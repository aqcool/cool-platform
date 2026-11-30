import { cloneDeep } from 'lodash-es';
import type { ApiIdInput } from '@/types/api'
import type { AccessPolicy } from '@/api/types/core/v1/role'

export class State {
  id: ApiIdInput = 0;
  name = '';
  key = '';
  data_scope = 1;
  custom_dept: { dept_ids: ApiIdInput[] } | null = null;
  accessPolicy: AccessPolicy | null = null;
  pid: ApiIdInput = 0;
  level = 1;
  tree = '';
  remark = '';
  sort = 0;
  status = 1;
  createdAt = '';
  updatedAt = '';
  label = '';
  value: ApiIdInput = 0;
  children: State[] | null = null;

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
    return new State(state);
  }
  return new State();
}
