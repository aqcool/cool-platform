<template>
  <Dialog :open="open" @update:open="handleOpenChange">
    <DialogContent
      class="flex max-h-[min(760px,calc(100vh-3rem))] w-[calc(100vw-2rem)] flex-col gap-0 overflow-hidden rounded-2xl border border-[var(--hairline)] bg-surface p-0 shadow-[var(--popover-shadow)] sm:max-w-2xl"
    >
      <DialogHeader class="shrink-0 border-b border-[var(--hairline)] px-6 py-4 pr-12 text-left">
        <DialogTitle class="text-base font-semibold tracking-tight text-foreground">
          离线导入技能
        </DialogTitle>
        <DialogDescription class="text-xs text-muted-foreground">
          支持上传技能压缩包（.zip / .skill）、本地技能文件夹、SKILL.md 或 JSON 文件。
        </DialogDescription>
      </DialogHeader>

      <div class="min-h-0 flex-1 overflow-y-auto px-6 py-5">
        <div
          v-if="!candidates.length"
          class="flex min-h-[280px] flex-col items-center justify-center rounded-2xl border border-dashed border-[var(--hairline)] bg-canvas/45 px-6 py-10 text-center transition-colors"
          :class="isDragging && 'border-pill-active-icon bg-accent-soft/40'"
          @dragover.prevent="isDragging = true"
          @dragleave.prevent="isDragging = false"
          @drop.prevent="handleDrop"
        >
          <div
            class="mb-4 flex size-12 items-center justify-center rounded-2xl bg-surface text-muted-foreground shadow-[var(--card-shadow)]"
          >
            <Spinner v-if="parsing" class="size-5" />
            <Upload v-else class="size-5" />
          </div>
          <p class="text-sm font-medium text-foreground">
            {{ parsing ? "正在解析技能包…" : "拖拽技能压缩包或文件到此处" }}
          </p>
          <p class="mt-1.5 text-xs text-muted-foreground">
            自动识别 SKILL.md、YAML 元数据及同目录脚本 / 参考文档，支持一次导入多个技能
          </p>
          <div class="mt-5 flex flex-wrap items-center justify-center gap-2">
            <Button
              type="button"
              variant="outline"
              size="sm"
              class="h-9 rounded-xl border-[var(--hairline)] bg-surface hover:bg-surface-hover"
              :disabled="parsing"
              @click="fileInputRef?.click()"
            >
              <FileArchive class="size-4" />选择文件
            </Button>
            <Button
              type="button"
              variant="outline"
              size="sm"
              class="h-9 rounded-xl border-[var(--hairline)] bg-surface hover:bg-surface-hover"
              :disabled="parsing"
              @click="folderInputRef?.click()"
            >
              <FolderOpen class="size-4" />选择文件夹
            </Button>
          </div>
        </div>

        <div v-else class="space-y-3">
          <div class="flex flex-wrap items-center justify-between gap-2">
            <span class="text-xs text-muted-foreground">
              已识别 {{ candidates.length }} 个技能，已选 {{ selectedCandidates.length }} 个
            </span>
            <div class="flex items-center gap-2">
              <Button
                type="button"
                variant="ghost"
                size="sm"
                class="h-7 rounded-lg px-2 text-xs text-muted-foreground hover:text-foreground"
                @click="resetCandidates"
              >
                重新选择
              </Button>
            </div>
          </div>

          <div class="space-y-3">
            <div
              v-for="item in candidates"
              :key="item.id"
              class="rounded-xl border border-[var(--hairline)] bg-canvas/35 p-4 transition-colors"
              :class="item.selected && 'border-pill-active-icon/40 bg-surface'"
            >
              <div class="flex items-start gap-3">
                <Checkbox
                  :id="`skill-import-${item.id}`"
                  class="mt-1"
                  :model-value="item.selected"
                  @update:model-value="item.selected = $event === true"
                />
                <div class="min-w-0 flex-1 space-y-3">
                  <div class="flex flex-wrap items-center gap-2">
                    <Input
                      v-model="item.name"
                      placeholder="技能名称"
                      class="h-8 min-w-44 flex-1 rounded-lg border-[var(--hairline)] bg-surface text-sm font-medium shadow-none"
                    />
                    <Badge
                      v-if="item.files.length"
                      variant="secondary"
                      class="h-6 cursor-pointer px-2 text-[11px] font-normal"
                      @click="item.showFiles = !item.showFiles"
                    >
                      {{ item.files.length }} 个附属文件
                    </Badge>
                    <template v-if="findExistingSkill(item.name)">
                      <Badge
                        variant="outline"
                        class="h-6 border-amber-300 bg-amber-50 px-2 text-[11px] font-normal text-amber-700"
                      >
                        同名已存在
                      </Badge>
                      <button
                        type="button"
                        class="inline-flex h-6 items-center rounded-md border px-2 text-[11px] font-medium transition-colors"
                        :class="
                          item.overwrite
                            ? 'border-pill-active-icon/40 bg-pill-active text-pill-active-icon'
                            : 'border-[var(--hairline)] bg-surface text-muted-foreground hover:text-foreground'
                        "
                        @click="item.overwrite = !item.overwrite"
                      >
                        {{ item.overwrite ? "将覆盖更新" : "点击改为覆盖" }}
                      </button>
                    </template>
                  </div>

                  <Input
                    v-model="item.description"
                    placeholder="填写技能描述"
                    class="h-8 rounded-lg border-[var(--hairline)] bg-surface text-xs shadow-none"
                  />

                  <div
                    v-if="item.showFiles && item.files.length"
                    class="rounded-lg border border-[var(--hairline)] bg-canvas/50 px-3 py-2 text-xs text-muted-foreground"
                  >
                    <div v-for="file in item.files" :key="file.path" class="truncate font-mono leading-5">
                      {{ file.path }}
                    </div>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </div>

        <input
          ref="fileInputRef"
          type="file"
          multiple
          accept=".zip,.skill,.md,.markdown,.json"
          class="hidden"
          @change="handleFileInput"
        />
        <input
          ref="folderInputRef"
          type="file"
          webkitdirectory
          multiple
          class="hidden"
          @change="handleFileInput"
        />
      </div>

      <DialogFooter
        class="shrink-0 gap-2 border-t border-[var(--hairline)] bg-surface px-6 py-3.5"
      >
        <Button
          type="button"
          variant="outline"
          class="h-9 rounded-xl border-[var(--hairline)] bg-surface hover:bg-surface-hover"
          :disabled="importing"
          @click="handleOpenChange(false)"
        >
          取消
        </Button>
        <Button
          type="button"
          class="h-9 rounded-xl px-5 shadow-sm"
          :disabled="importing || !selectedCandidates.length"
          @click="confirmImport"
        >
          <Spinner v-if="importing" data-icon="inline-start" />
          {{ importing ? "导入中…" : `导入${selectedCandidates.length ? ` (${selectedCandidates.length})` : ""}` }}
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>

