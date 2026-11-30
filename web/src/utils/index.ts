import {
  CircleEllipsis,
} from 'lucide-vue-next';
import { h } from 'vue';
import { Avatar, AvatarFallback, AvatarImage } from '@/components/ui/avatar';
import { PageEnum } from '@/enums/pageEnum';
import { isArray, isJsonString, isNullObject } from './is/index';
import { cloneDeep } from 'lodash-es';
import { DictType, useDictStore } from '@/store/modules/dict';
import { getFileExt } from '@/utils/urlUtils';
import { getIconRender } from '@/utils/icons';

/**
 * render 图标
 * */
export function renderIcon(icon: any, props: any = null) {
  return () => h(icon, props);
}

// renderOptionTag 选项标签
export const renderOptionTag = (type: DictType, value: any) => {
  if (isNullObject(value)) {
    return ``;
  }
  const dict = useDictStore();
  const variantMap: Record<string, string> = {
    success: 'bg-green-100 text-green-800',
    warning: 'bg-yellow-100 text-yellow-800',
    error: 'bg-red-100 text-red-800',
    info: 'bg-blue-100 text-blue-800',
    primary: 'bg-primary-100 text-primary-800',
    default: 'bg-gray-100 text-gray-800',
  };
  const typeClass = variantMap[dict.getType(type, value)] || variantMap.default;
  return h(
    'span',
    {
      class: `inline-flex items-center rounded px-2 py-0.5 text-xs font-medium mr-1.5 ${typeClass}`,
    },
    dict.getLabel(type, value)
  );
};

/**
 * 递归组装菜单格式
 */
export function generatorMenu(routerMap: Array<any>) {
  const result = filterRouter(routerMap).map((item) => {
    const isRoot = isRootRouter(item);
    const info = isRoot ? item.children[0] : item;

    // 获取图标：直接使用 item.meta.icon（已经是渲染函数或组件对象）
    // 如果为空，根据 item.name 智能推断
    const icon =
      item.meta?.icon ||
      item.icon ||
      (info.name ? getIconRender(inferIconFromName(info.name)) : null);

    // 构建菜单对象，优先使用 meta 中的值，但避免覆盖关键字段
    const currentMenu: any = {
      label: info.meta?.title || info.title,
      key: info.name,
      icon: icon,
      // 显式设置 meta 相关字段
      title: info.meta?.title || info.title,
      hidden: info.meta?.hidden || false,
      alwaysShow: info.meta?.alwaysShow || false,
      status: info.meta?.status,
      permissions: info.meta?.permissions || null,
    };

    // 是否有子菜单，并递归处理
    if (info.children && info.children.length > 0) {
      // Recursion
      currentMenu.children = generatorMenu(info.children);

      // 当生成后子集为空，则删除子集空数组，否则加载时仍为目录格式！
      if (currentMenu.children.length === 0) {
        delete currentMenu.children;
      }
    }
    return currentMenu;
  });

  return result;
}

/**
 * 根据菜单 name 智能推断图标
 */
function inferIconFromName(name: string): string {
  const nameLower = name.toLowerCase();

  // 常见菜单名称到图标的映射
  const iconMap: Record<string, string> = {
    // 概览相关
    dashboard: 'home',
    console: 'layout-dashboard',
    workplace: 'briefcase',

    // 系统管理
    system: 'settings',
    user: 'users',
    role: 'shield',
    menu: 'menu',
    dept: 'building-2',
    post: 'briefcase',
    dict: 'book-open',
    config: 'settings',
    connect: 'link',
    blacklist: 'ban',

    // 知识中心
    knowledgebases: 'book-open',
    knowledge: 'book',
    knowledgegraph: 'network',
    detail: 'file-text',

    // 集成管理
    models: 'flask-conical',
    integrations: 'plug',

    // 审计中心
    audit: 'filter',
    log: 'scroll-text',
    login_log: 'log-in',
    monitor_serve_log: 'activity',

    // 附件管理
    storage: 'hard-drive',
    file_list: 'file',

    // 个人中心
    home: 'user',
    home_account: 'user-cog',
    home_message: 'mail',
  };

  // 精确匹配
  if (iconMap[nameLower]) {
    return iconMap[nameLower];
  }

  // 部分匹配
  for (const [key, icon] of Object.entries(iconMap)) {
    if (nameLower.includes(key)) {
      return icon;
    }
  }

  // 默认返回 LayoutDashboard 对应的名称
  return 'layout-dashboard';
}

