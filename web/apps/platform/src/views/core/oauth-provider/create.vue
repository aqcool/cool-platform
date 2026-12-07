<script lang="ts" setup>
import { ArrowLeft, Search } from 'lucide-vue-next';
import { computed, ref } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { Input } from '@cool/ui/components/ui/input';
import {
  categorySelectTitles,
  getCategoryProviderTypes,
  resolveProviderCategory,
  type ProviderTypeMeta,
} from './catalog';
import ProviderCatalogGrid from './ProviderCatalogGrid.vue';

const route = useRoute();
const router = useRouter();

const keyword = ref('');

const category = computed(() => resolveProviderCategory(route.query.category));
const categoryTypes = computed(() => getCategoryProviderTypes(category.value));

const filteredTypes = computed(() => {
  const q = keyword.value.trim().toLowerCase();
  if (!q) return categoryTypes.value;
  return categoryTypes.value.filter(
    (item) =>
      item.name.toLowerCase().includes(q) ||
      item.value.toLowerCase().includes(q) ||
      item.description.toLowerCase().includes(q)
  );
});

function handleBack() {
  void router.push({ path: '/core/oauth-provider', query: { category: category.value } });
}

function handleSelectProvider(item: ProviderTypeMeta) {
  void router.push({
    path: `/core/oauth-provider/create/${item.value}`,
    query: { category: category.value },
  });
}
</script>

<template>
  <div class="flex h-full min-h-0 flex-col overflow-hidden">
    <div class="shrink-0">
      <button
        type="button"
        class="inline-flex items-center gap-1.5 text-sm text-muted-foreground transition-colors hover:text-foreground"
        @click="handleBack"
      >
        <ArrowLeft class="h-4 w-4" />
        返回
      </button>

      <h1 class="mt-2.5 text-2xl font-semibold tracking-tight text-foreground">
        {{ categorySelectTitles[category] }}
      </h1>

      <div class="relative mt-5">
        <Search
          aria-hidden="true"
          class="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground"
        />
        <Input
          id="oauth-provider-catalog-search"
          v-model="keyword"
          type="search"
          aria-label="搜索"
          placeholder="搜索"
          class="h-10 rounded-xl bg-surface pl-9 text-sm"
        />
      </div>
    </div>

    <div class="mt-5 min-h-0 flex-1 overflow-y-auto pr-1 pb-4">
      <ProviderCatalogGrid :items="filteredTypes" @select="handleSelectProvider" />
    </div>
  </div>
</template>
