/**
 * Upload API - 文件上传（旧接口，已完全废弃）
 *
 * 接口状态：
 * - ⚠️ 已废弃：所有上传功能已迁移到 Storage 服务
 * - Core 不再承诺旧上传入口可用
 * - Storage 服务自动处理大文件分片
 *
 * 注意：
 * - 所有函数均已废弃，请使用 @/composables/useStorageUpload 替代
 * - Storage 服务使用 S3 预签名URL，自动处理大文件分片上传
 */

const deprecatedUploadError = new Error('请使用 Storage 服务上传 API');

/**
 * ⚠️ 已废弃：上传图片
 * 请使用 @/composables/useStorageUpload 替代
 * 
 * @deprecated 使用 useStorageUpload 替代
 */
export function UploadImage(params: Record<string, any>) {
  console.warn('UploadImage is deprecated, use Storage API instead', params);
  return Promise.reject(deprecatedUploadError);
}

/**
 * ⚠️ 已废弃：检查文件分片
 * Storage 服务使用 S3 预签名URL，自动处理大文件分片上传
 * 
 * @deprecated 使用 useStorageUpload 替代，无需手动检查分片
 */
export function CheckMultipart(params: Record<string, any>) {
  console.warn('CheckMultipart is deprecated, use Storage API instead', params);
  return Promise.reject(deprecatedUploadError);
}

/**
 * ⚠️ 已废弃：分片上传
 * Storage 服务使用 S3 预签名URL，自动处理大文件分片上传
 * 
 * @deprecated 使用 useStorageUpload 替代，S3 自动处理分片
 */
export function UploadPart(params: { file: File; chunkIndex: number; uploadId: string }) {
  console.warn('UploadPart is deprecated, use Storage API instead', params);
  return Promise.reject(deprecatedUploadError);
}
