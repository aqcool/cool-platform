<template>
  <div
    v-if="visible"
    ref="drawerRef"
    class="w-80 border border-gray-200 dark:border-gray-700 bg-white dark:bg-gray-800 flex flex-col transition-all duration-300 z-20 shadow-lg absolute right-4 top-4 bottom-6 rounded-2xl"
  >
    <div
      class="h-14 flex items-center justify-between px-4 border-b border-gray-100 dark:border-gray-700 bg-gray-50/50 dark:bg-gray-800/50 backdrop-blur-sm rounded-t-2xl"
    >
      <div class="font-medium text-gray-700 dark:text-gray-200 text-base">
        引用来源 ({{ list.length }})
      </div>
      <Button variant="ghost" size="icon" @click="emit('close')">
        <X />
      </Button>
    </div>

    <div class="flex-1 overflow-y-auto p-3 space-y-3">
      <t-popup
        v-for="item in list"
        :key="item.index"
        placement="left"
        :overlay-style="{ maxWidth: '400px', maxHeight: '300px' }"
        trigger="click"
        hide-empty-popup
      >
        <div
          class="group p-4 rounded-xl border border-gray-100 dark:border-gray-700 bg-white dark:bg-gray-800 hover:shadow-md hover:border-blue-200 dark:hover:border-blue-800 transition-all cursor-pointer relative overflow-hidden"
          @click="emit('open', item)"
        >
          <div
            class="absolute top-4 right-4 w-5 h-5 rounded-full bg-gray-100 dark:bg-gray-700 text-gray-400 dark:text-gray-500 text-[10px] flex items-center justify-center font-mono group-hover:bg-blue-50 group-hover:text-blue-500 transition-colors"
          >
            {{ item.index + 1 }}
          </div>

          <div class="flex flex-col gap-2 pr-6">
            <div
              v-if="item.siteName && item.siteName !== '未知来源'"
              class="flex items-center gap-1.5"
            >
              <div
                class="w-4 h-4 rounded flex items-center justify-center overflow-hidden flex-shrink-0"
                :class="
                  item.favicon && !item.isFileIcon
                    ? 'bg-white shadow-sm border border-gray-100 dark:border-gray-600'
                    : ''
                "
              >
                <img
                  v-if="resolveIcon(item).isFileIcon"
                  :src="resolveIcon(item).src"
                  class="w-4 h-4 object-contain"
                />
                <img
                  v-else-if="resolveIcon(item).src"
                  :src="resolveIcon(item).src"
                  class="w-3 h-3 object-contain"
                  @error="emit('favicon-error', item)"
                />
                <File size="12px" class="text-gray-400" />
              </div>
              <span class="text-xs text-gray-500 truncate max-w-[150px]">{{ item.siteName }}</span>
            </div>

            <h4
              class="text-sm font-bold text-gray-800 dark:text-gray-200 leading-snug truncate max-w-[220px] group-hover:text-blue-600 dark:group-hover:text-blue-400 transition-colors"
              :title="item.title"
            >
              {{ item.title }}
            </h4>

            <div class="text-xs text-gray-400 dark:text-gray-500 leading-relaxed line-clamp-3">
              <span v-if="item.displayDate" class="text-gray-500 dark:text-gray-400 mr-1">
                {{ item.displayDate }} -
              </span>
              <span>{{ item.snippet || '暂无内容预览' }}</span>
            </div>
          </div>
        </div>

        <template #content>
          <div class="p-4 max-w-[400px] max-h-[300px] overflow-y-auto">
            <!-- 顶部：标题和操作按钮 -->
            <div class="flex items-start justify-between gap-3 mb-3">
              <div class="flex items-start gap-3 flex-1 min-w-0">
                <div
                  class="w-8 h-8 rounded-lg flex items-center justify-center overflow-hidden flex-shrink-0 bg-white dark:bg-gray-700 shadow-sm border border-gray-100 dark:border-gray-600"
                >
                  <img
                    v-if="resolveIcon(item).isFileIcon"
                    :src="resolveIcon(item).src"
                    class="w-5 h-5 object-contain"
                  />
                  <img
                    v-else-if="resolveIcon(item).src"
                    :src="resolveIcon(item).src"
                    class="w-4 h-4 object-contain"
                    @error="emit('favicon-error', item)"
                  />
                  <File size="16px" class="text-gray-400" />
                </div>
                <div class="flex-1 min-w-0">
                  <h5
                    class="text-sm font-semibold text-gray-800 dark:text-gray-100 leading-tight break-words"
                  >
                    {{ item.title }}
                  </h5>
                  <div class="flex items-center gap-2 mt-1">
                    <span
                      v-if="item.siteName && item.siteName !== '未知来源'"
                      class="text-xs text-gray-500"
                    >
                      {{ item.siteName }}
                    </span>
                    <span v-if="item.displayDate" class="text-xs text-gray-400">
                      {{ item.displayDate }}
                    </span>
                  </div>
                </div>
              </div>
              <!-- 操作按钮 -->
              <div class="flex items-center gap-1 flex-shrink-0" @click.stop>
                <t-tooltip content="复制内容" placement="top">
                  <Button variant="ghost" size="icon" @click.stop="handleCopy(item)">
                    <Copy size="14px" />
                  </Button>
                </t-tooltip>
                <t-tooltip
                  v-if="item.url || item.knowledge_id || item.knowledgeId"
                  content="跳转原文"
                  placement="top"
                >
                  <Button variant="ghost" size="icon" @click.stop="handleOpenSource(item)">
                    <Link size="14px" />
                  </Button>
                </t-tooltip>
              </div>
            </div>

            <!-- 分块详情 -->
            <div class="border-t border-gray-200 dark:border-gray-600 pt-3">
              <div class="text-xs text-gray-500 dark:text-gray-400 mb-2 font-medium">分块详情</div>
              <div class="text-sm text-gray-700 dark:text-gray-300 leading-relaxed break-words">
                <MessageResponse :content="item.content || item.snippet || '暂无详细内容'" />
              </div>
            </div>
          </div>
        </template>
      </t-popup>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, watch, computed, onBeforeUnmount } from 'vue';
