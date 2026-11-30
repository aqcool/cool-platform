<template>
  <Dialog :open="showModal" @update:open="showModal = $event">
    <DialogContent class="sm:max-w-[500px]">
      <DialogHeader>
        <DialogTitle>{{ isBatchMode ? `批量移动 (${moveItems.length}项)` : '移动到' }}</DialogTitle>
      </DialogHeader>

      <div class="py-2">
        <div class="flex items-center gap-2 mb-4 text-sm text-muted-foreground">
          <Button variant="ghost" size="sm" @click="goToRoot">
            <Home class="w-4 h-4 mr-1" />
            根目录
          </Button>
          <template v-for="(item, index) in pathStack" :key="item.id">
            <span>/</span>
            <Button
              variant="ghost"
              size="sm"
              :class="index === pathStack.length - 1 ? 'text-foreground cursor-default' : ''"
              @click="goToPath(index)"
            >
              {{ item.name }}
            </Button>
          </template>
        </div>

        <div v-loading="loading" class="min-h-[200px] max-h-[300px] overflow-y-auto">
          <div
            v-if="currentPid !== 0 || pathStack.length > 0"
            class="flex items-center gap-3 px-3 py-2 rounded-lg cursor-pointer hover:bg-muted mb-1"
            @click="goUp"
          >
            <ArrowLeft class="w-5 h-5 text-muted-foreground" />
            <span class="text-muted-foreground">返回上级</span>
          </div>

          <div
            v-for="folder in folders"
            :key="folder.id"
            class="flex items-center gap-3 px-3 py-2 rounded-lg cursor-pointer hover:bg-primary/10 mb-1"
            :class="{
              'bg-primary/20 border border-primary/50': selectedId === folder.id,
              'opacity-50 cursor-not-allowed': folder.id === excludeId,
            }"
            @click="handleFolderClick(folder)"
            @dblclick="enterFolder(folder)"
          >
            <Folder class="w-5 h-5 text-yellow-500" />
            <span class="flex-1 truncate">{{ folder.name }}</span>
            <Check v-if="selectedId === folder.id" class="w-4 h-4 text-green-600" />
          </div>

          <div
            v-if="!loading && folders.length === 0"
            class="py-8 text-center text-muted-foreground"
          >
            <div class="flex flex-col items-center gap-2">
              <FolderOpen class="w-10 h-10 text-muted-foreground/50" />
              <p>当前目录为空</p>
            </div>
          </div>
        </div>

        <div v-if="isBatchMode" class="mb-3 text-sm text-muted-foreground">
          选中项: {{ moveItems.map(i => i.name).slice(0, 3).join('、') }}{{ moveItems.length > 3 ? ` 等${moveItems.length}项` : '' }}
        </div>
        <div class="mt-4 pt-3 border-t text-sm text-muted-foreground">
          <span v-if="selectedId === null">
            将移动到: <strong>{{ currentPid === 0 ? '根目录' : pathStack.at(-1)?.name }}</strong>
          </span>
          <span v-else>
            将移动到: <strong>{{ selectedName }}</strong>
          </span>
        </div>
      </div>

      <DialogFooter>
        <Button variant="outline" @click="closeModal">取消</Button>
        <Button :loading="submitting" @click="handleSubmit">确定</Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>

<script lang="ts" setup>
import { ref } from 'vue';
import { toast } from 'vue-sonner';
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogFooter,
} from '@/components/ui/dialog';
import { Button } from '@/components/ui/button';
import { listFiles, moveFile as moveFileApi, moveFolder, type File as StorageFile } from '@/api/storage';
import { Folder, ArrowLeft, Home, Check, FolderOpen } from 'lucide-vue-next';

const emit = defineEmits(['success']);

const showModal = ref(false);
const loading = ref(false);
const submitting = ref(false);

const moveItemId = ref<number>(0);
const moveItemName = ref('');
const moveItemType = ref<'file' | 'folder'>('file');
const excludeId = ref<number>(0);

