<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import {
  ArrowRight,
} from 'lucide-vue-next'
import { Button } from '@/components/ui/button'
import { Textarea } from '@/components/ui/textarea'

const router = useRouter()
const query = ref('')

function submit() {
  const q = query.value.trim()
  router.push({
    path: '/mindcore/develop',
    query: q ? { q } : {},
  })
}
</script>

<template>
  <div class="overflow-hidden rounded-lg border border-slate-200 bg-white shadow-sm">
    <div class="px-5 pb-2 pt-5 sm:px-6 sm:pt-6">
      <Textarea
        v-model="query"
        placeholder="描述要构建或验证的智能体能力..."
        class="min-h-[100px] resize-none border-0 bg-transparent p-0 text-base leading-relaxed text-slate-900 shadow-none placeholder:text-slate-400 focus-visible:ring-0 sm:min-h-[120px]"
        @keydown.enter.exact.prevent="submit()"
      />
    </div>

    <div
      class="flex flex-col items-stretch justify-between gap-3 border-t border-slate-200 px-4 py-3 sm:flex-row sm:items-center sm:px-5 sm:py-4"
    >
      <div class="text-xs leading-5 text-slate-500">
        进入项目后，可继续绑定模型、插件、知识库、数据库和入口工作流。
      </div>

      <div class="flex items-center justify-start gap-2 sm:justify-end">
        <Button
          class="h-9 gap-2 rounded-lg bg-slate-950 px-4 text-white hover:bg-slate-800"
          @click="submit()"
        >
          进入项目
          <ArrowRight class="h-4 w-4" />
        </Button>
      </div>
    </div>
  </div>
</template>