<script setup lang="ts">
import { computed, ref } from "vue";
import { FileArchive, FolderOpen, Upload } from "lucide-vue-next";
import { toast } from "vue-sonner";
import { CreateSkill, ListSkills, UpdateSkill, type Skill } from "@cool/api/mindcore/v1/skill";
import { Badge } from "@cool/ui/components/ui/badge";
import { Button } from "@cool/ui/components/ui/button";
import { Checkbox } from "@cool/ui/components/ui/checkbox";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@cool/ui/components/ui/dialog";
import { Input } from "@cool/ui/components/ui/input";
import { Spinner } from "@cool/ui/components/ui/spinner";
import { parseOfflineSkillFiles, type ParsedSkillCandidate } from "../skill/offline-import";

interface ImportRow extends ParsedSkillCandidate {
  selected: boolean;
  overwrite: boolean;
  showFiles: boolean;
}

const emit = defineEmits<{ reloadTable: [] }>();

const open = ref(false);
const isDragging = ref(false);
const parsing = ref(false);
const importing = ref(false);
const fileInputRef = ref<HTMLInputElement | null>(null);
const folderInputRef = ref<HTMLInputElement | null>(null);
const existingSkills = ref<Skill[]>([]);
const candidates = ref<ImportRow[]>([]);

const selectedCandidates = computed(() => candidates.value.filter((item) => item.selected));