const moveItems = ref<Array<{ id: number; name: string; type: 'file' | 'folder' }>>([]);
const isBatchMode = ref(false);

const currentPid = ref(0);
const pathStack = ref<{ id: number; name: string }[]>([]);
const folders = ref<any[]>([]);

const selectedId = ref<number | null>(null);
const selectedName = ref('');

async function loadFolders() {
  loading.value = true;
  try {
    const res = await listFiles({
      parent_id: currentPid.value || undefined,
      type: 'folder',
      page_size: 200,
    });
    folders.value = (res.items || []).filter(
      (item: StorageFile) => item.id !== excludeId.value
    );
  } catch (e) {
    console.error(e);
    toast.error('加载目录失败');
  } finally {
    loading.value = false;
  }
}

function open(item: { id: number; name: string; parent_id: number; type?: 'file' | 'folder' }) {
  moveItemId.value = item.id;
  moveItemName.value = item.name;
  moveItemType.value = item.type || 'file';
  excludeId.value = item.id;
  currentPid.value = item.parent_id || 0;
  pathStack.value = [];
  selectedId.value = null;
  selectedName.value = '';
  showModal.value = true;
  loadFolders();
}

function openBatch(items: Array<{ id: number; name: string; parent_id: number; type: 'file' | 'folder' }>, pid: number) {
  moveItems.value = items.map(item => ({ id: item.id, name: item.name, type: item.type }));
  isBatchMode.value = true;
  excludeId.value = 0;
  currentPid.value = pid || 0;
  pathStack.value = [];
  selectedId.value = null;
  selectedName.value = '';
  showModal.value = true;
  loadFolders();
}

function closeModal() {
  showModal.value = false;
  moveItems.value = [];
  isBatchMode.value = false;
}

function handleFolderClick(folder: any) {
  if (folder.id === excludeId.value) return;
  if (selectedId.value === folder.id) {
    selectedId.value = null;
    selectedName.value = '';
  } else {
    selectedId.value = folder.id;
    selectedName.value = folder.name;
  }
}

function enterFolder(folder: any) {
  if (folder.id === excludeId.value) return;
  pathStack.value.push({ id: folder.id, name: folder.name });
  currentPid.value = folder.id;
  selectedId.value = null;
  selectedName.value = '';
  loadFolders();
}

function goUp() {
  if (pathStack.value.length > 0) {
    pathStack.value.pop();
    currentPid.value = pathStack.value.at(-1)?.id ?? 0;
  } else {
    currentPid.value = 0;
  }
  selectedId.value = null;
  selectedName.value = '';
  loadFolders();
}

function goToRoot() {
  pathStack.value = [];
  currentPid.value = 0;
  selectedId.value = null;
  selectedName.value = '';
  loadFolders();
}

function goToPath(index: number) {
  pathStack.value = pathStack.value.slice(0, index + 1);
  currentPid.value = pathStack.value.at(-1)?.id ?? 0;
  selectedId.value = null;
  selectedName.value = '';
  loadFolders();
}

async function handleSubmit() {
  const targetPid = selectedId.value ?? currentPid.value;

  if (!isBatchMode.value && targetPid === moveItemId.value) {
    toast.warning('不能移动到自身');
    return;
  }

  submitting.value = true;
  try {
    if (isBatchMode.value) {
      const movePromises = moveItems.value.map(item => {
        if (item.type === 'folder') {
          return moveFolder(item.id, targetPid);
        }
        return moveFileApi(item.id, targetPid);
      });
      await Promise.all(movePromises);
      toast.success(`成功移动 ${moveItems.value.length} 项`);
    } else {
      if (moveItemType.value === 'folder') {
        await moveFolder(moveItemId.value, targetPid);
      } else {
        await moveFileApi(moveItemId.value, targetPid);
      }
      toast.success('移动成功');
    }
    closeModal();
    emit('success');
  } catch (e) {
    console.error(e);
    toast.error(isBatchMode.value ? '部分移动失败' : '移动失败');
  } finally {
    submitting.value = false;
  }
}

defineExpose({ open, openBatch });
</script>
