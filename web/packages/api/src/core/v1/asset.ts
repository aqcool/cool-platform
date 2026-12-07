import { getAccessToken } from '../../shared/alova';

export type AssetCategory = 'avatar' | 'logo' | 'branding';

export interface UploadAssetResult {
  key: string;
  url: string;
}

/**
 * 上传 IAM 展示型图片（头像 / 站点 Logo / 登录品牌图标），并在传入 oldUrl 时由服务端清理同租户旧图。
 * POST /core/v1/assets/upload
 */
export async function uploadAsset(
  file: File,
  category: AssetCategory,
  oldUrl?: string
): Promise<UploadAssetResult> {
  const formData = new FormData();
  formData.append('file', file);
  formData.append('category', category);
  if (oldUrl) {
    formData.append('old_url', oldUrl);
  }

  const token = getAccessToken();
  const headers: Record<string, string> = {};
  if (token) {
    headers.Authorization = `Bearer ${token}`;
  }

  const response = await fetch('/core/v1/assets/upload', {
    method: 'POST',
    headers,
    body: formData,
    credentials: 'include',
  });

  const payload = await response.json().catch(() => ({}));
  if (!response.ok) {
    throw new Error(payload?.message || `上传图片失败 (${response.status})`);
  }
  return payload as UploadAssetResult;
}
