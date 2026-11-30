import type { FormSchema } from '@/types/form';
import { defRangeShortcuts } from '@/utils/date';
import {
  defaultFAQState,
  defaultState,
  type FAQEntry,
  type KnowledgeItem,
  type OCRBlock,
} from './knowledge/model';

export { defaultFAQState, defaultState };
export type { FAQEntry, KnowledgeItem, OCRBlock };

export class State {
  public id = ''; // id
  public type = 'document'; // 知识库类型
  public name = ''; // 名称
  public description = ''; // 描述
  public isTemporary = false; // 是否为临时性的
  public summaryModelId = '';
  public embeddingModelId = '';

  public faqConfig = {
    indexMode: 'question_only',
    questionIndexMode: 'separate',
  };

  public chunkingConfig = {
    chunkSize: 512,
    chunkOverlap: 100,
    separators: ['\n\n', '\n', '。', '！', '？', ';', '；'],
  };

  public multimodalConfig = {
    enabled: false,
    vllmModelId: '',
  };

  public nodeExtractConfig = {
    enabled: false,
    text: '',
    tags: [] as string[],
    nodes: [] as Array<{
      name: string;
      attributes: string[];
    }>,
    relations: [] as Array<{
      node1: string;
      node2: string;
      type: string;
    }>,
  };

  public questionGenerationConfig = {
    enabled: false,
    questionCount: 3,
  };

  public createdAt = ''; // 创建时间
  public updatedAt = ''; // 更新时间
  public deletedAt = ''; // deleted_at

  constructor(state?: Partial<State>) {
    if (state) {
      Object.assign(this, state);
    }
  }
}

export function newState(state: State | Record<string, any> | null): State {
  if (state !== null) {
    const s = new State();
    const inputState = state as any;

    if (inputState.id) s.id = inputState.id;
    if (inputState.name) s.name = inputState.name;
    if (inputState.description) s.description = inputState.description;
    if (inputState.type) s.type = inputState.type;

    // Model Config Mapping
    if (inputState.summaryModelId) s.summaryModelId = String(inputState.summaryModelId);
    if (inputState.embeddingModelId) s.embeddingModelId = String(inputState.embeddingModelId);

    // Chunking Config Mapping
    let chunkConfig = inputState.chunkingConfig;
    if (typeof chunkConfig === 'string') {
      try {
        chunkConfig = JSON.parse(chunkConfig);
      } catch (e) {
        console.warn('Failed to parse chunkingConfig:', e);
      }
    }
    if (chunkConfig) {
      s.chunkingConfig.chunkSize = chunkConfig.chunkSize || chunkConfig.chunk_size || 512;
      s.chunkingConfig.chunkOverlap = chunkConfig.chunkOverlap || chunkConfig.chunk_overlap || 100;
      if (chunkConfig.separators) s.chunkingConfig.separators = chunkConfig.separators;
    }

    // FAQ Config
    let faq = inputState.faqConfig;
    if (typeof faq === 'string') {
      try {
        faq = JSON.parse(faq);
      } catch (e) {
        console.warn('Failed to parse faqConfig:', e);
      }
    }
    if (faq) Object.assign(s.faqConfig, faq);

    // Multimodal Config
    let mm = inputState.multimodalConfig || inputState.vlmConfig;
    if (mm) {
      if (typeof mm === 'string') {
        try {
          mm = JSON.parse(mm);
        } catch (e) {
          console.warn('Failed to parse multimodalConfig:', e);
        }
      }
      Object.assign(s.multimodalConfig, mm);
      // Ensure field mapping if backend uses different name
      if (mm.vlm_model_id) s.multimodalConfig.vllmModelId = String(mm.vlm_model_id);
      if (mm.model_id) s.multimodalConfig.vllmModelId = String(mm.model_id);
      if (mm.vllmModelId) s.multimodalConfig.vllmModelId = String(mm.vllmModelId);
    }

    // Question Generation
    let qg = inputState.questionGenerationConfig;
    if (typeof qg === 'string') {
      try {
        qg = JSON.parse(qg);
      } catch (e) {
        console.warn('Failed to parse questionGenerationConfig:', e);
      }
    }
    if (qg) {
      s.questionGenerationConfig.questionCount = qg.questionCount || qg.question_count || 3;
      s.questionGenerationConfig.enabled = qg.enabled !== undefined ? qg.enabled : false;
    }

    // Node Extract (Graph)
    const graph = inputState.graphConfig;
    if (graph) {
      s.nodeExtractConfig.enabled = graph.enabled;
    }
    let extract = inputState.extractConfig;
    if (typeof extract === 'string') {
      try {
        extract = JSON.parse(extract);
      } catch (e) {
        console.warn('Failed to parse extractConfig:', e);
      }
    }
    if (extract) Object.assign(s.nodeExtractConfig, extract);
    if (inputState.nodeExtractConfig)
      Object.assign(s.nodeExtractConfig, inputState.nodeExtractConfig);

    // Parse extra_config from backend
    if (inputState.extra_config) {
      try {
        const extra = JSON.parse(inputState.extra_config);
        if (extra.faqConfig) Object.assign(s.faqConfig, extra.faqConfig);
        if (extra.chunkingConfig) Object.assign(s.chunkingConfig, extra.chunkingConfig);
        if (extra.multimodalConfig) Object.assign(s.multimodalConfig, extra.multimodalConfig);
        if (extra.nodeExtractConfig) Object.assign(s.nodeExtractConfig, extra.nodeExtractConfig);
        if (extra.questionGenerationConfig)
          Object.assign(s.questionGenerationConfig, extra.questionGenerationConfig);
      } catch (e) {
        console.warn('Failed to parse extra_config:', e);
      }
    }

    // Direct mapping for models
    if (inputState.embedding_model) s.embeddingModelId = inputState.embedding_model;
    if (inputState.summary_model) s.summaryModelId = inputState.summary_model;

    return s;
  }
  return new State();
}

