<script setup lang="ts">
import { ref, inject, watch, type Ref } from 'vue';
import { Plus, Trash2 } from 'lucide-vue-next';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Textarea } from '@/components/ui/textarea';
import { Label } from '@/components/ui/label';
import { toast } from 'vue-sonner';
import {
  ListAppConversationTemplates,
  SaveAppConversationTemplate,
  DeleteAppConversationTemplate,
} from '@/api/mindcore/v1/app';

const appId = inject<Ref<string>>('appId');
const templates = ref<
  Array<{ id?: string; template_name: string; template_json: string; is_online?: boolean }>
>([]);
const loading = ref(false);

async function load() {
  const id = appId?.value;
  if (!id) return;
  loading.value = true;
  try {
    const res = await ListAppConversationTemplates(id, false);
    templates.value = (res?.items || []).map((t) => ({
      id: String(t.id),
      template_name: t.template_name,
      template_json: t.template_json || '{}',
      is_online: t.is_online,
    }));
    if (templates.value.length === 0) {
      templates.value.push({ template_name: '默认会话', template_json: '{}' });
    }
  } catch (e: any) {
    toast.error(e?.message || '加载会话模板失败');
  } finally {
    loading.value = false;
  }
}

function addTemplate() {
  templates.value.push({ template_name: '新模板', template_json: '{}' });
}

async function saveOne(idx: number) {
  const id = appId?.value;
  if (!id) {
    toast.error('请先保存应用');
    return;
  }
  const t = templates.value[idx];
  if (!t.template_name.trim()) {
    toast.error('请填写模板名称');
    return;
  }
  try {
    const saved = await SaveAppConversationTemplate({
      app_id: id,
      id: t.id && !String(t.id).startsWith('new') ? t.id : undefined,
      template_name: t.template_name,
      template_json: t.template_json,
    });
    if (saved?.id) templates.value[idx].id = String(saved.id);
    toast.success('模板已保存');
  } catch (e: any) {
    toast.error(e?.message || '保存失败');
  }
}

async function removeOne(idx: number) {
  const id = appId?.value;
  const t = templates.value[idx];
  if (t.id && id) {
    try {
      await DeleteAppConversationTemplate(id, t.id);
    } catch (e: any) {
      toast.error(e?.message || '删除失败');
      return;
    }
  }
  templates.value.splice(idx, 1);
  if (templates.value.length === 0) addTemplate();
}

watch(
  () => appId?.value,
  (v) => {
    if (v) load();
  },
  { immediate: true },
);
</script>

<template>
  <div class="space-y-4 p-4">
    <div class="flex items-center justify-between">
      <Label class="text-xs text-gray-500">会话模板（Chatflow）</Label>
      <Button variant="outline" size="sm" class="h-7 gap-1 text-xs" @click="addTemplate">
        <Plus class="size-3" />
        添加
      </Button>
    </div>

    <div v-if="loading" class="text-xs text-gray-400">加载中…</div>

    <div
      v-for="(t, idx) in templates"
      :key="t.id || `new-${idx}`"
      class="space-y-2 rounded-lg border border-gray-200 p-3"
    >
      <div class="flex items-center gap-2">
        <Input v-model="t.template_name" class="h-8 flex-1 text-xs" placeholder="模板名称" />
        <span
          v-if="t.is_online"
          class="shrink-0 rounded bg-green-100 px-1.5 py-0.5 text-[10px] text-green-700"
        >已发布</span>
        <Button variant="ghost" size="icon" class="size-7" @click="removeOne(idx)">
          <Trash2 class="size-3.5 text-red-500" />
        </Button>
      </div>
      <Textarea
        v-model="t.template_json"
        class="min-h-24 font-mono text-xs"
        placeholder='{"nodes":[]}'
      />
      <Button size="sm" class="h-7 w-full text-xs" @click="saveOne(idx)">保存模板</Button>
    </div>

    <p class="text-[10px] text-gray-400">应用发布时会将草稿模板同步到 online 表。</p>
  </div>
</template>
