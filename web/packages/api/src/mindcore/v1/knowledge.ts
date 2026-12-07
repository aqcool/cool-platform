import { getAccessToken, mindcoreAlova } from "../../shared/alova";

export type KnowledgeType = "corpus" | "faq" | "wiki";
export type KnowledgeStatus = "active" | "disabled";
export type KnowledgeItemKind =
  | "document"
  | "web"
  | "manual"
  | "faq"
  | "wiki"
  | "image"
  | "audio"
  | "video";
export type KnowledgeItemStatus = "pending" | "processing" | "ready" | "failed" | "disabled";
export type KnowledgeChunkKind =
  | "text"
  | "parent"
  | "table"
  | "image"
  | "image_region"
  | "audio_segment"
  | "video_scene"
  | "keyframe"
  | "faq_canonical"
  | "faq_similar"
  | "faq_negative"
  | "wiki";
export type KnowledgeChunkStatus = "pending" | "ready" | "failed";

export interface KnowledgeMetadataField {
  key: string;
  name: string;
  type: "string" | "number" | "boolean" | "date" | "datetime" | "string_array";
  required?: boolean;
  filterable?: boolean;
  multiple?: boolean;
  default_value?: unknown;
}

export type KnowledgeGraphPropertyType =
  | "KNOWLEDGE_GRAPH_PROPERTY_TYPE_STRING"
  | "KNOWLEDGE_GRAPH_PROPERTY_TYPE_NUMBER"
  | "KNOWLEDGE_GRAPH_PROPERTY_TYPE_INTEGER"
  | "KNOWLEDGE_GRAPH_PROPERTY_TYPE_BOOLEAN"
  | "KNOWLEDGE_GRAPH_PROPERTY_TYPE_DATE"
  | "KNOWLEDGE_GRAPH_PROPERTY_TYPE_DATETIME";

export interface KnowledgeGraphPropertySchema {
  key: string;
  name: string;
  type: KnowledgeGraphPropertyType;
  required: boolean;
  multiple: boolean;
  enum_values: string[];
  description: string;
}

export interface KnowledgeGraphEntitySchema {
  key: string;
  name: string;
  description: string;
  properties: KnowledgeGraphPropertySchema[];
}

export interface KnowledgeGraphRelationSchema {
  key: string;
  name: string;
  description: string;
  source_entity_types: string[];
  target_entity_types: string[];
  directed: boolean;
  prior_weight: number;
  properties: KnowledgeGraphPropertySchema[];
}

export interface KnowledgeGraphExtractionExample {
  text: string;
  entities: Record<string, unknown>[];
  relations: Record<string, unknown>[];
}

export interface KnowledgeGraphConfig {
  enabled: boolean;
  entity_types: KnowledgeGraphEntitySchema[];
  relation_types: KnowledgeGraphRelationSchema[];
  instructions: string;
  examples: KnowledgeGraphExtractionExample[];
}

export interface KnowledgeProcessingConfig {
  parent_child: boolean;
  chunk_size: number;
  chunk_overlap: number;
  parent_chunk_size: number;
  graph?: KnowledgeGraphConfig;
  media?: KnowledgeMediaProcessingConfig;
}

export interface KnowledgeMediaProcessingConfig {
  enabled: boolean;
  language: string;
  diarization: boolean;
  max_shard_duration_ms: number | string;
  shard_overlap_ms: number | string;
  scene_detection: boolean;
  scene_threshold: number;
  max_keyframes_per_scene: number;
  vision_caption: boolean;
  audio_events: boolean;
  multimodal_index: boolean;
  retrieval_window_ms: number | string;
}

export interface KnowledgeModelBindings {
  embedding: string;
  vision: string;
  asr: string;
  ocr: string;
  graph_extract: string;
  document_parse: string;
  audio_event: string;
  multimodal_embedding: string;
}

export interface Knowledge {
  id: string;
  tenant_id: string;
  name: string;
  type: KnowledgeType;
  status: KnowledgeStatus;
  icon_uri: string;
  processing_config: KnowledgeProcessingConfig;
  model_bindings: KnowledgeModelBindings;
  metadata_schema: KnowledgeMetadataField[];
  owner_id: string;
  creator_id: string;
  item_count: number;
  chunk_count: number;
  created_at: string;
  updated_at: string;
}

