import { storageAlova } from '@/api/shared/alova';
import type { PageRequest } from '@/types/api';

export enum FileStatus {
  FILE_STATUS_PENDING = 0,
  FILE_STATUS_UPLOADED = 1,
}

export enum FileVisibility {
  FILE_VISIBILITY_PRIVATE = 1,
  FILE_VISIBILITY_TENANT = 2,
  FILE_VISIBILITY_PUBLIC = 3,
}

export enum BizType {
  BIZ_TYPE_GENERAL = 1,
  BIZ_TYPE_AVATAR = 2,
  BIZ_TYPE_DOCUMENT = 3,
  BIZ_TYPE_CALL_RECORDING = 4,
}

export interface File {
  id: number;
  tenant_id: number;
  type: string;
  parent_id: number;
  level: number;
  tree: string;
  name: string;
  ext: string;
  mime_type: string;
  size: number;
  bucket: string;
  object_key: string;
  sha256: string;
  status: FileStatus;
  biz_type: BizType;
  visibility: FileVisibility;
  uploaded_by: number;
  created_at?: string;
  updated_at?: string;
}

export interface FileSet {
  items: File[];
  total: number;
}

export interface UploadInfo {
  upload_id: string;
  file_id: number;
  upload_url: string;
  expires_at: string;
}

export interface DownloadInfo {
  download_url: string;
  expires_at: string;
}

export interface InitiateUploadRequest {
  parent_id: number;
  name: string;
  size: number;
  mime_type: string;
  biz_type?: BizType;
  visibility?: FileVisibility;
  sha256?: string;
}

export interface ListFilesRequest extends PageRequest {
  parent_id?: number;
  type?: string;
  order_by?: string;
}

export interface UpdateFileRequest {
  file: Partial<File>;
}

export interface MoveFileRequest {
  target_parent_id: number;
}

export interface BatchDeleteFilesRequest {
  ids: number[];
}

export interface BatchGetDownloadUrlsRequest {
  ids: number[];
  expires_in?: number;
}

export interface BatchGetDownloadUrlsResponse {
  download_urls: Record<number, DownloadInfo>;
}

export interface CreateFolderRequest {
  parent_id: number;
  name: string;
}

export interface CreateFolderResponse {
  file: File;
}

export interface MoveFolderRequest {
  new_parent_id: number;
}

export function initiateUpload(data: InitiateUploadRequest) {
  return storageAlova.Post<UploadInfo>('/storage/v1/file/initiate-upload', data);
}

export function confirmUpload(id: number, sha256?: string) {
  return storageAlova.Post<File>('/storage/v1/file/confirm-upload', { id, sha256 });
}

export function getDownloadUrl(objectKey: string, expiresIn?: number) {
  return storageAlova.Get<DownloadInfo>('/storage/v1/file/download-url', {
    params: { object_key: objectKey, ...(expiresIn ? { expires_in: expiresIn } : {}) },
  });
}

export function listFiles(params?: ListFilesRequest) {
  return storageAlova.Get<FileSet>('/storage/v1/file/list', { params });
}

export function getFile(id: number) {
  return storageAlova.Get<File>('/storage/v1/file/detail', { params: { id } });
}

export function updateFile(file: Partial<File>) {
  return storageAlova.Post<File>('/storage/v1/file/update', {
    id: file.id,
    name: file.name,
    biz_type: file.biz_type,
    visibility: file.visibility,
  });
}

export function deleteFile(id: number) {
  return storageAlova.Post<void>('/storage/v1/file/delete', { id });
}

export function batchDeleteFiles(ids: number[]) {
  return storageAlova.Post<void>('/storage/v1/file/batch-delete', { ids });
}

export function moveFile(id: number, targetParentId: number) {
  return storageAlova.Post<File>('/storage/v1/file/move', {
    id,
    target_parent_id: targetParentId,
  });
}

export function batchGetDownloadUrls(ids: number[], expiresIn?: number) {
  return storageAlova.Post<BatchGetDownloadUrlsResponse>('/storage/v1/file/batch-download-urls', {
    ids,
    expires_in: expiresIn,
  });
}

export function createFolder(data: CreateFolderRequest) {
  return storageAlova.Post<CreateFolderResponse>('/storage/v1/file/create-folder', data);
}

export function deleteFolder(id: number) {
  return storageAlova.Post<void>('/storage/v1/file/delete-folder', { id });
}

export function moveFolder(id: number, newParentId: number) {
  return storageAlova.Post<File>('/storage/v1/file/move-folder', {
    id,
    new_parent_id: newParentId,
  });
}

export interface MultipartUploadInfo {
  upload_id: string;
  file_id: number;
  part_size: number;
  parts: PartInfo[];
}

export interface PartInfo {
  part_number: number;
  upload_url: string;
}

export interface CompletedPart {
  part_number: number;
  etag: string;
}

export interface CompleteMultipartUploadRequest {
  file_id: number;
  upload_id: string;
  parts: CompletedPart[];
}

export function initiateMultipartUpload(data: InitiateUploadRequest) {
  return storageAlova.Post<MultipartUploadInfo>('/storage/v1/file/initiate-multipart-upload', data);
}

export function completeMultipartUpload(data: CompleteMultipartUploadRequest) {
  return storageAlova.Post<File>('/storage/v1/file/complete-multipart-upload', data);
}

export function abortMultipartUpload(fileId: number, uploadId: string) {
  return storageAlova.Post<void>('/storage/v1/file/abort-multipart-upload', {
    file_id: fileId,
    upload_id: uploadId,
  });
}
