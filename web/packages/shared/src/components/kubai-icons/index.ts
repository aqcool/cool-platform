import { defineComponent, h, type Component } from 'vue';
import KubaiMenuIcon, { type KubaiIconSurface } from './KubaiMenuIcon.vue';
import type { KubaiLineVariant } from './line-renderer';
import type { KubaiMenuIconName } from './menu-icons.data';

export { KubaiMenuIcon };
export const KubaiIcon = KubaiMenuIcon;
export type { KubaiIconSurface, KubaiLineVariant, KubaiMenuIconName };
export type KubaiIconName = KubaiMenuIconName;

export interface KubaiMenuIconDefaults {
  size?: number | string;
  variant?: KubaiLineVariant;
  strokeWidth?: number | string;
  surface?: KubaiIconSurface;
  trigger?: 'parent' | 'hover' | 'none';
}

/** Creates a reusable menu icon component bound to a Kubai icon name and optional defaults. */
export function createKubaiMenuIcon(
  name: KubaiMenuIconName,
  defaults?: KubaiMenuIconDefaults
): Component {
  return defineComponent({
    name: `KubaiMenuIcon_${name}`,
    inheritAttrs: false,
    props: {
      size: { type: [Number, String], default: defaults?.size },
      variant: { type: String as () => KubaiLineVariant | undefined, default: defaults?.variant },
      active: { type: Boolean, default: false },
      strokeWidth: { type: [Number, String], default: defaults?.strokeWidth },
      surface: { type: String as () => KubaiIconSurface | undefined, default: defaults?.surface },
      trigger: {
        type: String as () => 'parent' | 'hover' | 'none' | undefined,
        default: defaults?.trigger,
      },
      title: { type: String, default: undefined },
    },
    setup(props, { attrs }) {
      return () =>
        h(KubaiMenuIcon, {
          ...attrs,
          name,
          size: props.size,
          variant: props.variant,
          active: props.active,
          strokeWidth: props.strokeWidth,
          surface: props.surface,
          trigger: props.trigger,
          title: props.title,
        });
    },
  });
}

export const createKubaiIcon = createKubaiMenuIcon;
