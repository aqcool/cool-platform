import type { ModelConfig } from '@/api/mindcore/v1/integration';

export interface ProviderConfig {
  name: string;
  base_url: string;
  api_key_placeholder: string;
  models: ModelConfig[];
}

export const provider_configs: Record<string, ProviderConfig> = {
  openai: {
    name: 'OpenAI',
    base_url: 'https://api.openai.com/v1',
    api_key_placeholder: 'sk-xxx',
    models: [
      {
        name: 'gpt-4o',
        max_tokens: 128000,
        thinking_mode: false,
        image_support: true,
        tool_calling: true,
      },
      {
        name: 'gpt-4o-mini',
        max_tokens: 128000,
        thinking_mode: false,
        image_support: true,
        tool_calling: true,
      },
      {
        name: 'o1-preview',
        max_tokens: 128000,
        thinking_mode: true,
        image_support: false,
        tool_calling: false,
      },
      {
        name: 'o1-mini',
        max_tokens: 65536,
        thinking_mode: true,
        image_support: false,
        tool_calling: false,
      },
      {
        name: 'gpt-4-turbo',
        max_tokens: 128000,
        thinking_mode: false,
        image_support: true,
        tool_calling: true,
      },
      {
        name: 'gpt-3.5-turbo',
        max_tokens: 16385,
        thinking_mode: false,
        image_support: false,
        tool_calling: true,
      },
    ],
  },
  anthropic: {
    name: 'Anthropic Claude',
    base_url: 'https://api.anthropic.com/v1',
    api_key_placeholder: 'sk-ant-xxx',
    models: [
      {
        name: 'claude-3-5-sonnet-20241022',
        max_tokens: 200000,
        thinking_mode: true,
        image_support: true,
        tool_calling: true,
      },
      {
        name: 'claude-3-5-haiku-20241022',
        max_tokens: 200000,
        thinking_mode: false,
        image_support: true,
        tool_calling: true,
      },
      {
        name: 'claude-3-opus-20240229',
        max_tokens: 200000,
        thinking_mode: false,
        image_support: true,
        tool_calling: true,
      },
      {
        name: 'claude-3-sonnet-20240229',
        max_tokens: 200000,
        thinking_mode: false,
        image_support: true,
        tool_calling: true,
      },
      {
        name: 'claude-3-haiku-20240307',
        max_tokens: 200000,
        thinking_mode: false,
        image_support: true,
        tool_calling: true,
      },
    ],
  },
  deepseek: {
    name: 'DeepSeek',
    base_url: 'https://api.deepseek.com/v1',
    api_key_placeholder: 'sk-xxx',
    models: [
      {
        name: 'deepseek-chat',
        max_tokens: 64000,
        thinking_mode: false,
        image_support: false,
        tool_calling: true,
      },
      {
        name: 'deepseek-coder',
        max_tokens: 64000,
        thinking_mode: false,
        image_support: false,
        tool_calling: true,
      },
    ],
  },
  qwen: {
    name: '通义千问',
    base_url: 'https://dashscope.aliyuncs.com/compatible-mode/v1',
    api_key_placeholder: 'sk-xxx',
    models: [
      {
        name: 'qwen-plus',
        max_tokens: 32000,
        thinking_mode: false,
        image_support: true,
        tool_calling: true,
      },
      {
        name: 'qwen-turbo',
        max_tokens: 8000,
        thinking_mode: false,
        image_support: true,
        tool_calling: true,
      },
      {
        name: 'qwen-max',
        max_tokens: 8000,
        thinking_mode: false,
        image_support: true,
        tool_calling: true,
      },
      {
        name: 'qwen-long',
        max_tokens: 10000000,
        thinking_mode: false,
        image_support: true,
        tool_calling: true,
      },
    ],
  },
  zhipu: {
    name: '智谱 AI',
    base_url: 'https://open.bigmodel.cn/api/paas/v4',
    api_key_placeholder: 'sk-xxx',
    models: [
      {
        name: 'glm-4',
        max_tokens: 128000,
        thinking_mode: false,
        image_support: true,
        tool_calling: true,
      },
      {
        name: 'glm-4v',
        max_tokens: 4000,
        thinking_mode: false,
        image_support: true,
        tool_calling: true,
      },
      {
        name: 'glm-3-turbo',
        max_tokens: 32000,
        thinking_mode: false,
        image_support: false,
        tool_calling: true,
      },
    ],
  },
  siliconflow: {
    name: 'SiliconFlow',
    base_url: 'https://api.siliconflow.cn/v1',
    api_key_placeholder: 'sk-xxx',
    models: [
      {
        name: 'Qwen/Qwen2.5-7B-Instruct',
        max_tokens: 32000,
        thinking_mode: false,
        image_support: false,
        tool_calling: false,
      },
      {
        name: 'deepseek-ai/DeepSeek-V2.5',
        max_tokens: 64000,
        thinking_mode: false,
        image_support: false,
        tool_calling: true,
      },
    ],
  },
  custom: {
    name: '自定义',
    base_url: '',
    api_key_placeholder: 'xxx',
    models: [],
  },
};

export const provider_list = Object.entries(provider_configs).map(([key, config]) => ({
  key,
  ...config,
}));