export interface KnowledgeItem {
  id: string;
  tenant_id: string;
  knowledge_id: string;
  parent_id?: string;
  kind: KnowledgeItemKind;
  title: string;
  content: string;
  slug: string;
  sort_order: number;
  source_uri: string;
  object_key: string;
  mime_type: string;
  size_bytes: string | number;
  content_hash: string;
  media_info: Record<string, unknown>;
  artifacts?: Record<string, unknown>[];
  custom_metadata: Record<string, unknown>;
  source_refs: Record<string, unknown>[];
  status: KnowledgeItemStatus;
  hatchet_run_id: string;
  fail_reason: string;
  creator_id: string;
  chunk_count: number;
  created_at: string;
  updated_at: string;
}

export interface KnowledgeChunk {
  id: string;
  tenant_id: string;
  knowledge_id: string;
  item_id: string;
  parent_id?: string;
  kind: KnowledgeChunkKind;
  sequence: number;
  content: string;
  embedding_content: string;
  token_count: number;
  content_hash: string;
  locator: Record<string, unknown>;
  metadata: Record<string, unknown>;
  artifacts?: Record<string, unknown>[];
  enabled: boolean;
  status: KnowledgeChunkStatus;
  fail_reason: string;
  hit_count: string | number;
  creator_id: string;
  created_at: string;
  updated_at: string;
}

export interface PageResult<T> {
  items: T[];
  total: number;
}

export function CreateKnowledge(params: {
  name: string;
  type: KnowledgeType;
  icon_uri?: string;
  processing_config?: KnowledgeProcessingConfig;
  model_bindings?: KnowledgeModelBindings;
  metadata_schema?: KnowledgeMetadataField[];
}) {
  return mindcoreAlova.Post<Knowledge>("/mindcore/v1/knowledge/create", params);
}

export function GetKnowledge(id: string | number) {
  return mindcoreAlova.Get<Knowledge>("/mindcore/v1/knowledge/detail", { params: { id } });
}

export function UpdateKnowledge(
  id: string | number,
  params: Partial<
    Pick<
      Knowledge,
      "name" | "type" | "status" | "icon_uri" | "processing_config" | "model_bindings"
    >
  > & {
    metadata_schema?: KnowledgeMetadataField[];
    replace_metadata_schema?: boolean;
  }
) {
  return mindcoreAlova.Post<Knowledge>("/mindcore/v1/knowledge/update", { id, ...params });
}

export function ListKnowledges(params?: {
  mine_only?: boolean;
  page?: number;
  page_size?: number;
  filter?: string;
  order_by?: string;
  keyword?: string;
  type?: KnowledgeType;
  status?: KnowledgeStatus;
}) {
  return mindcoreAlova.Get<PageResult<Knowledge>>("/mindcore/v1/knowledge/list", { params });
}

export function DeleteKnowledge(id: string | number) {
  return mindcoreAlova.Post<Knowledge>("/mindcore/v1/knowledge/delete", { id });
}

export function isKnowledgeRuntimeEnabled(knowledge?: Pick<Knowledge, "status"> | null) {
  return knowledge?.status === "active";
}

export function CreateKnowledgeItem(
  knowledgeId: string | number,
  params: {
    parent_id?: string | number;
    kind: KnowledgeItemKind;
    title: string;
    content?: string;
    slug?: string;
    sort_order?: number;
    source_uri?: string;
    mime_type?: string;
    custom_metadata?: Record<string, unknown>;
    source_refs?: Record<string, unknown>[];
  }
) {
  return mindcoreAlova.Post<KnowledgeItem>("/mindcore/v1/knowledge/item/create", {
    knowledge_id: knowledgeId,
    ...params,
  });
}

export function GetKnowledgeItem(knowledgeId: string | number, itemId: string | number) {
  return mindcoreAlova.Get<KnowledgeItem>("/mindcore/v1/knowledge/item/detail", {
    params: { knowledge_id: knowledgeId, item_id: itemId },
  });
}

export function UpdateKnowledgeItem(
  knowledgeId: string | number,
  itemId: string | number,
  params: Partial<
    Pick<
      KnowledgeItem,
      | "title"
      | "content"
      | "slug"
      | "sort_order"
      | "source_uri"
      | "custom_metadata"
      | "source_refs"
      | "status"
    >
  > & {
    parent_id?: string | number;
    clear_parent?: boolean;
    replace_source_refs?: boolean;
  }
) {
  return mindcoreAlova.Post<KnowledgeItem>("/mindcore/v1/knowledge/item/update", {
    knowledge_id: knowledgeId,
    item_id: itemId,
    ...params,
  });
}

