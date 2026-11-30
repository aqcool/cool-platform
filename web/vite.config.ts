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

/** 开发环境 API 代理：各微服务统一走 /{service}/v1，避免与 SPA 页面路由冲突 */
const DEV_API_PROXY: ProxyList = [
  ['/v1', 'http://localhost:8888'],
  ['/core/v1', 'http://localhost:8888'],
  ['/mindcore/v1', 'http://localhost:8888'],
  ['/message/v1', 'http://localhost:8888'],
  ['/storage/v1', 'http://localhost:8888'],
  ['/atlas/v1', 'http://localhost:8888'],
  ['/.well-known', 'http://localhost:8888'],
  ['/oauth', 'http://localhost:8888'],
  ['/saml', 'http://localhost:8888'],
  ['/connection', 'http://localhost:8009'],
];

function wrapperEnv(envConf: Record<string, string>): ViteEnv {
  const ret: any = {};
  for (const envName of Object.keys(envConf)) {
    let realName: string | boolean | number = envConf[envName].replace(/\\n/g, '\n');
    realName = realName === 'true' ? true : realName === 'false' ? false : realName;
    if (envName === 'VITE_PORT') realName = Number(realName);
    if (envName === 'VITE_PROXY') {
      try { realName = JSON.parse(realName as string); } catch {}
    }
    ret[envName] = realName;
  }
  return ret;
}

function createProxy(list: ProxyList = []) {
  const ret: Record<string, ProxyOptions> = {};
  for (const [prefix, target] of list) {
    ret[prefix] = {
      target,
      changeOrigin: true,
      ws: true,
      secure: target.startsWith('https://') ? false : undefined,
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

function getConfigFileName(env: Record<string, any>) {
  return `__PRODUCTION__${env.VITE_GLOB_APP_SHORT_NAME || '__APP'}__CONF__`.toUpperCase().replace(/\s/g, '');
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
  const { VITE_PUBLIC_PATH, VITE_PORT, VITE_PROXY, VITE_DROP_CONSOLE } = viteEnv;
  const isBuild = command === 'build';
  const devProxy = Array.isArray(VITE_PROXY) && VITE_PROXY.length > 0 ? VITE_PROXY : DEV_API_PROXY;

  return {
    base: VITE_PUBLIC_PATH,
    resolve: {
      tsconfigPaths: true,
      alias: [
        { find: '@', replacement: resolve(process.cwd(), 'src') },
        { find: '/#/', replacement: resolve(process.cwd(), 'types') },
      ],
      dedupe: ['vue'],
    },
    plugins: createVitePlugins(viteEnv, isBuild),
    define: {
      __VUE_OPTIONS_API__: false,
      __VUE_PROD_DEVTOOLS__: false,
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
      proxy: createProxy(isBuild ? [] : devProxy),
    },
    optimizeDeps: {
      include: [
        '@vueuse/core',
        'lodash-es',
        'date-fns',
        'pinia',
        'vue-i18n',
        'axios',
      ],
      exclude: ['alova', 'alova/client', 'alova/fetch', 'alova/vue'],
    },
    build: {
      target: 'es2020',
      cssTarget: 'chrome80',
      chunkSizeWarningLimit: 2000,
      esbuild: {
        drop: VITE_DROP_CONSOLE ? ['console', 'debugger'] : [],
      },
      rollupOptions: {
        output: {
          manualChunks(id: string) {
            if (id.includes('@tiptap/')) return 'vendor-tiptap';
            if (id.includes('/echarts/') || id.includes('/zrender/')) return 'vendor-echarts';
            if (id.includes('/node_modules/d3') || id.includes('/d3-')) return 'vendor-d3';
            if (id.includes('/node_modules/ai/') || id.includes('/node_modules/ai@')) return 'vendor-ai';
            if (id.includes('yjs') || id.includes('y-protocols')) return 'vendor-yjs';
            if (id.includes('codemirror') || id.includes('@codemirror/')) return 'vendor-codemirror';
            if (id.includes('/shiki/') || id.includes('@shikijs/')) return 'vendor-shiki';
            if (
              id.includes('/node_modules/vue/') ||
              id.includes('/node_modules/vue-router/') ||
              id.includes('/node_modules/pinia/')
            ) return 'vendor-vue';
          },
        },
      },
    },
  };
};
