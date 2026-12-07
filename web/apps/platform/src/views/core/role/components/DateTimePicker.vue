<script setup lang="ts">
import { computed, ref } from 'vue';
import type { DateValue } from 'reka-ui';
import { parseDate } from '@internationalized/date';
import { CalendarIcon, X } from 'lucide-vue-next';
import { Button } from '@cool/ui/components/ui/button';
import { Calendar } from '@cool/ui/components/ui/calendar';
import { Input } from '@cool/ui/components/ui/input';
import { Popover, PopoverContent, PopoverTrigger } from '@cool/ui/components/ui/popover';
import { cn } from '@cool/ui/lib/utils';

const props = withDefaults(
  defineProps<{
    modelValue?: string;
    placeholder?: string;
    disabled?: boolean;
    defaultTime?: string;
    id?: string;
  }>(),
  {
    modelValue: '',
    placeholder: '选择日期时间',
    disabled: false,
    defaultTime: '00:00',
    id: undefined,
  }
);

const emit = defineEmits<{
  'update:modelValue': [value: string];
  change: [value: string];
}>();

const open = ref(false);

const datePart = computed(() => {
  const raw = props.modelValue?.trim() || '';
  const match = /^(\d{4}-\d{2}-\d{2})(?:T(\d{2}:\d{2}))?/.exec(raw);
  return match?.[1] || '';
});

const timePart = computed(() => {
  const raw = props.modelValue?.trim() || '';
  const match = /^(\d{4}-\d{2}-\d{2})(?:T(\d{2}:\d{2}))?/.exec(raw);
  return match?.[2] || (datePart.value ? props.defaultTime : '');
});

const calendarDate = computed<DateValue | undefined>(() => {
  if (!datePart.value) return undefined;
  try {
    return parseDate(datePart.value) as DateValue;
  } catch {
    return undefined;
  }
});

const displayText = computed(() => {
  if (!datePart.value) return props.placeholder;
  return `${datePart.value} ${timePart.value || props.defaultTime}`;
});

function emitValue(nextValue: string) {
  emit('update:modelValue', nextValue);
  emit('change', nextValue);
}

function handleDateSelect(value: DateValue | undefined) {
  if (!value) return;
  const nextDate = value.toString();
  const nextTime = timePart.value || props.defaultTime;
  emitValue(`${nextDate}T${nextTime}`);
}

function handleTimeChange(value: string | number) {
  const nextTime = String(value).trim();
  if (!datePart.value || !/^\d{2}:\d{2}$/.test(nextTime)) return;
  emitValue(`${datePart.value}T${nextTime}`);
}

function handleClear() {
  open.value = false;
  emitValue('');
}
</script>

<template>
  <div class="flex items-center gap-1.5">
    <Popover v-model:open="open">
      <PopoverTrigger as-child>
        <Button
          :id="id"
          type="button"
          variant="outline"
          :disabled="disabled"
          :class="
            cn(
              'h-9 min-w-0 flex-1 justify-start bg-surface text-left font-normal',
              !datePart && 'text-muted-foreground'
            )
          "
        >
          <CalendarIcon class="mr-2 size-4 shrink-0 text-muted-foreground" />
          <span class="truncate">{{ displayText }}</span>
        </Button>
      </PopoverTrigger>
      <PopoverContent class="w-auto p-0" align="start">
        <Calendar
          :model-value="calendarDate"
          locale="zh-CN"
          layout="month-and-year"
          initial-focus
          @update:model-value="handleDateSelect"
        />
        <div
          class="flex items-center justify-between gap-2 border-t border-[var(--hairline)] px-3 py-2.5"
        >
          <span class="text-xs text-muted-foreground">时间</span>
          <Input
            type="time"
            :model-value="timePart"
            :disabled="!datePart"
            aria-label="选择时间"
            class="h-8 w-28 font-mono text-xs"
            @update:model-value="handleTimeChange"
          />
        </div>
      </PopoverContent>
    </Popover>

    <Button
      v-if="datePart && !disabled"
      type="button"
      variant="ghost"
      size="icon"
      class="size-9 shrink-0 text-muted-foreground hover:text-foreground"
      aria-label="清除时间"
      @click="handleClear"
    >
      <X class="size-4" />
    </Button>
  </div>
</template>
