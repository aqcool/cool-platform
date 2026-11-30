import type { VariantProps } from 'class-variance-authority';
import { cva } from 'class-variance-authority';

export { default as Tag } from './Tag.vue';

export const tagVariants = cva(
  'inline-flex items-center gap-1.5 rounded-md border px-2.5 py-0.5 text-xs font-medium transition-colors',
  {
    variants: {
      variant: {
        default: 'border-gray-200 bg-gray-50 text-gray-700 hover:bg-gray-100',
        primary: 'border-blue-200 bg-blue-50 text-blue-700 hover:bg-blue-100',
        success: 'border-green-200 bg-green-50 text-green-700 hover:bg-green-100',
        warning: 'border-orange-200 bg-orange-50 text-orange-700 hover:bg-orange-100',
        danger: 'border-red-200 bg-red-50 text-red-700 hover:bg-red-100',
      },
    },
    defaultVariants: {
      variant: 'default',
    },
  }
);

export type TagVariants = VariantProps<typeof tagVariants>;
