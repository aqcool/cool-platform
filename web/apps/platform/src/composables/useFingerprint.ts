/**
 * useFingerprint - 浏览器指纹收集 composable
 *
 * 采集 canvas / WebGL / 硬件 / 环境 等多维度信息，生成稳定的设备标识字符串。
 * 结果会缓存于 localStorage，后续调用直接返回缓存值，避免重复计算。
 *
 * 精度覆盖场景：
 *  - 换 IP（常见：移动网络切换）→ 仍识别为同一设备 ✓
 *  - 换浏览器 → 视为不同设备 ✓
 *  - 无痕模式 → 每次生成，但在同一会话内稳定 ✓
 */

import { ref } from 'vue';

const CACHE_KEY = 'cp_device_fp';
const CACHE_VERSION = 'v1';

/** 简单的非加密哈希（djb2 变体），将字符串压缩为 hex */
function hashString(str: string): string {
  let h1 = 0xdeadbeef;
  let h2 = 0x41c6ce57;
  for (let i = 0; i < str.length; i++) {
    const ch = str.charCodeAt(i);
    h1 = Math.imul(h1 ^ ch, 2654435761);
    h2 = Math.imul(h2 ^ ch, 1597334677);
  }
  h1 = Math.imul(h1 ^ (h1 >>> 16), 2246822507) ^ Math.imul(h2 ^ (h2 >>> 13), 3266489909);
  h2 = Math.imul(h2 ^ (h2 >>> 16), 2246822507) ^ Math.imul(h1 ^ (h1 >>> 13), 3266489909);
  const hi = (h2 >>> 0).toString(16).padStart(8, '0');
  const lo = (h1 >>> 0).toString(16).padStart(8, '0');
  return hi + lo;
}

/** Canvas 指纹：绘制固定内容后取 dataURL 的哈希 */
function getCanvasFingerprint(): string {
  try {
    const canvas = document.createElement('canvas');
    canvas.width = 240;
    canvas.height = 60;
    const ctx = canvas.getContext('2d');
    if (!ctx) return 'no-canvas';

    // 绘制文字：不同字体渲染引擎 / 抗锯齿算法会产生细微差异
    ctx.textBaseline = 'top';
    ctx.font = '14px Arial, sans-serif';
    ctx.fillStyle = '#f60';
    ctx.fillRect(125, 1, 62, 20);
    ctx.fillStyle = '#069';
    ctx.fillText('cool-platform 🚀', 2, 15);
    ctx.fillStyle = 'rgba(102,204,0,0.7)';
    ctx.fillText('cool-platform 🚀', 4, 17);

    // WebGL 文字叠加
    ctx.font = "bold 18px 'Times New Roman'";
    ctx.fillStyle = 'rgb(0,100,200)';
    ctx.strokeStyle = 'rgb(200,0,100)';
    ctx.fillText('FINGERPRINT', 10, 38);

    return hashString(canvas.toDataURL());
  } catch {
    return 'canvas-error';
  }
}

/** WebGL 指纹：GPU 渲染器 + 厂商信息 */
function getWebGLFingerprint(): string {
  try {
    const canvas = document.createElement('canvas');
    const gl = canvas.getContext('webgl') as WebGLRenderingContext | null
      ?? canvas.getContext('experimental-webgl') as WebGLRenderingContext | null;
    if (!gl) return 'no-webgl';

    const ext = gl.getExtension('WEBGL_debug_renderer_info');
    const renderer = ext ? gl.getParameter(ext.UNMASKED_RENDERER_WEBGL) : gl.getParameter(gl.RENDERER);
    const vendor = ext ? gl.getParameter(ext.UNMASKED_VENDOR_WEBGL) : gl.getParameter(gl.VENDOR);
    return hashString(`${vendor}::${renderer}`);
  } catch {
    return 'webgl-error';
  }
}

