<template>
  <section class="overflow-hidden rounded-2xl border bg-background shadow-sm">
    <header
      class="flex flex-wrap items-center justify-between gap-3 border-b bg-muted/20 px-4 py-3"
    >
      <div class="flex min-w-0 items-center gap-3">
        <div
          class="flex size-9 shrink-0 items-center justify-center rounded-lg border bg-background shadow-sm"
        >
          <component :is="sourceIcon" class="size-4" />
        </div>
        <div class="min-w-0">
          <h2 class="truncate text-sm font-semibold">{{ view.item.title }}</h2>
          <p class="mt-0.5 truncate text-xs text-muted-foreground">{{ sourceMeta }}</p>
        </div>
      </div>
      <div class="flex items-center gap-4 text-xs text-muted-foreground">
        <label
          v-if="view.item.kind === 'document' || view.item.kind === 'image'"
          class="flex items-center gap-2"
        >
          显示位置 <Switch v-model="showLocations" aria-label="显示位置" />
        </label>
        <label
          v-if="view.item.kind === 'audio' || view.item.kind === 'video'"
          class="flex items-center gap-2"
        >
          跟随播放 <Switch v-model="followPlayback" aria-label="跟随播放" />
        </label>
      </div>
    </header>

    <Alert v-if="displayWarnings.length" class="rounded-none border-x-0 border-t-0">
      <CircleAlert />
      <AlertTitle>部分内容需要注意</AlertTitle>
      <AlertDescription>{{ displayWarnings.join("；") }}</AlertDescription>
    </Alert>

    <div class="grid min-h-[660px] xl:grid-cols-[minmax(0,1fr)_420px]">
      <div class="min-w-0 border-b xl:border-r xl:border-b-0">
        <PdfDocumentViewer
          v-if="view.item.kind === 'document'"
          v-model:current-page="currentPage"
          :source="sourceUrl"
          :page-count="pageCount"
          :entries="view.entries"
          :selected-id="selectedEntryId"
          :show-locations="showLocations"
          @loaded="pageCount = $event"
          @select="selectEntry"
        />

        <div
          v-else-if="view.item.kind === 'image'"
          class="flex min-h-[660px] items-center justify-center overflow-auto bg-muted/20 p-6"
        >
          <div
            v-if="sourceUrl"
            class="relative max-w-full overflow-hidden rounded-lg bg-background shadow-xl ring-1 ring-border"
          >
            <img
              :src="sourceUrl"
              :alt="view.item.title"
              class="block max-h-[720px] max-w-full object-contain"
            />
            <div class="pointer-events-none absolute inset-0">
              <button
                v-for="entry in imageEntries"
                :key="entry.id"
                type="button"
                class="pointer-events-auto absolute rounded-[3px] border-2 transition-all"
                :class="imageOverlayClass(entry)"
                :style="imageOverlayStyle(entry)"
                @click="selectEntry(entry)"
              />
            </div>
          </div>
          <p v-else class="text-sm text-muted-foreground">原文件暂时无法访问</p>
        </div>

        <div v-else class="flex min-h-[660px] flex-col bg-slate-950 text-white">
          <div
            v-if="view.item.kind === 'video'"
            class="relative flex min-h-[360px] flex-1 items-center justify-center bg-black"
          >
            <video
              v-if="mediaSourceUrl"
              ref="mediaElement"
              :src="mediaSourceUrl"
              controls
              preload="metadata"
              class="max-h-[620px] w-full bg-black"
              @loadedmetadata="syncMediaDuration"
              @timeupdate="handleTimeUpdate"
              @error="handleMediaError"
            />
            <div v-else class="text-sm text-slate-400">原视频暂时无法访问</div>
            <div
              v-if="activeTranscript"
              class="pointer-events-none absolute inset-x-6 bottom-16 text-center"
            >
              <span
                class="inline-block max-w-3xl rounded-lg bg-black/75 px-4 py-2 text-sm leading-6 shadow-lg backdrop-blur"
              >
                <strong v-if="activeTranscript.speaker" class="mr-2 font-medium text-teal-300">{{
                  activeTranscript.speaker
                }}</strong
                >{{ cleanContent(activeTranscript.content) }}
              </span>
            </div>
          </div>

          <div
            v-else
            class="flex flex-1 flex-col items-center justify-center gap-6 bg-[radial-gradient(circle_at_50%_20%,rgb(15_118_110_/_0.25),transparent_46%)] px-8 py-12"
          >
            <div
              class="flex size-24 items-center justify-center rounded-full border border-white/10 bg-white/5 shadow-2xl"
            >
              <AudioLines class="size-10 text-teal-300" />
            </div>
            <div class="text-center">
              <p class="max-w-xl truncate text-base font-medium">{{ view.item.title }}</p>
              <p class="mt-1 text-xs text-slate-400">
                {{ formatTime(playheadMs) }} / {{ formatTime(durationMs) }}
              </p>
            </div>
            <audio
              v-if="mediaSourceUrl"
              ref="mediaElement"
              :src="mediaSourceUrl"
              controls
              preload="metadata"
              class="w-full max-w-2xl"
              @loadedmetadata="syncMediaDuration"
              @timeupdate="handleTimeUpdate"
              @error="handleMediaError"
            />
            <p v-else class="text-sm text-slate-400">原音频暂时无法访问</p>
          </div>

          <div class="border-t border-white/10 bg-slate-950 px-4 py-4">
            <div v-if="sceneResources.length" class="mb-4 flex gap-2 overflow-x-auto pb-1">
              <button
                v-for="resource in sceneResources"
                :key="resource.id"
                type="button"
                class="relative w-28 shrink-0 overflow-hidden rounded-lg border border-white/10 bg-white/5 text-left transition hover:border-teal-300/60"
                @click="seekTo(resource.start_ms || resource.timestamp_ms || 0)"
              >
                <img
                  v-if="resource.url"
                  :src="resource.url"
                  :alt="resource.label"
                  class="aspect-video w-full object-cover"
                />
                <span
                  v-else
                  class="flex aspect-video items-center justify-center text-[10px] text-slate-500"
                  >无缩略图</span
                >
                <span class="block truncate px-2 py-1.5 text-[10px] text-slate-300">{{
                  formatTime(resource.start_ms || resource.timestamp_ms || 0)
                }}</span>
              </button>
            </div>

            <div class="overflow-x-auto">
              <div class="min-w-[620px]">
                <div class="mb-2 grid grid-cols-[76px_minmax(0,1fr)] items-center gap-3">
                  <span class="text-[10px] font-semibold tracking-[0.12em] text-slate-400"
                    >时间线</span
                  >
                  <div class="flex justify-between font-mono text-[9px] text-slate-500">
                    <span v-for="tick in timelineTicks" :key="tick">{{ formatTime(tick) }}</span>
                  </div>
                </div>
                <div
                  v-for="track in timelineTracks"
                  :key="track.role"
                  class="grid grid-cols-[76px_minmax(0,1fr)] items-center gap-3 py-1"
                >
                  <span class="truncate text-xs text-slate-400">{{ track.label }}</span>
                  <div
                    class="relative h-7 cursor-crosshair rounded-md bg-white/10"
                    @click="seekFromTimeline"
                  >
                    <div
                      class="pointer-events-none absolute inset-y-0 z-20 w-px bg-white/80"
                      :style="{ left: `${timelineProgress * 100}%` }"
                    />
                    <button
                      v-for="entry in track.entries"
                      :key="entry.id"
                      type="button"
                      class="absolute inset-y-1 overflow-hidden rounded-sm px-1 text-left text-[9px] leading-5 transition hover:brightness-125"
                      :class="timelineEntryClass(entry)"
                      :style="timelineEntryStyle(entry)"
                      :title="cleanContent(entry.content)"
                      @click.stop="selectEntry(entry)"
                    >
                      <span class="block truncate">{{
                        entry.speaker || roleLabel(entry.role)
                      }}</span>
                    </button>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>

      <aside class="flex min-h-[660px] min-w-0 flex-col">
        <div class="border-b px-4 pt-4">
          <div class="flex items-center justify-between gap-3">
            <div>
              <h3 class="text-sm font-semibold">解析内容</h3>
              <p class="mt-0.5 text-xs text-muted-foreground">点击内容，左侧跳到对应位置</p>
            </div>
            <Badge variant="secondary" class="tabular-nums">{{ visibleEntries.length }}</Badge>
          </div>
          <div class="mt-4 flex gap-5 text-xs">
            <button
              v-for="tab in panelTabs"
              :key="tab.value"
              type="button"
              class="relative pb-3 font-medium transition-colors"
              :class="
                panelTab === tab.value
                  ? 'text-foreground'
                  : 'text-muted-foreground hover:text-foreground'
              "
              @click="panelTab = tab.value"
            >
              {{ tab.label }}
              <span
                v-if="panelTab === tab.value"
                class="absolute inset-x-0 bottom-0 h-0.5 rounded-full bg-primary"
              />
            </button>
          </div>
        </div>

        <template v-if="panelTab === 'content'">
          <div class="flex flex-wrap gap-1.5 border-b px-3 py-2.5">
            <button
              v-for="filter in layerFilters"
              :key="filter.value"
              type="button"
              class="rounded-md px-2.5 py-1.5 text-xs transition-colors"
              :class="
                activeLayer === filter.value
                  ? 'bg-foreground text-background'
                  : 'text-muted-foreground hover:bg-muted hover:text-foreground'
              "
              @click="activeLayer = filter.value"
            >
              {{ filter.label }} <span class="ml-1 opacity-60">{{ filter.count }}</span>
            </button>
          </div>
          <ScrollArea class="min-h-0 flex-1">
            <div v-if="visibleEntries.length" class="space-y-2 p-3">
              <button
                v-for="entry in visibleEntries"
                :id="entryElementId(entry.id)"
                :key="entry.id"
                type="button"
                class="group w-full rounded-xl border p-3 text-left transition-all"
                :class="
                  selectedEntryId === entry.id
                    ? 'border-primary bg-primary/[0.045] shadow-sm ring-1 ring-primary/15'
                    : 'border-transparent bg-muted/30 hover:border-border hover:bg-muted/50'
                "
                @click="selectEntry(entry)"
              >
                <div class="flex items-start gap-3">
                  <span
                    class="mt-0.5 flex size-7 shrink-0 items-center justify-center rounded-md"
                    :class="entryIconClass(entry)"
                  >
                    <component :is="entryIcon(entry)" class="size-3.5" />
                  </span>
                  <span class="min-w-0 flex-1">
                    <span
                      class="flex flex-wrap items-center gap-1.5 text-[10px] text-muted-foreground"
                    >
                      <span class="font-medium text-foreground/75">{{
                        roleLabel(entry.role)
                      }}</span>
                      <span v-if="entry.locator">· {{ locatorLabel(entry) }}</span>
                      <Badge v-if="entry.speaker" variant="outline" class="h-4 px-1 text-[9px]">{{
                        entry.speaker
                      }}</Badge>
                      <span v-if="entry.confidence !== undefined" class="ml-auto tabular-nums"
                        >{{ Math.round(entry.confidence * 100) }}%</span
                      >
                    </span>
                    <span
                      class="mt-1.5 block whitespace-pre-wrap text-sm leading-6 text-foreground/85"
                      >{{ cleanContent(entry.content) }}</span
                    >
                    <span v-if="entry.labels?.length" class="mt-2 flex flex-wrap gap-1">
                      <Badge
                        v-for="label in entry.labels"
                        :key="label"
                        variant="secondary"
                        class="text-[9px]"
                        >{{ eventLabel(label) }}</Badge
                      >
                    </span>
                  </span>
                  <LocateFixed
                    class="mt-1 size-3.5 shrink-0 text-muted-foreground opacity-0 transition-opacity group-hover:opacity-100"
                  />
                </div>
              </button>
            </div>
            <div
              v-else
              class="flex min-h-48 items-center justify-center px-6 text-center text-sm text-muted-foreground"
            >
              当前没有可展示的解析内容
            </div>
          </ScrollArea>
        </template>

        <template v-else>
          <div class="border-b px-4 py-3 text-xs text-muted-foreground">
            当前选中内容的定位和处理字段
          </div>
          <ScrollArea class="min-h-0 flex-1">
            <pre
              class="m-3 overflow-x-auto rounded-xl bg-slate-950 p-4 font-mono text-[11px] leading-5 text-slate-200"
              >{{ selectedData }}</pre
            >
          </ScrollArea>
        </template>

        <footer
          class="grid grid-cols-3 border-t bg-muted/20 px-3 py-3 text-center text-[10px] text-muted-foreground"
        >
          <span
            ><strong class="block text-sm font-semibold text-foreground">{{ parsedCount }}</strong
            >解析内容</span
          >
          <span class="border-x"
            ><strong class="block text-sm font-semibold text-foreground">{{
              view.item.chunk_count
            }}</strong
            >知识分块</span
          >
          <span
            ><strong class="block text-sm font-semibold text-foreground">{{
              displayResourceCount
            }}</strong
            >相关文件</span
          >
        </footer>
      </aside>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, nextTick, ref, watch } from "vue";
