<script setup lang="ts">
import FavoriteButton from "@/components/mindcore/FavoriteButton.vue";
import { computed, onMounted, ref } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { toast } from 'vue-sonner';
import { ArrowLeft, TextCursorInput } from 'lucide-vue-next';
import { Button } from '@cool/ui/components/ui/button';
import {
  Card,
  CardContent,
  CardFooter,
  CardHeader,
} from '@cool/ui/components/ui/card';
import { Field, FieldGroup, FieldLabel } from '@cool/ui/components/ui/field';
import { Input } from '@cool/ui/components/ui/input';
import { Skeleton } from '@cool/ui/components/ui/skeleton';
import PromptEditor from '@/components/mindcore/PromptEditor.vue';
import {
  CreatePromptTemplate,
  GetPromptTemplate,
  UpdatePromptTemplate,
} from '@cool/api/mindcore/v1/prompt-template';

const route = useRoute();
const router = useRouter();
const id = computed(() => String(route.query.id || ''));
const editing = computed(() => Boolean(id.value));

const loading = ref(false);
const saving = ref(false);
const form = ref({ name: '', content: '' });

async function load() {
  if (!id.value) return;
  loading.value = true;
  try {
    const result: any = await GetPromptTemplate(id.value);
    const item = result.data ?? result;
    form.value = {
      name: item.name || '',
      content: item.content || '',
    };
  } catch (error: any) {
    toast.error(error?.message || '加载提示词失败');
  } finally {
    loading.value = false;
  }
}

async function save() {
  if (!form.value.name.trim() || !form.value.content.trim()) {
    toast.error('名称和内容不能为空');
    return;
  }
  saving.value = true;
  try {
    const payload = {
      name: form.value.name.trim(),
      content: form.value.content,
    };
    if (editing.value) {
      await UpdatePromptTemplate(id.value, payload);
    } else {
      await CreatePromptTemplate(payload);
    }
    toast.success('提示词已保存');
    router.push({ path: '/mindcore/library', query: { tab: 'prompt_template' } });
  } catch (error: any) {
    toast.error(error?.message || '保存提示词失败');
  } finally {
    saving.value = false;
  }
}

onMounted(load);
</script>

<template>
  <div
    class="flex h-full min-h-0 w-full flex-col gap-5 overflow-y-auto"
  >
    <header class="flex items-center gap-3">
      <Button variant="ghost" size="icon" class="rounded-xl" aria-label="返回" @click="router.back()">
        <ArrowLeft />
      </Button>
      <div class="flex size-10 items-center justify-center rounded-xl bg-accent-soft text-pill-active-icon">
        <TextCursorInput class="size-5" />
      </div>
      <div class="min-w-0">
        <h1 class="truncate text-2xl font-semibold tracking-tight text-foreground">
          {{ editing ? '编辑提示词' : '新建提示词' }}
        </h1>
      </div>
      <FavoriteButton v-if="editing && !loading" resource-type="prompt_template" :resource-id="id" />
    </header>

    <Card
      v-if="loading"
      class="gap-0 overflow-hidden rounded-2xl border-0 bg-surface p-6 shadow-[var(--card-shadow)]"
      aria-busy="true"
    >
      <CardHeader class="gap-4 px-0 py-0">
        <div class="flex flex-col gap-2">
          <Skeleton class="h-5 w-20" />
          <Skeleton class="h-4 w-48" />
        </div>
        <div class="grid gap-4 md:grid-cols-2">
          <Skeleton class="h-16 w-full" />
          <Skeleton class="h-16 w-full" />
        </div>
      </CardHeader>
      <CardContent class="px-0 pt-4">
        <Skeleton class="h-[360px] w-full" />
      </CardContent>
    </Card>

    <form v-else @submit.prevent="save">
      <Card
        class="gap-0 overflow-hidden rounded-2xl border-0 bg-surface p-6 shadow-[var(--card-shadow)]"
      >
        <CardHeader class="gap-0 px-0 py-0">
          <FieldGroup class="grid gap-4">
            <Field class="gap-2">
              <FieldLabel for="resource-name">名称</FieldLabel>
              <Input
                id="resource-name"
                v-model="form.name"
                class="rounded-xl"
                autocomplete="off"
                required
              />
            </Field>
          </FieldGroup>
        </CardHeader>

        <CardContent class="px-0 pb-0 pt-4">
          <FieldGroup>
            <Field class="gap-2">
              <div class="flex items-center justify-between gap-3">
                <FieldLabel for="resource-content">提示词内容</FieldLabel>
                <span class="text-xs tabular-nums text-muted-foreground">
                  {{ form.content.length.toLocaleString() }} 字
                </span>
              </div>
              <PromptEditor
                v-model="form.content"
                class="h-[360px]"
                aria-label="提示词内容"
              />
            </Field>
          </FieldGroup>
        </CardContent>

        <CardFooter class="justify-end gap-2 px-0 pb-0 pt-5">
          <Button type="button" variant="ghost" class="rounded-xl" @click="router.back()">取消</Button>
          <Button type="submit" class="rounded-xl shadow-sm" :disabled="saving">
            {{ saving ? '保存中' : '保存' }}
          </Button>
        </CardFooter>
      </Card>
    </form>
  </div>
</template>
