import { h } from 'vue';
import { Badge } from '@/components/ui/badge';
import type { FormSchema } from '@/types/form';

export interface KnowledgeItem {
  id: string;
  knowledgeBaseId: string;
  type: string;
  title: string;
  description: string;
  source: string;
  parseStatus: string;
  enableStatus: string;
  embeddingModelId: string;
  fileName: string;
  fileType: string;
  fileSize: number;
  filePath: string;
  fileHash: string;
  storageSize: number;
  metadata: any;
  createdAt: string;
  updatedAt: string;
  processedAt: string;
  errorMessage: string;
  deletedAt: string;
  tagId: string;
  tagIds?: string[];
  summaryStatus: string;
}

export interface OCRBlock {
  block_label: string;
  block_content: string;
  block_bbox: number[];
  block_id: number;
  block_order: number;
  group_id: number;
  text_level?: number;
}

export const defaultState: KnowledgeItem = {
  id: '',
  knowledgeBaseId: '',
  type: '',
  title: '',
  description: '',
  source: '',
  parseStatus: '',
  enableStatus: '',
  embeddingModelId: '',
  fileName: '',
  fileType: '',
  fileSize: 0,
  filePath: '',
  fileHash: '',
  storageSize: 0,
  metadata: {},
  createdAt: '',
  updatedAt: '',
  processedAt: '',
  errorMessage: '',
  deletedAt: '',
  tagId: '',
  tagIds: [],
  summaryStatus: '',
};

export const columns = [
  {
    title: '标题',
    key: 'title',
    width: 200,
  },
  {
    title: '类型',
    key: 'type',
    width: 100,
  },
  {
    title: '文件名',
    key: 'fileName',
    width: 200,
  },
  {
    title: '文件大小',
    key: 'fileSize',
    width: 100,
    render(row) {
      if (!row.fileSize) return '0 B';
      if (row.fileSize < 1024) return row.fileSize + ' B';
      if (row.fileSize < 1024 * 1024) return (row.fileSize / 1024).toFixed(2) + ' KB';
      return (row.fileSize / (1024 * 1024)).toFixed(2) + ' MB';
    },
  },
  {
    title: '解析状态',
    key: 'parseStatus',
    width: 100,
    render(row) {
      // 假设 success 是成功，fail 是失败，processing 是处理中
      let variant: 'default' | 'secondary' | 'destructive' | 'outline' = 'secondary';
      if (row.parseStatus === 'success') variant = 'default';
      if (row.parseStatus === 'fail') variant = 'destructive';
      if (row.parseStatus === 'processing') variant = 'outline';

      return h(
        Badge,
        {
          variant,
        },
        { default: () => row.parseStatus || '未知' }
      );
    },
  },
  {
    title: '启用状态',
    key: 'enableStatus',
    width: 100,
    render(row) {
      return h(
        Badge,
        {
          variant: row.enableStatus === '1' ? 'default' : 'outline',
        },
        { default: () => (row.enableStatus === '1' ? '启用' : '禁用') }
      );
    },
  },
  {
    title: '创建时间',
    key: 'createdAt',
    width: 180,
  },
];

export interface FAQEntry {
  id: string;
  chunkId: string;
  knowledgeId: string;
  knowledgeBaseId: string;
  tagId: string;
  isEnabled: boolean;
  isRecommended: boolean;
  standardQuestion: string;
  similarQuestions: string[];
  negativeQuestions: string[];
  answers: string[];
  answerStrategy: 'all' | 'random';
  updatedAt: string;
  createdAt: string;
}

export const defaultFAQState: FAQEntry = {
  id: '',
  chunkId: '',
  knowledgeId: '',
  knowledgeBaseId: '',
  tagId: '',
  isEnabled: true,
  isRecommended: false,
  standardQuestion: '',
  similarQuestions: [],
  negativeQuestions: [],
  answers: [],
  answerStrategy: 'all',
  updatedAt: '',
  createdAt: '',
};

export const schemas: FormSchema[] = [
  {
    field: 'title',
    component: 'NInput',
    label: '标题',
    componentProps: {
      placeholder: '请输入标题',
    },
  },
  {
    field: 'type',
    component: 'NInput',
    label: '类型',
    componentProps: {
      placeholder: '请输入类型',
    },
  },
];