import { useRouter } from 'vue-router';
import { Link, Copy, File, X } from 'lucide-vue-next';
import { toast } from 'vue-sonner';
import { Button } from '@/components/ui/button';
import MessageResponse from '@/components/ai-elements/message/MessageResponse.vue';
import { GetKnowledgeDocument as GetKnowledge } from '@/api/mindcore/v1/knowledge';
import { fetchGroupConfig } from '@/composables/useCoreConfiguration';
import { CONFIG_GROUP_STORAGE } from '@/constants/configuration';
import iconPdf from '@/assets/svg/file/pdf.svg';
import iconWord from '@/assets/svg/file/microsoft-word.svg';
import iconExcel from '@/assets/svg/file/microsoft-excel.svg';
import iconPpt from '@/assets/svg/file/microsoft-powerpoint.svg';
import iconTxt from '@/assets/svg/file/txt.svg';
import iconZip from '@/assets/svg/file/zip.svg';
import iconRar from '@/assets/svg/file/rar.svg';
import iconImage from '@/assets/svg/file/jpeg.svg';
import iconPng from '@/assets/svg/file/png.svg';
import iconGif from '@/assets/svg/file/gif.svg';
import iconSvg from '@/assets/svg/file/svg.svg';
import iconCode from '@/assets/svg/file/code.svg';
import iconJson from '@/assets/svg/file/json.svg';
import iconMd from '@/assets/svg/file/md.svg';
import iconCss from '@/assets/svg/file/css.svg';
import iconJs from '@/assets/svg/file/js.svg';
import iconVideo from '@/assets/svg/file/video.svg';
import iconMp4 from '@/assets/svg/file/mp4.svg';
import iconMp3 from '@/assets/svg/file/mp3.svg';
import iconFile from '@/assets/svg/file/file.svg';

const props = defineProps<{
  visible: boolean;
  list: any[];
}>();

const emit = defineEmits<{
  (e: 'close'): void;
  (e: 'open', item: any): void;
  (e: 'favicon-error', item: any): void;
}>();

const drawerRef = ref<HTMLElement | null>(null);
const list = computed(() => props.list || []);
const fileIconMap: Record<string, string> = {
  pdf: iconPdf,
  doc: iconWord,
  docx: iconWord,
  xls: iconExcel,
  xlsx: iconExcel,
  ppt: iconPpt,
  pptx: iconPpt,
  txt: iconTxt,
  md: iconMd,
  json: iconJson,
  css: iconCss,
  js: iconJs,
  ts: iconCode,
  jsx: iconCode,
  tsx: iconCode,
  vue: iconCode,
  html: iconCode,
  zip: iconZip,
  rar: iconRar,
  '7z': iconZip,
  tar: iconZip,
  gz: iconZip,
  jpg: iconImage,
  jpeg: iconImage,
  png: iconPng,
  gif: iconGif,
  svg: iconSvg,
  mp3: iconMp3,
  mp4: iconMp4,
  mov: iconVideo,
  avi: iconVideo,
  mkv: iconVideo,
};

const getFileExt = (value?: string) => {
  if (!value) return '';
  const normalized = String(value).split('?')[0].split('#')[0];
  const parts = normalized.split('.');
  if (parts.length < 2) return '';
  return parts.pop()?.toLowerCase() || '';
};

