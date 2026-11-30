import { mindcoreAlova, getAccessToken, refreshAccessToken } from '@/api/shared/alova';
export interface Artifact {
  id: string;
  name: string;
  version: number;
  mime_type: string;
  size_bytes: string;
  session_id: string;
  source_session_id: string;
  agent_id: string;
  run_id: string;
  agent_name: string;
  storage_status: 'available' | 'missing' | 'deleted';
  created_at: string;
}
export function ListArtifacts(
  params: { page?: number; page_size?: number; keyword?: string; kind?: string } = {}
) {
  return mindcoreAlova.Get<{ items: Artifact[]; total: number }>('/mindcore/v1/artifact/list', {
    params,
    cacheFor: null,
  });
}
export function ListArtifactVersions(params: { id: string; page?: number; page_size?: number }) {
  return mindcoreAlova.Get<{ items: Artifact[]; total: number }>('/mindcore/v1/artifact/versions', {
    params,
    cacheFor: null,
  });
}
export function DeleteArtifact(params: { id: string; all_versions?: boolean }) {
  return mindcoreAlova.Post<{ deleted: number }>('/mindcore/v1/artifact/delete', params);
}
export function BackfillArtifacts() {
  return mindcoreAlova.Post<{ indexed: number }>('/mindcore/v1/artifact/backfill', {});
}
export async function DownloadArtifact(params: {
  id?: string;
  session_id?: string;
  name?: string;
  version?: number;
}) {
  const query = new URLSearchParams();
  for (const [key, value] of Object.entries(params))
    if (value !== undefined) query.set(key, String(value));
  const accessToken = getAccessToken();
  let response = await fetch(`/mindcore/v1/artifact/download?${query}`, {
    headers: { Authorization: `Bearer ${accessToken}` },
  });
  if (response.status === 401) {
    const refreshed = await refreshAccessToken(accessToken);
    response = await fetch(`/mindcore/v1/artifact/download?${query}`, {
      headers: { Authorization: `Bearer ${refreshed}` },
    });
  }
  if (!response.ok) {
    const body = await response.json().catch(() => null);
    throw new Error(body?.message || `下载失败（${response.status}）`);
  }
  const blob = await response.blob();
  const disposition = response.headers.get('Content-Disposition') || '';
  const encoded = disposition.match(/filename\*=utf-8''([^;]+)/i)?.[1];
  const plain =
    disposition.match(/filename="([^"]+)"/)?.[1] || disposition.match(/filename=([^;]+)/)?.[1];
  const filename = encoded
    ? decodeURIComponent(encoded)
    : plain ||
      params.name
        ?.replace(/^user:/, '')
        .split('/')
        .pop() ||
      'artifact';
  const url = URL.createObjectURL(blob);
  const link = document.createElement('a');
  link.href = url;
  link.download = filename;
  document.body.appendChild(link);
  link.click();
  link.remove();
  setTimeout(() => URL.revokeObjectURL(url), 1000);
}
