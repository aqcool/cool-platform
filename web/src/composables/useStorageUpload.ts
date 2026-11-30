/**
 * Storage 上传 Hook
 * 封装预签名URL上传流程：initiateUpload → 直传S3 → confirmUpload
 * 大文件(>5MB)自动使用分片上传
 */
import { toast } from 'vue-sonner';
import { computed, reactive, unref } from 'vue';
import { useUploader } from 'alova/client';
import { uploadAlova } from '@/api/shared/alova';
import {
  initiateUpload,
  confirmUpload,
  getFile,
  initiateMultipartUpload,
  completeMultipartUpload,
  abortMultipartUpload,
  type File as StorageFile,
  type InitiateUploadRequest,
  type CompletedPart,
  BizType,
  FileVisibility,
} from '@/api/storage/v1/file';

const MULTIPART_THRESHOLD = 5 * 1024 * 1024; // 5MB

export interface UploadTask {
  id: string;
  file: File;
  progress: number;
  status: 'pending' | 'uploading' | 'confirming' | 'success' | 'error';
  error?: string;
  result?: StorageFile;
}

export interface UseStorageUploadOptions {
  /** 父目录ID，支持传入函数以获取最新值 */
  parentId?: number | (() => number);
  /** 业务类型 */
  bizType?: BizType;
  /** 可见性 */
  visibility?: FileVisibility;
  /** 上传进度回调 */
  onProgress?: (taskId: string, progress: number) => void;
  /** 单个文件上传成功回调 */
  onSuccess?: (taskId: string, file: StorageFile) => void;
  /** 单个文件上传失败回调 */
  onError?: (taskId: string, error: Error) => void;
  /** 所有文件上传完成回调 */
  onComplete?: (results: StorageFile[]) => void;
}

interface UploadContext {
  id: string;
  sha256: string;
  uploadInfoFileId: number;
  result?: StorageFile;
  confirming?: boolean;
  skipUpload?: boolean;
}

const uploadContextMap = new WeakMap<File, UploadContext>();

/**
 * 计算文件 SHA256
 */
async function calculateSHA256(file: File): Promise<string> {
  const buffer = await file.arrayBuffer();
  const hashBuffer = await crypto.subtle.digest('SHA-256', buffer);
  const hashArray = Array.from(new Uint8Array(hashBuffer));
  return hashArray.map((b) => b.toString(16).padStart(2, '0')).join('');
}

function createTaskId() {
  return `${Date.now()}-${Math.random().toString(36).slice(2, 11)}`;
}

function toError(error: unknown) {
  return error instanceof Error ? error : new Error('上传失败');
}

function toPercent(uploaded: number, total: number) {
  return total > 0 ? Math.round((uploaded / total) * 100) : 0;
}

