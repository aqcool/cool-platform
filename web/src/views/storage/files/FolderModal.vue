<template>
  <Dialog :open="showModal" @update:open="showModal = $event">
    <DialogContent class="sm:max-w-[500px]">
      <DialogHeader>
        <DialogTitle>{{ type === 'add' ? '新建文件夹' : '重命名' }}</DialogTitle>
      </DialogHeader>

      <div class="py-4">
        <Form @submit="handleSubmit">
          <FormField v-slot="{ componentField: _componentField }" name="name">
            <FormItem>
              <FormLabel>名称</FormLabel>
              <FormControl>
                <Input
                  v-model="formParams.name"
                  placeholder="请输入名称"
                  @keydown.enter.prevent="handleSubmit"
                />
              </FormControl>
              <FormMessage v-if="formErrors.name">{{ formErrors.name }}</FormMessage>
            </FormItem>
          </FormField>
        </Form>
      </div>

      <DialogFooter>
        <Button type="button" variant="outline" @click="closeModal">取消</Button>
        <Button type="button" :loading="loading" @click="handleSubmit">确定</Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>

<script lang="ts" setup>
import { ref, reactive } from 'vue';
import { toast } from 'vue-sonner';
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogFooter,
} from '@/components/ui/dialog';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import {
  Form,
  FormField,
  FormItem,
  FormLabel,
  FormControl,
  FormMessage,
} from '@/components/ui/form';
import { createFolder, updateFile } from '@/api/storage';

const emit = defineEmits(['reload']);

const showModal = ref(false);
const loading = ref(false);
const type = ref<'add' | 'edit'>('add');
const formErrors = reactive({ name: '' });

const formParams = reactive({
  id: 0,
  name: '',
  parent_id: 0,
});

function open(t: 'add' | 'edit' = 'add', data?: any) {
  type.value = t;
  showModal.value = true;
  formParams.id = data?.id || 0;
  formParams.name = data?.name || '';
  formParams.parent_id = data?.parent_id || 0;
  formErrors.name = '';
}

function closeModal() {
  showModal.value = false;
}

async function handleSubmit() {
  if (!formParams.name.trim()) {
    formErrors.name = '请输入名称';
    return;
  }
  formErrors.name = '';

  loading.value = true;

  try {
    if (type.value === 'add') {
      await createFolder({
        name: formParams.name,
        parent_id: formParams.parent_id,
      });
    } else {
      await updateFile({ id: formParams.id, name: formParams.name });
    }
    toast.success('操作成功');
    closeModal();
    emit('reload');
  } catch (e) {
    console.error(e);
    toast.error('操作失败');
  } finally {
    loading.value = false;
  }
}

defineExpose({ open });
</script>