/** 音频指纹：通过 OscillatorNode 输出特征值 */
async function getAudioFingerprint(): Promise<string> {
  try {
    const AudioContext = window.AudioContext || (window as any).webkitAudioContext;
    if (!AudioContext) return 'no-audio';
    if (!window.AudioWorkletNode) return 'no-audio-worklet';

    const ctx = new AudioContext();
    if (!ctx.audioWorklet) {
      await ctx.close().catch(() => { /* ignore */ });
      return 'no-audio-worklet';
    }

    let workletUrl: string | null = null;

    return await new Promise<string>((resolve) => {
      // 确保只处理一次，避免重复回调导致重复 close
      let settled = false;
      let oscillator: OscillatorNode | null = null;
      let workletNode: AudioWorkletNode | null = null;
      let gain: GainNode | null = null;
      let timeoutId: ReturnType<typeof setTimeout> | null = null;

      const settle = (value: string) => {
        if (settled) return;
        settled = true;
        if (timeoutId) clearTimeout(timeoutId);
        try { oscillator?.disconnect(); } catch { /* ignore */ }
        try { workletNode?.disconnect(); } catch { /* ignore */ }
        try { gain?.disconnect(); } catch { /* ignore */ }
        if (workletUrl) {
          URL.revokeObjectURL(workletUrl);
          workletUrl = null;
        }
        // 仅在 running 状态时关闭，避免 InvalidStateError
        if (ctx.state !== 'closed') {
          ctx.close().catch(() => { /* ignore */ });
        }
        resolve(value);
      };

      try {
        const workletCode = `
          class FingerprintProcessor extends AudioWorkletProcessor {
            constructor() {
              super();
              this.done = false;
            }

            process(inputs) {
              if (this.done) return false;
              const input = inputs[0] && inputs[0][0];
              if (!input) return true;

              let sum = 0;
              for (let i = 0; i < input.length; i++) {
                sum += Math.abs(input[i]);
              }
              this.done = true;
              this.port.postMessage(sum.toString());
              return false;
            }
          }

          registerProcessor('fingerprint-processor', FingerprintProcessor);
        `;

        const blob = new Blob([workletCode], { type: 'application/javascript' });
        workletUrl = URL.createObjectURL(blob);

        ctx.audioWorklet.addModule(workletUrl).then(() => {
          oscillator = ctx.createOscillator();
          workletNode = new AudioWorkletNode(ctx, 'fingerprint-processor', {
            numberOfInputs: 1,
            numberOfOutputs: 1,
            outputChannelCount: [1],
          });
          gain = ctx.createGain();

          oscillator.type = 'triangle';
          oscillator.frequency.setValueAtTime(10000, ctx.currentTime);
          gain.gain.setValueAtTime(0, ctx.currentTime); // 静音

          oscillator.connect(workletNode);
          workletNode.connect(gain);
          gain.connect(ctx.destination);

          workletNode.port.addEventListener('message', (event: MessageEvent<string>) => {
            settle(hashString(event.data));
          });
          workletNode.port.addEventListener('messageerror', () => settle('audio-worklet-message-error'));
          workletNode.port.start();

          oscillator.start(0);
        }).catch(() => {
          settle('audio-worklet-setup-error');
        });

        // 超时保底：5 秒后仍未回调则返回 fallback
        timeoutId = setTimeout(() => settle('audio-timeout'), 5000);
      } catch {
        settle('audio-setup-error');
      }
    });
  } catch {
    return 'audio-error';
  }
}

/** 收集所有指纹维度 */
async function collectComponents(): Promise<Record<string, string>> {
  const nav = navigator;
  const scr = screen;

  const components: Record<string, string> = {
    // 浏览器环境
    userAgent:         nav.userAgent,
    language:          nav.language || '',
    languages:         (nav.languages || []).join(','),
    platform:          nav.platform || '',
    cookieEnabled:     String(nav.cookieEnabled),
    doNotTrack:        nav.doNotTrack || 'unspecified',

    // 硬件
    hardwareConcurrency: String(nav.hardwareConcurrency || 0),
    deviceMemory:      String((nav as any).deviceMemory || 0),
    maxTouchPoints:    String(nav.maxTouchPoints || 0),

    // 屏幕
    screenWidth:       String(scr.width),
    screenHeight:      String(scr.height),
    screenDepth:       String(scr.colorDepth),
    devicePixelRatio:  String(window.devicePixelRatio || 1),

    // 时区
    timezone:          Intl.DateTimeFormat().resolvedOptions().timeZone || '',
    timezoneOffset:    String(new Date().getTimezoneOffset()),

    // 渲染
    canvas:            getCanvasFingerprint(),
    webgl:             getWebGLFingerprint(),
  };

  // 音频（异步）
  components.audio = await getAudioFingerprint();

  return components;
}

/** 从缓存读取指纹 */
function readCache(): string | null {
  try {
    const raw = localStorage.getItem(CACHE_KEY);
    if (!raw) return null;
    const { version, value } = JSON.parse(raw);
    if (version !== CACHE_VERSION) return null;
    return value as string;
  } catch {
    return null;
  }
}

/** 写入缓存 */
function writeCache(fp: string): void {
  try {
    localStorage.setItem(CACHE_KEY, JSON.stringify({ version: CACHE_VERSION, value: fp }));
  } catch {
    // 隐私模式下 localStorage 可能不可用，忽略
  }
}

// 模块级单例 promise，防止页面内多次并发采集
let _collectPromise: Promise<string> | null = null;

/** 采集并返回浏览器指纹（16 字符 hex），结果跨调用缓存 */
export async function collectFingerprint(): Promise<string> {
  // 优先从 localStorage 缓存读取
  const cached = readCache();
  if (cached) return cached;

  // 防并发：如果已在采集中，等待同一个 promise
  if (_collectPromise) return _collectPromise;

  _collectPromise = collectComponents().then((components) => {
    const raw = Object.entries(components)
      .toSorted(([a], [b]) => a.localeCompare(b))
      .map(([k, v]) => `${k}:${v}`)
      .join('|');
    const fp = hashString(raw);
    writeCache(fp);
    return fp;
  }).finally(() => {
    _collectPromise = null;
  });

  return _collectPromise;
}

// -------- Vue Composable 封装 --------

const _fingerprint = ref<string>('');
let _initiated = false;

/**
 * useFingerprint - 在组件中使用浏览器指纹
 *
 * @example
 * const { fingerprint, ready } = useFingerprint()
 * // fingerprint.value 在 ready.value === true 后有效
 */
export function useFingerprint() {
  const ready = ref(false);

  if (!_initiated) {
    _initiated = true;
    collectFingerprint().then((fp) => {
      _fingerprint.value = fp;
      ready.value = true;
    });
  } else if (_fingerprint.value) {
    ready.value = true;
  } else {
    // 已启动但尚未完成，等待
    collectFingerprint().then((fp) => {
      _fingerprint.value = fp;
      ready.value = true;
    });
  }

  return {
    fingerprint: _fingerprint,
    ready,
    /** 等待指纹就绪后返回值，兼容非响应式场景 */
    getFingerprint: () => collectFingerprint(),
  };
}
