import { cloneDeep } from 'lodash-es';
import type { ApiIdInput } from '@cool/api/common-types'

export class State {
  id: ApiIdInput = 0;
  app_id: ApiIdInput = '0';
  name = '';
  key = '';
  valid_from = '';
  valid_until = '';
  remark = '';
  sort = 0;
  status = 1;
  createdAt = '';
  updatedAt = '';
  label = '';
  value: ApiIdInput = 0;

  constructor(state?: Partial<State>) {
    if (state) {
      Object.keys(this).forEach((key) => {
        if (state[key] !== undefined) {
          this[key] = state[key];
        }
      });
    }
  }
}

export function newState(state: State | Record<string, any> | null): State {
  if (state !== null) {
    if (state instanceof State) {
      return cloneDeep(state);
    }
    return new State(cloneDeep(state));
  }
  return new State();
}

function padTwo(n: number): string {
  return String(n).padStart(2, '0');
}

export function toDatetimeLocalValue(iso?: string): string {
  if (!iso) return '';
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return '';
  return `${d.getFullYear()}-${padTwo(d.getMonth() + 1)}-${padTwo(d.getDate())}T${padTwo(d.getHours())}:${padTwo(d.getMinutes())}`;
}

export function fromDatetimeLocalValue(localStr?: string): string | undefined {
  if (!localStr?.trim()) return undefined;
  const d = new Date(localStr);
  return Number.isNaN(d.getTime()) ? undefined : d.toISOString();
}
