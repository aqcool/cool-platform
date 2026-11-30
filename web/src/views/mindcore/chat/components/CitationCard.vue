<script setup lang="ts">
import { Copy, FileText, Link } from 'lucide-vue-next';
import { toast } from 'vue-sonner';
import {
  InlineCitation,
  InlineCitationCard,
  InlineCitationCardBody,
  InlineCitationCardTrigger,
} from '@/components/ai-elements/inline-citation';
import type { ParsedCitation } from '../types';

const props = defineProps<{
  citation: ParsedCitation;
}>();

const emit = defineEmits<{
  open: [citation: ParsedCitation];
}>();

async function copySummary(): Promise<void> {
  if (!props.citation.summary) return;
  try {
    await navigator.clipboard.writeText(props.citation.summary);
    toast.success('已复制摘要');
  } catch {
    toast.error('复制失败');
  }
}
</script>

<template>
  <InlineCitation>
    <InlineCitationCard>
      <InlineCitationCardTrigger :sources="[citation.url]" :index="citation.index" />
      <InlineCitationCardBody
        class="w-80 overflow-hidden rounded-xl border border-gray-200 p-0 shadow-lg dark:border-gray-700"
      >
        <div class="cursor-pointer p-4" @click="emit('open', citation)">
          <div class="mb-2 flex items-center justify-between">
            <div class="flex items-center gap-2">
              <div class="flex size-5 items-center justify-center rounded-full bg-blue-500 text-white">
                <FileText class="size-3" />
              </div>
              <span class="text-sm font-medium text-gray-700 dark:text-gray-200">
                {{ citation.knowledge_id ? '知识库' : '外部链接' }}
              </span>
            </div>
            <div class="flex items-center gap-1">
              <button
                v-if="citation.summary"
                class="rounded p-1 text-gray-400 transition-colors hover:bg-gray-100 hover:text-gray-600 dark:text-gray-500 dark:hover:bg-gray-700 dark:hover:text-gray-300"
                type="button"
                title="复制摘要"
                @click.stop="copySummary"
              >
                <Copy class="size-4" />
              </button>
              <Link v-if="citation.url" class="size-3.5 text-gray-400" />
              <span
                class="inline-flex size-5 items-center justify-center rounded-full bg-gray-100 text-[10px] font-semibold text-gray-500 dark:bg-gray-700 dark:text-gray-400"
              >
                {{ citation.index }}
              </span>
            </div>
          </div>
          <h4 class="mb-2 line-clamp-2 text-base font-semibold leading-snug text-gray-900 dark:text-gray-100">
            {{ citation.title || '未命名文档' }}
          </h4>
          <p class="line-clamp-3 text-sm leading-relaxed text-gray-500 dark:text-gray-400">
            {{ citation.summary || '暂无摘要' }}
          </p>
        </div>
      </InlineCitationCardBody>
    </InlineCitationCard>
  </InlineCitation>
</template>
