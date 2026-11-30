<script setup lang="ts">
import Tag from '@/components/ui/tag';

const handleTagClose = (tag: string) => {
  console.log('关闭标签:', tag);
};
</script>

<template>
  <div class="p-8 space-y-4">
    <h2 class="text-xl font-bold">Tag 组件测试</h2>

    <div class="space-y-2">
      <h3 class="text-lg font-semibold">基础变体</h3>
      <div class="flex gap-2 flex-wrap">
        <Tag variant="default">默认标签</Tag>
        <Tag variant="primary">主要标签</Tag>
        <Tag variant="success">成功标签</Tag>
        <Tag variant="warning">警告标签</Tag>
        <Tag variant="danger">危险标签</Tag>
      </div>
    </div>

    <div class="space-y-2">
      <h3 class="text-lg font-semibold">可关闭标签</h3>
      <div class="flex gap-2 flex-wrap">
        <Tag variant="default" closable @close="handleTagClose('default')">默认</Tag>
        <Tag variant="primary" closable @close="handleTagClose('primary')">主要</Tag>
        <Tag variant="success" closable @close="handleTagClose('success')">成功</Tag>
        <Tag variant="warning" closable @close="handleTagClose('warning')">警告</Tag>
        <Tag variant="danger" closable @close="handleTagClose('danger')">危险</Tag>
      </div>
    </div>

    <div class="space-y-2">
      <h3 class="text-lg font-semibold">自定义内容</h3>
      <div class="flex gap-2 flex-wrap">
        <Tag variant="success">
          <span class="flex items-center gap-1">✓ 已完成</span>
        </Tag>
        <Tag variant="warning">
          <span class="flex items-center gap-1">⚠ 处理中</span>
        </Tag>
        <Tag variant="danger" closable @close="handleTagClose('failed')">
          <span class="flex items-center gap-1">✗ 已失败</span>
        </Tag>
      </div>
    </div>
  </div>
</template>
