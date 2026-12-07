<script setup lang="ts">
import { Spinner } from '@cool/ui/components/ui/spinner'
</script>

<template>
  <div data-slot="captcha-loading" class="flex h-full w-full items-center justify-center gap-2 text-sm text-muted-foreground">
    <Spinner />
    <span>正在获取验证码</span>
  </div>
</template>
