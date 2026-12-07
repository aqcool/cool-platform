import type {
  WorkflowInputBindings,
  WorkflowInputSegments,
  WorkflowTemplateSegment,
  WorkflowVariableReference,
} from './types';

const referencePattern = /\{\{\.([A-Za-z_][A-Za-z0-9_]*)\}\}/g;

export function cloneVariableReference(
  reference: WorkflowVariableReference
): WorkflowVariableReference {
  return {
    source_node_id: reference.source_node_id,
    source_port_id: reference.source_port_id,
    display_name: reference.display_name,
    data_type: reference.data_type,
  };
}

export function cloneInputBindings(
  bindings: WorkflowInputBindings | undefined
): WorkflowInputBindings {
  return Object.fromEntries(
    Object.entries(bindings || {}).map(([field, references]) => [
      field,
      references.map(cloneVariableReference),
    ])
  );
}

export function cloneTemplateSegments(
  segments: WorkflowTemplateSegment[]
): WorkflowTemplateSegment[] {
  return segments.map((segment) =>
    segment.kind === 'reference'
      ? { kind: 'reference', reference: cloneVariableReference(segment.reference) }
      : { kind: 'text', text: segment.text }
  );
}

export function cloneInputSegments(
  inputSegments: WorkflowInputSegments | undefined
): WorkflowInputSegments {
  return Object.fromEntries(
    Object.entries(inputSegments || {}).map(([field, segments]) => [
      field,
      cloneTemplateSegments(segments),
    ])
  );
}

export function referenceDisplayToken(reference: WorkflowVariableReference): string {
  return `{{.${reference.display_name}}}`;
}

export function renderTemplateSegments(segments: WorkflowTemplateSegment[]): string {
  return segments
    .map((segment) =>
      segment.kind === 'reference' ? referenceDisplayToken(segment.reference) : segment.text
    )
    .join('');
}

export function reconcileTemplateSegments(
  value: string,
  previous: WorkflowTemplateSegment[]
): WorkflowTemplateSegment[] {
  const references = new Map<string, WorkflowVariableReference[]>();
  for (const segment of previous) {
    if (segment.kind !== 'reference') continue;
    const items = references.get(segment.reference.display_name) || [];
    items.push(segment.reference);
    references.set(segment.reference.display_name, items);
  }

  const next: WorkflowTemplateSegment[] = [];
  let cursor = 0;
  for (const match of value.matchAll(referencePattern)) {
    const index = match.index ?? 0;
    appendText(next, value.slice(cursor, index));
    const displayName = match[1];
    const reference = references.get(displayName)?.shift();
    if (reference) {
      next.push({ kind: 'reference', reference });
    } else {
      appendText(next, match[0]);
    }
    cursor = index + match[0].length;
  }
  appendText(next, value.slice(cursor));
  return next;
}

export function insertTemplateReference(
  value: string,
  previous: WorkflowTemplateSegment[],
  offset: number,
  reference: WorkflowVariableReference
): WorkflowTemplateSegment[] {
  const segments = reconcileTemplateSegments(value, previous);
  const boundedOffset = Math.max(0, Math.min(offset, value.length));
  const next: WorkflowTemplateSegment[] = [];
  let cursor = 0;
  let inserted = false;

  for (const segment of segments) {
    const display =
      segment.kind === 'reference' ? referenceDisplayToken(segment.reference) : segment.text;
    const end = cursor + display.length;
    if (!inserted && boundedOffset <= end) {
      if (segment.kind === 'text') {
        const localOffset = Math.max(0, boundedOffset - cursor);
        appendText(next, segment.text.slice(0, localOffset));
        next.push({ kind: 'reference', reference });
        appendText(next, segment.text.slice(localOffset));
      } else if (boundedOffset - cursor < display.length / 2) {
        next.push({ kind: 'reference', reference }, segment);
      } else {
        next.push(segment, { kind: 'reference', reference });
      }
      inserted = true;
    } else {
      next.push(segment);
    }
    cursor = end;
  }
  if (!inserted) next.push({ kind: 'reference', reference });
  return compactTemplateSegments(next);
}

export function templateSegmentReferences(
  segments: WorkflowTemplateSegment[]
): WorkflowVariableReference[] {
  const seen = new Set<string>();
  const references: WorkflowVariableReference[] = [];
  for (const segment of segments) {
    if (segment.kind !== 'reference') continue;
    const key = `${segment.reference.source_node_id}:${segment.reference.source_port_id}`;
    if (seen.has(key)) continue;
    seen.add(key);
    references.push(segment.reference);
  }
  return references;
}

function compactTemplateSegments(segments: WorkflowTemplateSegment[]): WorkflowTemplateSegment[] {
  const next: WorkflowTemplateSegment[] = [];
  for (const segment of segments) {
    if (segment.kind === 'text') appendText(next, segment.text);
    else next.push(segment);
  }
  return next;
}

function appendText(segments: WorkflowTemplateSegment[], text: string) {
  if (!text) return;
  const last = segments.at(-1);
  if (last?.kind === 'text') last.text += text;
  else segments.push({ kind: 'text', text });
}
