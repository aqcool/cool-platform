import { ref, computed, nextTick } from 'vue';
import { toast } from 'vue-sonner';
import { useConfirm } from '@/composables/useConfirm';
// 已移除旧API导入: MindCore后端无标签能力
// import {
//   ListKnowledgeTags,
//   CreateKnowledgeTag,
//   DeleteKnowledgeTag,
// } from '@/api/mindcore/v1/knowledgebase';
import { UpdateKnowledge } from '@/api/mindcore/v1/knowledge';
import type { KnowledgeItem } from '../../model';

export interface KnowledgeTag {
  id: string;
  knowledgeBaseId: string;
  name: string;
  color: string;
  sortOrder: number;
  createdAt?: string;
  updatedAt?: string;
}

export function useKnowledgeTags(knowledgeBaseId: () => string) {
  const confirm = useConfirm();

  const tagList = ref<KnowledgeTag[]>([]);
  const tagFormLoading = ref(false);
  const showTagColorPicker = ref(false);
  const showAddTagInput = ref(false);
  const newTagName = ref('');
  const addTagInputRef = ref<HTMLInputElement | null>(null);

  const tagColorOptions = [
    '#1677ff',
    '#52c41a',
    '#faad14',
    '#f5222d',
    '#13c2c2',
    '#722ed1',
    '#fa541c',
    '#2f54eb',
  ];

  const tagOptions = computed(() =>
    tagList.value.map((tag) => ({
      label: tag.name,
      value: tag.id,
    }))
  );

  const tagMap = computed<Record<string, KnowledgeTag>>(() => {
    const result: Record<string, KnowledgeTag> = {};
    tagList.value.forEach((tag) => {
      result[tag.id] = tag;
    });
    return result;
  });

  async function loadTagList() {
    // MindCore后端无标签API,返回空数组
    tagList.value = [];
    return;
    
    // const kbId = knowledgeBaseId();
    // if (!kbId) {
    //   tagList.value = [];
    //   return;
    // }
    // const res = await ListKnowledgeTags(kbId);
    // tagList.value = Array.isArray(res) ? res : (res as any)?.list || [];
  }

  function getKnowledgeTag(item: KnowledgeItem) {
    const tagID = item.tagId || item.tagIds?.[0] || '';
    if (!tagID) return null;
    return tagMap.value[tagID] || null;
  }

  function getKnowledgeTagStyle(item: KnowledgeItem) {
    const tag = getKnowledgeTag(item);
    if (!tag || !tag.color) return {};
    return {
      backgroundColor: tag.color,
      color: '#fff',
      borderColor: tag.color,
    };
  }

  function getTagPillStyle(tag: KnowledgeTag, active: boolean) {
    if (!tag.color) {
      return active ? { borderColor: '#1677ff', color: '#1677ff' } : {};
    }
    return active
      ? { backgroundColor: tag.color, color: '#fff', borderColor: tag.color }
      : {
          color: tag.color,
          borderColor: tag.color,
          backgroundColor: 'transparent',
        };
  }

  function handleNewTagInput(value: string) {
    newTagName.value = value;
    showTagColorPicker.value = value.trim().length > 0;
  }

  function startAddTag() {
    showAddTagInput.value = true;
    nextTick(() => {
      const input = addTagInputRef.value;
      if (input) {
        input.focus();
      } else {
        setTimeout(() => {
          addTagInputRef.value?.focus();
        }, 50);
      }
    });
  }

  function handleInputBlur() {
    setTimeout(() => {
      if (!newTagName.value.trim() && !showTagColorPicker.value) {
        showAddTagInput.value = false;
      }
    }, 200);
  }

  async function handleCreateTag(color: string, onSuccess?: () => void) {
    // MindCore后端无标签API
    toast.error('标签功能暂未迁移');
    return;
    
    // const name = newTagName.value.trim();
    // if (!name) {
    //   toast.error('请输入标签名称');
    //   return;
    // }
    // const kbId = knowledgeBaseId();
    // if (!kbId) {
    //   toast.error('缺少知识库ID');
    //   return;
    // }
    //
    // tagFormLoading.value = true;
    // try {
    //   await CreateKnowledgeTag(kbId, {
    //     name,
    //     color,
    //     sortOrder: 0,
    //   });
    //   toast.success('创建成功');
    //   newTagName.value = '';
    //   showTagColorPicker.value = false;
    //   showAddTagInput.value = false;
    //   await loadTagList();
    //   onSuccess?.();
    // } finally {
    //   tagFormLoading.value = false;
    // }
  }

  async function handleDeleteTag(row: KnowledgeTag, onSuccess?: () => void) {
    // MindCore后端无标签API
    toast.error('标签功能暂未迁移');
    return;
    
    // const result = await confirm.show({
    //   title: '提示',
    //   content: `确认删除标签「${row.name}」吗？`,
    //   confirmText: '确定',
    //   cancelText: '取消',
    // });
    // if (result) {
    //   const kbId = knowledgeBaseId();
    //   if (!kbId) return;
    //   DeleteKnowledgeTag(kbId, row.id).then(() => {
    //     toast.success('删除成功');
    //     loadTagList();
    //     onSuccess?.();
    //   });
    // }
  }

  async function handleTagChange(val: string, item: KnowledgeItem, onSuccess?: () => void) {
    if (!val) return;
    if (tagMap.value[val]) {
      try {
        await UpdateKnowledge(item.id, {
          description: item.description,
        });
        toast.success('标签更新成功');
        item.tagId = val;
        item.tagIds = [val];
        onSuccess?.();
      } catch {
        toast.error('标签更新失败');
      }
    }
  }

  async function handleClearItemTag(item: KnowledgeItem, onSuccess?: () => void) {
    try {
      await UpdateKnowledge(item.id, {
        description: item.description,
      });
      item.tagId = '';
      item.tagIds = [];
      toast.success('标签已移除');
      onSuccess?.();
    } catch {
      toast.error('标签移除失败');
    }
  }

  async function handleTagCreate(
    val: string | number | boolean,
    item: KnowledgeItem,
    onSuccess?: () => void
  ) {
    const nameVal = String(val || '').trim();
    if (!nameVal) return;

    const existingTag = tagList.value.find((t) => t.name === nameVal);
    if (existingTag) {
      await handleTagChange(existingTag.id, item, onSuccess);
      return;
    }

    try {
      const color = tagColorOptions[Math.floor(Math.random() * tagColorOptions.length)];
      const kbId = knowledgeBaseId();
      if (!kbId) return;

      await CreateKnowledgeTag(kbId, {
        name: nameVal,
        color,
        sortOrder: 0,
      });

      await loadTagList();

      const newTag = tagList.value.find((t) => t.name === nameVal);
      if (newTag) {
        await handleTagChange(newTag.id, item, onSuccess);
      }
    } catch {
      toast.error('标签创建失败');
    }
  }

  return {
    tagList,
    tagOptions,
    tagMap,
    tagColorOptions,
    tagFormLoading,
    showTagColorPicker,
    showAddTagInput,
    newTagName,
    addTagInputRef,
    loadTagList,
    getKnowledgeTag,
    getKnowledgeTagStyle,
    getTagPillStyle,
    handleNewTagInput,
    startAddTag,
    handleInputBlur,
    handleCreateTag,
    handleDeleteTag,
    handleTagChange,
    handleClearItemTag,
    handleTagCreate,
  };
}
