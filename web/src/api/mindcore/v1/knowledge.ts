import { mindcoreAlova } from '@/api/shared/alova';

export interface Knowledge {
  id: string;
  tenant_id: string;
  name: string;
  description: string;
  owner_id: string;
  format_type: string;
  status: number;
  icon_uri: string;
  created_at: string;
  updated_at: string;
}

export interface KnowledgeSet {
  items: Knowledge[];
  total: number;
}

export interface KnowledgeDocument {
  id: string;
  tenant_id: string;
  knowledge_id: string;
  name: string;
  source_uri: string;
  mime_type: string;
  status: number;
  parse_status: number;
  chunk_count: number;
  created_at: string;
  updated_at: string;
}

export interface KnowledgeDocumentSet {
  items: KnowledgeDocument[];
  total: number;
}

export interface KnowledgeChunk {
  id: string;
  tenant_id: string;
  document_id: string;
  content: string;
  metadata_json: string;
  embedding_status: number;
  created_at: string;
}

export interface KnowledgeChunkSet {
  items: KnowledgeChunk[];
  total: number;
}

export function CreateKnowledge(params: {
  name: string;
  description?: string;
  format_type?: string;
  icon_uri?: string;
}) {
  return mindcoreAlova.Post<Knowledge>('/v1/knowledge/create', params);
}

export function GetKnowledge(id: string | number) {
  return mindcoreAlova.Get<Knowledge>('/v1/knowledge/detail', { params: { id } });
}

export function UpdateKnowledge(
  id: string | number,
  params: { name?: string; description?: string; icon_uri?: string; status?: number }
) {
  return mindcoreAlova.Post<Knowledge>('/v1/knowledge/update', { id, ...params });
}

export function ListKnowledges(params?: {
  page?: number;
  page_size?: number;
  filter?: string;
  order_by?: string;
}) {
  return mindcoreAlova.Get<KnowledgeSet>('/v1/knowledge/list', { params });
}

export function DeleteKnowledge(id: string | number) {
  return mindcoreAlova.Post<void>('/v1/knowledge/delete', { id });
}

export function CreateKnowledgeDocument(
  knowledgeId: string | number,
  params: { name: string; source_uri?: string; mime_type?: string }
) {
  return mindcoreAlova.Post<KnowledgeDocument>('/v1/knowledge/document/create', {
    knowledge_id: knowledgeId,
    ...params,
  });
}

export function ListKnowledgeDocuments(
  knowledgeId: string | number,
  params?: { page?: number; page_size?: number; filter?: string; order_by?: string }
) {
  return mindcoreAlova.Get<KnowledgeDocumentSet>('/v1/knowledge/documents', {
    params: { knowledge_id: knowledgeId, ...params },
  });
}

export function DeleteKnowledgeDocument(
  knowledgeId: string | number,
  documentId: string | number
) {
  return mindcoreAlova.Post<void>('/v1/knowledge/document/delete', {
    knowledge_id: knowledgeId,
    document_id: documentId,
  });
}

export function UpdateKnowledgeDocument(
  knowledgeId: string | number,
  documentId: string | number,
  params: { name?: string; source_uri?: string; mime_type?: string; status?: number }
) {
  return mindcoreAlova.Post<KnowledgeDocument>('/v1/knowledge/document/update', {
    knowledge_id: knowledgeId,
    document_id: documentId,
    ...params,
  });
}

export function GetKnowledgeDocument(
  knowledgeId: string | number,
  documentId: string | number
) {
  return mindcoreAlova.Get<KnowledgeDocument>('/v1/knowledge/document/detail', {
    params: { knowledge_id: knowledgeId, document_id: documentId },
  });
}

export function GetDocument(id: string | number) {
  return mindcoreAlova.Get<KnowledgeDocument>('/v1/knowledge/document/detail', { params: { id } });
}

export function ListKnowledgeChunks(
  knowledgeId: string | number,
  documentId: string | number,
  params?: { page?: number; page_size?: number }
) {
  return mindcoreAlova.Get<KnowledgeChunkSet>('/v1/knowledge/chunks', {
    params: { knowledge_id: knowledgeId, document_id: documentId, ...params },
  });
}

export function UpdateKnowledgeChunk(
  chunkId: string | number,
  params: { content?: string; metadata_json?: string }
) {
  return mindcoreAlova.Post<KnowledgeChunk>('/v1/knowledge/chunk/update', { id: chunkId, ...params });
}

export function UploadKnowledgeDocument(
  knowledgeId: string | number,
  file: File,
  options?: { name?: string }
) {
  const formData = new FormData();
  formData.append('file', file);
  formData.append('knowledge_id', String(knowledgeId));
  if (options?.name) {
    formData.append('name', options.name);
  }
  return mindcoreAlova.Post<KnowledgeDocument>('/v1/knowledge/document/upload', formData);
}

export interface DocumentProgress {
  document_id: string;
  parse_status: number;
  current_stage: string;
  processed_count: number;
  total_count: number;
  error_message: string;
  chunk_count: number;
}

export function GetDocumentProgress(documentId: string | number) {
  return mindcoreAlova.Get<{ progress: DocumentProgress }>('/v1/knowledge/document/progress', {
    params: { document_id: documentId },
  });
}

export function CreateKnowledgeChunk(
  documentId: string | number,
  params: { content: string; metadata_json?: string }
) {
  return mindcoreAlova.Post<KnowledgeChunk>('/v1/knowledge/chunk/create', {
    document_id: documentId,
    ...params,
  });
}

export function DeleteKnowledgeChunk(chunkId: string | number) {
  return mindcoreAlova.Post<void>('/v1/knowledge/chunk/delete', { id: chunkId });
}

export interface DocumentReview {
  id: string;
  tenant_id: string;
  document_id: string;
  reviewer_id: string;
  status: number;
  comments: string;
  reviewed_at: string;
  created_at: string;
}

export function CreateDocumentReview(
  documentId: string | number,
  params: { reviewer_id?: number; comments?: string }
) {
  return mindcoreAlova.Post<DocumentReview>('/v1/knowledge/document/review/create', {
    document_id: documentId,
    ...params,
  });
}

export function GetDocumentReview(documentId: string | number) {
  return mindcoreAlova.Get<DocumentReview>('/v1/knowledge/document/review', {
    params: { document_id: documentId },
  });
}

export function SaveDocumentReview(
  documentId: string | number,
  params: { status: number; comments?: string; reviewer_id: number }
) {
  return mindcoreAlova.Post<DocumentReview>('/v1/knowledge/document/review/save', {
    document_id: documentId,
    ...params,
  });
}

export function UpdateChunkEmbeddingStatus(
  chunkId: string | number,
  params: { embedding_status: number; error_message?: string }
) {
  return mindcoreAlova.Post<KnowledgeChunk>('/v1/knowledge/chunk/embedding-status', {
    id: chunkId,
    ...params,
  });
}
