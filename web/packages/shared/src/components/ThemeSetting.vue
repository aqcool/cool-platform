<template>
  <Popover v-model:open="open">
    <PopoverTrigger as-child>
      <button
        type="button"
        data-kubai-trigger
        class="flex h-8 w-8 items-center justify-center rounded-lg text-muted-foreground transition-colors hover:bg-surface-hover hover:text-foreground"
        title="主题与布局"
        aria-label="主题与布局设置"
      >
        <KubaiIcon name="palette" :size="18" surface="canvas" />
      </button>
    </PopoverTrigger>

    <PopoverContent
      align="end"
      :side-offset="8"
      class="w-60 rounded-2xl border border-[var(--hairline)] bg-surface p-3 shadow-[var(--popover-shadow)]"
    >
      <div class="space-y-3">
        <div>
          <div class="mb-1.5 px-1.5 text-[11px] font-medium text-eyebrow">配色方案</div>
          <div class="space-y-0.5">
            <button
              v-for="palette in THEME_PALETTES"
              :key="palette.theme"
              type="button"
              class="flex w-full items-center justify-between rounded-xl px-2.5 py-2 text-left text-xs transition-colors"
              :class="
                activeTheme === palette.theme
                  ? 'bg-accent-soft font-semibold text-pill-active-icon'
                  : 'text-foreground hover:bg-surface-hover'
              "
              @click="selectPalette(palette.theme)"
            >
              <div class="flex items-center gap-2.5">
                <span
                  class="h-3.5 w-3.5 shrink-0 rounded-full ring-1 ring-black/10 dark:ring-white/15"
                  :style="{ backgroundColor: palette.dot }"
                />
                <span>{{ palette.name }}</span>
              </div>
              <Check v-if="activeTheme === palette.theme" class="h-3.5 w-3.5 shrink-0" />
            </button>
          </div>
        </div>

        <div class="border-t border-[var(--hairline)] pt-2.5">
          <div class="mb-1.5 px-1.5 text-[11px] font-medium text-eyebrow">外观模式</div>
          <div class="grid grid-cols-3 gap-1 rounded-xl bg-canvas p-1">
            <button
              v-for="mode in appearanceModes"
              :key="mode.label"
              type="button"
              data-kubai-trigger
              class="flex items-center justify-center gap-1 rounded-lg py-1.5 text-xs transition-all"
              :class="
                currentMode === mode.value
                  ? 'bg-surface font-medium text-foreground shadow-xs'
                  : 'text-muted-foreground hover:text-foreground'
              "
              @click="selectAppearance(mode.value)"
            >
              <KubaiIcon
                :name="mode.icon"
                :size="15"
                :active="currentMode === mode.value"
                :surface="currentMode === mode.value ? 'surface' : 'canvas'"
              />
              <span>{{ mode.label }}</span>
            </button>
          </div>
        </div>

        <div class="border-t border-[var(--hairline)] pt-2.5">
          <div class="mb-1.5 flex items-center justify-between px-1.5">
            <span class="text-[11px] font-medium text-eyebrow">内容宽度</span>
            <span class="text-[10px] tabular-nums text-muted-foreground">
              {{ activeContentWidth === 'fixed' ? '1200px' : '自适应' }}
            </span>
          </div>
          <div class="grid grid-cols-2 gap-1 rounded-xl bg-canvas p-1">
            <button
              v-for="mode in contentWidthModes"
              :key="mode.value"
              type="button"
              :title="mode.hint"
              class="flex items-center justify-center gap-1.5 rounded-lg py-1.5 text-xs transition-all"
              :class="
                activeContentWidth === mode.value
                  ? 'bg-surface font-medium text-foreground shadow-xs'
                  : 'text-muted-foreground hover:text-foreground'
              "
              @click="selectContentWidth(mode.value)"
            >
              <svg
                class="h-[15px] w-[15px] shrink-0"
                viewBox="0 0 20 20"
                fill="none"
                aria-hidden="true"
              >
                <rect
                  x="2"
                  y="3.5"
                  width="16"
                  height="13"
                  rx="2.5"
                  stroke="currentColor"
                  stroke-width="1.5"
                  opacity="0.45"
                />
                <rect
                  v-if="mode.value === 'fluid'"
                  x="4.5"
                  y="6"
                  width="11"
                  height="8"
                  rx="1.25"
                  fill="currentColor"
                />
                <rect
                  v-else
                  x="6.5"
                  y="6"
                  width="7"
                  height="8"
                  rx="1.25"
                  fill="currentColor"
                />
              </svg>
              <span>{{ mode.label }}</span>
            </button>
          </div>
        </div>
      </div>
    </PopoverContent>
  </Popover>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue';
import { Check } from 'lucide-vue-next';
import { Popover, PopoverContent, PopoverTrigger } from '@cool/ui/components/ui/popover';
import { KubaiIcon, type KubaiIconName } from './kubai-icons';
import {
  THEME_PALETTES,
  normalizeContentWidth,
  normalizeTheme,
  type ContentWidthMode,
  type Theme,
} from '../settings/projectSetting';
import { useProjectSettingStore } from '../store/modules/projectSetting';

const open = ref(false);
const settingStore = useProjectSettingStore();

const activeTheme = computed(() => normalizeTheme(settingStore.appTheme));
const currentMode = computed(() =>
  settingStore.darkTheme === undefined ? null : settingStore.darkTheme
);
const activeContentWidth = computed(() => normalizeContentWidth(settingStore.contentWidth));

const appearanceModes: Array<{ label: string; value: boolean | null; icon: KubaiIconName }> = [
  { label: '浅色', value: false, icon: 'sun' },
  { label: '深色', value: true, icon: 'moon' },
  { label: '系统', value: null, icon: 'monitor' },
];

const contentWidthModes: Array<{
  label: string;
  value: ContentWidthMode;
  hint: string;
}> = [
  { label: '流式', value: 'fluid', hint: '主体内容铺满可用宽度' },
  { label: '定宽', value: 'fixed', hint: '主体内容居中定宽（最大 1200px）' },
];

function selectPalette(theme: Theme) {
  settingStore.setAppTheme(theme);
}

function selectAppearance(value: boolean | null) {
  settingStore.setDarkTheme(value);
}

function selectContentWidth(value: ContentWidthMode) {
  settingStore.setContentWidth(value);
}
</script>