export function useStorageUpload(options: UseStorageUploadOptions = {}) {
  const results: StorageFile[] = [];

  // 分片上传的响应式任务列表
  const multipartTasks = reactive<Map<string, UploadTask>>(new Map());

  const uploader = useUploader(({ file }) => {
    return uploadAlova.Put<StorageFile>('', file, {
      headers: {
        'Content-Type': file.type || 'application/octet-stream',
      },
      shareRequest: false,
      meta: {
        prepareUpload: async () => {
          const sha256 = await calculateSHA256(file);
          const parentIdValue =
            typeof options.parentId === 'function' ? options.parentId() : options.parentId;
          const uploadRequest: InitiateUploadRequest = {
            name: file.name,
            size: file.size,
            mime_type: file.type,
            biz_type: options.bizType,
            visibility: options.visibility,
            parent_id: parentIdValue || 0,
            sha256,
          };

          const uploadInfo = await initiateUpload(uploadRequest);
          const skipUpload = !uploadInfo.upload_url;
          uploadContextMap.set(file, {
            id: createTaskId(),
            sha256,
            uploadInfoFileId: uploadInfo.file_id,
            confirming: false,
            skipUpload,
          });

          return uploadInfo.upload_url || '__skip_upload__';
        },
      },
      transform: async () => {
        const context = uploadContextMap.get(file);
        if (!context) {
          throw new Error('上传上下文不存在');
        }

        context.confirming = true;
        const result = context.skipUpload
          ? await getFile(context.uploadInfoFileId)
          : await confirmUpload(context.uploadInfoFileId, context.sha256);
        context.confirming = false;
        context.result = result;
        return result;
      },
    });
  });

  const uploadTasks = computed<UploadTask[]>(() => {
    const alovaTasks = unref(uploader.fileList).map((item) => {
      const context = uploadContextMap.get(item.file);
      const progress = toPercent(item.progress.uploaded, item.progress.total);

      return {
        id: context?.id || item.file.name,
        file: item.file,
        progress,
        status: (context?.confirming
          ? 'confirming'
          : item.status === 1
            ? 'uploading'
            : item.status === 2
              ? 'success'
              : item.status === 3
                ? 'error'
                : 'pending') as UploadTask['status'],
        error: item.error?.message,
        result: context?.result,
      };
    });

    const multipartArr = Array.from(multipartTasks.values());
    return [...alovaTasks, ...multipartArr];
  });

  uploader.onSuccess(({ method, data }) => {
    const file = method.data as File;
    const context = uploadContextMap.get(file);
    const taskId = context?.id || file.name;
    const result = data as StorageFile;

    if (!results.some((item) => item.id === result.id)) {
      results.push(result);
    }
    options.onProgress?.(taskId, 100);
    options.onSuccess?.(taskId, result);
  });

  uploader.onError(({ method, error }) => {
    const file = method.data as File;
    const context = uploadContextMap.get(file);
    options.onError?.(context?.id || file.name, toError(error));
  });

  /**
   * 分片上传单个大文件
   */
  async function uploadFileMultipart(file: File): Promise<StorageFile> {
    const taskId = createTaskId();
    const task: UploadTask = reactive({
      id: taskId,
      file,
      progress: 0,
      status: 'uploading',
    });
    multipartTasks.set(taskId, task);

    let uploadId = '';
    let fileId = 0;

    try {
      const sha256 = await calculateSHA256(file);
      const parentIdValue =
        typeof options.parentId === 'function' ? options.parentId() : options.parentId;

      // 1. 发起分片上传
      const info = await initiateMultipartUpload({
        name: file.name,
        size: file.size,
        mime_type: file.type,
        biz_type: options.bizType,
        visibility: options.visibility,
        parent_id: parentIdValue || 0,
        sha256,
      });

      uploadId = info.upload_id;
      fileId = info.file_id;
      const partSize = info.part_size;

      // 2. 逐片上传
      const completedParts: CompletedPart[] = [];
      const totalParts = info.parts.length;

      for (let i = 0; i < totalParts; i++) {
        const part = info.parts[i];
        const start = i * partSize;
        const end = Math.min(start + partSize, file.size);
        const blob = file.slice(start, end);

        const response = await fetch(part.upload_url, {
          method: 'PUT',
          headers: { 'Content-Type': 'application/octet-stream' },
          body: blob,
        });

        if (!response.ok) {
          throw new Error(`分片 ${part.part_number} 上传失败: ${response.status}`);
        }

        const etag = response.headers.get('ETag') || '';
        completedParts.push({
          part_number: part.part_number,
          etag: etag.replace(/"/g, ''),
        });

        task.progress = Math.round(((i + 1) / totalParts) * 100);
        options.onProgress?.(taskId, task.progress);
      }

      // 3. 完成分片上传
      task.status = 'confirming';
      const result = await completeMultipartUpload({
        file_id: fileId,
        upload_id: uploadId,
        parts: completedParts,
      });

      task.status = 'success';
      task.progress = 100;
      task.result = result;

      if (!results.some((item) => item.id === result.id)) {
        results.push(result);
      }
      options.onSuccess?.(taskId, result);
      return result;
    } catch (err) {
      task.status = 'error';
      task.error = toError(err).message;
      options.onError?.(taskId, toError(err));

      // 尝试中止分片上传
      if (uploadId && fileId) {
        try {
          await abortMultipartUpload(fileId, uploadId);
        } catch {
          /* ignore */
        }
      }
      throw err;
    } finally {
      multipartTasks.delete(taskId);
    }
  }

  async function appendAndUpload(files: File[]) {
    if (files.length === 0) return [];
    const beforeCount = results.length;

    // 按大小分流
    const smallFiles = files.filter((f) => f.size <= MULTIPART_THRESHOLD);
    const largeFiles = files.filter((f) => f.size > MULTIPART_THRESHOLD);

    // 小文件走原有 alova uploader
    if (smallFiles.length > 0) {
      await uploader.appendFiles(smallFiles.map((file) => ({ file })));
      await uploader.upload();
    }

    // 大文件走分片上传
    for (const file of largeFiles) {
      try {
        await uploadFileMultipart(file);
      } catch {
        /* error already handled in uploadFileMultipart */
      }
    }

    const currentResults = results.slice(beforeCount);
    options.onComplete?.(currentResults);

    if (currentResults.length > 0) {
      toast.success(`成功上传 ${currentResults.length} 个文件`);
    }

    const errors = unref(uploader.fileList)
      .filter((item) => item.status === 3)
      .map((item) => item.error)
      .filter(Boolean);

    if (errors.length > 0 && currentResults.length === 0) {
      throw errors[0];
    }

    return currentResults;
  }

  /**
   * 上传单个文件
   */
  async function uploadFile(file: File): Promise<StorageFile> {
    await clearTasks();
    const [result] = await appendAndUpload([file]);

    if (!result) {
      throw new Error('上传失败');
    }

    return result;
  }

  /**
   * 批量上传文件
   */
  async function uploadFiles(files: File[]): Promise<StorageFile[]> {
    return appendAndUpload(files);
  }

  /**
   * 清除上传任务
   */
  async function clearTasks() {
    await uploader.abort();
    uploader.removeFiles();
    results.splice(0, results.length);
  }

  return {
    uploadTasks,
    isUploading: computed(() => Boolean(unref(uploader.uploading))),
    fileList: uploader.fileList,
    progress: uploader.progress,
    successCount: uploader.successCount,
    failCount: uploader.failCount,
    abort: uploader.abort,
    removeFiles: uploader.removeFiles,
    uploadFile,
    uploadFiles,
    clearTasks,
  };
}
