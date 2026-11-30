export type ParsedItemKind = "document" | "image" | "audio" | "video";
export type ParsedContentLayer = "parsed" | "event" | "chunk";
export type ParsedContentRole =
  | "heading"
  | "paragraph"
  | "table"
  | "image"
  | "transcript"
  | "audio_event"
  | "scene"
  | "keyframe"
  | "chunk";

export interface PageBounds {
  x: number;
  y: number;
  width: number;
  height: number;
}

export interface PageLocator {
  type: "page";
  page: number;
  bounds?: PageBounds;
}

export interface TimelineLocator {
  type: "timeline";
  start_ms: number;
  end_ms: number;
}

export type ParsedContentLocator = PageLocator | TimelineLocator;

export interface ParsedFileResource {
  id: string;
  type:
    | "source"
    | "document_asset"
    | "media_audio"
    | "media_preview"
    | "keyframe"
    | "scene_frames"
    | "manifest";
  object_key?: string;
  media_type: string;
  label: string;
  url?: string;
  scene_id?: string;
  frame_id?: string;
  timestamp_ms?: number;
  start_ms?: number;
  end_ms?: number;
}

export interface ParsedContentEntry {
  id: string;
  layer: ParsedContentLayer;
  role: ParsedContentRole;
  sequence: number;
  content: string;
  locator?: ParsedContentLocator;
  confidence?: number;
  speaker?: string;
  language?: string;
  labels?: string[];
  chunk_id?: string;
  resource_ids?: string[];
  raw: Record<string, unknown>;
}

export interface ParsedContentView {
  item: {
    id: string;
    title: string;
    kind: ParsedItemKind;
    mime_type: string;
    size_bytes: number;
    page_count: number;
    duration_ms: number;
    parser: string;
    status: string;
    fail_reason: string;
    warnings: string[];
    chunk_count: number;
  };
  resources: ParsedFileResource[];
  entries: ParsedContentEntry[];
}
