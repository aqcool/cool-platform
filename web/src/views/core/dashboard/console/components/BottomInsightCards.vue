<script setup lang="ts">
import GlobalAiTrendsCard from './GlobalAiTrendsCard.vue'
import ResourceUtilizationCard from './ResourceUtilizationCard.vue'
import RecentGenerationsCard from './RecentGenerationsCard.vue'
</script>

<template>
  <div class="grid grid-cols-1 gap-4 lg:grid-cols-2 2xl:grid-cols-12">
    <GlobalAiTrendsCard class="2xl:col-span-5" />
    <ResourceUtilizationCard class="2xl:col-span-7" />
    <RecentGenerationsCard class="col-span-1 lg:col-span-2 2xl:col-span-12" />
  </div>
</template>
