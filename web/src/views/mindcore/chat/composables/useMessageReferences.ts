import type { DynamicToolUIPart, UIMessage } from 'ai';
import type { ChatUIMessage, ParsedCitation, ReferenceItem } from '../types';

function safeParseJson<T>(text: string): T | null {
  try {
    return JSON.parse(text) as T;
  } catch {
    return null;
  }
}

function normalizeJSONArray(value: unknown): unknown[] {
  if (!value) return [];
  if (Array.isArray(value)) return value;
  if (typeof value === 'string') {
    const parsed = safeParseJson<unknown[]>(value);
    return Array.isArray(parsed) ? parsed : [];
  }
  return [];
}

export function normalizeReferences(value: unknown): ReferenceItem[] {
  return normalizeJSONArray(value)
    .map((item: any, idx) => {
      const knowledgeId = String(item?.knowledge_id || item?.knowledgeId || '');
      const documentId = String(item?.document_id || item?.documentId || '');
      const chunkId = String(item?.chunk_id || item?.chunkId || '');
      const content = String(item?.content || item?.snippet || '');
      const url = String(item?.url || (knowledgeId ? `/#/knowledge/${knowledgeId}` : ''));

      return {
        index: idx,
        title: String(item?.title || item?.name || '未知来源'),
        content,
        snippet: String(item?.snippet || content.slice(0, 200)),
        url,
        knowledge_id: knowledgeId,
        knowledgeId,
        document_id: documentId,
        documentId,
        chunk_id: chunkId,
        chunkId,
        siteName: item?.siteName || (knowledgeId ? '知识库' : '外部链接'),
        favicon: item?.favicon,
        displayDate: item?.displayDate,
      } satisfies ReferenceItem;
    })
    .filter((item) => item.title || item.content || item.url);
}

export function dedupeReferences(references: ReferenceItem[]): ReferenceItem[] {
  const seen = new Set<string>();
  return references.filter((reference) => {
    const key = [
      reference.knowledge_id || reference.knowledgeId || '',
      reference.document_id || reference.documentId || '',
      reference.chunk_id || reference.chunkId || '',
      reference.title || '',
      reference.content || reference.snippet || '',
      reference.url || '',
    ].join('::');
    if (seen.has(key)) return false;
    seen.add(key);
    return true;
  });
}

export function extractReferencesFromMessage(message: UIMessage | null): ReferenceItem[] {
  if (!message) return [];

  const metadataReferences = ((message as ChatUIMessage).metadata?.references || []).map(
    (item, idx) => Object.assign({}, item, { index: idx })
  );
  if (metadataReferences.length > 0) {
    return metadataReferences;
  }

  const refs: ReferenceItem[] = [];
  const toolParts = message.parts.filter(
    (part) => part.type === 'dynamic-tool'
  ) as DynamicToolUIPart[];

  toolParts.forEach((toolPart) => {
    refs.push(...normalizeReferences((toolPart.output as any)?.references));
  });

  return dedupeReferences(refs).map((item, idx) => Object.assign({}, item, { index: idx }));
}

export function parseCitations(
  text: string
): Array<{ type: 'text'; content: string } | { type: 'citation'; citation: ParsedCitation }> {
  const result: Array<
    { type: 'text'; content: string } | { type: 'citation'; citation: ParsedCitation }
  > = [];
  const refRegex = /\[ref:([^\]]+)\]/g;
  let lastIndex = 0;
  let match: RegExpExecArray | null = null;

  while ((match = refRegex.exec(text)) !== null) {
    if (match.index > lastIndex) {
      result.push({ type: 'text', content: text.slice(lastIndex, match.index) });
    }

    const parts = match[1].split('|');
    if (parts.length >= 4) {
      const url = parts[parts.length - 1].trim();
      const knowledgeMatch = url.match(/\/knowledge\/(\d+)/);
      result.push({
        type: 'citation',
        citation: {
          index: Number.parseInt(parts[0].trim(), 10) || 0,
          title: parts[1].trim(),
          summary: parts.slice(2, parts.length - 1).join('|').trim(),
          url,
          knowledge_id: knowledgeMatch?.[1],
        },
      });
    } else {
      result.push({ type: 'text', content: match[0] });
    }

    lastIndex = match.index + match[0].length;
  }

  if (lastIndex < text.length) {
    result.push({ type: 'text', content: text.slice(lastIndex) });
  }

  return result;
}

export function isMessageCompleted(message: UIMessage | null): boolean {
  if (!message) return true;
  return (message as ChatUIMessage).metadata?.isCompleted !== false;
}

export function useMessageReferences() {
  return {
    dedupeReferences,
    extractReferencesFromMessage,
    isMessageCompleted,
    normalizeReferences,
    parseCitations,
  };
}