const resolveIcon = (item: any) => {
  const url = item?.url || '';
  const title = item?.title || '';
  const ext = getFileExt(url) || getFileExt(title);
  if (ext && fileIconMap[ext]) {
    return { src: fileIconMap[ext], isFileIcon: true };
  }
  if (item?.favicon) {
    return { src: item.favicon, isFileIcon: false };
  }
  return { src: iconFile, isFileIcon: true };
};

const handleClickOutside = (event: MouseEvent) => {
  if (!props.visible) return;
  const target = event.target as Node | null;
  if (!target) return;

  // 检查点击目标是否在 drawer 内部
  const drawerEl = drawerRef.value;
  if (drawerEl && drawerEl.contains(target)) return;

  // 检查点击目标是否在 TDesign popup 或 tooltip 内部（它们 portal 到 body 上）
  const tPopup = (target as HTMLElement).closest('[class*="t-popup"]');
  const tTooltip = (target as HTMLElement).closest('[class*="t-tooltip"]');
  if (tPopup || tTooltip) return;

  emit('close');
};

const router = useRouter();

// URL 转换工具函数（参考知识详情页）
const normalizeUrl = (value: string) => value.replace(/([^:]\/)\/+/g, '$1');

const getStorageBaseUrl = (config: any) => {
  const domain = String(config.domain || '').trim();
  if (domain) return domain;
  const endpoint = String(config.endpoint || '').trim();
  if (!endpoint) return '';
  const hasScheme = /^https?:\/\//i.test(endpoint);
  const scheme = config.use_ssl === 1 ? 'https://' : 'http://';
  return hasScheme ? endpoint : `${scheme}${endpoint}`;
};

const buildAccessUrl = (value: string, storageConfig?: any) => {
  if (!value) return '';
  if (/^https?:\/\//i.test(value)) return normalizeUrl(value);
  if (value.startsWith('s3://')) {
    const baseUrl = getStorageBaseUrl(storageConfig);
    if (!baseUrl) return value;
    const rawPath = value.slice(5);
    const left = baseUrl.replace(/\/+$/, '');
    const right = rawPath.replace(/^\/+/, '');
    return normalizeUrl(`${left}/${right}`);
  }
  return normalizeUrl(value);
};

const handleCopy = async (item: any) => {
  const text = item.content || item.snippet || '';
  if (!text) {
    toast('暂无内容可复制');
    return;
  }
  try {
    // 移除 markdown 标记，只保留纯文本
    const plainText = text
      .replace(/[*_[\]()]/g, '')
      .replace(/#{1,6}\s+/g, '')
      .replace(/```/g, '')
      .trim();
    await navigator.clipboard.writeText(plainText);
    toast.success('内容已复制到剪贴板');
  } catch {
    toast.error('复制失败，请手动复制');
  }
};

const handleOpenSource = async (item: any) => {
  let fileUrl = item.url || '';
  let fileName = item.title || '';

  // 如果没有直接的 url，但有 knowledge_id，获取知识详情
  if (!fileUrl && (item.knowledge_id || item.knowledgeId)) {
    const knowledgeId = item.knowledge_id || item.knowledgeId;
    const documentId = item.document_id || item.documentId;
    if (documentId) {
      try {
        const res: any = await GetKnowledge(knowledgeId, documentId);
        fileUrl = res?.source_uri || res?.sourceUri || '';
        fileName = res?.name || item.title || '';
      } catch {
        toast.error('获取文件信息失败');
        return;
      }
    }
  }

  if (!fileUrl) {
    toast('未找到文件路径');
    return;
  }

  // 获取存储配置并转换 URL
  try {
    const storageConfig = await fetchGroupConfig(CONFIG_GROUP_STORAGE);
    fileUrl = buildAccessUrl(fileUrl, { storageConfig });
  } catch {
    // 如果获取配置失败，仍使用原始 URL 尝试
  }

  // 在新标签页打开预览页面 - 使用编码后的 URL
  const encodedUrl = btoa(encodeURIComponent(fileUrl));
  const routeUrl = router.resolve({
    path: '/preview',
    query: {
      url: encodedUrl,
      name: fileName,
    },
  });
  window.open(routeUrl.href, '_blank');
};

watch(
  () => props.visible,
  (visible) => {
    if (visible) {
      document.addEventListener('mousedown', handleClickOutside);
    } else {
      document.removeEventListener('mousedown', handleClickOutside);
    }
  },
  { immediate: true }
);

onBeforeUnmount(() => {
  document.removeEventListener('mousedown', handleClickOutside);
});
</script>
