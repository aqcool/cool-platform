<template>
  <div
    class="w-64 flex-shrink-0 h-full overflow-y-auto py-12 pl-8 pr-8 hidden lg:block"
    v-if="headings.length > 0"
  >
    <div class="sticky top-0">
      <div class="border-l-2 border-gray-100 dark:border-gray-800 relative">
        <!-- 激活指示器 -->
        <div
          class="absolute left-[-2px] w-[2px] bg-blue-500 transition-all duration-300"
          :style="{
            top: activeHeadingTop + 'px',
            height: activeHeadingHeight + 'px',
            opacity: activeHeadingId ? 1 : 0,
          }"
        ></div>

        <div
          v-for="(heading, index) in headings"
          :key="index"
          class="pl-4 py-1 text-base cursor-pointer transition-colors duration-200 hover:text-blue-500 truncate"
          :class="[
            activeHeadingId === heading.id
              ? 'text-blue-600 font-medium'
              : 'text-gray-500 dark:text-gray-400',
            heading.level === 1 ? 'mb-1' : '',
            heading.level > 1 ? 'ml-2 text-sm' : '',
          ]"
          @click="$emit('scroll-to-heading', heading.id)"
          :id="'outline-item-' + heading.id"
          :title="heading.text"
        >
          {{ heading.text }}
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
defineProps<{
  headings: any[];
  activeHeadingId: string | null;
  activeHeadingTop: number;
  activeHeadingHeight: number;
}>();

defineEmits(['scroll-to-heading']);
</script>
