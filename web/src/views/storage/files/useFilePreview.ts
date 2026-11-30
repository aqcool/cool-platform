import { ref } from 'vue';
import { toast } from 'vue-sonner';
import { getDownloadUrl } from '@/api/storage';

interface FilePreviewState {
  isOpen: boolean;
  objectKey: string | null;
  fileUrl: string | null;
  fileName: string;
  mimeType: string;
  fileSize: string;
  loading: boolean;
  error: string | null;
}

interface UseFilePreviewReturn {
  state: FilePreviewState;
  openPreview: (
    objectKey: string,
    fileName: string,
    mimeType?: string,
    fileSize?: string
  ) => Promise<void>;
  closePreview: () => void;
  retryLoad: () => Promise<void>;
  downloadFile: () => void;
}

// URL 缓存（简单实现，避免频繁调用 API）
const urlCache = new Map<string, { url: string; timestamp: number }>();
const CACHE_DURATION = 5 * 60 * 1000; // 5 分钟缓存

/**
 * 文件预览 Composable
 * 处理文件预览的状态管理和 URL 获取
 */
export function useFilePreview(): UseFilePreviewReturn {
  const state = ref<FilePreviewState>({
    isOpen: false,
    objectKey: null,
    fileUrl: null,
    fileName: '',
    mimeType: '',
    fileSize: '',
    loading: false,
    error: null,
  });

  /**
   * 获取文件下载 URL（带缓存）
   */
  const fetchFileUrl = async (objectKey: string): Promise<string> => {
    if (!objectKey) {
      throw new Error('object_key 为空');
    }
    // 检查缓存
    const cached = urlCache.get(objectKey);
    if (cached && Date.now() - cached.timestamp < CACHE_DURATION) {
      return cached.url;
    }

    // 调用 API 获取 URL
    const response = await getDownloadUrl(objectKey);
    const url = response.download_url;

    // 更新缓存
    urlCache.set(objectKey, {
      url,
      timestamp: Date.now(),
    });

    return url;
  };

  /**
   * 打开文件预览
   */
  const openPreview = async (
    objectKey: string,
    fileName: string,
    mimeType?: string,
    fileSize?: string
  ): Promise<void> => {
    try {
      state.value.loading = true;
      state.value.error = null;
      state.value.objectKey = objectKey;
      state.value.fileName = fileName;
      state.value.mimeType = mimeType || '';
      state.value.fileSize = fileSize || '';
      state.value.isOpen = true;

      // 获取文件 URL
      const url = await fetchFileUrl(objectKey);
      state.value.fileUrl = url;
      state.value.loading = false;
    } catch (error: any) {
      state.value.loading = false;
      state.value.error = error.message || '获取文件链接失败';
      state.value.isOpen = true; // 即使失败也打开对话框，显示错误信息
      toast.error('无法预览文件');
    }
  };

  /**
   * 关闭文件预览
   */
  const closePreview = (): void => {
    state.value.isOpen = false;
    state.value.fileUrl = null;
    state.value.objectKey = null;
    state.value.fileName = '';
    state.value.mimeType = '';
    state.value.fileSize = '';
    state.value.loading = false;
    state.value.error = null;
  };

  /**
   * 重试加载文件
   */
  const retryLoad = async (): Promise<void> => {
    if (state.value.objectKey) {
      // 清除缓存，强制重新获取
      urlCache.delete(state.value.objectKey);

      await openPreview(
        state.value.objectKey,
        state.value.fileName,
        state.value.mimeType,
        state.value.fileSize
      );
    }
  };

  /**
   * 下载文件
   */
  const downloadFile = (): void => {
    if (state.value.fileUrl) {
      window.open(state.value.fileUrl, '_blank');
    }
  };

  return {
    state: state.value,
    openPreview,
    closePreview,
    retryLoad,
    downloadFile,
  };
}

/**
 * 清理 URL 缓存
 */
export function clearUrlCache(): void {
  urlCache.clear();
}
