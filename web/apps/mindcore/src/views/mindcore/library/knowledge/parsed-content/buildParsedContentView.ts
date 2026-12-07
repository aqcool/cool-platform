import type { KnowledgeChunk, KnowledgeItem } from "@cool/api/mindcore/v1/knowledge";
import type {
  PageBounds,
  ParsedContentEntry,
  ParsedContentLayer,
  ParsedContentLocator,
  ParsedContentRole,
  ParsedContentView,
  ParsedFileResource,
  ParsedItemKind,
} from "./types";

export function isParsedFileItem(item?: KnowledgeItem | null): boolean {
  if (!item) return false;
  if (item.kind === "document") {
    return (
      item.mime_type.toLowerCase().includes("pdf") || item.title.toLowerCase().endsWith(".pdf")
    );
  }
  return item.kind === "image" || item.kind === "audio" || item.kind === "video";
}

export function buildParsedContentView(
  item: KnowledgeItem,
  chunks: KnowledgeChunk[]
): ParsedContentView {
  const resources = buildResources(item, chunks);
  const entries = chunks
    .map((chunk) => buildEntry(chunk, resources))
    .filter((entry): entry is ParsedContentEntry => entry !== null)
    .toSorted(compareEntries);
  const pageCount = Math.max(
    readNumber(readRecord(item.media_info).page_count),
    readNumber(readRecord(readRecord(item.media_info).parse).page_count),
    ...entries.map((entry) => (entry.locator?.type === "page" ? entry.locator.page : 0)),
    item.kind === "document" ? 1 : 0
  );

  return {
    item: {
      id: item.id,
      title: item.title,
      kind: item.kind as ParsedItemKind,
      mime_type: item.mime_type,
      size_bytes: readNumber(item.size_bytes),
      page_count: pageCount,
      duration_ms: readNumber(readRecord(item.media_info).duration_ms),
      parser: readString(readRecord(item.media_info).parser),
      status: item.status,
      fail_reason: item.fail_reason,
      warnings: readStrings(readRecord(item.media_info).warnings),
      chunk_count: Number(item.chunk_count || chunks.length),
    },
    resources,
    entries,
  };
}

function buildResources(item: KnowledgeItem, chunks: KnowledgeChunk[]): ParsedFileResource[] {
  const resources: ParsedFileResource[] = [];
  const sourceKey = item.object_key || stripS3Prefix(item.source_uri);
  resources.push({
    id: `source-${item.id}`,
    type: "source",
    object_key: sourceKey || undefined,
    media_type: item.mime_type,
    label: "原文件",
    url: isWebURL(item.source_uri) ? item.source_uri : undefined,
  });

  const artifacts = uniqueArtifacts([
    ...(item.artifacts || []),
    ...chunks.flatMap((chunk) => chunk.artifacts || []),
  ]);
  for (const [index, artifact] of artifacts.entries()) {
    const type = readString(artifact.type);
    const timeline = readRecord(artifact.timeline);
    const resourceType = artifactResourceType(type);
    if (!resourceType) continue;
    resources.push({
      id: `${resourceType}-${
        readString(artifact.frame_id) || readString(artifact.scene_id) || index
      }`,
      type: resourceType,
      object_key: readString(artifact.object_key) || undefined,
      media_type: readString(artifact.media_type) || "application/octet-stream",
      label: resourceLabel(resourceType, artifact),
      scene_id: readString(artifact.scene_id) || undefined,
      frame_id: readString(artifact.frame_id) || undefined,
      timestamp_ms: optionalNumber(artifact.timestamp_ms),
      start_ms: optionalNumber(timeline.start_ms),
      end_ms: optionalNumber(timeline.end_ms),
    });
  }
  return resources;
}

function buildEntry(
  chunk: KnowledgeChunk,
  resources: ParsedFileResource[]
): ParsedContentEntry | null {
  const content = chunk.content.trim();
  if (!content) return null;
  const metadata = readRecord(chunk.metadata);
  const locator = buildLocator(chunk.locator);
  const labels = readStrings(metadata.event_labels);
  const role = chunkRole(chunk, metadata, labels);
  const layer: ParsedContentLayer =
    role === "audio_event" ? "event" : chunk.kind === "parent" ? "chunk" : "parsed";
  const sceneID = readString(metadata.scene_id);
  const frameID = readString(metadata.frame_id);
  const resourceIDs = resources
    .filter(
      (resource) =>
        (sceneID && resource.scene_id === sceneID) ||
        (frameID && resource.frame_id === frameID) ||
        (role === "keyframe" && resource.type === "keyframe")
    )
    .map((resource) => resource.id);

  return {
    id: `chunk-${chunk.id}`,
    layer,
    role,
    sequence: Number(chunk.sequence || 0),
    content,
    locator,
    confidence: optionalNumber(metadata.confidence),
    speaker: readStrings(metadata.speaker_ids).join("、") || undefined,
    language: readStrings(metadata.languages).join("、") || undefined,
    labels: labels.length ? labels : undefined,
    chunk_id: chunk.id,
    resource_ids: resourceIDs.length ? resourceIDs : undefined,
    raw: {
      chunk_id: chunk.id,
      kind: chunk.kind,
      sequence: chunk.sequence,
      locator: chunk.locator,
      metadata: chunk.metadata,
      artifacts: chunk.artifacts,
    },
  };
}

