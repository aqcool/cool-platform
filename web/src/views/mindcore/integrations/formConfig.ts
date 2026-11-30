export interface FormField {
  key: string;
  label: string;
  type?: 'text' | 'password' | 'url' | 'select' | 'number' | 'textarea' | 'provider-select' | 'model-list-editor' | 'capability-editor';
  placeholder?: string;
  secret?: boolean;
  options?: { label: string; value: string }[];
  min?: number;
  max?: number;
  step?: number;
  suffix?: string;
  default?: unknown;
  visible_when?: {
    field: string;
    in: string[];
  };
}

export interface FormFieldGroup {
  section?: string;
  fields: FormField[];
}

export const formConfigMap: Record<string, FormFieldGroup[]> = {
  model: [
    {
      section: '服务商配置',
      fields: [
        { key: 'provider', label: '服务商', type: 'provider-select' },
        { key: 'base_url', label: 'API 地址', type: 'url', placeholder: 'https://api.openai.com/v1' },
        { key: 'api_key', label: 'API Key', type: 'password', placeholder: 'sk-xxx', secret: true },
        { key: 'org_id', label: 'Org ID (可选)', type: 'text', placeholder: '用于区分组织', secret: true },
      ],
    },
    {
      section: '模型配置',
      fields: [
        { key: 'name', label: '模型名称', type: 'text', placeholder: '例如：gpt-4o, claude-3.5-sonnet, gemini-2.0-flash' },
        { key: 'max_tokens', label: '最大上下文', type: 'number', placeholder: '128000', suffix: 'tokens' },
        { key: 'capabilities', label: '模型能力', type: 'capability-editor' },
        { key: 'timeout', label: '超时时间', type: 'number', placeholder: '60', suffix: '秒' },
      ],
    },
  ],
  image_gen: [
    {
      section: '连接设置',
      fields: [
        { key: 'provider', label: '服务商', type: 'select', placeholder: '选择服务商',
          options: [
            { label: 'OpenAI (DALL-E)', value: 'openai' },
            { label: 'Stability AI', value: 'stability' },
            { label: 'Midjourney', value: 'midjourney' },
            { label: '自定义', value: 'custom' },
          ],
        },
        { key: 'base_url', label: 'API 地址', type: 'url', placeholder: 'https://api.openai.com/v1' },
        { key: 'api_key', label: 'API Key', type: 'password', placeholder: 'sk-xxx', secret: true },
      ],
    },
    {
      section: '默认参数',
      fields: [
        { key: 'default_size', label: '默认尺寸', type: 'select', placeholder: '选择尺寸',
          options: [
            { label: '1024x1024', value: '1024x1024' },
            { label: '1024x1792', value: '1024x1792' },
            { label: '1792x1024', value: '1792x1024' },
            { label: '512x512', value: '512x512' },
          ],
        },
        { key: 'default_quality', label: '默认质量', type: 'select', placeholder: '选择质量',
          options: [
            { label: '标准', value: 'standard' },
            { label: '高清', value: 'hd' },
          ],
        },
      ],
    },
  ],
  speech: [
    {
      section: '连接设置',
      fields: [
        { key: 'provider', label: '服务商', type: 'select', placeholder: '选择服务商',
          options: [
            { label: 'OpenAI', value: 'openai' },
            { label: 'Azure', value: 'azure' },
            { label: 'ElevenLabs', value: 'elevenlabs' },
            { label: '自定义', value: 'custom' },
          ],
        },
        { key: 'base_url', label: 'API 地址', type: 'url', placeholder: 'https://api.openai.com/v1' },
        { key: 'api_key', label: 'API Key', type: 'password', placeholder: 'sk-xxx', secret: true },
      ],
    },
    {
      section: '默认参数',
      fields: [
        { key: 'default_voice', label: '默认声音', placeholder: 'alloy / echo / nova' },
        { key: 'default_model', label: '默认模型', placeholder: 'tts-1' },
      ],
    },
  ],
  web_search: [
    {
      section: '连接设置',
      fields: [
        { key: 'provider', label: '搜索引擎', type: 'select', placeholder: '选择搜索引擎',
          options: [
            { label: 'Tavily', value: 'tavily' },
            { label: 'Google Search API', value: 'google' },
            { label: 'Bing Search', value: 'bing' },
            { label: 'Exa', value: 'exa' },
            { label: 'SearXNG (自部署)', value: 'searxng' },
            { label: '自定义', value: 'custom' },
          ],
        },
        { key: 'base_url', label: 'API 地址', type: 'url', placeholder: 'https://api.tavily.com' },
        { key: 'api_key', label: 'API Key', type: 'password', placeholder: '', secret: true },
      ],
    },
    {
      section: '搜索参数',
      fields: [
        { key: 'max_results', label: '最大结果数', type: 'number', placeholder: '5', min: 1, max: 20 },
      ],
    },
  ],
  content_processing: [
    {
      section: '配置',
      fields: [
        { key: 'base_url', label: 'API 地址', type: 'url', placeholder: 'http://localhost:8080' },
        { key: 'api_key', label: 'API Key', type: 'password', placeholder: '', secret: true },
        { key: 'config', label: '额外配置 (JSON)', type: 'textarea', placeholder: '{"workers": 4, "timeout": 30}' },
      ],
    },
  ],
  feishu: [
    {
      section: '应用配置',
      fields: [
        { key: 'app_id', label: 'App ID', placeholder: 'cli_xxx' },
        { key: 'app_secret', label: 'App Secret', type: 'password', placeholder: '', secret: true },
        { key: 'webhook_url', label: 'Webhook URL', type: 'url', placeholder: 'https://open.feishu.cn/open-apis/bot/v2/hook/xxx' },
      ],
    },
  ],
  wechat: [
    {
      section: '公众号配置',
      fields: [
        { key: 'app_id', label: 'AppID', placeholder: 'wx_xxx' },
        { key: 'app_secret', label: 'AppSecret', type: 'password', placeholder: '', secret: true },
        { key: 'token', label: 'Token', type: 'password', placeholder: '微信服务器验证 Token', secret: true },
        { key: 'encoding_aes_key', label: 'EncodingAESKey', type: 'password', placeholder: '消息加密密钥', secret: true },
      ],
    },
  ],
  wecom: [
    {
      section: '企业微信配置',
      fields: [
        { key: 'corp_id', label: '企业ID', placeholder: 'ww_xxx' },
        { key: 'agent_id', label: 'AgentId', placeholder: '1000001' },
        { key: 'secret', label: 'Secret', type: 'password', placeholder: '', secret: true },
      ],
    },
  ],
  email: [
    {
      section: 'SMTP 配置',
      fields: [
        { key: 'smtp_host', label: 'SMTP 服务器', placeholder: 'smtp.gmail.com' },
        { key: 'smtp_port', label: '端口', type: 'select', placeholder: '选择端口',
          options: [
            { label: '25 (明文)', value: '25' },
            { label: '465 (SSL)', value: '465' },
            { label: '587 (STARTTLS)', value: '587' },
          ],
        },
        { key: 'username', label: '邮箱账号', placeholder: 'user@example.com' },
        { key: 'password', label: '密码/授权码', type: 'password', placeholder: '', secret: true },
        { key: 'from_name', label: '发件人名称', placeholder: 'My Platform' },
      ],
    },
  ],
  figma: [
    {
      section: '连接设置',
      fields: [
        { key: 'access_token', label: 'Personal Access Token', type: 'password', placeholder: 'figd_xxx', secret: true },
      ],
    },
  ],
  github: [
    {
      section: '连接设置',
      fields: [
        { key: 'access_token', label: 'Personal Access Token', type: 'password', placeholder: 'ghp_xxx / github_pat_xxx', secret: true },
        { key: 'api_url', label: 'API 地址', type: 'url', placeholder: 'https://api.github.com (Enterprise 用户请填写)' },
      ],
    },
  ],
  gitlab: [
    {
      section: '连接设置',
      fields: [
        { key: 'base_url', label: 'GitLab 地址', type: 'url', placeholder: 'https://gitlab.com' },
        { key: 'access_token', label: 'Access Token', type: 'password', placeholder: 'glpat-xxx', secret: true },
      ],
    },
  ],
};

export function getFormFields(integrationType: string): FormField[] {
  const groups = formConfigMap[integrationType] || [];
  return groups.flatMap(g => g.fields);
}

export function getFormFieldsWithSections(integrationType: string): FormFieldGroup[] {
  return formConfigMap[integrationType] || [];
}

export function getNamePlaceholder(integrationType: string): string {
  const placeholders: Record<string, string> = {
    model: '例如：gpt-4o, claude-3.5-sonnet, gemini-2.0-flash',
    image_gen: '例如：DALL-E 图像生成',
    speech: '例如：OpenAI TTS',
    web_search: '例如：Tavily 搜索',
    content_processing: '例如：内容处理服务',
    feishu: '例如：飞书机器人',
    wechat: '例如：微信公众号',
    wecom: '例如：企业微信机器人',
    email: '例如：工作邮箱',
    figma: '例如：Figma 团队',
    github: '例如：GitHub 账号',
    gitlab: '例如：GitLab 实例',
  };
  return placeholders[integrationType] || '例如：我的集成';
}
