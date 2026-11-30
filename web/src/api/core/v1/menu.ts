import { coreAlova } from '@/api/shared/alova';
import type { ApiIdInput, Menu, MenuNodeSet, PageRequest } from '@/api/shared/types';

/**
 * 菜单列表
 * GET /v1/menu/list
 */
export function listMenus(params?: PageRequest) {
  return coreAlova.Get<MenuNodeSet>('/v1/menu/list', { params });
}

/**
 * 获取菜单详情
 * GET /v1/menu/detail
 */
export function getMenu(id: ApiIdInput) {
  return coreAlova.Get<Menu>('/v1/menu/detail', { params: { id } });
}

/**
 * 创建菜单
 * POST /v1/menu/create
 */
export function createMenu(menu: Partial<Menu>) {
  return coreAlova.Post<Menu>('/v1/menu/create', {
    pid: menu.pid,
    title: menu.title,
    name: menu.name,
    path: menu.path,
    icon: menu.icon,
    type: menu.type,
    redirect: menu.redirect,
    component: menu.component,
    always_show: menu.always_show,
    is_root: menu.is_root,
    is_frame: menu.is_frame,
    frame_src: menu.frame_src,
    keep_alive: menu.keep_alive,
    hidden: menu.hidden,
    affix: menu.affix,
    sort: menu.sort,
    remark: menu.remark,
    status: menu.status,
  });
}

/**
 * 更新菜单
 * POST /v1/menu/update
 */
export function updateMenu(id: ApiIdInput, menu: Partial<Menu>) {
  return coreAlova.Post<Menu>('/v1/menu/update', {
    id,
    pid: menu.pid,
    title: menu.title,
    name: menu.name,
    path: menu.path,
    icon: menu.icon,
    type: menu.type,
    redirect: menu.redirect,
    component: menu.component,
    always_show: menu.always_show,
    is_root: menu.is_root,
    is_frame: menu.is_frame,
    frame_src: menu.frame_src,
    keep_alive: menu.keep_alive,
    hidden: menu.hidden,
    affix: menu.affix,
    sort: menu.sort,
    remark: menu.remark,
    status: menu.status,
  });
}

/**
 * 删除菜单
 * POST /v1/menu/delete
 */
export function deleteMenu(id: ApiIdInput) {
  return coreAlova.Post<void>('/v1/menu/delete', { id });
}
