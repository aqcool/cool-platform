import { cloneDeep } from 'lodash-es';

export class State {
  public id = 0;
  public ip = '';
  public remark = '';
  public status = 1;
  public createTime = '';
  public updateTime = '';

  constructor(state?: Partial<State>) {
    if (state) {
      Object.assign(this, state);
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
