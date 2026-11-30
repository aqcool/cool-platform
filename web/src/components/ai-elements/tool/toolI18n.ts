const toolNameMap: Record<string, string> = {
  kb_search: '知识库检索',
  kb_data_analysis: '知识库数据分析',
  web_search: '联网搜索',
};

const fieldLabelMap: Record<string, string> = {
  knowledge_base_id: '知识库ID',
  knowledge_base_ids: '知识库ID列表',
  knowledge_bases: '知识库ID列表',
  knowledge_id: '文档ID',
  knowledge_ids: '文档ID列表',
  query: '检索问题',
  top_k: '返回数量',
  summary: '摘要',
  hit_count: '命中分块数',
  document_count: '命中文档数',
  search_mode: '检索模式',
  references: '引用文档',
  content: '分块内容',
  title: '文档标题',
  chunk_id: '分块ID',
  chunk_ids: '分块ID列表',
  chunk_index: '分块序号',
  score: '匹配分数',
  link: '原文链接',
  document_title: '文档标题',
  document_name: '文档名称',
  filename: '文件名',
  url: '来源链接',
  tool_call_id: '工具调用ID',
  tool_name: '工具名称',
  tool_args: '工具参数',
  type: '类型',
};

const fieldValueMap: Record<string, string> = {
  keyword: '关键词检索',
  keywords: '关键词检索',
  vector: '向量检索',
  hybrid: '混合检索',
  graph: '图谱检索',
};

function localizeValue(value: unknown): unknown {
  if (Array.isArray(value)) {
    return value.map(localizeValue);
  }
  if (value && typeof value === 'object') {
    return Object.fromEntries(
      Object.entries(value as Record<string, unknown>).map(([key, innerValue]) => [
        fieldLabelMap[key] || key,
        localizeValue(innerValue),
      ])
    );
  }
  if (typeof value === 'string') {
    return fieldValueMap[value] || value;
  }
  return value;
}

export function localizeToolName(name?: string): string {
  if (!name) return '工具';
  return toolNameMap[name] || name;
}

export function formatLocalizedToolPayload(payload: unknown): string {
  const localized = localizeValue(payload);
  if (typeof localized === 'string') {
    return localized;
  }
  return JSON.stringify(localized, null, 2);
}
