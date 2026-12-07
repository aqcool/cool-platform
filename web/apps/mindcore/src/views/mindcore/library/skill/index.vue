<script setup lang="ts">
import FavoriteButton from "@/components/mindcore/FavoriteButton.vue";
import { computed, onMounted, ref } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { toast } from 'vue-sonner';
import type { BundledLanguage } from 'shiki';
import { ArrowLeft, Code2, Pencil, Plus, Sparkles, Trash2 } from 'lucide-vue-next';
import { CodeBlock } from '@/components/ai-elements/code-block';
import { FileTree, FileTreeFile } from '@/components/ai-elements/file-tree';
import { CreateSkill, GetSkill, UpdateSkill } from '@cool/api/mindcore/v1/skill';
import PromptEditor from '@/components/mindcore/PromptEditor.vue';
import { Button } from '@cool/ui/components/ui/button';
import { Input } from '@cool/ui/components/ui/input';
import { ScrollArea } from '@cool/ui/components/ui/scroll-area';
import { Skeleton } from '@cool/ui/components/ui/skeleton';
import { Textarea } from '@cool/ui/components/ui/textarea';
import SkillFileTreeNode, { type SkillFileTreeNode as FileTreeNode } from './SkillFileTreeNode.vue';

interface SkillFile {
  key: number;
  path: string;
  content: string;
}

const route = useRoute();
const router = useRouter();
const id = computed(() => String(route.query.id || ''));
const editing = computed(() => Boolean(id.value));

const loading = ref(false);
const saving = ref(false);
const selectedFileKey = ref<number | null>(null);
const fileMode = ref<'edit' | 'preview'>('edit');
let fileKey = 0;

const form = ref({
  name: '',
  description: '',
  content: '',
  files: [] as SkillFile[],
});

const selectedFile = computed(
  () => form.value.files.find((item) => item.key === selectedFileKey.value) || null
);
const selectedPath = computed({
  get: () => selectedFile.value?.path || 'SKILL.md',
  set: (path: string) => {
    if (path === 'SKILL.md') {
      selectedFileKey.value = null;
      fileMode.value = 'edit';
      return;
    }
    const file = form.value.files.find((item) => item.path === path);
    if (file) {
      selectedFileKey.value = file.key;
      fileMode.value = 'edit';
    }
  },
});
const fileTreeNodes = computed(() => buildFileTree(form.value.files));
const expandedFolders = computed(() => {
  const folders = new Set<string>();
  for (const file of form.value.files) {
    const segments = file.path.split('/').filter(Boolean);
    let current = '';
    for (const segment of segments.slice(0, -1)) {
      current = current ? `${current}/${segment}` : segment;
      folders.add(current);
    }
  }
  return folders;
});
const selectedFileLanguage = computed<BundledLanguage>(() =>
  languageForPath(selectedFile.value?.path || '')
);

function buildFileTree(files: SkillFile[]) {
  const roots: FileTreeNode[] = [];
  for (const file of files) {
    const segments = file.path.split('/').filter(Boolean);
    let nodes = roots;
    let currentPath = '';
    segments.forEach((segment, index) => {
      currentPath = currentPath ? `${currentPath}/${segment}` : segment;
      const isFile = index === segments.length - 1;
      let node = nodes.find((item) => item.name === segment);
      if (!node) {
        node = {
          name: segment,
          path: currentPath,
          type: isFile ? 'file' : 'folder',
          ...(isFile ? {} : { children: [] }),
        };
        nodes.push(node);
      }
      if (!isFile) nodes = node.children || [];
    });
  }
  sortFileTree(roots);
  return roots;
}

function sortFileTree(nodes: FileTreeNode[]) {
  nodes.sort((a, b) =>
    a.type === b.type ? a.name.localeCompare(b.name) : a.type === 'folder' ? -1 : 1
  );
  nodes.forEach((node) => node.children && sortFileTree(node.children));
}

function languageForPath(filePath: string): BundledLanguage {
  const extension = filePath.split('.').pop()?.toLowerCase();
  const languages: Record<string, BundledLanguage> = {
    md: 'markdown',
    txt: 'markdown',
    sh: 'bash',
    bash: 'bash',
    py: 'python',
    js: 'javascript',
    ts: 'typescript',
    json: 'json',
    yaml: 'yaml',
    yml: 'yaml',
    go: 'go',
    sql: 'sql',
  };
  return languages[extension || ''] || 'markdown';
}