function buildLocator(value: Record<string, unknown>): ParsedContentLocator | undefined {
  const locator = readRecord(value);
  const timeline = readRecord(locator.timeline);
  const startMS = optionalNumber(timeline.start_ms);
  const endMS = optionalNumber(timeline.end_ms);
  if (startMS !== undefined && endMS !== undefined && endMS > startMS) {
    return { type: "timeline", start_ms: startMS, end_ms: endMS };
  }

  const coordinate = readRecord(locator.coordinate);
  const page = readNumber(coordinate.page || locator.page);
  if (page <= 0) return undefined;
  const bounds = normalizedBounds(coordinate.bounds);
  return { type: "page", page, ...(bounds ? { bounds } : {}) };
}

function normalizedBounds(value: unknown): PageBounds | undefined {
  if (!Array.isArray(value) || value.length < 4) return undefined;
  const [x0, y0, x1, y1] = value.map(Number);
  if (![x0, y0, x1, y1].every(Number.isFinite) || x1 <= x0 || y1 <= y0) return undefined;
  return {
    x: clampRatio(x0),
    y: clampRatio(y0),
    width: clampRatio(x1) - clampRatio(x0),
    height: clampRatio(y1) - clampRatio(y0),
  };
}

function chunkRole(
  chunk: KnowledgeChunk,
  metadata: Record<string, unknown>,
  labels: string[]
): ParsedContentRole {
  if (labels.length > 0 || chunk.content.includes("[audio_event:")) return "audio_event";
  switch (chunk.kind) {
    case "table":
      return "table";
    case "image":
    case "image_region":
      return "image";
    case "audio_segment":
      return "transcript";
    case "video_scene":
      return "scene";
    case "keyframe":
      return "keyframe";
    case "parent":
      return "chunk";
  }
  const layoutClass = readString(metadata.layout_class);
  return layoutClass.includes("title") || /^#{1,6}\s/.test(chunk.content) ? "heading" : "paragraph";
}

function uniqueArtifacts(artifacts: Record<string, unknown>[]): Record<string, unknown>[] {
  const seen = new Set<string>();
  return artifacts.filter((artifact) => {
    const key = `${readString(artifact.type)}:${readString(artifact.object_key)}`;
    if (!readString(artifact.object_key) || seen.has(key)) return false;
    seen.add(key);
    return true;
  });
}

function artifactResourceType(type: string): ParsedFileResource["type"] | null {
  return (
    (
      {
        document_asset: "document_asset",
        media_audio: "media_audio",
        media_preview: "media_preview",
        media_keyframe: "keyframe",
        media_scene_frames: "scene_frames",
        media_manifest: "manifest",
      } as Record<string, ParsedFileResource["type"]>
    )[type] || null
  );
}

function resourceLabel(
  type: ParsedFileResource["type"],
  artifact: Record<string, unknown>
): string {
  if (type === "keyframe") return `关键帧 ${readString(artifact.frame_id)}`.trim();
  if (type === "scene_frames") return `场景 ${readString(artifact.scene_id)}`.trim();
  if (type === "media_audio") return "标准音轨";
  if (type === "media_preview") return "视频预览";
  if (type === "manifest") return "解析记录";
  return readString(artifact.name) || "文档图片";
}

function compareEntries(left: ParsedContentEntry, right: ParsedContentEntry): number {
  if (left.locator?.type === "page" && right.locator?.type === "page") {
    if (left.locator.page !== right.locator.page) return left.locator.page - right.locator.page;
    return (left.locator.bounds?.y || 0) - (right.locator.bounds?.y || 0);
  }
  if (left.locator?.type === "timeline" && right.locator?.type === "timeline") {
    return left.locator.start_ms - right.locator.start_ms;
  }
  return left.sequence - right.sequence;
}

function readRecord(value: unknown): Record<string, unknown> {
  return value && typeof value === "object" && !Array.isArray(value)
    ? (value as Record<string, unknown>)
    : {};
}

function readString(value: unknown): string {
  return typeof value === "string" ? value.trim() : "";
}

function readStrings(value: unknown): string[] {
  if (Array.isArray(value)) return value.map(readString).filter(Boolean);
  const single = readString(value);
  return single ? [single] : [];
}

function readNumber(value: unknown): number {
  const number = Number(value || 0);
  return Number.isFinite(number) ? number : 0;
}

function optionalNumber(value: unknown): number | undefined {
  if (value === null || value === undefined || value === "") return undefined;
  const number = Number(value);
  return Number.isFinite(number) ? number : undefined;
}

function clampRatio(value: number): number {
  return Math.min(1, Math.max(0, value));
}

function stripS3Prefix(value: string): string {
  return value.startsWith("s3://") ? value.slice(5) : "";
}

function isWebURL(value: string): boolean {
  return /^https?:\/\//i.test(value);
}
