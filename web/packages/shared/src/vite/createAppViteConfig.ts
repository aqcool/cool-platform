import type { UserConfig, ConfigEnv, Plugin, ProxyOptions } from 'vite';
import { loadEnv } from 'vite';
import { resolve } from 'node:path';
import fs from 'fs-extra';
import Components from 'unplugin-vue-components/vite';
import AutoImport from 'unplugin-auto-import/vite';
import vue from '@vitejs/plugin-vue';
import vueJsx from '@vitejs/plugin-vue-jsx';
import { createHtmlPlugin } from 'vite-plugin-html';
import Oxc from 'unplugin-oxc/vite';
import tailwindcss from '@tailwindcss/vite';

const GLOB_CONFIG_FILE_NAME = 'app.config.js';
const RUNTIME_APP_URL_KEYS = ['VITE_PLATFORM_URL', 'VITE_MINDCORE_URL', 'VITE_LICENSE_URL'] as const;

type ProxyList = [string, string][];

export interface AppViteConfigOptions {
  /** 应用根目录（通常传入 import.meta.dirname 或 process.cwd()） */
  appDir: string;
  /** 额外的 manualChunks 规则 */
  extraManualChunks?: (id: string) => string | undefined;
}

function createDevApiProxy(): ProxyList {
  return [
    ['/v1', 'http://127.0.0.1:8080'],
    ['/mindcore/v1', 'http://127.0.0.1:8080'],
    ['/license/v1', 'http://127.0.0.1:8080'],
    ['/.well-known', 'http://127.0.0.1:8080'],
    ['/oauth', 'http://127.0.0.1:8080'],
  ];
}

function wrapperEnv(envConf: Record<string, string>): Record<string, any> {
  const ret: Record<string, any> = {};
  for (const envName of Object.keys(envConf)) {
    let realName: string | boolean | number = envConf[envName].replace(/\\n/g, '\n');
    realName = realName === 'true' ? true : realName === 'false' ? false : realName;
    if (envName === 'VITE_PORT') realName = Number(realName);
    ret[envName] = realName;
  }
  return ret;
}

function targetPort(target: string): string {
  try {
    return new URL(target).port;
  } catch {
    return '';
  }
}

function createProxy(list: ProxyList = []) {
  const ret: Record<string, ProxyOptions> = {};
  const directServicePorts: Record<string, string> = {
    mindcore: '8400',
  };
  for (const [prefix, target] of list) {
    const servicePrefix = prefix.match(/^\/(mindcore)\/v1$/)?.[1];
    const isDirectServiceTarget =
      !!servicePrefix && targetPort(target) === directServicePorts[servicePrefix];
    ret[prefix] = {
      target,
      changeOrigin: true,
      ws: true,
      timeout: 180000,
      proxyTimeout: 180000,
      secure: target.startsWith('https://') ? false : undefined,
      rewrite: isDirectServiceTarget
        ? (path) => path.replace(new RegExp(`^/${servicePrefix}/v1`), '/v1')
        : undefined,
      /**
       * SPA 路由与 API 前缀冲突时的兜底：
       * 浏览器地址栏刷新/直达会带 Accept: text/html，应返回 index.html 而非转发到 Gateway；
       * 但 OIDC /oauth/authorize、/oauth/logout 与 /.well-known 协议端点必须直达后端（支持 302 静默单点登录）。
       */
      bypass(req) {
        const url = req.url ?? '';
        if (
          url.startsWith('/oauth/authorize') ||
          url.startsWith('/oauth/logout') ||
          url.startsWith('/.well-known/')
        ) {
          return;
        }
        const accept = req.headers.accept ?? '';
        if (accept.includes('text/html')) {
          return '/index.html';
        }
      },
    };
  }
  return ret;
}

function getConfigFileName(env: Record<string, any>) {
  return `__PRODUCTION__${env.VITE_GLOB_APP_SHORT_NAME || '__APP'}__CONF__`
    .toUpperCase()
    .replace(/\s/g, '');
}

function configHtmlPlugin(env: Record<string, any>, isBuild: boolean) {
  const { VITE_GLOB_APP_TITLE, VITE_PUBLIC_PATH = '/' } = env;
  const path = VITE_PUBLIC_PATH.endsWith('/') ? VITE_PUBLIC_PATH : `${VITE_PUBLIC_PATH}/`;
  const getAppConfigSrc = () => `${path || '/'}${GLOB_CONFIG_FILE_NAME}?v=${Date.now()}`;

  return createHtmlPlugin({
    minify: isBuild,
    inject: {
      data: {
        title: VITE_GLOB_APP_TITLE,
      },
      tags: isBuild
        ? [
            {
              tag: 'script',
              attrs: {
                src: getAppConfigSrc(),
              },
            },
          ]
        : [],
    },
  });
}

