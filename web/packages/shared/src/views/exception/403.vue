<template>
  <div class="flex flex-col justify-center w-full h-screen py-[50px] rounded">
    <div class="text-center">
      <img src="../../assets/images/exception/403.svg" alt="" class="w-[350px] mx-auto" />
    </div>
    <div class="text-center">
      <h1 class="py-5 text-base text-gray-500">抱歉，你无权访问该页面</h1>
      <Button @click="goHome">回到首页</Button>
    </div>
  </div>
</template>

<script lang="ts" setup>
import { useRouter } from 'vue-router';
import { Button } from '@cool/ui/components/ui/button';

const router = useRouter();
function goHome() {
  router.push('/');
}
</script>
