import { getAccess } from '@/api/core/v1/account';
import type { AccessMenuNode } from '@/api/shared/types';
import { constantRouterIcon } from './router-icons';
import { RouteRecordRaw } from 'vue-router';
import { Layout, ParentLayout } from '@/router/constant';
import type { AppRouteRecordRaw } from '@/router/types';
import { getIconRender } from '@/utils/icons';

const Iframe = () => import('@/components/iframe/index.vue');
const ChatLayout = () => import('@/layout/ChatLayout.vue');
const LayoutMap = new Map<string, () => Promise<typeof import('*.vue')>>();

LayoutMap.set('LAYOUT', Layout);
LayoutMap.set('ADMIN_LAYOUT', Layout);
LayoutMap.set('BASE_LAYOUT', Layout);
LayoutMap.set('BLANK', ParentLayout);
LayoutMap.set('BLANK_LAYOUT', ParentLayout);
LayoutMap.set('CHAT_LAYOUT', ChatLayout);
LayoutMap.set('IFRAME', Iframe);

const defaultRootLayout = 'LAYOUT';

function normalizeRoutePath(path?: string) {
  return (path || '').replace('//', '/');
}

function isLayoutComponent(component?: string) {
  return !!component && LayoutMap.has(component);
}

function toNumber(value: string | number | undefined | null) {
  return Number(value || 0);
}

function buildRouteMeta(menuNode: AccessMenuNode) {
  return {
    title: menuNode.title,
    label: menuNode.title,
    icon: constantRouterIcon[menuNode.icon] || getIconRender(menuNode.icon) || null,
    type: menuNode.type,
    hidden: menuNode.meta?.hidden || false,
    noKeepAlive: !menuNode.meta?.keep_alive,
    affix: menuNode.meta?.affix || false,
    frameSrc: menuNode.meta?.frame_src || undefined,
    alwaysShow: menuNode.meta?.always_show || false,
    status: menuNode.status,
    isRoot: toNumber(menuNode.is_root) === 1,
    isFrame: toNumber(menuNode.is_frame) === 1,
  };
}

function buildRouteName(name: string, suffix: string) {
  return name ? `${name}${suffix}` : suffix;
}

/**
 * 将后端 MenuNode 转换为前端路由格式
 */
const transformMenuNodeToRoute = (
  menuNode: AccessMenuNode,
  parentPath = ''
): AppRouteRecordRaw | null => {
  // 构建完整路径
  const fullPath = normalizeRoutePath(
    parentPath && menuNode.path ? `${parentPath}/${menuNode.path}` : menuNode.path || ''
  );
  const meta = buildRouteMeta(menuNode);

  let component = menuNode.component || '';
  const isRootPage =
    toNumber(menuNode.type) === 2 &&
    toNumber(menuNode.pid) === 0 &&
    toNumber(menuNode.is_root) === 1;
  const componentIsLayout = isLayoutComponent(component);

  // 顶级页面菜单默认包后台布局。若需要指定非默认布局，请使用目录节点承载布局 key。
  if (isRootPage && !componentIsLayout) {
    const childPath = fullPath.startsWith('/') ? fullPath.slice(1) : fullPath;
    return {
      path: fullPath,
      name: buildRouteName(menuNode.name || menuNode.path || String(menuNode.id), 'Root'),
      component: defaultRootLayout,
      redirect: menuNode.redirect || undefined,
      meta,
      children: [
        {
          path: '',
          name: menuNode.name || childPath || '',
          component: component,
          meta: {
            ...meta,
            hidden: true,
          },
        },
      ],
    };
  }

  // 目录类型如果没有 component，默认使用 LAYOUT。
  if (toNumber(menuNode.type) === 1 && !component) {
    component = 'LAYOUT';
  }

  const route: AppRouteRecordRaw = {
    path: fullPath,
    name: menuNode.name || '',
    component: component,
    redirect: menuNode.redirect || undefined,
    meta,
  };

  // 处理子菜单
  if (menuNode.children && menuNode.children.length > 0) {
    const children = menuNode.children
      .map((child) => transformMenuNodeToRoute(child, fullPath))
      .filter((r): r is AppRouteRecordRaw => r !== null);

    if (children.length > 0) {
      route.children = children;

      // 目录类型：如果没有 redirect，默认跳转第一个子路由
      if (toNumber(menuNode.type) === 1 && !route.redirect && children[0].path) {
        route.redirect = children[0].path;
      }
    }
  }

  return route;
};

/**
 * 格式化 后端 结构信息并递归生成层级路由表
 * @deprecated 请使用 transformMenuTreeToRoute
 * @param routerMap
 * @param parent
 * @returns {*}
 */