function parseFiles(raw: string): SkillFile[] {
  if (!raw.trim()) return [];
  const value = JSON.parse(raw);
  if (!Array.isArray(value)) throw new Error('技能文件格式无效');
  return value.map((item) => ({
    key: ++fileKey,
    path: String(item?.path || ''),
    content: String(item?.content || ''),
  }));
}

function normalizeFilePath(value: string) {
  const normalized = value.trim().replaceAll('\\', '/').replace(/\/{2,}/g, '/');
  const segments = normalized.split('/');
  if (
    !normalized ||
    normalized.startsWith('/') ||
    segments.some((segment) => segment === '..') ||
    segments.at(-1)?.toLowerCase() === 'skill.md'
  ) {
    return '';
  }
  return segments.filter((segment) => segment && segment !== '.').join('/');
}

function validate() {
  if (!form.value.name.trim()) return '请填写名称';
  if (!form.value.description.trim()) return '请填写描述';
  if (!form.value.content.trim()) return '请填写 SKILL.md';

  const paths = new Set<string>();
  for (const file of form.value.files) {
    const path = normalizeFilePath(file.path);
    if (!path) return '文件路径无效';
    if (paths.has(path)) return `文件路径重复：${path}`;
    paths.add(path);
    file.path = path;
  }
  return '';
}

function returnToLibrary() {
  router.push({ path: '/mindcore/library', query: { tab: 'skill' } });
}

async function load() {
  if (!id.value) return;
  loading.value = true;
  try {
    const result: any = await GetSkill(id.value);
    const item = result.data ?? result;
    form.value = {
      name: item.name || '',
      description: item.description || '',
      content: item.content || '',
      files: parseFiles(item.docs_json || '[]'),
    };
  } catch (error: any) {
    toast.error(error?.message || '加载技能失败');
  } finally {
    loading.value = false;
  }
}

async function save() {
  const message = validate();
  if (message) {
    toast.error(message);
    return;
  }

  saving.value = true;
  const payload = {
    name: form.value.name.trim(),
    description: form.value.description.trim(),
    content: form.value.content.trim(),
    docs_json: JSON.stringify(
      form.value.files.map(({ path, content }) => ({ path, content }))
    ),
  };
  try {
    if (editing.value) {
      await UpdateSkill(id.value, payload);
    } else {
      await CreateSkill(payload);
    }
    toast.success('技能已保存');
    returnToLibrary();
  } catch (error: any) {
    toast.error(error?.message || '保存技能失败');
  } finally {
    saving.value = false;
  }
}

function addFile() {
  const paths = new Set(form.value.files.map((item) => item.path));
  let index = 1;
  while (paths.has(`references/file-${index}.md`)) index += 1;
  const item: SkillFile = {
    key: ++fileKey,
    path: `references/file-${index}.md`,
    content: '',
  };
  form.value.files.push(item);
  selectedFileKey.value = item.key;
  fileMode.value = 'edit';
}

function removeFile(key: number) {
  const index = form.value.files.findIndex((item) => item.key === key);
  if (index < 0) return;
  form.value.files.splice(index, 1);
  selectedFileKey.value = form.value.files[Math.min(index, form.value.files.length - 1)]?.key ?? null;
}

onMounted(load);
</script>

