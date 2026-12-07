import { ref } from 'vue';
import { cloneDeep } from 'lodash-es';
import { listRoles } from '@cool/api/polaris/v1/role';
import { listGroups, type UserGroup } from '@cool/api/polaris/v1/group';
import type { ApiIdInput } from '@cool/api/common-types';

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
  must_change_password: false,
  send_invite: false,
  primary_group_id: null as ApiIdInput | null,
  group_ids: [] as ApiIdInput[],
  mobile: '',
  email: '',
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
  must_change_password: boolean;
  send_invite: boolean;
  primary_group_id: ApiIdInput | null;
  group_ids: ApiIdInput[];
  mobile: string;
  email: string;
  sort: number;
  status: number;
  is_super: boolean;
}

export interface GroupTreeOption {
  id: string;
  name: string;
  parent_id: string;
  type: string;
  children?: GroupTreeOption[];
}

export const roleTreeOptions = ref<any[]>([]);
export const groupOptions = ref<{ label: string; value: string; type: string }[]>([]);
export const groupTreeOptions = ref<GroupTreeOption[]>([]);

function buildGroupTree(items: UserGroup[]): GroupTreeOption[] {
  const byId = new Map<string, GroupTreeOption>();
  const ordered: GroupTreeOption[] = items.map((g) => {
    const node: GroupTreeOption = {
      id: String(g.id),
      name: g.name,
      parent_id: String(g.parent_id || '0'),
      type: g.type || 'group',
    };
    byId.set(node.id, node);
    return node;
  });

  const roots: GroupTreeOption[] = [];
  for (const node of ordered) {
    const parent = node.parent_id !== '0' ? byId.get(node.parent_id) : undefined;
    if (parent) {
      if (!parent.children) parent.children = [];
      parent.children.push(node);
    } else {
      roots.push(node);
    }
  }
  return roots;
}

export async function loadOptions() {
  const [roleSet, groupSet] = await Promise.all([
    listRoles({ page: 1, page_size: 1000 }),
    listGroups({ page: 1, page_size: 1000 }),
  ]);
  roleTreeOptions.value = roleSet.items || [];
  const groups = groupSet.items || [];
  groupOptions.value = groups.map((item) => ({
    label: item.name,
    value: String(item.id),
    type: item.type || 'group',
  }));
  groupTreeOptions.value = buildGroupTree(groups);
}

export function newState(state: any | null): any {
  if (state !== null) {
    return cloneDeep(state);
  }
  return cloneDeep(defaultState);
}
