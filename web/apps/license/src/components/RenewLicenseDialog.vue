<script setup lang="ts">
import { ref, watch } from 'vue';
import { toast } from 'vue-sonner';
import { renewLicense, type License } from '@cool/api/license/v1';
import { Button } from '@cool/ui/components/ui/button';
import {
  Dialog,
  DialogContent,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@cool/ui/components/ui/dialog';
import { Input } from '@cool/ui/components/ui/input';
import { Label } from '@cool/ui/components/ui/label';

const props = defineProps<{
  open: boolean;
  license: License | null;
}>();

const emit = defineEmits<{
  'update:open': [value: boolean];
  renewed: [license: License];
}>();

const mode = ref<'extend' | 'perpetual'>('extend');
const extendDays = ref(365);
const submitting = ref(false);

watch(
  () => props.open,
  (val) => {
    if (val) {
      mode.value = 'extend';
      extendDays.value = 365;
    }
  },
);

async function handleSubmit() {
  if (!props.license) return;
  submitting.value = true;
  try {
    const updated = await renewLicense(props.license.id, {
      extend_days: mode.value === 'extend' ? Number(extendDays.value) || 365 : 0,
      perpetual: mode.value === 'perpetual',
    });
    toast.success('续期成功');
    emit('update:open', false);
    emit('renewed', updated);
  } catch (err: any) {
    toast.error(err?.message || '续期失败');
  } finally {
    submitting.value = false;
  }
}
</script>

<template>
  <Dialog :open="open" @update:open="emit('update:open', $event)">
    <DialogContent class="sm:max-w-md overflow-hidden">
      <DialogHeader class="min-w-0">
        <DialogTitle>续期</DialogTitle>
        <p v-if="license" class="truncate text-xs text-muted-foreground">
          {{ license.name || '未命名' }}
        </p>
      </DialogHeader>

      <form class="space-y-4 py-1" @submit.prevent="handleSubmit">
        <div class="flex gap-2">
          <Button
            type="button"
            size="sm"
            :variant="mode === 'extend' ? 'default' : 'outline'"
            @click="mode = 'extend'"
          >
            顺延天数
          </Button>
          <Button
            type="button"
            size="sm"
            :variant="mode === 'perpetual' ? 'default' : 'outline'"
            @click="mode = 'perpetual'"
          >
            永久有效
          </Button>
        </div>

        <div v-if="mode === 'extend'" class="space-y-1.5">
          <Label class="text-xs text-muted-foreground">顺延天数</Label>
          <Input v-model.number="extendDays" type="number" min="1" required />
        </div>

        <DialogFooter>
          <Button type="button" variant="outline" @click="emit('update:open', false)">取消</Button>
          <Button type="submit" :disabled="submitting">
            {{ submitting ? '提交中...' : '确定' }}
          </Button>
        </DialogFooter>
      </form>
    </DialogContent>
  </Dialog>
</template>
