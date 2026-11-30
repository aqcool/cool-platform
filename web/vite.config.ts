import type { UserConfig, ConfigEnv, Plugin, ProxyOptions } from 'vite';
import { loadEnv } from 'vite';
import { resolve } from 'path';
import fs from 'fs-extra';
import Components from 'unplugin-vue-components/vite';
import AutoImport from 'unplugin-auto-import/vite';
import vue from '@vitejs/plugin-vue';
import vueJsx from '@vitejs/plugin-vue-jsx';
import { createHtmlPlugin } from 'vite-plugin-html';
import Oxc from 'unplugin-oxc/vite';
import tailwindcss from '@tailwindcss/vite';

const GLOB_CONFIG_FILE_NAME = 'app.config.js';

type ProxyList = [string, string][];

/** 开发环境 API 代理：各微服务统一走服务前缀路径。 */
function createDevApiProxy(storageTarget: string): ProxyList {
  return [
    ['/core/v1', 'http://127.0.0.1:8080'],
    ['/mindcore/v1', 'http://127.0.0.1:8080'],
    ['/message/v1', 'http://127.0.0.1:8080'],
    ['/storage/v1', 'http://127.0.0.1:8080'],
    ['/cool-platform-storage', storageTarget],
    ['/.well-known', 'http://127.0.0.1:8080'],
    ['/oauth', 'http://127.0.0.1:8080'],
    ['/socket.io', 'http://127.0.0.1:8080'],
  ];
}

function wrapperEnv(envConf: Record<string, string>): ViteEnv {
  const ret: any = {};
  for (const envName of Object.keys(envConf)) {
    let realName: string | boolean | number = envConf[envName].replace(/\\n/g, '\n');
    realName = realName === 'true' ? true : realName === 'false' ? false : realName;
    if (envName === 'VITE_PORT') realName = Number(realName);
    ret[envName] = realName;
  }
  return ret;
}

function createProxy(list: ProxyList = []) {
  const ret: Record<string, ProxyOptions> = {};
  const directServicePorts: Record<string, string> = {
    core: '8300',
    mindcore: '8400',
    message: '8500',
    storage: '8103',
  };
  for (const [prefix, target] of list) {
    const servicePrefix = prefix.match(/^\/(core|mindcore|message|storage)\/v1$/)?.[1];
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
       * 浏览器地址栏刷新/直达会带 Accept: text/html，应返回 index.html 而非转发到 Gateway。
       */
      bypass(req) {
        const accept = req.headers.accept ?? '';
        if (accept.includes('text/html')) {
          return '/index.html';
        }
      },
    };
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

function getConfigFileName(env: Record<string, any>) {
  return `__PRODUCTION__${env.VITE_GLOB_APP_SHORT_NAME || '__APP'}__CONF__`
    .toUpperCase()
    .replace(/\s/g, '');
}

function configHtmlPlugin(env: ViteEnv, isBuild: boolean) {
  const { VITE_GLOB_APP_TITLE, VITE_PUBLIC_PATH } = env;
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

type PluginOption = Plugin | Plugin[];

function createBuildConfigPlugin(): PluginOption {
  return {
    name: 'build-config',
    apply: 'build',
    closeBundle: async () => {
      const envConfig = getEnvConfig();
      if (Object.keys(envConfig).length === 0) return;

      const configFileName = getConfigFileName(envConfig);
      const windowConf = `window.${configFileName}`;
      const configStr = `${windowConf}=${JSON.stringify(envConfig)};Object.freeze(${windowConf});Object.defineProperty(window,"${configFileName}",{configurable:false,writable:false});`;

      await fs.ensureDir('dist');
      fs.writeFileSync(`dist/${GLOB_CONFIG_FILE_NAME}`, configStr);
      console.log(`✨ configuration file: dist/${GLOB_CONFIG_FILE_NAME}`);
    },
  };
}

function getEnvConfig(match = 'VITE_GLOB_', confFiles = ['.env', '.env.production']) {
  const envConfig: Record<string, string> = {};
  for (const file of confFiles) {
    try {
      const filePath = resolve(process.cwd(), file);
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
  return Object.fromEntries(Object.entries(envConfig).filter(([k]) => k.startsWith(match)));
}

function createVitePlugins(viteEnv: ViteEnv, isBuild: boolean) {
  return [
    vue(),
    vueJsx(),
    tailwindcss(),
    Oxc(),
    Components({
      dts: true,
      resolvers: [],
    }),
    AutoImport({
      imports: [
        'vue',
        'vue-router',
        {
          '@/locale/index': ['t'],
        },
      ],
      dts: 'auto-imports.d.ts',
    }),
    configHtmlPlugin(viteEnv, isBuild),
    ...(isBuild ? [createBuildConfigPlugin()] : []),
  ];
}

export default ({ command, mode }: ConfigEnv): UserConfig => {
  const viteEnv = wrapperEnv(loadEnv(mode, process.cwd()));
  const { VITE_PUBLIC_PATH, VITE_PORT, VITE_DROP_CONSOLE, VITE_STORAGE_PROXY_TARGET } = viteEnv;
  const isBuild = command === 'build';
  const devApiProxy = createDevApiProxy(VITE_STORAGE_PROXY_TARGET || 'http://127.0.0.1:9000');

  return {
    base: VITE_PUBLIC_PATH,
    resolve: {
      tsconfigPaths: true,
      alias: [
        { find: '@', replacement: resolve(process.cwd(), 'src') },
        { find: '/#/', replacement: resolve(process.cwd(), 'types') },
        // engine.io-client@6.6.6 同时声明了 exports 和 browser(map) 字段，exports 生效时
        // browser 对 .node.js 子文件的重定向失效，导致 Node 代码(process.nextTick/fs/
        // child_process)打进浏览器 bundle。直接 alias 到预构建的浏览器 ESM bundle 绕开此问题。
        // 参考：https://socket.io/docs/v4/client-with-bundlers/
        { find: /^engine\.io-client$/, replacement: 'engine.io-client/dist/engine.io.esm.min.js' },
      ],
      dedupe: ['vue', 'prosemirror-model'],
    },
    plugins: createVitePlugins(viteEnv, isBuild),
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
          minify: { compress: { dropConsole: VITE_DROP_CONSOLE, dropDebugger: VITE_DROP_CONSOLE } },
          manualChunks(id: string) {
            if (id.includes('@tiptap/')) return 'vendor-tiptap';
            if (id.includes('/node_modules/d3') || id.includes('/d3-')) return 'vendor-d3';
            if (id.includes('/node_modules/ai/') || id.includes('/node_modules/ai@'))
              return 'vendor-ai';
            if (id.includes('codemirror') || id.includes('@codemirror/'))
              return 'vendor-codemirror';
            if (id.includes('/shiki/') || id.includes('@shikijs/')) return 'vendor-shiki';
            if (
              id.includes('/node_modules/vue/') ||
              id.includes('/node_modules/vue-router/') ||
              id.includes('/node_modules/pinia/')
            )
              return 'vendor-vue';
          },
        },
      },
    },
  };
};
