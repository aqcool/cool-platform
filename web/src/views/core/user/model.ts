import { ref } from 'vue';
import { cloneDeep } from 'lodash-es';
import { listRoles } from '@/api/core/v1/role';
import { getDeptTree } from '@/api/core/v1/dept';
import { listPosts } from '@/api/core/v1/post';
import { useDictStore } from '@/store/modules/dict';
import type { ApiIdInput } from '@/api/shared/types';

const dict = useDictStore();

export const defaultState = {
  id: 0,
  role_id: null as ApiIdInput | null,
  real_name: '',
  username: '',
  password: '',
  dept_id: null as ApiIdInput | null,
  post_ids: null as any,
  mobile: '',
  email: '',
  sex: 1,
  leader: '',
  phone: '',
  sort: 0,
  status: 1,
  access: '',
};

export const accessOptions = [
  { label: '普通用户', value: 'user' },
  { label: '租户管理员', value: 'tenant_admin' },
  { label: '平台管理员', value: 'platform_admin' },
];

export interface State {
  id: ApiIdInput;
  role_id: ApiIdInput | null;
  real_name: string;
  username: string;
  password: string;
  dept_id: ApiIdInput | null;
  post_ids: any;
  mobile: string;
  email: string;
  sex: number;
  leader: string;
  phone: string;
  sort: number;
  status: number;
}

export const deptTreeOptions = ref<any[]>([]);
export const roleTreeOptions = ref<any[]>([]);
export const postOptions = ref<{ label: string; value: number }[]>([]);

export async function loadOptions() {
  await dict.loadOptions(['sys_user_sex', 'sys_normal_disable']);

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