function findExistingSkill(name: string) {
  const normalized = name.trim().toLowerCase();
  if (!normalized) return undefined;
  return existingSkills.value.find((skill) => skill.name.trim().toLowerCase() === normalized);
}

function resetCandidates() {
  candidates.value = [];
  if (fileInputRef.value) fileInputRef.value.value = "";
  if (folderInputRef.value) folderInputRef.value.value = "";
}

function handleOpenChange(value: boolean) {
  open.value = value;
  if (!value) {
    isDragging.value = false;
    resetCandidates();
  }
}

async function openModal() {
  open.value = true;
  resetCandidates();
  try {
    const result = await ListSkills({ page: 1, page_size: 200 });
    existingSkills.value = result.items || [];
  } catch {
    existingSkills.value = [];
  }
}

async function processFiles(files: File[]) {
  if (!files.length) return;
  parsing.value = true;
  try {
    const parsed = await parseOfflineSkillFiles(files);
    candidates.value = parsed.map((item) => ({
      ...item,
      selected: true,
      overwrite: Boolean(findExistingSkill(item.name)),
      showFiles: false,
    }));
  } catch (error) {
    toast.error(error instanceof Error ? error.message : "解析技能文件失败");
  } finally {
    parsing.value = false;
  }
}

function handleFileInput(event: Event) {
  const target = event.target as HTMLInputElement;
  const files = Array.from(target.files || []);
  void processFiles(files);
  target.value = "";
}

function handleDrop(event: DragEvent) {
  isDragging.value = false;
  const files = Array.from(event.dataTransfer?.files || []);
  void processFiles(files);
}

async function confirmImport() {
  const targets = selectedCandidates.value;
  if (!targets.length) return;

  for (const item of targets) {
    if (!item.name.trim() || !item.description.trim() || !item.content.trim()) {
      toast.error(`技能「${item.name || "未命名"}」的名称、描述和内容不能为空`);
      return;
    }
  }

  importing.value = true;
  let createdCount = 0;
  let updatedCount = 0;
  let skippedCount = 0;
  try {
    for (const item of targets) {
      const existing = findExistingSkill(item.name);
      const docsJson = JSON.stringify(item.files);
      if (existing) {
        if (!item.overwrite) {
          skippedCount += 1;
          continue;
        }
        await UpdateSkill(existing.id, {
          name: item.name.trim(),
          description: item.description.trim(),
          content: item.content.trim(),
          docs_json: docsJson,
        });
        updatedCount += 1;
      } else {
        await CreateSkill({
          name: item.name.trim(),
          description: item.description.trim(),
          content: item.content.trim(),
          docs_json: docsJson,
        });
        createdCount += 1;
      }
    }

    const parts: string[] = [];
    if (createdCount) parts.push(`新增 ${createdCount} 个`);
    if (updatedCount) parts.push(`覆盖 ${updatedCount} 个`);
    if (skippedCount) parts.push(`跳过 ${skippedCount} 个`);
    toast.success(parts.length ? `导入完成：${parts.join("，")}` : "未导入任何技能");
    handleOpenChange(false);
    emit("reloadTable");
  } catch (error) {
    toast.error(error instanceof Error ? error.message : "导入技能失败");
  } finally {
    importing.value = false;
  }
}

defineExpose({ openModal });
</script>
