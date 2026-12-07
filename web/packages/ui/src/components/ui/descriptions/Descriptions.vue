<template>
  <div :class="['w-full', size === 'small' ? 'text-sm' : 'text-base']">
    <table class="w-full border-collapse">
      <tbody>
        <tr
          v-for="(item, index) in items"
          :key="index"
          class="border-b border-gray-100 last:border-0"
        >
          <td
            class="py-2 pr-4 font-medium text-gray-500 align-top"
            :class="labelPlacement === 'top' ? 'block pb-1' : 'w-24'"
          >
            {{ item.label }}
          </td>
          <td class="py-2 text-gray-900 align-top">
            <slot :name="`label:${item.label}`" :value="item.value">
              {{ item.value }}
            </slot>
          </td>
        </tr>
      </tbody>
    </table>
  </div>
</template>

<script lang="ts" setup>
import { computed, useSlots } from 'vue';

interface DescriptionsProps {
  labelPlacement?: 'left' | 'top';
  column?: number;
  size?: 'small' | 'medium' | 'large';
  bordered?: boolean;
}

withDefaults(defineProps<DescriptionsProps>(), {
  labelPlacement: 'left',
  column: 1,
  size: 'medium',
  bordered: true,
});

const slots = useSlots();

const items = computed(() => {
  const defaultSlot = slots.default?.();
  if (!defaultSlot) return [];

  return defaultSlot
    .filter((vnode) => vnode.type && (vnode.type as any).name === 'DescriptionsItem')
    .map((vnode) => ({
      label: vnode.props?.label,
      value:
        typeof vnode.children === 'object' && !Array.isArray(vnode.children)
          ? typeof vnode.children?.default === 'function'
            ? vnode.children.default()
            : vnode.props?.value
          : vnode.children,
    }));
});
</script>
