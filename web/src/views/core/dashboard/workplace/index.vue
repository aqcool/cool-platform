<script setup lang="ts">
import WelcomeHeader from './components/WelcomeHeader.vue'
import FeatureCards from './components/FeatureCards.vue'
import WorkbenchQuery from './components/WorkbenchQuery.vue'
</script>

<template>
  <div
    class="-m-4 flex h-[calc(100%+2rem)] min-h-0 w-[calc(100%+2rem)] flex-col overflow-auto bg-white dark:bg-background sm:-m-6 sm:h-[calc(100%+3rem)] sm:w-[calc(100%+3rem)]"
  >
    <div
      class="mx-auto flex w-full max-w-5xl flex-1 flex-col justify-center gap-8 px-4 py-8 md:gap-10 md:px-6 md:py-12 lg:max-w-6xl"
    >
      <WelcomeHeader />
      <FeatureCards />
      <WorkbenchQuery />
    </div>
  </div>
</template>
