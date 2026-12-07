<script setup lang="ts">
import { ref, watch } from 'vue';
import { Bookmark, BookmarkCheck, RefreshCw } from 'lucide-vue-next';
import { toast } from 'vue-sonner';
import { Button } from '@cool/ui/components/ui/button';
import { Spinner } from '@cool/ui/components/ui/spinner';
import { GetFavorite, SetFavorite, type FavoriteResourceType } from '@cool/api/mindcore/v1/favorite';
const props = withDefaults(
  defineProps<{
    resourceType: FavoriteResourceType;
    resourceId: string;
    initialFavorited?: boolean;
  }>(),
  { initialFavorited: undefined }
);
const emit = defineEmits<{ changed: [favorited: boolean] }>();
const favorited = ref(false);
const busy = ref(false);
const failed = ref(false);
let generation = 0;
async function load() {
  const current = ++generation;
  failed.value = false;
  busy.value = true;
  try {
    if (props.initialFavorited !== undefined) favorited.value = props.initialFavorited;
    else {
      const result = await GetFavorite(props.resourceType, props.resourceId);
      if (generation === current) favorited.value = result.favorited === true;
    }
  } catch {
    if (generation === current) failed.value = true;
  } finally {
    if (generation === current) busy.value = false;
  }
}
async function toggle() {
  if (failed.value) return load();
  const current = generation;
  busy.value = true;
  try {
    const result = await SetFavorite(props.resourceType, props.resourceId, !favorited.value);
    if (generation !== current) return;
    favorited.value = result.favorited === true;
    emit('changed', result.favorited === true);
    toast.success(result.favorited ? '已收藏' : '已取消收藏');
  } catch (error) {
    toast.error(error instanceof Error ? error.message : '收藏操作失败');
  } finally {
    if (generation === current) busy.value = false;
  }
}
watch(() => [props.resourceType, props.resourceId, props.initialFavorited], load, {
  immediate: true,
});
</script>
<template>
  <Button
    variant="outline"
    size="sm"
    :disabled="busy"
    :aria-pressed="favorited"
    @click.stop="toggle"
  >
    <Spinner v-if="busy" data-icon="inline-start" />
    <RefreshCw v-else-if="failed" data-icon="inline-start" />
    <BookmarkCheck v-else-if="favorited" data-icon="inline-start" />
    <Bookmark v-else data-icon="inline-start" />
    {{ failed ? '重试收藏状态' : favorited ? '取消收藏' : '收藏' }}
  </Button>
</template>