import {
  AlignLeft,
  AudioLines,
  Boxes,
  Camera,
  CircleAlert,
  FileText,
  Film,
  Heading,
  Image,
  LocateFixed,
  Table2,
  Text,
  Volume2,
} from "lucide-vue-next";
import { Badge } from "@cool/ui/components/ui/badge";
import { Alert, AlertDescription, AlertTitle } from "@cool/ui/components/ui/alert";
import { ScrollArea } from "@cool/ui/components/ui/scroll-area";
import { Switch } from "@cool/ui/components/ui/switch";
import PdfDocumentViewer from "./PdfDocumentViewer.vue";
import type {
  ParsedContentEntry,
  ParsedContentLayer,
  ParsedContentRole,
  ParsedContentView,
} from "./types";

const props = defineProps<{ view: ParsedContentView }>();

const currentPage = ref(1);
const pageCount = ref(props.view.item.page_count);
const selectedEntryId = ref("");
const activeLayer = ref<"all" | ParsedContentLayer>("all");
const panelTab = ref<"content" | "details">("content");
const showLocations = ref(true);
const followPlayback = ref(true);
const playheadMs = ref(0);
const mediaDurationMs = ref(0);
const mediaError = ref("");
const mediaElement = ref<HTMLMediaElement | null>(null);

