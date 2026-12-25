<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref } from 'vue';

const canvasRef = ref<HTMLCanvasElement | null>(null);

let gl: WebGLRenderingContext | null = null;
let rafId = 0;
let resizeObserver: ResizeObserver | null = null;
let themeObserver: MutationObserver | null = null;
let intersectionObserver: IntersectionObserver | null = null;
let isVisible = true;
let isDark = false;
let startTime = 0;

// Smoothly interpolated normalized pointer (0..1)
const targetMouse = { x: 0.5, y: 0.5 };
const smoothMouse = { x: 0.5, y: 0.5 };

let uTimeLoc: WebGLUniformLocation | null = null;
let uResLoc: WebGLUniformLocation | null = null;
let uMouseLoc: WebGLUniformLocation | null = null;
let uDarkLoc: WebGLUniformLocation | null = null;

const VERT_SRC = `
attribute vec2 a_pos;
void main() {
  gl_Position = vec4(a_pos, 0.0, 1.0);
}
`;

// Inspira-style organic Silk Cloth Wave Shader tuned to Warm Sand (#F7F6F3) & Amber (#B45309)
const FRAG_SRC = `
precision highp float;

uniform float u_time;
uniform vec2 u_res;
uniform vec2 u_mouse;
uniform float u_dark;

float hash(vec2 p) {
  return fract(sin(dot(p, vec2(127.1, 311.7))) * 43758.5453123);
}

float noise(vec2 p) {
  vec2 i = floor(p);
  vec2 f = fract(p);
  vec2 u = f * f * (3.0 - 2.0 * f);
  return mix(
    mix(hash(i + vec2(0.0, 0.0)), hash(i + vec2(1.0, 0.0)), u.x),
    mix(hash(i + vec2(0.0, 1.0)), hash(i + vec2(1.0, 1.0)), u.x),
    u.y
  );
}

void main() {
  vec2 uv = gl_FragCoord.xy / u_res.xy;
  vec2 aspect = vec2(u_res.x / max(u_res.y, 1.0), 1.0);
  vec2 p = (uv - 0.5) * aspect * 2.1;

  // Subtle pointer influence
  vec2 m = (u_mouse - 0.5) * aspect * 1.4;
  float dist = length(p - m);
  float ripple = exp(-dist * 1.8) * 0.22;

  float t = u_time * 0.22;

  // Flowing silk domain-warped folds
  vec2 q = p;
  q.x += 0.35 * sin(q.y * 2.1 + t * 1.15) + ripple * (p.x - m.x);
  q.y += 0.30 * cos(q.x * 1.8 - t * 0.95) + ripple * (p.y - m.y);

  float n1 = noise(q * 1.7 + vec2(t * 0.4, -t * 0.25));
  float n2 = noise(q * 3.1 - vec2(t * 0.3, t * 0.35) + n1 * 1.2);
  float silk = sin(q.x * 3.2 + q.y * 2.0 + n1 * 3.6 + n2 * 2.2 - t * 1.4);
  float fold = 0.5 + 0.5 * silk;
  float sheen = pow(clamp(fold, 0.0, 1.0), 3.2);

  // Concentrate silk wave gracefully through the middle-right & center, fading smoothly into canvas at edges
  float bandMask = smoothstep(0.0, 0.32, uv.y) * smoothstep(1.0, 0.58, uv.y);
  float edgeFade = smoothstep(0.0, 0.14, uv.x) * smoothstep(1.0, 0.86, uv.x);
  float mask = clamp(bandMask * edgeFade * 0.88 + 0.12, 0.0, 1.0);

  // Light Mode: Warm Alabaster (#F7F6F3) + Champagne Sand (#EFE4D4) + Soft Amber Gold (#D97706 / #B45309)
  vec3 lightBase = vec3(0.9686, 0.9647, 0.9529);
  vec3 lightChampagne = vec3(0.937, 0.894, 0.831);
  vec3 lightAmber = vec3(0.82, 0.52, 0.24);
  vec3 lightCol = mix(lightBase, lightChampagne, fold * 0.72 * mask);
  lightCol = mix(lightCol, lightAmber, sheen * 0.16 * mask + ripple * 0.18);

  // Dark Mode: Warm Obsidian (#100E0C) + Deep Bronze (#241B14) + Luminous Amber (#D97706)
  vec3 darkBase = vec3(0.0627, 0.0549, 0.0471);
  vec3 darkBronze = vec3(0.165, 0.118, 0.082);
  vec3 darkAmber = vec3(0.86, 0.54, 0.12);
  vec3 darkCol = mix(darkBase, darkBronze, fold * 0.78 * mask);
  darkCol = mix(darkCol, darkAmber, sheen * 0.22 * mask + ripple * 0.22);

  vec3 finalCol = mix(lightCol, darkCol, u_dark);

  // Soft top & bottom seamless fade into exact page canvas
  vec3 canvasCol = mix(lightBase, darkBase, u_dark);
  float verticalEdge = smoothstep(0.0, 0.16, uv.y) * smoothstep(1.0, 0.82, uv.y);
  finalCol = mix(canvasCol, finalCol, verticalEdge);

  gl_FragColor = vec4(finalCol, 1.0);
}
`;

function syncTheme() {
  isDark = document.documentElement.classList.contains('dark');
}

