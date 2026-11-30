import type { ApiId } from './common';

/**
 * 菜单状态
 */
export type MenuStatus = 0 | 1;

/**
 * 菜单类型
 */
export type MenuType = 1 | 2;

/**
 * 是否标志（0=否，1=是）
 */
export type MenuYesNo = 0 | 1;

/**
 * 菜单信息
 */
export interface Menu {
  id: ApiId;
  pid: ApiId;
  level: number;
  tree: string;
  title: string;
  name: string;
  path: string;
  icon: string;
  type: MenuType;
  redirect: string;
  component: string;
  always_show: MenuYesNo;
  is_root: MenuYesNo;
  is_frame: MenuYesNo;
  frame_src: string;
  keep_alive: MenuYesNo;
  hidden: MenuYesNo;
  affix: MenuYesNo;
  sort: number;
  remark: string;
  status: MenuStatus;
  created_at?: string;
  updated_at?: string;
}

/**
 * 菜单集合
 */
export interface MenuSet {
  items: Menu[];
  total?: number;
}

/**
 * 菜单树节点
 */
export interface MenuTree {
  menu: Menu;
  children?: MenuTree[];
}

/**
 * 菜单元数据
 */
export interface MenuMeta {
  hidden: boolean;
  keep_alive: boolean;
  affix: boolean;
  frame_src: string;
  always_show: boolean;
}

/**
 * 菜单节点（扁平化结构）
 */
export interface MenuNode {
  id: ApiId;
  pid: ApiId;
  title: string;
  name: string;
  path: string;
  icon: string;
  type: MenuType;
  component: string;
  redirect: string;
  is_root: number;
  is_frame: number;
  always_show: number;
  remark: string;
  frame_src: string;
  keep_alive: number;
  hidden: number;
  affix: number;
  sort: number;
  status: MenuStatus;
  children?: MenuNode[];
}

/**
 * 菜单节点集合（树形结构）
 */
export interface MenuNodeSet {
  items: MenuNode[];
  total?: number;
}

/**
 * 动态路由菜单节点（仅 /v1/accounts/access 使用）
 */
export interface AccessMenuNode extends Omit<
  MenuNode,
  'affix' | 'always_show' | 'children' | 'frame_src' | 'hidden' | 'keep_alive'
> {
  meta?: MenuMeta;
  children?: AccessMenuNode[];
}

/**
 * 角色摘要
 */
export interface RoleSummary {
  id: ApiId;
  name: string;
  code: string;
}

/**
 * 账户访问资源
 */
export interface AccountAccess {
  menus: AccessMenuNode[];
  permissions: string[];
  roles: RoleSummary[];
}
