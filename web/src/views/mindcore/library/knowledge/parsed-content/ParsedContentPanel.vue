<template>
  <div
    v-if="item.status === 'pending' || item.status === 'processing'"
    class="flex min-h-[420px] flex-col items-center justify-center rounded-2xl border bg-muted/20 px-6 text-center"
  >
    <LoaderCircle class="size-7 animate-spin text-primary" />
    <h2 class="mt-4 text-base font-semibold">
      {{ item.status === "pending" ? "等待处理" : "正在解析文件" }}
    </h2>
    <p class="mt-1 max-w-md text-sm leading-6 text-muted-foreground">
      处理完成后，这里会显示原文件、解析内容和对应位置。
    </p>
  </div>

  <div
    v-else-if="item.status === 'failed'"
    class="flex min-h-[420px] flex-col items-center justify-center rounded-2xl border border-destructive/20 bg-destructive/[0.035] px-6 text-center"
  >
    <CircleAlert class="size-7 text-destructive" />
    <h2 class="mt-4 text-base font-semibold">文件处理失败</h2>
    <p class="mt-1 max-w-xl text-sm leading-6 text-muted-foreground">
      {{ item.fail_reason || "没有返回具体原因，请重新处理后再试。" }}
    </p>
  </div>

  <div
    v-else-if="loading"
    class="flex min-h-[420px] items-center justify-center rounded-2xl border"
  >
    <Spinner class="size-5" />
  </div>

  <div
    v-else-if="loadError"
    class="flex min-h-[420px] flex-col items-center justify-center rounded-2xl border px-6 text-center"
  >
    <FileWarning class="size-7 text-amber-500" />
    <h2 class="mt-4 text-base font-semibold">原文件暂时无法加载</h2>
    <p class="mt-1 max-w-xl text-sm leading-6 text-muted-foreground">{{ loadError }}</p>
    <Button variant="outline" class="mt-4" @click="loadView"
      ><RefreshCw class="mr-2 size-4" />重新加载</Button
    >
  </div>

  <ParsedContentWorkbench v-else-if="resolvedView" :view="resolvedView" />
</template>

<script setup lang="ts">
import { ref, watch } from "vue";
import { CircleAlert, FileWarning, LoaderCircle, RefreshCw } from "lucide-vue-next";
import { getDownloadUrl } from "@/api/storage";
import type { KnowledgeChunk, KnowledgeItem } from "@/api/mindcore/v1/knowledge";
import { Button } from "@/components/ui/button";
import { Spinner } from "@/components/ui/spinner";
import { buildParsedContentView } from "./buildParsedContentView";
import ParsedContentWorkbench from "./ParsedContentWorkbench.vue";
import type { ParsedContentView, ParsedFileResource } from "./types";

const props = defineProps<{ item: KnowledgeItem; chunks: KnowledgeChunk[] }>();

const loading = ref(false);
const loadError = ref("");
const resolvedView = ref<ParsedContentView | null>(null);
const urlCache = new Map<string, { url: string; expiresAt: number }>();

async function resolveResource(resource: ParsedFileResource): Promise<ParsedFileResource> {
  if (resource.url || !resource.object_key) return resource;
  const cached = urlCache.get(resource.object_key);
  if (cached && cached.expiresAt > Date.now() + 60_000) return { ...resource, url: cached.url };
  const response = await getDownloadUrl(resource.object_key, 3600);
  const url = browserFileURL(response.download_url);
  if (!url) throw new Error(`无法获取“${resource.label}”的访问地址`);
  urlCache.set(resource.object_key, { url, expiresAt: Date.now() + 3_600_000 });
  return { ...resource, url };
}

function browserFileURL(value: string): string {
  if (!value || !import.meta.env.DEV) return value;
  try {
    const url = new URL(value);
    if (url.pathname.startsWith("/cool-platform-storage/")) return `${url.pathname}${url.search}`;
  } catch {
    return value;
  }
  return value;
}

async function loadView() {
  const view = buildParsedContentView(props.item, props.chunks);
  loadError.value = "";
  if (props.item.status !== "ready") {
    resolvedView.value = view;
    return;
  }
  loading.value = true;
  try {
    const source = view.resources.find((resource) => resource.type === "source");
    const sourceResult = source ? await resolveResource(source) : null;
    if (!sourceResult?.url) throw new Error("文件没有可用的对象存储地址");

    const secondary = await Promise.allSettled(
      view.resources
        .filter((resource) => resource.type !== "source" && resource.type !== "manifest")
        .map(resolveResource)
    );
    const resources = [
      sourceResult,
      ...secondary.flatMap((result) => (result.status === "fulfilled" ? [result.value] : [])),
      ...view.resources.filter((resource) => resource.type === "manifest"),
    ];
    const failedResources = secondary
      .flatMap((result, index) =>
        result.status === "rejected"
          ? [
              view.resources.filter(
                (resource) => resource.type !== "source" && resource.type !== "manifest"
              )[index]?.label,
            ]
          : []
      )
      .filter((label): label is string => Boolean(label));
    resolvedView.value = {
      ...view,
      item: {
        ...view.item,
        warnings: failedResources.length
          ? [...view.item.warnings, `以下相关文件暂时无法加载：${failedResources.join("、")}`]
          : view.item.warnings,
      },
      resources,
    };
  } catch (error) {
    resolvedView.value = null;
    loadError.value = error instanceof Error ? error.message : "获取文件访问地址失败";
  } finally {
    loading.value = false;
  }
}

watch(
  () => [
    props.item.id,
    props.item.status,
    props.item.updated_at,
    props.chunks.map((chunk) => `${chunk.id}:${chunk.updated_at}`).join("|"),
  ],
  loadView,
  { immediate: true }
);
</script>
