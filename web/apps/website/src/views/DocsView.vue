<script setup lang="ts">
import { computed, ref, watch } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { Check, Copy, Search } from 'lucide-vue-next';
import { DOC_ARTICLES } from '@/data/products';

const route = useRoute();
const router = useRouter();

const keyword = ref('');
const copiedIdx = ref<number | null>(null);

const currentSlug = computed(() => String(route.params.slug || DOC_ARTICLES[0].slug));
const activeArticle = computed(
  () => DOC_ARTICLES.find((a) => a.slug === currentSlug.value) ?? DOC_ARTICLES[0]
);

watch(
  activeArticle,
  (art) => {
    document.title = `${art.title} · 开发者文档 · 武汉灵创引擎`;
  },
  { immediate: true }
);

const groupedDocs = computed(() => {
  const kw = keyword.value.trim().toLowerCase();
  const filtered = DOC_ARTICLES.filter((a) => {
    if (!kw) return true;
    const text = [
      a.group,
      a.title,
      a.lead,
      ...a.sections.map((s) => `${s.heading} ${(s.paragraphs || []).join(' ')} ${s.code || ''}`),
    ]
      .join(' ')
      .toLowerCase();
    return text.includes(kw);
  });

  const groups: Array<{ name: string; items: typeof DOC_ARTICLES }> = [];
  for (const item of filtered) {
    let g = groups.find((x) => x.name === item.group);
    if (!g) {
      g = { name: item.group, items: [] };
      groups.push(g);
    }
    g.items.push(item);
  }
  return groups;
});

function selectDoc(slug: string) {
  void router.push(`/docs/${slug}`);
}

async function copyCode(text: string, idx: number) {
  try {
    await navigator.clipboard.writeText(text);
    copiedIdx.value = idx;
    setTimeout(() => {
      if (copiedIdx.value === idx) copiedIdx.value = null;
    }, 1500);
  } catch {
    // ignore clipboard errors
  }
}
</script>

<template>
  <div class="min-h-[82vh] bg-[var(--canvas)] pt-24 pb-20 text-[var(--foreground)]">
    <div class="mx-auto grid max-w-[1200px] gap-8 px-6 lg:grid-cols-[260px_minmax(0,1fr)]">
      <!-- Left Sidebar -->
      <aside class="lg:sticky lg:top-24 lg:self-start">
        <div class="relative mb-5">
          <Search class="pointer-events-none absolute top-1/2 left-3 h-4 w-4 -translate-y-1/2 text-[var(--text-eyebrow)]" />
          <input
            v-model="keyword"
            type="search"
            placeholder="搜索产品文档..."
            class="console-surface w-full rounded-xl py-2 pr-3 pl-9 text-sm text-[var(--foreground)] placeholder:text-[var(--text-eyebrow)] outline-none transition focus:border-[var(--brand-bg)]"
          />
        </div>

        <div class="space-y-5">
          <div v-for="group in groupedDocs" :key="group.name">
            <div class="mb-1.5 px-2.5 text-xs font-semibold text-[var(--text-eyebrow)]">{{ group.name }}</div>
            <div class="space-y-0.5">
              <button
                v-for="art in group.items"
                :key="art.slug"
                type="button"
                class="block w-full rounded-xl px-3 py-2 text-left text-sm transition-colors"
                :class="
                  activeArticle.slug === art.slug
                    ? 'bg-[var(--pill-active-bg)] font-medium text-[var(--pill-active-fg)]'
                    : 'text-[var(--muted-foreground)] hover:bg-[var(--surface-hover)] hover:text-[var(--foreground)]'
                "
                @click="selectDoc(art.slug)"
              >
                {{ art.title }}
              </button>
            </div>
          </div>

          <div v-if="groupedDocs.length === 0" class="px-2.5 text-xs text-[var(--text-eyebrow)]">
            未找到匹配的文档
          </div>
        </div>
      </aside>

      <!-- Main Article -->
      <article class="console-surface min-w-0 max-w-[820px] rounded-2xl p-7 md:p-10">
        <div class="mb-2 font-mono-code text-xs font-medium text-[var(--pill-active-icon)]">
          {{ activeArticle.group }}
        </div>
        <h1 class="text-3xl font-bold tracking-tight text-[var(--foreground)]">{{ activeArticle.title }}</h1>
        <p class="mt-3 border-b border-[var(--hairline)] pb-6 text-base leading-relaxed text-[var(--muted-foreground)]">
          {{ activeArticle.lead }}
        </p>

        <div v-for="(sec, idx) in activeArticle.sections" :key="sec.heading" class="mt-8">
          <h2 class="text-lg font-semibold text-[var(--foreground)]">{{ sec.heading }}</h2>

          <p
            v-for="p in sec.paragraphs || []"
            :key="p"
            class="mt-3 text-sm leading-relaxed text-[var(--muted-foreground)]"
          >
            {{ p }}
          </p>

          <ul v-if="sec.bullets?.length" class="mt-3 list-disc space-y-2 pl-5 text-sm leading-relaxed text-[var(--muted-foreground)]">
            <li v-for="b in sec.bullets" :key="b">{{ b }}</li>
          </ul>

          <div v-if="sec.table" class="mt-4 overflow-x-auto rounded-xl border border-[var(--hairline)]">
            <table class="w-full text-left text-sm">
              <thead class="bg-[var(--canvas)] text-xs font-semibold text-[var(--foreground)]">
                <tr>
                  <th v-for="h in sec.table.headers" :key="h" class="px-4 py-2.5">{{ h }}</th>
                </tr>
              </thead>
              <tbody class="divide-y divide-[var(--hairline)]">
                <tr v-for="row in sec.table.rows" :key="row[0]">
                  <td class="whitespace-nowrap px-4 py-2.5 font-medium text-[var(--foreground)]">{{ row[0] }}</td>
                  <td class="px-4 py-2.5 font-mono-code text-xs text-[var(--muted-foreground)]">{{ row[1] }}</td>
                </tr>
              </tbody>
            </table>
          </div>

          <div v-if="sec.code" class="relative mt-4 overflow-hidden rounded-xl bg-[var(--code-bg)] p-4 text-[var(--code-fg)]">
            <button
              type="button"
              class="absolute top-3 right-3 inline-flex items-center gap-1 rounded-md border border-white/15 bg-white/10 px-2.5 py-1 text-xs text-white transition hover:bg-white/20"
              @click="copyCode(sec.code, idx)"
            >
              <Check v-if="copiedIdx === idx" class="h-3.5 w-3.5 text-emerald-400" />
              <Copy v-else class="h-3.5 w-3.5" />
              {{ copiedIdx === idx ? '已复制' : '复制' }}
            </button>
            <pre class="overflow-x-auto pr-16 font-mono-code text-xs leading-relaxed">{{ sec.code }}</pre>
          </div>
        </div>
      </article>
    </div>
  </div>
</template>