/**
 * 混合菜单
 * */
export function generatorMenuMix(routerMap: Array<any>, routerName: string, location: string) {
  const cloneRouterMap = cloneDeep(routerMap);
  const newRouter = filterRouter(cloneRouterMap);
  if (location === 'header') {
    const firstRouter: any[] = [];
    newRouter.forEach((item) => {
      const isRoot = isRootRouter(item);
      const info = isRoot ? item.children[0] : item;
      info.children = undefined;
      const currentMenu: any = {
        label: info.meta?.title || info.title,
        key: info.name,
        title: info.meta?.title || info.title,
        icon: info.meta?.icon || info.icon,
      };
      firstRouter.push(currentMenu);
    });
    return firstRouter;
  } else {
    return getChildrenRouter(newRouter.filter((item) => item.name === routerName));
  }
}

/**
 * 递归组装子菜单
 * */
export function getChildrenRouter(routerMap: Array<any>) {
  return filterRouter(routerMap).map((item) => {
    const isRoot = isRootRouter(item);
    const info = isRoot ? item.children[0] : item;
    const currentMenu: any = {
      label: info.meta?.title || info.title,
      key: info.name,
      title: info.meta?.title || info.title,
      icon: info.meta?.icon || info.icon,
    };
    // 是否有子菜单，并递归处理
    if (info.children && info.children.length > 0) {
      // Recursion
      currentMenu.children = getChildrenRouter(info.children);
    }
    return currentMenu;
  });
}

/**
 * 判断根路由 Router
 * 当 alwaysShow 为 true 时，强制显示根菜单
 * 当 alwaysShow 为 false 且 children 为空时，认为是根路由
 */
export function isRootRouter(item) {
  // 使用 alwaysShow（布尔值）或 always_show（数字）进行判断
  const alwaysShow = item.meta?.alwaysShow || Number(item.meta?.always_show || 0) === 1;
  if (!alwaysShow && item.meta?.isRoot === true && item.children?.length === 1) {
    return true;
  }
  if (!alwaysShow && item.children?.length === 0) {
    return true;
  }

  return false;
}

/**
 * 排除Router
 * */
export function filterRouter(routerMap: Array<any>) {
  return routerMap.filter((item) => {
    const isHidden = (item.meta?.hidden || false) != true;
    const isSpecialPath = !['/:path(.*)*', '/', PageEnum.REDIRECT, PageEnum.BASE_LOGIN].includes(
      item.path
    );

    return isHidden && isSpecialPath;
  });
}

// 获取树的所有节点key
export function getAllExpandKeys(treeData: any): any[] {
  let expandedKeys: any = [];
  const expandKeys = (items: any[]) => {
    items.forEach((item: any) => {
      expandedKeys.push(item.key);
      if (item.children && item.children.length > 0) {
        expandKeys(item.children);
      }
    });
  };

  expandKeys(treeData);

  // 去重并转换为数组
  expandedKeys = Array.from(new Set(expandedKeys));
  return expandedKeys;
}

// 从树中查找指定节点
export function findTreeNode(data: any, key?: string | number, keyField = 'key'): any {
  for (const item of data) {
    if (item[keyField] == key) {
      return item;
    } else {
      if (item.children && item.children.length) {
        const foundItem = findTreeNode(item.children, key);
        if (foundItem) {
          return foundItem;
        }
      }
    }
  }
  return null;
}
