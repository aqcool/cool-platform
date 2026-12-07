<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue';
import { KUBAI_MENU_ICONS, type KubaiLineIconDef, type KubaiMenuIconName } from './menu-icons.data';
import { attach, bindParentTrigger, type KubaiLineController } from './line-motion';
import { LINE_VIEWBOX, lineMarkup, nextIconUid, type KubaiLineVariant } from './line-renderer';

export type KubaiIconSurface = 'canvas' | 'pill' | 'surface';

const props = withDefaults(
  defineProps<{
    name: KubaiMenuIconName;
    size?: number | string;
    variant?: KubaiLineVariant;
    active?: boolean;
    strokeWidth?: number | string;
    surface?: KubaiIconSurface;
    trigger?: 'parent' | 'hover' | 'none';
    title?: string;
  }>(),
  {
    size: 18,
    active: false,
    trigger: 'parent',
  }
);

const uid = nextIconUid();
const svgRef = ref<SVGSVGElement | null>(null);
let controller: KubaiLineController | null = null;
let unbindTrigger: (() => void) | null = null;

const iconDef = computed<KubaiLineIconDef>(() => KUBAI_MENU_ICONS[props.name]);
const resolvedVariant = computed<KubaiLineVariant>(
  () => props.variant ?? (props.active ? 'solid-tint' : 'outline')
);
const resolvedStroke = computed<number>(() => {
  if (props.strokeWidth != null) {
    const num = Number(props.strokeWidth);
    if (Number.isFinite(num) && num > 0) return num;
  }
  return props.active ? 2 : 1.85;
});
const resolvedSurface = computed<KubaiIconSurface>(
  () => props.surface ?? (props.active ? 'pill' : 'canvas')
);
const bgVar = computed<string>(() => {
  if (resolvedSurface.value === 'pill') return 'var(--kl-active-bg)';
  if (resolvedSurface.value === 'surface') return 'var(--kl-surface-bg)';
  return 'var(--canvas)';
});
const toCssSize = (v: number | string) =>
  typeof v === 'number' || /^\d+(\.\d+)?$/.test(v) ? `${v}px` : v;

const svgStyle = computed(() => ({
  '--kl-bg': bgVar.value,
  width: toCssSize(props.size),
  height: toCssSize(props.size),
}));

const esc = (s: string) =>
  s.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;');

const innerHtml = computed(() => {
  const titleMarkup = props.title ? `<title>${esc(props.title)}</title>` : '';
  const markup = lineMarkup(iconDef.value, {
    s: resolvedStroke.value,
    variant: resolvedVariant.value,
  }).replace(/__K__/g, uid);
  return `${titleMarkup}${markup}`;
});

function cleanupMotion() {
  unbindTrigger?.();
  unbindTrigger = null;
  controller?.destroy();
  controller = null;
}

function attachMotion() {
  cleanupMotion();
  const svg = svgRef.value;
  if (!svg) return;
  svg.setAttribute('data-variant', resolvedVariant.value);
  controller = attach(svg, iconDef.value.fx);
  if (props.trigger === 'none') return;
  const host =
    props.trigger === 'parent'
      ? svg.closest('[data-kubai-trigger]') || svg.closest('a, button') || svg.parentElement || svg
      : svg;
  unbindTrigger = bindParentTrigger(host, controller);
}

onMounted(attachMotion);
onBeforeUnmount(cleanupMotion);
watch([() => props.trigger, innerHtml], attachMotion, { flush: 'post' });
</script>

<template>
  <svg
    ref="svgRef"
    xmlns="http://www.w3.org/2000/svg"
    :viewBox="LINE_VIEWBOX"
    :width="size"
    :height="size"
    fill="none"
    overflow="visible"
    :role="title ? 'img' : undefined"
    :aria-hidden="title ? undefined : 'true'"
    :style="svgStyle"
    :class="['kubai-menu-icon shrink-0', `kubai-menu-icon-${name}`]"
    v-html="innerHtml"
  />
</template>