const sourceIcon = computed(
  () => ({ document: FileText, image: Image, audio: AudioLines, video: Film }[props.view.item.kind])
);
const sourceResource = computed(() =>
  props.view.resources.find((resource) => resource.type === "source")
);
const sourceUrl = computed(() => sourceResource.value?.url || "");
const mediaSourceUrl = computed(() => {
  if (props.view.item.kind === "audio") {
    return (
      props.view.resources.find((resource) => resource.type === "media_audio")?.url ||
      sourceUrl.value
    );
  }
  if (props.view.item.kind === "video") {
    return (
      props.view.resources.find((resource) => resource.type === "media_preview")?.url ||
      sourceUrl.value
    );
  }
  return sourceUrl.value;
});
const displayWarnings = computed(() => [
  ...props.view.item.warnings,
  ...(mediaError.value ? [mediaError.value] : []),
]);
const durationMs = computed(() => mediaDurationMs.value || props.view.item.duration_ms);
const timelineProgress = computed(() =>
  durationMs.value ? Math.min(1, playheadMs.value / durationMs.value) : 0
);
const selectedEntry = computed(() =>
  props.view.entries.find((entry) => entry.id === selectedEntryId.value)
);
const imageEntries = computed(() =>
  props.view.entries.filter((entry) => entry.locator?.type === "page" && entry.locator.bounds)
);
const sceneResources = computed(() =>
  props.view.resources.filter(
    (resource) => resource.type === "scene_frames" || resource.type === "keyframe"
  )
);
const displayResourceCount = computed(
  () => props.view.resources.filter((resource) => resource.type !== "manifest").length
);
const parsedCount = computed(
  () => props.view.entries.filter((entry) => entry.layer !== "chunk").length
);
const sourceMeta = computed(() => {
  const parts = [kindLabel(props.view.item.kind)];
  if (props.view.item.kind === "document") parts.push(`${pageCount.value} 页`);
  if (props.view.item.kind === "audio" || props.view.item.kind === "video")
    parts.push(formatTime(durationMs.value));
  parts.push(formatSize(props.view.item.size_bytes));
  return parts.join(" · ");
});
const layerFilters = computed(() =>
  [
    { value: "all" as const, label: "全部", count: props.view.entries.length },
    {
      value: "parsed" as const,
      label: "解析内容",
      count: props.view.entries.filter((entry) => entry.layer === "parsed").length,
    },
    {
      value: "event" as const,
      label: "声音识别",
      count: props.view.entries.filter((entry) => entry.layer === "event").length,
    },
    {
      value: "chunk" as const,
      label: "知识分块",
      count: props.view.entries.filter((entry) => entry.layer === "chunk").length,
    },
  ].filter((filter) => filter.value === "all" || filter.count > 0)
);
const visibleEntries = computed(() =>
  props.view.entries.filter(
    (entry) => activeLayer.value === "all" || entry.layer === activeLayer.value
  )
);
const timelineTicks = computed(() =>
  Array.from({ length: 5 }, (_, index) => Math.round((durationMs.value / 4) * index))
);
const timelineTracks = computed(() => {
  const tracks: Array<{ role: ParsedContentRole; label: string }> =
    props.view.item.kind === "video"
      ? [
          { role: "scene", label: "画面场景" },
          { role: "keyframe", label: "关键帧" },
          { role: "transcript", label: "语音内容" },
          { role: "audio_event", label: "声音识别" },
        ]
      : [
          { role: "transcript", label: "语音内容" },
          { role: "audio_event", label: "声音识别" },
        ];
  return tracks
    .map((track) => ({
      role: track.role,
      label: track.label,
      entries: props.view.entries.filter(
        (entry) => entry.role === track.role && entry.locator?.type === "timeline"
      ),
    }))
    .filter((track) => track.entries.length > 0);
});
const activeTranscript = computed(() =>
  props.view.entries.find((entry) => entry.role === "transcript" && containsPlayhead(entry))
);
const selectedData = computed(() =>
  JSON.stringify(
    selectedEntry.value?.raw || {
      item_id: props.view.item.id,
      parser: props.view.item.parser,
      status: props.view.item.status,
      warnings: props.view.item.warnings,
    },
    null,
    2
  )
);
const panelTabs = [
  { value: "content" as const, label: "内容列表" },
  { value: "details" as const, label: "详细信息" },
];