// 表单验证规则
export const rules = {
  name: {
    required: true,
    trigger: ['blur', 'input'],
    type: 'string' as const,
    message: '请输入名称',
  },
  type: {
    required: true,
    trigger: ['blur', 'input'],
    type: 'string' as const,
    message: '请选择知识库类型',
  },
  summaryModelId: {
    required: true,
    trigger: ['blur', 'change'],
    type: 'string' as const,
    message: '请选择摘要模型',
  },
  embeddingModelId: {
    required: true,
    trigger: ['blur', 'change'],
    type: 'string' as const,
    message: '请选择Embedding模型',
  },
  'chunkingConfig.chunkSize': {
    required: true,
    type: 'number' as const,
    trigger: ['blur', 'change'],
    message: '请输入分块大小',
  },
};

// 表格搜索表单
export const schemas = ref<FormSchema[]>([
  {
    field: 'id',
    component: 'NInput',
    label: 'id',
    componentProps: {
      placeholder: '请输入id',
    },
  },
  {
    field: 'createdAt',
    component: 'NDatePicker',
    label: '创建时间',
    componentProps: {
      type: 'datetimerange',
      clearable: true,
      shortcuts: defRangeShortcuts(),
    },
  },
]);

// 表格列
export const columns = [
  {
    title: 'id',
    key: 'id',
    align: 'left',
    width: -1,
  },
  {
    title: '名称',
    key: 'name',
    align: 'left',
    width: -1,
  },
  {
    title: '排序',
    key: 'description',
    align: 'left',
    width: -1,
  },
  {
    title: '是否为临时性的',
    key: 'isTemporary',
    align: 'left',
    width: -1,
  },
  {
    title: '知识库类型',
    key: 'type',
    align: 'left',
    width: -1,
  },
  {
    title: '创建时间',
    key: 'createdAt',
    align: 'left',
    width: -1,
  },
  {
    title: '更新时间',
    key: 'updatedAt',
    align: 'left',
    width: -1,
  },
];