function getEnvConfig(
  appDir: string,
  match = 'VITE_GLOB_',
  confFiles = ['.env', '.env.production', '.env.production.local']
) {
  const envConfig: Record<string, string> = {};
  for (const file of confFiles) {
    try {
      const filePath = resolve(appDir, file);
      if (!fs.existsSync(filePath)) continue;
      const content = fs.readFileSync(filePath, 'utf-8');
      for (const line of content.split('\n')) {
        const trimmed = line.trim();
        if (!trimmed || trimmed.startsWith('#')) continue;
        const [key, ...values] = trimmed.split('=');
        if (key && values.length) envConfig[key.trim()] = values.join('=').trim();
      }
    } catch {}
  }

  for (const [key, value] of Object.entries(process.env)) {
    if (typeof value !== 'string') continue;
    if (
      key.startsWith(match) ||
      (RUNTIME_APP_URL_KEYS as readonly string[]).includes(key)
    ) {
      envConfig[key] = value;
    }
  }

  const runtimeConfig: Record<string, string> = Object.fromEntries(
    Object.entries(envConfig).filter(([k]) => k.startsWith(match))
  );
  for (const key of RUNTIME_APP_URL_KEYS) {
    runtimeConfig[key] = envConfig[key] ?? '';
  }
  return runtimeConfig;
}

function createBuildConfigPlugin(appDir: string): Plugin {
  return {
    name: 'build-config',
    apply: 'build',
    closeBundle: async () => {
      const envConfig = getEnvConfig(appDir);
      if (Object.keys(envConfig).length === 0) return;

      const configFileName = getConfigFileName(envConfig);
      const windowConf = `window.${configFileName}`;
      const configStr = `${windowConf}=${JSON.stringify(envConfig)};Object.freeze(${windowConf});Object.defineProperty(window,"${configFileName}",{configurable:false,writable:false});`;

      const distDir = resolve(appDir, 'dist');
      await fs.ensureDir(distDir);
      fs.writeFileSync(resolve(distDir, GLOB_CONFIG_FILE_NAME), configStr);
      console.log(`✨ configuration file: ${distDir}/${GLOB_CONFIG_FILE_NAME}`);
    },
  };
}

/**
 * 生成各独立前端 App 复用的 Vite 配置，统一代理、Tailwind、AutoImport、去重与构建产物规范。
 */
export function createAppViteConfig(options: AppViteConfigOptions) {
  const { appDir, extraManualChunks } = options;

  return ({ command, mode }: ConfigEnv): UserConfig => {
    const viteEnv = wrapperEnv(loadEnv(mode, appDir));
    const {
      VITE_PUBLIC_PATH = '/',
      VITE_PORT,
      VITE_DROP_CONSOLE,
    } = viteEnv;
    const isBuild = command === 'build';
    const devApiProxy = createDevApiProxy();

    return {
      root: appDir,
      base: VITE_PUBLIC_PATH,
      resolve: {
        tsconfigPaths: true,
        alias: [
          { find: '@', replacement: resolve(appDir, 'src') },
        ],
        dedupe: ['vue', 'pinia', 'vue-router', 'prosemirror-model'],
      },
      plugins: [
        vue(),
        vueJsx(),
        tailwindcss(),
        Oxc(),
        Components({
          dts: resolve(appDir, 'components.d.ts'),
          resolvers: [],
        }),
        AutoImport({
          imports: [
            'vue',
            'vue-router',
            {
              '@cool/shared/locale/index': ['t'],
            },
          ],
          dts: resolve(appDir, 'auto-imports.d.ts'),
        }),
        configHtmlPlugin(viteEnv, isBuild),
        ...(isBuild ? [createBuildConfigPlugin(appDir)] : []),
      ],
      define: {
        __VUE_OPTIONS_API__: false,
        __VUE_PROD_DEVTOOLS__: false,
        'process.env.NODE_ENV': JSON.stringify(mode),
      },
      css: {
        preprocessorOptions: {
          less: {
            modifyVars: {},
            javascriptEnabled: true,
          },
        },
      },
      server: {
        host: true,
        port: VITE_PORT,
        proxy: createProxy(isBuild ? [] : devApiProxy),
      },
      optimizeDeps: {
        include: ['@vueuse/core', 'lodash-es', 'date-fns', 'pinia', 'vue-i18n'],
        exclude: ['alova', 'alova/client', 'alova/fetch', 'alova/vue'],
      },
      build: {
        target: 'es2020',
        cssTarget: 'chrome80',
        chunkSizeWarningLimit: 2000,
        rollupOptions: {
          output: {
            minify: {
              compress: { dropConsole: Boolean(VITE_DROP_CONSOLE), dropDebugger: Boolean(VITE_DROP_CONSOLE) },
            },
            manualChunks(id: string) {
              const custom = extraManualChunks?.(id);
              if (custom) return custom;
              if (
                id.includes('/node_modules/vue/') ||
                id.includes('/node_modules/vue-router/') ||
                id.includes('/node_modules/pinia/')
              ) {
                return 'vendor-vue';
              }
            },
          },
        },
      },
    };
  };
}