function kindLabel(kind: ParsedContentView["item"]["kind"]) {
  return { document: "PDF 文档", image: "图片", audio: "音频", video: "视频" }[kind];
}

function formatTime(value: number) {
  const seconds = Math.max(0, Math.floor(value / 1000));
  const hours = Math.floor(seconds / 3600);
  const minutes = Math.floor((seconds % 3600) / 60);
  const rest = seconds % 60;
  return hours > 0
    ? `${hours.toString().padStart(2, "0")}:${minutes.toString().padStart(2, "0")}:${rest
        .toString()
        .padStart(2, "0")}`
    : `${minutes.toString().padStart(2, "0")}:${rest.toString().padStart(2, "0")}`;
}

function formatSize(value: number) {
  if (!value) return "—";
  if (value < 1024) return `${value} B`;
  if (value < 1024 ** 2) return `${(value / 1024).toFixed(1)} KB`;
  return `${(value / 1024 ** 2).toFixed(1)} MB`;
}

function containsPlayhead(entry: ParsedContentEntry) {
  return (
    entry.locator?.type === "timeline" &&
    playheadMs.value >= entry.locator.start_ms &&
    playheadMs.value < entry.locator.end_ms
  );
}

function roleLabel(role: ParsedContentRole) {
  return {
    heading: "标题",
    paragraph: "正文",
    table: "表格",
    image: "图片",
    transcript: "语音内容",
    audio_event: "声音事件",
    scene: "画面场景",
    keyframe: "关键帧",
    chunk: "知识分块",
  }[role];
}

