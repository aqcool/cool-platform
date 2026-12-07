<script setup lang="ts">
import SubgraphParentConfig from "./SubgraphParentConfig.vue";

const props = defineProps<{ data: Record<string, unknown>; kind: "break" | "continue" }>();
const emit = defineEmits<{ (e: "update", data: Record<string, unknown>): void }>();
</script>

<template>
  <div class="space-y-4">
    <SubgraphParentConfig :data="props.data" @update="emit('update', $event)" />
    <p class="text-sm leading-6 text-muted-foreground">
      {{
        props.kind === "break"
          ? "终止当前循环并进入完成分支。"
          : "跳过当前循环体剩余节点并进入下一轮。"
      }}
    </p>
  </div>
</template>
