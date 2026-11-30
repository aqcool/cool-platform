<script setup lang="ts">
import { FileTreeFile, FileTreeFolder } from '@/components/ai-elements/file-tree';

export interface SkillFileTreeNode {
  name: string;
  path: string;
  type: 'file' | 'folder';
  children?: SkillFileTreeNode[];
}

defineOptions({ name: 'SkillFileTreeNode' });
defineProps<{ node: SkillFileTreeNode }>();
</script>

<template>
  <FileTreeFolder v-if="node.type === 'folder'" :path="node.path" :name="node.name">
    <SkillFileTreeNode
      v-for="child in node.children"
      :key="child.path"
      :node="child"
    />
  </FileTreeFolder>
  <FileTreeFile v-else :path="node.path" :name="node.name" />
</template>
