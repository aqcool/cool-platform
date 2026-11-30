/**
 * XSS 过滤工具
 * 使用 DOMPurify 对 HTML 内容进行安全过滤
 */
import DOMPurify, { type Config } from 'dompurify';

/**
 * 过滤 HTML 内容，防止 XSS 攻击
 * @param html 原始 HTML 内容
 * @param options DOMPurify 配置选项
 * @returns 过滤后的安全 HTML
 */
export function sanitizeHtml(html: string, options?: Config): string {
  if (!html) return '';

  // 默认配置：允许安全的标签和属性
  const defaultOptions: Config = {
    ALLOWED_TAGS: [
      'p',
      'br',
      'span',
      'div',
      'h1',
      'h2',
      'h3',
      'h4',
      'h5',
      'h6',
      'strong',
      'em',
      'b',
      'i',
      'u',
      's',
      'del',
      'ins',
      'ul',
      'ol',
      'li',
      'dl',
      'dt',
      'dd',
      'a',
      'img',
      'video',
      'audio',
      'source',
      'blockquote',
      'pre',
      'code',
      'table',
      'thead',
      'tbody',
      'tr',
      'th',
      'td',
      'hr',
      'sub',
      'sup',
    ],
    ALLOWED_ATTR: [
      'href',
      'src',
      'alt',
      'title',
      'width',
      'height',
      'class',
      'id',
      'style',
      'target',
      'rel',
      'controls',
      'autoplay',
      'loop',
      'muted',
    ],
    ALLOW_DATA_ATTR: false, // 禁止 data-* 属性
    ...options,
  };

  return DOMPurify.sanitize(html, { ...defaultOptions, RETURN_TRUSTED_TYPE: false });
}

/**
 * 过滤 Markdown 渲染后的 HTML（允许更多格式化标签）
 * @param html Markdown 渲染后的 HTML
 * @returns 过滤后的安全 HTML
 */
export function sanitizeMarkdown(html: string): string {
  return sanitizeHtml(html, {
    // Markdown 需要额外的标签支持
    ALLOWED_TAGS: undefined, // 使用 DOMPurify 默认允许的标签
    ALLOWED_ATTR: ['href', 'src', 'alt', 'title', 'class', 'id', 'target', 'rel'],
  });
}

/**
 * 过滤富文本内容（允许更多交互元素）
 * 注意: undefined 表示使用 DOMPurify 默认安全配置，会过滤危险标签和属性
 * @param html 富文本 HTML
 * @returns 过滤后的安全 HTML
 */
export function sanitizeRichText(html: string): string {
  return sanitizeHtml(html, {
    // undefined 表示使用 DOMPurify 默认配置（会过滤 script、on* 事件等危险内容）
    ALLOWED_TAGS: undefined,
    ALLOWED_ATTR: undefined,
  });
}

/**
 * 移除所有 HTML 标签，只保留纯文本
 * @param html HTML 内容
 * @returns 纯文本
 */
export function stripHtml(html: string): string {
  if (!html) return '';
  return DOMPurify.sanitize(html, { ALLOWED_TAGS: [] });
}

export default {
  sanitizeHtml,
  sanitizeMarkdown,
  sanitizeRichText,
  stripHtml,
};