function compileShader(context: WebGLRenderingContext, type: number, source: string) {
  const shader = context.createShader(type);
  if (!shader) return null;
  context.shaderSource(shader, source);
  context.compileShader(shader);
  if (!context.getShaderParameter(shader, context.COMPILE_STATUS)) {
    context.deleteShader(shader);
    return null;
  }
  return shader;
}

function initWebGL() {
  const canvas = canvasRef.value;
  if (!canvas) return false;

  const context = canvas.getContext('webgl', {
    alpha: false,
    antialias: false,
    powerPreference: 'low-power',
  });
  if (!context) return false;
  gl = context;

  const vs = compileShader(gl, gl.VERTEX_SHADER, VERT_SRC);
  const fs = compileShader(gl, gl.FRAGMENT_SHADER, FRAG_SRC);
  if (!vs || !fs) return false;

  const program = gl.createProgram();
  if (!program) return false;
  gl.attachShader(program, vs);
  gl.attachShader(program, fs);
  gl.linkProgram(program);
  if (!gl.getProgramParameter(program, gl.LINK_STATUS)) return false;

  gl.useProgram(program);

  const buf = gl.createBuffer();
  gl.bindBuffer(gl.ARRAY_BUFFER, buf);
  gl.bufferData(
    gl.ARRAY_BUFFER,
    new Float32Array([-1, -1, 1, -1, -1, 1, -1, 1, 1, -1, 1, 1]),
    gl.STATIC_DRAW
  );

  const posLoc = gl.getAttribLocation(program, 'a_pos');
  gl.enableVertexAttribArray(posLoc);
  gl.vertexAttribPointer(posLoc, 2, gl.FLOAT, false, 0, 0);

  uTimeLoc = gl.getUniformLocation(program, 'u_time');
  uResLoc = gl.getUniformLocation(program, 'u_res');
  uMouseLoc = gl.getUniformLocation(program, 'u_mouse');
  uDarkLoc = gl.getUniformLocation(program, 'u_dark');

  return true;
}

function resizeCanvas() {
  const canvas = canvasRef.value;
  if (!canvas || !canvas.parentElement || !gl) return;
  const rect = canvas.parentElement.getBoundingClientRect();
  const dpr = Math.min(window.devicePixelRatio || 1, 1.5);
  const w = Math.max(1, Math.floor(rect.width * dpr));
  const h = Math.max(1, Math.floor(rect.height * dpr));
  if (canvas.width !== w || canvas.height !== h) {
    canvas.width = w;
    canvas.height = h;
    gl.viewport(0, 0, w, h);
  }
}

function render(now: number) {
  if (!gl || !canvasRef.value) return;

  if (isVisible) {
    if (!startTime) startTime = now;
    const elapsed = (now - startTime) * 0.001;

    smoothMouse.x += (targetMouse.x - smoothMouse.x) * 0.05;
    smoothMouse.y += (targetMouse.y - smoothMouse.y) * 0.05;

    gl.uniform1f(uTimeLoc, elapsed);
    gl.uniform2f(uResLoc, canvasRef.value.width, canvasRef.value.height);
    gl.uniform2f(uMouseLoc, smoothMouse.x, 1.0 - smoothMouse.y);
    gl.uniform1f(uDarkLoc, isDark ? 1.0 : 0.0);

    gl.drawArrays(gl.TRIANGLES, 0, 6);
  }

  rafId = window.requestAnimationFrame(render);
}

function onPointerMove(e: PointerEvent) {
  const canvas = canvasRef.value;
  if (!canvas) return;
  const rect = canvas.getBoundingClientRect();
  if (rect.width <= 0 || rect.height <= 0) return;
  targetMouse.x = Math.min(1, Math.max(0, (e.clientX - rect.left) / rect.width));
  targetMouse.y = Math.min(1, Math.max(0, (e.clientY - rect.top) / rect.height));
}

onMounted(() => {
  syncTheme();
  if (!initWebGL()) return;
  resizeCanvas();

  themeObserver = new MutationObserver(syncTheme);
  themeObserver.observe(document.documentElement, {
    attributes: true,
    attributeFilter: ['class'],
  });

  if (canvasRef.value?.parentElement) {
    resizeObserver = new ResizeObserver(resizeCanvas);
    resizeObserver.observe(canvasRef.value.parentElement);

    intersectionObserver = new IntersectionObserver(
      (entries) => {
        isVisible = entries[0]?.isIntersecting ?? true;
      },
      { threshold: 0 }
    );
    intersectionObserver.observe(canvasRef.value.parentElement);
  }

  window.addEventListener('pointermove', onPointerMove, { passive: true });

  const reduced = window.matchMedia('(prefers-reduced-motion: reduce)').matches;
  if (reduced) {
    render(performance.now());
    window.cancelAnimationFrame(rafId);
    rafId = 0;
  } else {
    rafId = window.requestAnimationFrame(render);
  }
});

onBeforeUnmount(() => {
  if (rafId) window.cancelAnimationFrame(rafId);
  resizeObserver?.disconnect();
  themeObserver?.disconnect();
  intersectionObserver?.disconnect();
  window.removeEventListener('pointermove', onPointerMove);
});
</script>

<template>
  <canvas
    ref="canvasRef"
    aria-hidden="true"
    class="pointer-events-none absolute inset-0 z-0 h-full w-full"
  />
</template>
