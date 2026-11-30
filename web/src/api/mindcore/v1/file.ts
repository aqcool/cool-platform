import { mindcoreAlova } from '@/api/shared/alova';

export interface File {
  id: string;
  tenant_id: string;
  name: string;
  mime_type: string;
  size: number;
  storage_uri: string;
  storage_provider: string;
  owner_id: string;
  created_at: string;
  updated_at: string;
}

export interface FileSet {
  items: File[];
  total: number;
}

export function GetFile(id: string | number) {
  return mindcoreAlova.Get<File>('/v1/file/detail', { params: { id } });
}

export function ListFiles(params?: { page?: number; page_size?: number; filter?: string }) {
  return mindcoreAlova.Get<FileSet>('/v1/file/list', { params });
}

export function DeleteFile(id: string | number) {
  return mindcoreAlova.Post<void>('/v1/file/delete', { id });
}
