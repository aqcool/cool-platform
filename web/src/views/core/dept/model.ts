import { ref } from 'vue';
import { cloneDeep } from 'lodash-es';
import { getDeptTree } from '@/api/core/v1/dept';
import type { ApiIdInput } from '@/api/shared/types';

export class State {
  public id: ApiIdInput = 0;
  public pid: ApiIdInput = 0;
  public name = '';
  public code = '';
  public leader = '';
  public phone = '';
  public email = '';
  public level = 0;
  public tree = '';
  public sort = 0;
  public status = 1;
  public createdAt = '';
  public updatedAt = '';
  public children?: State[];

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

// 关系树选项
export const treeOption = ref<any[]>([]);

// 加载关系树选项
export function loadTreeOption() {
  getDeptTree().then((res) => {
    treeOption.value = convertDeptTreeToOptions(res);
  });
}

function convertDeptTreeNodeToOption(node: any): any {
  const dept = node.dept || node;
  const option: any = {
    id: dept.id,
    name: dept.name,
    pid: dept.pid,
  };
  if (node.children && node.children.length > 0) {
    option.children = node.children.map(convertDeptTreeNodeToOption);
  }
  return option;
}

// 将部门树转换为选项格式
function convertDeptTreeToOptions(tree: any): any[] {
  if (!tree) return [];
  return [convertDeptTreeNodeToOption(tree)];
}
