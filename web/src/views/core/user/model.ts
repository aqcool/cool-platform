import { ref } from 'vue';
import { cloneDeep } from 'lodash-es';
import { listRoles } from '@/api/core/v1/role';
import { getDeptTree } from '@/api/core/v1/dept';
import { listPosts } from '@/api/core/v1/post';
import type { ApiIdInput } from '@/types/api'

export const sexOptions = [
  { value: 0, label: '未知' },
  { value: 1, label: '男' },
  { value: 2, label: '女' },
];

export const statusOptions = [
  { value: 1, label: '正常' },
  { value: 2, label: '禁用' },
];

export const defaultState = {
  id: 0,
  role_ids: [] as ApiIdInput[],
  real_name: '',
  username: '',
  password: '',
  dept_id: null as ApiIdInput | null,
  post_ids: [] as ApiIdInput[],
  mobile: '',
  email: '',
  sex: 1,
  leader: '',
  phone: '',
  sort: 0,
  status: 1,
  is_super: false,
};

export interface State {
  id: ApiIdInput;
  role_ids: ApiIdInput[];
  real_name: string;
  username: string;
  password: string;
  dept_id: ApiIdInput | null;
  post_ids: ApiIdInput[];
  mobile: string;
  email: string;
  sex: number;
  leader: string;
  phone: string;
  sort: number;
  status: number;
  is_super: boolean;
}

export const deptTreeOptions = ref<any[]>([]);
export const roleTreeOptions = ref<any[]>([]);
export const postOptions = ref<{ label: string; value: number }[]>([]);

export async function loadOptions() {
  const [deptTree, roleSet, postSet] = await Promise.all([
    getDeptTree(),
    listRoles({ page: 1, page_size: 1000 }),
    listPosts({ page: 1, page_size: 1000 }),
  ]);
  deptTreeOptions.value = convertDeptTreeToOptions(deptTree);
  roleTreeOptions.value = convertListToTree(roleSet.items || []);
  postOptions.value = (postSet.items || []).map((item: any) => ({
    label: item.name,
    value: Number(item.id),
  }));
}

export function newState(state: any | null): any {
  if (state !== null) {
    return cloneDeep(state);
  }
  return cloneDeep(defaultState);
}

function convertDeptTreeToOptions(tree: any): any[] {
  if (!tree) return [];
  const convertNode = (node: any): any => {
    const dept = node.dept || node;
    const option: any = {
      id: dept.id,
      name: dept.name,
      pid: dept.pid,
    };
    const children = (node.children || []).map(convertNode);
    if (children.length) option.children = children;
    return option;
  };
  return [convertNode(tree)];
}

function convertListToTree(list: any[]): any[] {
  const map: Record<string, number> = {};
  const roots: any[] = [];
  const nodes = list.map((item, index) => {
    map[String(item.id)] = index;
    return { ...item, children: [] };
  });

  list.forEach((item, index) => {
    const node = nodes[index];
    const pid = item.pid || 0;
    if (Number(pid) === 0) {
      roots.push(node);
    } else if (map[String(pid)] !== undefined) {
      nodes[map[String(pid)]].children.push(node);
    }
  });

  return roots;
}