export function ListKnowledgeItems(
  knowledgeId: string | number,
  params?: {
    page?: number;
    page_size?: number;
    filter?: string;
    order_by?: string;
    keyword?: string;
    kind?: KnowledgeItemKind;
    status?: KnowledgeItemStatus;
    parent_id?: string | number;
    root_only?: boolean;
  }
) {
  return mindcoreAlova.Get<PageResult<KnowledgeItem>>("/mindcore/v1/knowledge/item/list", {
    params: { knowledge_id: knowledgeId, ...params },
  });
}

export function DeleteKnowledgeItem(knowledgeId: string | number, itemId: string | number) {
  return mindcoreAlova.Post<KnowledgeItem>("/mindcore/v1/knowledge/item/delete", {
    knowledge_id: knowledgeId,
    item_id: itemId,
  });
}

export function UploadKnowledgeItem(
  knowledgeId: string | number,
  file: File,
  options: { kind: KnowledgeItemKind; title?: string; custom_metadata?: Record<string, unknown> }
) {
  const formData = new FormData();
  formData.append("knowledge_id", String(knowledgeId));
  formData.append("kind", options.kind);
  formData.append("title", options.title || file.name);
  formData.append("file", file);
  if (options.custom_metadata)
    formData.append("custom_metadata", JSON.stringify(options.custom_metadata));
  return mindcoreAlova.Post<KnowledgeItem>("/mindcore/v1/knowledge/item/upload", formData);
}

export function CreateKnowledgeChunk(
  knowledgeId: string | number,
  itemId: string | number,
  params: {
    parent_id?: string | number;
    kind?: KnowledgeChunkKind;
    sequence?: number;
    content: string;
    embedding_content?: string;
    token_count?: number;
    locator?: Record<string, unknown>;
    metadata?: Record<string, unknown>;
    artifacts?: Record<string, unknown>[];
    enabled?: boolean;
  }
) {
  return mindcoreAlova.Post<KnowledgeChunk>("/mindcore/v1/knowledge/chunk/create", {
    knowledge_id: knowledgeId,
    item_id: itemId,
    ...params,
  });
}

export function GetKnowledgeChunk(knowledgeId: string | number, chunkId: string | number) {
  return mindcoreAlova.Get<KnowledgeChunk>("/mindcore/v1/knowledge/chunk/detail", {
    params: { knowledge_id: knowledgeId, chunk_id: chunkId },
  });
}

export function UpdateKnowledgeChunk(
  knowledgeId: string | number,
  chunkId: string | number,
  params: Partial<
    Pick<
      KnowledgeChunk,
      | "kind"
      | "sequence"
      | "content"
      | "embedding_content"
      | "token_count"
      | "locator"
      | "metadata"
      | "artifacts"
      | "enabled"
      | "status"
      | "fail_reason"
    >
  > & {
    parent_id?: string | number;
    clear_parent?: boolean;
    replace_artifacts?: boolean;
  }
) {
  return mindcoreAlova.Post<KnowledgeChunk>("/mindcore/v1/knowledge/chunk/update", {
    knowledge_id: knowledgeId,
    chunk_id: chunkId,
    ...params,
  });
}

export function ListKnowledgeChunks(
  knowledgeId: string | number,
  itemId: string | number,
  params?: {
    page?: number;
    page_size?: number;
    order_by?: string;
    parent_id?: string | number;
    root_only?: boolean;
  }
) {
  return mindcoreAlova.Get<PageResult<KnowledgeChunk>>("/mindcore/v1/knowledge/chunk/list", {
    params: { knowledge_id: knowledgeId, item_id: itemId, ...params },
  });
}

export function DeleteKnowledgeChunk(knowledgeId: string | number, chunkId: string | number) {
  return mindcoreAlova.Post<KnowledgeChunk>("/mindcore/v1/knowledge/chunk/delete", {
    knowledge_id: knowledgeId,
    chunk_id: chunkId,
  });
}

export async function fetchKnowledgeObjectBlob(objectKey: string): Promise<Blob> {
  const token = getAccessToken();
  const headers: Record<string, string> = {};
  if (token) {
    headers.Authorization = `Bearer ${token}`;
  }
  const res = await fetch(`/mindcore/v1/knowledge/object?key=${encodeURIComponent(objectKey)}`, {
    method: "GET",
    headers,
    credentials: "include",
  });
  if (!res.ok) {
    const text = await res.text().catch(() => "");
    throw new Error(text || `加载知识库对象失败 (${res.status})`);
  }
  return res.blob();
}
