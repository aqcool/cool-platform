import { ref, onMounted } from 'vue';
import { fetchGroupConfig } from '@/composables/useCoreConfiguration';
import { CONFIG_GROUP_PREVIEW } from '@/constants/configuration';
import type { File as StorageFile } from '@/api/storage/v1/file';

export interface BuildAccessOptions {
  storageConfig?: Record<string, any>;
  previewPrefix?: string;
}

export type StorageUriSource = Pick<StorageFile, 'bucket' | 'object_key' | 'type'> | {
  bucket?: string | null;
  object_key?: string | null;
  type?: string | null;
};

/**
 * 规范化 URL，去除多余斜杠
 */
function normalizeUrl(value: string) {
  return value.replace(/([^:]\/)\/+/g, '$1');
}

/**
 * 从存储配置中获取基础访问域名
 * - 优先使用自定义域名 domain
 * - 其次使用 endpoint，并根据 use_ssl 决定协议
 */
function getStorageBaseUrl(storageConfig?: Record<string, any>) {
  const config = storageConfig || {};
  const domain = String(config.domain || '').trim();
  if (domain) return domain;
  const endpoint = String(config.endpoint || '').trim();
  if (!endpoint) return '';
  const hasScheme = /^https?:\/\//i.test(endpoint);
  const scheme = config.use_ssl === 1 ? 'https://' : 'http://';
  return hasScheme ? endpoint : `${scheme}${endpoint}`;
}

/**
 * 根据规则构建可访问的文件路径
 */
function buildAccessUrl(value: string, opts?: BuildAccessOptions) {
  if (!value) return '';

  // 已是绝对地址
  if (/^https?:\/\//i.test(value)) return normalizeUrl(value);

  // 对象存储路径
  if (value.startsWith('s3://')) {
    const rawPath = value.slice(5);
    const prefix = String(opts?.previewPrefix || '').trim();
    if (prefix) {
      const left = prefix.replace(/\/+$/, '');
      const right = rawPath.replace(/^\/+/, '');
      return normalizeUrl(`${left}/${right}`);
    }
    // 无前缀时直接返回原始 s3 路径
    return value;
  }

  // 相对路径
  if (value.startsWith('/')) {
    return `${window.location.origin}${value}`;
  }

  return normalizeUrl(value);
}

function buildStorageUri(file: StorageUriSource | null | undefined) {
  if (!file || file.type === 'folder') return '';

  const bucket = String(file.bucket || '').trim();
  const objectKey = String(file.object_key || '').trim().replace(/^\/+/, '');
  if (!bucket || !objectKey) return '';

  return `s3://${bucket}/${objectKey}`;
}

export function usePreviewPrefix() {
  const previewPrefix = ref('');
  const load = async () => {
    try {
      const res = await fetchGroupConfig(CONFIG_GROUP_PREVIEW);
      const prefix = String(res.preview_prefix || '').trim();
      previewPrefix.value = prefix;
    } catch (error) {
      console.error('Failed to load preview prefix:', error);
    }
  };
  onMounted(() => {
    load();
  });
  return { previewPrefix };
}

export function useAccessUrl() {
  return {
    normalizeUrl,
    getStorageBaseUrl,
    buildStorageUri,
    buildAccessUrl,
  };
}
