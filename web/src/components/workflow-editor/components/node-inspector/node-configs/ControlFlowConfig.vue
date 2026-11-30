<script setup lang="ts">
import SubgraphParentConfig from './SubgraphParentConfig.vue';

const props = defineProps<{ data: Record<string, unknown>; kind: 'break' | 'continue' }>();
const emit = defineEmits<{ (e: 'update', data: Record<string, unknown>): void }>();
</script>

<template>
  <div class="space-y-4">
  <SubgraphParentConfig :data="props.data" @update="emit('update', $event)" />
  <div class="rounded-lg border border-dashed border-border bg-muted/40 p-4 text-sm text-muted-foreground">
    <template v-if="props.kind === 'break'">
      <p class="font-medium text-foreground">跳出循环 / 批处理</p>
      <p class="mt-2">将此节点放在循环或批处理的子图内（设置父节点 ID），执行后将终止当前循环体。</p>
    </template>
    <template v-else>
      <p class="font-medium text-foreground">继续下一轮</p>
      <p class="mt-2">跳过子图剩余节点，进入循环或批处理的下一次迭代。</p>
    </template>
    <p class="mt-2">除父节点外无需其它字段。</p>
  </div>
  </div>
</template>
