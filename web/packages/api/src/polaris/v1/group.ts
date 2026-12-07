/**
 * Group API - IAM 用户组管理
 */
import { polarisAlova } from '../../shared/alova';
import type { ApiIdInput, PageRequest } from '../../common-types';
import type {
  GetGroupRolesResponse,
  GroupInheritedRole,
  GroupMember,
  ListGroupMembersRequest,
  ListGroupMembersResponse,
  ListGroupsResponse,
  UserGroup,
} from '../../types/polaris/v1/group';

export type {
  GetGroupRolesResponse,
  GroupInheritedRole,
  GroupMember,
  ListGroupMembersRequest,
  ListGroupMembersResponse,
  ListGroupsResponse,
  UserGroup,
};

export function listGroups(params?: PageRequest) {
  return polarisAlova.Get<ListGroupsResponse>('/v1/group/list', { params });
}

export function getGroup(id: ApiIdInput) {
  return polarisAlova.Get<UserGroup>('/v1/group/detail', { params: { id } });
}

export function createGroup(group: Partial<UserGroup>) {
  return polarisAlova.Post<UserGroup>('/v1/group/create', {
    parent_id: group.parent_id ?? '0',
    type: group.type ?? 'group',
    leader_id: group.leader_id ?? '0',
    code: group.code,
    name: group.name,
    description: group.description,
    sort: group.sort,
    status: group.status,
  });
}

export function updateGroup(id: ApiIdInput, group: Partial<UserGroup>) {
  return polarisAlova.Post<UserGroup>('/v1/group/update', {
    id,
    parent_id: group.parent_id ?? '0',
    type: group.type ?? 'group',
    leader_id: group.leader_id ?? '0',
    code: group.code,
    name: group.name,
    description: group.description,
    sort: group.sort,
    status: group.status,
  });
}

export function deleteGroup(id: ApiIdInput) {
  return polarisAlova.Post<void>('/v1/group/delete', { id });
}

export function listGroupMembers(params: Partial<ListGroupMembersRequest> & { group_id: ApiIdInput }) {
  return polarisAlova.Get<ListGroupMembersResponse>('/v1/group/members', { params });
}

export function addGroupMembers(groupId: ApiIdInput, userIds: ApiIdInput[]) {
  return polarisAlova.Post<void>('/v1/group/members/add', {
    group_id: groupId,
    user_ids: userIds,
  });
}

export function removeGroupMembers(groupId: ApiIdInput, userIds: ApiIdInput[]) {
  return polarisAlova.Post<void>('/v1/group/members/remove', {
    group_id: groupId,
    user_ids: userIds,
  });
}

export function getGroupRoles(groupId: ApiIdInput, includeInherited = false) {
  return polarisAlova.Get<GetGroupRolesResponse>('/v1/group/roles', {
    params: {
      group_id: groupId,
      include_inherited: includeInherited || undefined,
    },
  });
}

export function setGroupRoles(groupId: ApiIdInput, roleIds: ApiIdInput[]) {
  return polarisAlova.Post<void>('/v1/group/roles', {
    group_id: groupId,
    role_ids: roleIds,
  });
}

export function setGroupMemberPrimary(groupId: ApiIdInput, userId: ApiIdInput) {
  return polarisAlova.Post<void>('/v1/group/members/primary', {
    group_id: groupId,
    user_id: userId,
  });
}
