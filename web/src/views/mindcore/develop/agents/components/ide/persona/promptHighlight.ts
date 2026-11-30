/** 高亮 Coze 风格占位符：`[...]` 与反引号包裹内容 */
export function escapeHtml(text: string): string {
  return text
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;');
}

export function highlightPromptHtml(text: string): string {
  let html = escapeHtml(text);
  html = html.replace(/\*\*([^*\n]+)\*\*/g, '<strong>$1</strong>');
  html = html.replace(
    /(`[^`]+`|\[[^\]]+\])/g,
    '<span style="color:#6b5cff">$1</span>',
  );
  return html;
}
