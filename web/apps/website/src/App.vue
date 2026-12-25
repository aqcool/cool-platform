<script setup lang="ts">
import { ref } from 'vue';
import SiteHeader from '@/components/SiteHeader.vue';
import SiteFooter from '@/components/SiteFooter.vue';
import ContactModal from '@/components/ContactModal.vue';
import ScrollProgressBar from '@/components/inspira/ScrollProgressBar.vue';
import { useWebsiteTheme } from '@/composables/useWebsiteTheme';

useWebsiteTheme();
const contactOpen = ref(false);
</script>

<template>
  <div class="flex min-h-screen flex-col bg-[var(--canvas)] text-[var(--foreground)] transition-colors duration-200">
    <ScrollProgressBar />
    <SiteHeader @open-contact="contactOpen = true" />
    <main class="flex-1">
      <RouterView v-slot="{ Component, route }">
        <Transition name="page-fade" mode="out-in">
          <component :is="Component" :key="route.fullPath" @open-contact="contactOpen = true" />
        </Transition>
      </RouterView>
    </main>
    <SiteFooter />

    <ContactModal :open="contactOpen" @close="contactOpen = false" />
  </div>
</template>