export const routerGenerator = (routerMap, parent?): any[] => {
  return routerMap.map((item) => {
    const currentRouter: any = {
      // 路由地址 动态拼接生成如 /dashboard/workplace
      path: `${(parent && parent.path) || ''}/${item.path}`,
      // 路由名称，建议唯一
      name: item.name || '',
      // 该路由对应页面的 组件
      component: item.component,
      // meta: 页面标题, 菜单图标, 页面权限(供指令权限用，可去掉)
      meta: {
        ...item.meta,
        label: item.meta.title,
        icon: constantRouterIcon[item.meta.icon] || getIconRender(item.meta.icon) || null,
        permissions: item.meta.permissions || null,
      },
    };

    // 为了防止出现后端返回结果不规范，处理有可能出现拼接出两个 反斜杠
    currentRouter.path = currentRouter.path.replace('//', '/');
    // 重定向 ,菜单类型为目录默认默认跳转
    if (toNumber(item.meta.type) === 1) {
      if (item.redirect) {
        currentRouter.redirect = item.redirect;
      }
    }
    // 是否有子菜单，并递归处理
    if (item.children && item.children.length > 0) {
      //如果未定义 redirect 默认第一个子路由为 redirect
      if (toNumber(item.meta.type) === 1) {
        if (!item.redirect) {
          currentRouter.redirect = `${item.path}/${item.children[0].path}`;
        }
      }
      // Recursion
      currentRouter.children = routerGenerator(item.children, currentRouter);
    }

    return currentRouter;
  });
};

/**
 * 动态生成菜单
 */
export const generatorDynamicRouter = (): Promise<RouteRecordRaw[]> => {
  return new Promise((resolve, reject) => {
    getAccess()
      .then((access) => {
        // 转换 MenuNode[] 为路由格式
        const routes: AppRouteRecordRaw[] = [];

        // 处理菜单列表
        if (access.menus && access.menus.length > 0) {
          for (const menuNode of access.menus) {
            const route = transformMenuNodeToRoute(menuNode);
            if (route) {
              routes.push(route);
            }
          }
        }
        asyncImportRoute(routes);
        resolve(routes as RouteRecordRaw[]);
      })
      .catch((err) => {
        reject(err);
      });
  });
};

/**
 * 查找views中对应的组件文件
 * */
let viewsModules: Record<string, () => Promise<Recordable>>;
export const asyncImportRoute = (routes: AppRouteRecordRaw[] | undefined): void => {
  viewsModules = viewsModules || import.meta.glob('../views/**/*.{vue,tsx}') || {};
  if (!routes) return;
  routes.forEach((item) => {
    if (!item.component && item.meta?.frameSrc) {
      item.component = 'IFRAME';
    }
    const { component, name } = item;
    const { children } = item;
    if (component) {
      const layoutFound = LayoutMap.get(component as string);
      if (layoutFound) {
        item.component = layoutFound;
      } else {
        item.component = dynamicImport(viewsModules, component as string);
      }
    } else if (children && children.length > 0) {
      // 有子菜单的目录类型，使用 LAYOUT
      item.component = Layout;
    } else if (name) {
      item.component = ParentLayout;
    }
    if (children) {
      asyncImportRoute(children);
    }
  });
};

/**
 * 动态导入
 * */
export const dynamicImport = (
  modules: Record<string, () => Promise<Recordable>>,
  component: string
) => {
  const keys = Object.keys(modules);

  // 去除前导斜杠，标准化路径
  let normalizedComponent = component.startsWith('/') ? component.substring(1) : component;

  const legacyComponentMap: Record<string, string> = {
    'core/user/user': 'core/user/index',
    'core/account/index': 'core/user/index',
  };
  normalizedComponent = legacyComponentMap[normalizedComponent] || normalizedComponent;

  const matchKeys = keys.filter((key) => {
    // 从 '../views/core/dict/index.vue' 提取 'core/dict/index'
    let k = key.replace('../views/', ''); // 注意：要替换 '../views/' 而不是 '../views'
    const lastIndex = k.lastIndexOf('.');
    k = k.substring(0, lastIndex);

    // 尝试精确匹配
    if (k === normalizedComponent) {
      return true;
    }

    // 尝试匹配 /path/name -> /path/name/index
    if (k === `${normalizedComponent}/index`) {
      return true;
    }

    return false;
  });

  if (matchKeys?.length === 1) {
    const matchKey = matchKeys[0];
    return modules[matchKey];
  }
  if (matchKeys?.length > 1) {
    return;
  }
};

/**
 * 移除隐藏的菜单
 * @param menus
 */
export const removeHiddenMenus = (menus: any[]) => {
  const arr: any[] = [];
  for (let j = 0; j < menus.length; j++) {
    if (menus[j].meta?.hidden === true) {
      continue;
    }

    if (menus[j].children?.length > 0) {
      menus[j].children = removeHiddenMenus(menus[j].children);
      if (menus[j].children?.length === 0) {
        delete menus[j].children;
      }
    }
    arr.push(menus[j]);
  }
  return arr;
};
