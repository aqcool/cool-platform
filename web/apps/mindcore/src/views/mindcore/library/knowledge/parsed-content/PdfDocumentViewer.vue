<template>
  <div class="grid h-full min-h-[660px] grid-cols-[72px_minmax(0,1fr)] bg-muted/20">
    <aside class="overflow-y-auto border-r p-2">
      <p class="mb-2 px-1 text-[10px] font-semibold tracking-[0.14em] text-muted-foreground">
        页面
      </p>
      <button
        v-for="pageNumber in pageTotal"
        :key="pageNumber"
        type="button"
        class="mb-2 flex aspect-[3/4] w-full items-center justify-center rounded-md border bg-background text-xs tabular-nums transition-colors hover:border-primary/50"
        :class="
          currentPage === pageNumber ? 'border-primary text-primary ring-2 ring-primary/10' : ''
        "
        @click="emit('update:currentPage', pageNumber)"
      >
        {{ pageNumber }}
      </button>
    </aside>

    <div class="min-w-0 overflow-auto p-4 sm:p-6">
      <div
        v-if="!source"
        class="flex min-h-[560px] items-center justify-center text-sm text-muted-foreground"
      >
        原文件暂时无法访问
      </div>
      <div v-else class="mx-auto max-w-[900px]">
        <Alert v-if="renderError" variant="destructive" class="mb-4">
          <TriangleAlert />
          <AlertTitle>PDF 无法显示</AlertTitle>
          <AlertDescription>{{ renderError }}</AlertDescription>
        </Alert>
        <div
          v-else
          class="relative overflow-hidden rounded-sm bg-white shadow-xl ring-1 ring-black/5"
        >
          <VuePdfEmbed
            :source="source"
            :page="currentPage"
            class="block w-full"
            @loaded="handleLoaded"
            @loading-failed="handleRenderError"
            @rendering-failed="handleRenderError"
          />
          <div class="pointer-events-none absolute inset-0">
            <button
              v-for="entry in pageEntries"
              :key="entry.id"
              type="button"
              class="pointer-events-auto absolute rounded-[3px] border-2 transition-all focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary"
              :class="overlayClass(entry)"
              :style="overlayStyle(entry)"
              :title="entry.content"
              @click="emit('select', entry)"
            />
          </div>
        </div>
        <p class="mt-3 text-center text-xs text-muted-foreground">
          第 {{ currentPage }} / {{ pageTotal }} 页
        </p>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { TriangleAlert } from "lucide-vue-next";
import VuePdfEmbed from "vue-pdf-embed";
import { Alert, AlertDescription, AlertTitle } from "@cool/ui/components/ui/alert";
import type { ParsedContentEntry } from "./types";

const props = defineProps<{
  source: string;
  currentPage: number;
  pageCount: number;
  entries: ParsedContentEntry[];
  selectedId: string;
  showLocations: boolean;
}>();

const emit = defineEmits<{
  "update:currentPage": [page: number];
  select: [entry: ParsedContentEntry];
  loaded: [pageCount: number];
}>();
const renderError = ref("");

const pageTotal = computed(() => Math.max(1, props.pageCount));
const pageEntries = computed(() =>
  props.entries.filter(
    (entry) =>
      entry.locator?.type === "page" &&
      entry.locator.page === props.currentPage &&
      entry.locator.bounds
  )
);

function handleLoaded(document: { numPages?: number }) {
  renderError.value = "";
  if (document?.numPages) emit("loaded", document.numPages);
}

function handleRenderError(error: unknown) {
  renderError.value =
    error instanceof Error && error.message
      ? error.message
      : "请确认文件完整且未加密，然后重新加载。";
}

watch(
  () => [props.source, props.currentPage],
  () => {
    renderError.value = "";
  }
);

function overlayStyle(entry: ParsedContentEntry) {
  if (entry.locator?.type !== "page" || !entry.locator.bounds) return {};
  const bounds = entry.locator.bounds;
  return {
    left: `${bounds.x * 100}%`,
    top: `${bounds.y * 100}%`,
    width: `${bounds.width * 100}%`,
    height: `${bounds.height * 100}%`,
  };
}

function overlayClass(entry: ParsedContentEntry) {
  if (!props.showLocations) return "border-transparent bg-transparent";
  if (props.selectedId === entry.id)
    return "z-10 border-primary bg-primary/15 shadow-[0_0_0_4px_rgb(59_130_246_/_0.12)]";
  return "border-sky-500/60 bg-sky-400/10 hover:border-primary hover:bg-primary/10";
}
</script>

<style scoped>
:deep(.vue-pdf-embed > div),
:deep(.vue-pdf-embed canvas) {
  width: 100% !important;
  height: auto !important;
}
</style>