function eventLabel(label: string) {
  return (
    (
      {
        alarm: "警报",
        metal_impact: "金属撞击",
        abnormal: "异常声音",
        mechanical_hum: "机械嗡鸣",
      } as Record<string, string>
    )[label] || label
  );
}

function cleanContent(value: string) {
  return value.replace(/^\[audio_event:[^\]]+\]\s*/, "").replace(/^\[[^\]]+\]\s*/, "");
}

function locatorLabel(entry: ParsedContentEntry) {
  if (entry.locator?.type === "page") return `第 ${entry.locator.page} 页`;
  if (entry.locator?.type === "timeline")
    return `${formatTime(entry.locator.start_ms)} – ${formatTime(entry.locator.end_ms)}`;
  return "";
}

function entryIcon(entry: ParsedContentEntry) {
  return {
    heading: Heading,
    paragraph: AlignLeft,
    table: Table2,
    image: Image,
    transcript: Text,
    audio_event: Volume2,
    scene: Camera,
    keyframe: Image,
    chunk: Boxes,
  }[entry.role];
}

function entryIconClass(entry: ParsedContentEntry) {
  return {
    heading: "bg-blue-500/10 text-blue-600 dark:text-blue-400",
    paragraph: "bg-sky-500/10 text-sky-600 dark:text-sky-400",
    table: "bg-violet-500/10 text-violet-600 dark:text-violet-400",
    image: "bg-amber-500/10 text-amber-600 dark:text-amber-400",
    transcript: "bg-teal-500/10 text-teal-600 dark:text-teal-400",
    audio_event: "bg-amber-500/10 text-amber-600 dark:text-amber-400",
    scene: "bg-violet-500/10 text-violet-600 dark:text-violet-400",
    keyframe: "bg-sky-500/10 text-sky-600 dark:text-sky-400",
    chunk: "bg-emerald-500/10 text-emerald-600 dark:text-emerald-400",
  }[entry.role];
}

