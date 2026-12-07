<script setup lang="ts">
import { CircleAlert } from 'lucide-vue-next'
import {
  Empty,
  EmptyDescription,
  EmptyHeader,
  EmptyMedia,
  EmptyTitle,
} from '@cool/ui/components/ui/empty'

defineProps<{ message: string }>()
</script>

<template>
  <Empty data-slot="captcha-error" class="min-h-[220px] rounded-lg border">
    <EmptyHeader>
      <EmptyMedia variant="icon">
        <CircleAlert />
      </EmptyMedia>
      <EmptyTitle>验证码加载失败</EmptyTitle>
      <EmptyDescription>{{ message }}</EmptyDescription>
    </EmptyHeader>
  </Empty>
</template>
