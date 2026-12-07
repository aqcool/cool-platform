import { App } from 'vue';

import { permission } from '../directives/permission';
import debounce from '../directives/debounce';
import draggable from '../directives/draggable';

/**
 * 注册全局自定义指令
 * @param app
 */
export function setupDirectives(app: App) {
  // 权限控制指令
  app.directive('permission', permission);
  // 防抖指令
  app.directive('debounce', debounce);
  // 拖拽指令
  app.directive('draggable', draggable);
}