<template>
  <div class="flex h-full min-h-0 w-full flex-col gap-5">
    <header class="flex shrink-0 items-center gap-3">
      <Button type="button" variant="ghost" size="icon" class="rounded-xl" aria-label="返回" @click="returnToLibrary">
        <ArrowLeft />
      </Button>
      <div class="flex size-10 items-center justify-center rounded-xl bg-accent-soft text-pill-active-icon">
        <Sparkles class="size-5" />
      </div>
      <h1 class="sr-only">{{ editing ? '编辑技能' : '新建技能' }}</h1>
      <div class="grid min-w-0 flex-1 grid-cols-[minmax(0,20rem)_minmax(0,1fr)] gap-3">
        <Input
          v-model="form.name"
          form="skill-form"
          class="rounded-xl border-border/50 bg-surface shadow-[var(--mc-elev-pill)]"
          autocomplete="off"
          aria-label="技能名称"
          placeholder="技能名称"
          :disabled="loading"
        />
        <Input
          v-model="form.description"
          form="skill-form"
          class="rounded-xl border-border/50 bg-surface shadow-[var(--mc-elev-pill)]"
          autocomplete="off"
          aria-label="技能描述"
          placeholder="技能描述"
          :disabled="loading"
        />
      </div>
      <FavoriteButton v-if="editing && !loading" resource-type="skill" :resource-id="id" />
    </header>

    <div v-if="loading" class="grid min-h-0 flex-1 grid-cols-[240px_minmax(0,1fr)] overflow-hidden rounded-2xl bg-surface shadow-[var(--card-shadow)]" aria-busy="true">
      <div class="flex flex-col gap-3 border-r border-[var(--hairline)] p-3">
        <Skeleton class="h-8 w-full" />
        <Skeleton class="h-8 w-3/4" />
        <Skeleton class="h-8 w-4/5" />
      </div>
      <div class="flex min-h-0 flex-col gap-4 p-4">
        <div class="grid grid-cols-2 gap-4">
          <Skeleton class="h-16" />
          <Skeleton class="h-16" />
        </div>
        <Skeleton class="min-h-0 flex-1" />
      </div>
    </div>

    <form id="skill-form" v-else class="flex min-h-0 flex-1 flex-col gap-4" @submit.prevent="save">
      <div class="grid min-h-0 flex-1 grid-cols-[240px_minmax(0,1fr)] overflow-hidden rounded-2xl border-0 bg-surface shadow-[var(--card-shadow)]">
        <aside class="flex min-h-0 flex-col border-r border-[var(--hairline)] bg-surface-hover/40">
          <div class="flex h-12 shrink-0 items-center justify-between gap-2 px-3">
            <span class="text-sm font-medium">文件</span>
            <Button type="button" variant="ghost" size="icon-sm" class="rounded-lg" aria-label="添加文件" @click="addFile">
              <Plus />
            </Button>
          </div>
          <ScrollArea class="min-h-0 flex-1 px-2 pb-2">
            <FileTree
              v-model:selected-path="selectedPath"
              :expanded="expandedFolders"
              class="border-0 bg-transparent"
            >
              <FileTreeFile path="SKILL.md" name="SKILL.md" />
              <SkillFileTreeNode
                v-for="node in fileTreeNodes"
                :key="node.path"
                :node="node"
              />
            </FileTree>
          </ScrollArea>
        </aside>

        <main v-if="!selectedFile" class="min-h-0 p-3">
          <PromptEditor
            v-model="form.content"
            class="h-full"
            aria-label="SKILL.md"
            placeholder="编写 SKILL.md"
          />
        </main>

        <main v-else class="flex min-h-0 flex-col gap-3 p-3">
          <div class="flex shrink-0 items-center gap-2">
            <Input v-model="selectedFile.path" class="rounded-xl font-mono" aria-label="文件路径" />
            <Button
              type="button"
              :variant="fileMode === 'edit' ? 'secondary' : 'ghost'"
              size="icon"
              class="shrink-0 rounded-xl"
              aria-label="编辑文件"
              @click="fileMode = 'edit'"
            >
              <Pencil />
            </Button>
            <Button
              type="button"
              :variant="fileMode === 'preview' ? 'secondary' : 'ghost'"
              size="icon"
              class="shrink-0 rounded-xl"
              aria-label="预览文件"
              @click="fileMode = 'preview'"
            >
              <Code2 />
            </Button>
            <Button
              type="button"
              variant="ghost"
              size="icon"
              class="shrink-0 rounded-xl"
              aria-label="删除文件"
              @click="removeFile(selectedFile.key)"
            >
              <Trash2 />
            </Button>
          </div>
          <Textarea
            v-if="fileMode === 'edit'"
            v-model="selectedFile.content"
            class="min-h-0 flex-1 resize-none rounded-xl font-mono"
            aria-label="文件内容"
          />
          <CodeBlock
            v-else
            :code="selectedFile.content"
            :language="selectedFileLanguage"
            :show-line-numbers="true"
            class="min-h-0 flex-1 overflow-auto rounded-xl"
          />
        </main>
      </div>

      <div class="flex shrink-0 justify-end gap-2">
        <Button type="button" variant="ghost" class="rounded-xl" @click="returnToLibrary">取消</Button>
        <Button type="submit" class="rounded-xl shadow-sm" :disabled="saving">{{ saving ? '保存中' : '保存' }}</Button>
      </div>
    </form>
  </div>
</template>
