<template>
  <div class="relative w-full h-full">
    <DocumentEditor
      v-if="config"
      :id="editorId"
      :document-server-url="props.documentServerUrl"
      :config="config"
      :on-load-component-error="onLoadComponentError"
      class="w-full h-full"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue';
import { DocumentEditor } from '@onlyoffice/document-editor-vue';
import { useUserStore } from '@/store/modules/user';
import { useAccessUrl, usePreviewPrefix } from '@/composables/useAccessUrl';

const emit = defineEmits<{
  (e: 'toggleFullscreen'): void;
}>();

const props = defineProps<{
  url: string;
  fileType: string;
  title: string;
  documentServerUrl: string;
  fullscreen?: boolean;
  userId?: string;
  userName?: string;
  callbackUrl?: string;
  filePath?: string;
  token?: string;
}>();

const editorId = `onlyoffice-editor-${Math.random().toString(36).substring(2, 9)}`;
const config = ref<any | null>(null);
const userStore = useUserStore();
const { previewPrefix } = usePreviewPrefix();
const { buildAccessUrl } = useAccessUrl();

const getDocumentType = (ext: string) => {
  const format = ext.toLowerCase().replace('.', '');
  if (['doc', 'docx', 'txt', 'odt', 'rtf', 'pdf'].includes(format)) return 'word';
  if (['xls', 'xlsx', 'ods', 'csv'].includes(format)) return 'cell';
  if (['ppt', 'pptx', 'odp'].includes(format)) return 'slide';
  return 'word';
};

const onAppError = (event: any) => {
  console.error('OnlyOffice Error:', event);
};

const onLoadComponentError = (errorCode: number, errorDescription: string) => {
  console.error('OnlyOffice Load Error:', errorCode, errorDescription);
};

/**
 * 构建 OnlyOffice 文档访问地址（复用通用 hooks）
 */
const buildOnlyOfficeUrl = (url: string) => {
  return buildAccessUrl(url, { previewPrefix: previewPrefix.value });
};

const buildConfig = async () => {
  if (!props.url || !props.documentServerUrl) {
    config.value = null;
    return;
  }

  try {
    const fileType = props.fileType.replace('.', '');
    const documentType = getDocumentType(fileType);
    const documentUrl = buildOnlyOfficeUrl(props.url);

    const nextConfig: any = {
      document: {
        fileType: fileType,
        key: new Date().getTime().toString(),
        title: props.title,
        url: documentUrl,
        permissions: {
          download: true,
          edit: false,
          print: true,
          review: false,
        },
      },
      documentType: documentType,
      editorConfig: {
        mode: 'view',
        lang: 'zh-CN',
        customization: {
          autosave: false,
          forcesave: false,
          header: false,
        },
        user: {
          id: String(userStore.info?.id ?? ''),
          name: userStore.info?.realName || userStore.info?.username || '匿名用户',
        },
      },
      token: props.token || undefined,
      height: '100%',
      width: '100%',
      events: {
        onError: onAppError,
      },
    };

    config.value = nextConfig;
  } catch (error) {
    console.error('Failed to init OnlyOffice editor:', error);
    config.value = null;
  }
};

// 预览前缀由 Hook 内部加载

watch(
  () => [
    props.url,
    props.documentServerUrl,
    props.fileType,
    props.title,
    props.userId,
    props.callbackUrl,
    props.token,
    previewPrefix.value,
  ],
  () => {
    buildConfig();
  },
  { immediate: true }
);
</script>