function imageOverlayStyle(entry: ParsedContentEntry) {
  if (entry.locator?.type !== "page" || !entry.locator.bounds) return {};
  const bounds = entry.locator.bounds;
  return {
    left: `${bounds.x * 100}%`,
    top: `${bounds.y * 100}%`,
    width: `${bounds.width * 100}%`,
    height: `${bounds.height * 100}%`,
  };
}

function imageOverlayClass(entry: ParsedContentEntry) {
  if (!showLocations.value) return "border-transparent bg-transparent";
  return selectedEntryId.value === entry.id
    ? "border-primary bg-primary/15 ring-4 ring-primary/15"
    : "border-sky-500/60 bg-sky-400/10 hover:border-primary";
}

function timelineEntryClass(entry: ParsedContentEntry) {
  const base =
    (
      {
        transcript: "bg-teal-400/25 text-teal-100",
        audio_event: "bg-amber-400/30 text-amber-100",
        scene: "bg-violet-400/25 text-violet-100",
        keyframe: "bg-sky-400/30 text-sky-100",
      } as Record<string, string>
    )[entry.role] || "bg-white/20";
  return `${base} ${
    selectedEntryId.value === entry.id ? "ring-2 ring-white" : "ring-1 ring-inset ring-white/15"
  }`;
}

function timelineEntryStyle(entry: ParsedContentEntry) {
  if (entry.locator?.type !== "timeline" || !durationMs.value) return {};
  return {
    left: `${(entry.locator.start_ms / durationMs.value) * 100}%`,
    width: `${Math.max(
      1.1,
      ((entry.locator.end_ms - entry.locator.start_ms) / durationMs.value) * 100
    )}%`,
  };
}

function syncMediaDuration() {
  mediaError.value = "";
  if (mediaElement.value?.duration && Number.isFinite(mediaElement.value.duration))
    mediaDurationMs.value = Math.round(mediaElement.value.duration * 1000);
}

function handleMediaError() {
  mediaError.value =
    props.view.item.kind === "video"
      ? "视频无法播放，请检查预览文件是否已经生成。"
      : "音频无法播放，请检查标准音轨是否已经生成。";
}

function handleTimeUpdate() {
  if (!mediaElement.value) return;
  playheadMs.value = Math.round(mediaElement.value.currentTime * 1000);
  if (!followPlayback.value) return;
  const preferredRoles: ParsedContentRole[] =
    props.view.item.kind === "video" ? ["transcript", "scene"] : ["transcript"];
  const active = preferredRoles
    .flatMap((role) => props.view.entries.filter((entry) => entry.role === role))
    .find(containsPlayhead);
  if (active && active.id !== selectedEntryId.value) selectEntry(active, false);
}

function seekTo(positionMS: number) {
  playheadMs.value = Math.max(0, Math.min(durationMs.value, positionMS));
  if (mediaElement.value) mediaElement.value.currentTime = playheadMs.value / 1000;
}

function seekFromTimeline(event: MouseEvent) {
  const target = event.currentTarget as HTMLElement;
  const ratio = Math.min(
    1,
    Math.max(0, (event.clientX - target.getBoundingClientRect().left) / target.clientWidth)
  );
  seekTo(Math.round(durationMs.value * ratio));
}

async function selectEntry(entry: ParsedContentEntry, scroll = true) {
  selectedEntryId.value = entry.id;
  if (entry.locator?.type === "page") currentPage.value = entry.locator.page;
  if (entry.locator?.type === "timeline") seekTo(entry.locator.start_ms);
  if (!scroll) return;
  await nextTick();
  document
    .getElementById(entryElementId(entry.id))
    ?.scrollIntoView({ behavior: "smooth", block: "nearest" });
}

function entryElementId(id: string) {
  return `parsed-content-${props.view.item.id}-${id}`;
}

watch(
  () => props.view.item.id,
  () => {
    currentPage.value = 1;
    pageCount.value = props.view.item.page_count;
    selectedEntryId.value = props.view.entries[0]?.id || "";
    activeLayer.value = "all";
    panelTab.value = "content";
    playheadMs.value = 0;
    mediaDurationMs.value = 0;
    mediaError.value = "";
  },
  { immediate: true }
);
</script>
