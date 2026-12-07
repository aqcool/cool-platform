// Copyright (c) 2026 Kubai087. Licensed under the MIT License.
// The line style's motion engine (线性): damped springs after SF Symbols' presets.

import type { KubaiLineFx, KubaiLineFxSpec } from './menu-icons.data';

const TAU = Math.PI * 2;
const clamp = (v: number, a = 0, b = 1): number => Math.min(b, Math.max(a, v));
const f = (v: number): number => +v.toFixed(3);

export interface Pose {
  x?: number;
  y?: number;
  r?: number;
  s?: number;
  sx?: number;
  sy?: number;
  gx?: number;
  gy?: number;
  a?: number;
  w?: number;
  clip?: number;
  clipY?: number;
  o?: [number, number];
}

export function impulse(t: number, hz = 1.8, z = 0.42): number {
  if (t <= 0) return 0;
  const w = TAU * hz;
  const wd = w * Math.sqrt(1 - z * z);
  const tp = Math.atan(wd / (z * w)) / wd;
  const peak = Math.exp(-z * w * tp) * Math.sin(wd * tp);
  return (Math.exp(-z * w * t) * Math.sin(wd * t)) / peak;
}

export function settle(t: number, hz = 2.2, z = 0.55): number {
  if (t <= 0) return 1;
  const w = TAU * hz;
  const wd = w * Math.sqrt(1 - z * z);
  return Math.exp(-z * w * t) * (Math.cos(wd * t) + ((z * w) / wd) * Math.sin(wd * t));
}

const easeOut = (u: number): number => 1 - Math.pow(1 - clamp(u), 3);
const inOut = (u: number): number => {
  const c = clamp(u);
  return c < 0.5 ? 4 * c * c * c : 1 - Math.pow(-2 * c + 2, 3) / 2;
};

export function scalePath(d: string, kx = 1, ky = 1, ox = 12, oy = 12): string {
  const tok = d.match(/[a-z]|-?(?:\d+\.?\d*|\.\d+)(?:e[-+]?\d+)?/gi) || [];
  const ARGS: Record<string, number> = { m: 2, l: 2, h: 1, v: 1, c: 6, s: 4, q: 4, t: 2, a: 7, z: 0 };
  const X = (v: number, rel: boolean) => f(rel ? v * kx : ox + (v - ox) * kx);
  const Y = (v: number, rel: boolean) => f(rel ? v * ky : oy + (v - oy) * ky);
  let out = '';
  let cmd = '';
  let i = 0;
  while (i < tok.length) {
    if (/[a-z]/i.test(tok[i])) {
      cmd = tok[i++];
      out += cmd;
      if (!ARGS[cmd.toLowerCase()]) continue;
    }
    const c = cmd.toLowerCase();
    const rel = cmd !== cmd.toUpperCase();
    const argc = ARGS[c] || 0;
    const a = tok.slice(i, i + argc).map(Number);
    i += argc;
    let v: number[];
    if (c === 'h') v = [X(a[0], rel)];
    else if (c === 'v') v = [Y(a[0], rel)];
    else if (c === 'a') {
      v = [
        f(Math.abs(a[0] * kx)),
        f(Math.abs(a[1] * ky)),
        a[2],
        a[3],
        kx * ky < 0 ? 1 - a[4] : a[4],
        X(a[5], rel),
        Y(a[6], rel),
      ];
    } else {
      v = a.map((q, j) => (j % 2 ? Y(q, rel) : X(q, rel)));
    }
    out += (/[a-z]$/i.test(out) ? '' : ' ') + v.join(' ');
  }
  return out;
}

const toArr = (v: number | number[]): number[] => (Array.isArray(v) ? v : [v]);

const isReducedMotion = (): boolean => {
  try {
    return Boolean(matchMedia('(prefers-reduced-motion: reduce)').matches);
  } catch {
    return false;
  }
};

const pathsOf = (el: Element): SVGPathElement[] =>
  el.tagName === 'path' ? [el as SVGPathElement] : Array.from(el.querySelectorAll('path'));

const REST = { x: 0, y: 0, r: 0, s: 1, sx: 1, sy: 1, gx: 1, gy: 1, a: 1, w: 1 } as const;
const SEG = 150;
const HOME = 0.42;

interface EffectImpl {
  loop?: boolean;
  len: (p: KubaiLineFxSpec, n: number) => number;
  pose: (p: KubaiLineFxSpec, t: number, i: number, n: number) => Pose;
}

export const EFFECTS: Record<string, EffectImpl> = {
  bounce: {
    len: (p, n) => 720 + (p.by ? (n - 1) * (p.stagger ?? 90) : 0),
    pose(p, t, i) {
      const u = (t - (p.by ? i * (p.stagger ?? 90) : 0)) / 1000;
      const amp = p.amp ?? 1.6;
      const lift = impulse(u - 0.07, 1.9, 0.45);
      const pre = u > 0 && u < 0.07 ? Math.sin((Math.PI * u) / 0.07) : 0;
      const land = impulse(u - 0.07, 3.8, 0.5);
      return {
        y: p.dir === 'down' ? amp * lift : -amp * Math.max(lift, -0.35),
        sy: 1 - 0.07 * pre + 0.03 * Math.max(land, -0.6),
        sx: 1 + 0.04 * pre,
      };
    },
  },
  beat: {
    len: () => 760,
    pose(p, t) {
      const b = (c: number) => {
        const u = (t - c) / 200;
        return u > 0 && u < 1 ? Math.sin(Math.PI * u) ** 2 : 0;
      };
      const tail = impulse((t - 420) / 1000, 3, 0.5);
      const amp = p.amp ?? 0.12;
      return { s: 1 + amp * b(0) + amp * 0.7 * b(240) + 0.015 * Math.max(0, tail) };
    },
  },
  wiggle: {
    len: (p) => 1000 + (p.delay ?? 0),
    pose(p, t) {
      const u = (t - (p.delay ?? 0)) / 1000;
      if (u <= 0) return {};
      const hz = p.hz ?? 3;
      const env = Math.exp(-u * 3.6) * clamp(u / 0.05);
      return { r: (p.deg ?? 10) * env * Math.sin(TAU * hz * u) };
    },
  },
  shake: {
    len: (p) => p.ms ?? 520,
    pose(p, t) {
      const L = p.ms ?? 520;
      const u = t / L;
      const amp = typeof p.x === 'number' ? p.x : 0.7;
      return { x: amp * Math.sin(TAU * 7 * u) * Math.sin(Math.PI * clamp(u)) };
    },
  },
  rotate: {
    len: (p) => (Math.abs(p.deg ?? 360) >= 180 ? 1050 : 820),
    pose(p, t) {
      const u = t / 1000;
      const deg = p.deg ?? 360;
      const big = Math.abs(deg) >= 180;
      const L = big ? 1050 : 820;
      const out: Pose = { r: deg * (1 - settle(u, big ? 1.25 : 1.9, big ? 0.62 : 0.5)) };
      if (p.dip) out.s = 1 - p.dip * clamp(t / 50) * clamp((L - t) / 260);
      return out;
    },
  },
  flip: {
    len: (p) => 820 * (p.turns ?? 1),
    pose(p, t) {
      const turns = p.turns ?? 1;
      const L = 820 * turns;
      return { sx: Math.cos(TAU * turns * inOut(t / L)) };
    },
  },
  orbit: {
    len: (p) => 700 * (p.turns ?? 1),
    pose(p, t) {
      const turns = p.turns ?? 1;
      const L = 700 * turns;
      const q = TAU * turns * inOut(t / L);
      const R = p.R ?? 0.9;
      return { x: R * Math.sin(q), y: R * (Math.cos(q) - 1) * 0.9 };
    },
  },
  draw: {
    len: (p, n) => 380 + (n - 1) * (p.stagger ?? 150) + 40,
    pose(p, t, i) {
      const u = (t - i * (p.stagger ?? 150)) / 380;
      return { w: easeOut(u) };
    },
  },
  variable: {
    loop: true,
    len: (p, n) => 120 + n * (p.step ?? 160) + 460,
    pose(p, t, i, n) {
      const step = p.step ?? 160;
      const P = 120 + n * step + 460;
      const q = t % P;
      const DIM = 0.25;
      const fade = (v: number) => clamp(v / 120);
      if (q < 120) return { a: 1 - (1 - DIM) * fade(q) };
      const on = q - 120 - i * step;
      if (p.mode !== 'iterative') return { a: on < 0 ? DIM : DIM + (1 - DIM) * fade(on) };
      const lit = on < 0 ? 0 : on < step * 1.5 ? fade(on) : 1 - fade(on - step * 1.5);
      const end = P - 140;
      return { a: DIM + (1 - DIM) * Math.max(lit, q > end ? fade(q - end) : 0) };
    },
  },
  from: {
    len: (p, n) => 760 + (p.delay ?? 0) + (p.by ? (n - 1) * (p.stagger ?? 80) : 0),
    pose(p, t, i) {
      const u = (t - (p.delay ?? 0) - (p.by ? i * (p.stagger ?? 80) : 0)) / 1000;
      const k = settle(Math.max(u, 0), p.hz ?? 2.2, p.z ?? 0.55);
      const out: Pose = {};
      for (const key of ['x', 'y', 'r', 's', 'sx', 'sy', 'gx', 'gy'] as const) {
        const val = p[key];
        if (typeof val === 'number') out[key] = REST[key] + (val - REST[key]) * k;
      }
      if (typeof p.a === 'number') out.a = p.a + (1 - p.a) * easeOut(u / 0.18);
      return out;
    },
  },
  keys: {
    len(p) {
      if (p.ms) return p.ms + HOME * 1000;
      const k = Math.max(
        1,
        ...(['x', 'y', 'r', 's', 'sx', 'sy', 'gx', 'gy', 'a'] as const).map((key) =>
          Array.isArray(p[key]) ? p[key].length : 0
        )
      );
      return 190 + (k - 1) * SEG + HOME * 1000 + (p.by ? 70 : 0);
    },
    pose(p, t, i) {
      const propKeys = (['x', 'y', 'r', 's', 'sx', 'sy', 'gx', 'gy', 'a'] as const).filter(
        (k) => p[k] != null
      );
      const k = Math.max(1, ...propKeys.map((key) => toArr(p[key] as number | number[]).length));
      const localT = t - (p.by ? i * (p.stagger ?? 70) : 0);
      const out: Pose = {};
      const go = p.ms ? p.ms : 190 + (k - 1) * SEG;
      for (const key of propKeys) {
        const v = toArr(p[key] as number | number[]);
        const rest = REST[key];
        const home = key === 'a' && p.ghost ? 0 : rest;
        const pts = [home, ...v];
        const last = v[v.length - 1];
        if (localT <= 0) {
          out[key] = home;
          continue;
        }
        if (localT < go) {
          const seg = go / v.length;
          const way = (q: number) => Math.sign(pts[q + 1] - pts[q]);
          let a = Math.min(v.length - 1, Math.floor(localT / seg));
          let b = a + 1;
          const d = way(a);
          if (d) {
            while (a > 0 && way(a - 1) === d) a--;
            while (b < v.length && way(b) === d) b++;
          }
          const u = (localT - a * seg) / ((b - a) * seg);
          out[key] = pts[a] + (pts[b] - pts[a]) * (a === 0 ? easeOut(u) : inOut(u));
        } else {
          out[key] =
            key === 'a'
              ? last + (home - last) * easeOut((localT - go) / (HOME * 600))
              : rest + (last - rest) * settle((localT - go) / 1000);
        }
      }
      return out;
    },
  },
  turn: {
    loop: true,
    len: (p) => p.ms ?? 1100,
    pose(p, t, i) {
      const L = p.ms ?? 1100;
      const rad = Math.PI / 180;
      const at = (p.at || [0])[i] ?? 0;
      const q = at + (p.step ?? 36) * ((t % L) / L);
      const [e0, e1] = p.edge ?? [70, 90];
      const off = Math.abs(((q + 540) % 360) - 180);
      return {
        gx: Math.sin(q * rad) / Math.sin(at * rad),
        a: 1 - clamp((off - e0) / (e1 - e0)),
      };
    },
  },
  leaf: {
    len: (p, n) => (p.ms ?? 560) + (n - 1) * (p.stagger ?? 200),
    pose(p, t, i) {
      const u = (t - i * (p.stagger ?? 200)) / (p.ms ?? 560);
      if (u <= 0 || u >= 1) return { a: 0 };
      return { [p.axis === 'y' ? 'gy' : 'gx']: Math.cos(Math.PI * inOut(u)), a: 1 };
    },
  },
  scan: {
    len: (p) => 2 * (p.ms ?? 460) + (p.hold ?? 200) + 120,
    pose(p, t, i) {
      const S = p.ms ?? 460;
      const H = p.hold ?? 200;
      const F = 90;
      const Y = p.axis === 'y';
      const p0 = (Y ? p.y0 : p.x0) ?? 3;
      const p1 = (Y ? p.y1 : p.x1) ?? 21;
      const back = t >= S + H;
      const u = back ? (t - S - H) / S : t / S;
      const pos = t < S ? p1 + (p0 - p1) * inOut(u) : back ? p0 + (p1 - p0) * inOut(u) : p0;
      if (i > 0) return Y ? { clipY: pos } : { clip: pos };
      const a = back
        ? clamp((t - S - H) / F) * (1 - clamp((t - 2 * S - H) / 120))
        : clamp(t / 60) * (1 - clamp((t - S + F) / F));
      return { [Y ? 'y' : 'x']: pos - 12, a };
    },
  },
};

const mergePose = (a: Pose, b: Pose): Pose => ({
  x: (a.x ?? 0) + (b.x ?? 0),
  y: (a.y ?? 0) + (b.y ?? 0),
  r: (a.r ?? 0) + (b.r ?? 0),
  s: (a.s ?? 1) * (b.s ?? 1),
  sx: (a.sx ?? 1) * (b.sx ?? 1),
  sy: (a.sy ?? 1) * (b.sy ?? 1),
  a: a.a == null ? b.a : b.a == null ? a.a : a.a * b.a,
  w: a.w == null ? b.w : b.w == null ? a.w : Math.min(a.w, b.w),
  gx: a.gx == null ? b.gx : b.gx == null ? a.gx : a.gx * b.gx,
  gy: a.gy == null ? b.gy : b.gy == null ? a.gy : a.gy * b.gy,
  clip: a.clip == null ? b.clip : b.clip == null ? a.clip : Math.min(a.clip, b.clip),
  clipY: a.clipY == null ? b.clipY : b.clipY == null ? a.clipY : Math.min(a.clipY, b.clipY),
  o: b.o ?? a.o,
});

export function transform(p: Pose): string {
  const [ox, oy] = p.o || [12, 12];
  const s = p.s ?? 1;
  const sx = s * (p.sx ?? 1);
  const sy = s * (p.sy ?? 1);
  return `translate(${f((p.x ?? 0) + ox)} ${f((p.y ?? 0) + oy)}) rotate(${f(p.r ?? 0)}) scale(${f(sx)} ${f(sy)}) translate(${-ox} ${-oy})`;
}

function groups(spec: KubaiLineFxSpec): string[][] {
  if (!spec.on || !Array.isArray(spec.on)) return [['all']];
  const list = spec.on.map((g) => (Array.isArray(g) ? g : [g]));
  return spec.by || ['draw', 'variable', 'turn', 'leaf', 'scan'].includes(spec.t)
    ? list
    : [list.flat()];
}

export interface KubaiLineController {
  svg: SVGSVGElement;
  play: () => void;
  hover: (on: boolean) => void;
  at: (t: number) => void;
  rest: () => void;
  destroy: () => void;
  readonly length: number;
  readonly loops: boolean;
}

export function attach(svg: SVGSVGElement, fx?: KubaiLineFx): KubaiLineController {
  const list: KubaiLineFxSpec[] = fx ? (Array.isArray(fx) ? fx : [fx]) : [];
  const raf =
    typeof globalThis.requestAnimationFrame === 'function'
      ? globalThis.requestAnimationFrame.bind(globalThis)
      : (fn: FrameRequestCallback) => setTimeout(() => fn(performance.now()), 16) as unknown as number;
  const caf =
    typeof globalThis.cancelAnimationFrame === 'function'
      ? globalThis.cancelAnimationFrame.bind(globalThis)
      : (id: number) => clearTimeout(id);
  const fill = svg.getAttribute('data-variant') === 'fill';

  const find = (name: string): SVGElement[] =>
    Array.from(svg.querySelectorAll<SVGElement>(`[data-l="${name}"]`));

  const pathCenter = (el: Element): [number, number] => {
    const ARGS: Record<string, number> = { m: 2, l: 2, h: 1, v: 1, c: 6, s: 4, q: 4, t: 2, a: 7, z: 0 };
    let x0 = Infinity;
    let y0 = Infinity;
    let x1 = -Infinity;
    let y1 = -Infinity;
    const add = (px: number, py: number) => {
      if (px < x0) x0 = px;
      if (px > x1) x1 = px;
      if (py < y0) y0 = py;
      if (py > y1) y1 = py;
    };
    for (const p of pathsOf(el)) {
      const tok = (p.getAttribute('d') || '').match(/[a-z]|-?(?:\d+\.?\d*|\.\d+)(?:e[-+]?\d+)?/gi) || [];
      let cmd = '';
      let i = 0;
      let x = 0;
      let y = 0;
      let sx = 0;
      let sy = 0;
      while (i < tok.length) {
        if (/[a-z]/i.test(tok[i])) {
          cmd = tok[i++];
          if (cmd.toLowerCase() === 'z') {
            x = sx;
            y = sy;
            continue;
          }
        }
        const c = cmd.toLowerCase();
        const rel = cmd !== cmd.toUpperCase();
        const n = ARGS[c];
        if (!n) break;
        const a = tok.slice(i, i + n).map(Number);
        i += n;
        if (c === 'h') {
          x = rel ? x + a[0] : a[0];
          add(x, y);
        } else if (c === 'v') {
          y = rel ? y + a[0] : a[0];
          add(x, y);
        } else if (c === 'a') {
          x = rel ? x + a[5] : a[5];
          y = rel ? y + a[6] : a[6];
          add(x, y);
        } else {
          for (let j = 0; j < n; j += 2) {
            const px = rel ? x + a[j] : a[j];
            const py = rel ? y + a[j + 1] : a[j + 1];
            add(px, py);
            if (j === n - 2) {
              x = px;
              y = py;
            }
          }
          if (c === 'm') {
            sx = x;
            sy = y;
            cmd = rel ? 'l' : 'L';
          }
        }
      }
    }
    return x0 <= x1 ? [f((x0 + x1) / 2), f((y0 + y1) / 2)] : [12, 12];
  };

  const centre = (name: string): [number, number] => {
    const all = find(name);
    const el = all.find((e) => !e.closest('mask'));
    if (el && typeof (el as SVGGraphicsElement).getBBox === 'function') {
      try {
        const b = (el as SVGGraphicsElement).getBBox();
        if (b.width || b.height) return [b.x + b.width / 2, b.y + b.height / 2];
      } catch {
        /* detached or hidden svg */
      }
    }
    const maskEl = all.find((e) => e.closest('mask'));
    const target = el || maskEl;
    return target ? pathCenter(target) : [12, 12];
  };

  const parts = list.map((given) => {
    const spec: KubaiLineFxSpec = fill && given.fill ? { ...given, ...given.fill } : given;
    const gs = groups(spec);
    const E = EFFECTS[spec.t];
    if (!E) throw new Error(`Unknown effect ${spec.t}`);
    return {
      spec,
      gs,
      E,
      len: E.len(spec, gs.length),
      o: spec.oBadge ? centre(gs[0][0]) : spec.o,
    };
  });

  const names = [...new Set(parts.flatMap((p) => p.gs.flat()))];
  const nodes: Record<string, SVGElement[]> = Object.fromEntries(names.map((n) => [n, find(n)]));
  const ghost: Record<string, boolean> = Object.fromEntries(
    names.map((n) => [n, nodes[n].some((e) => e.getAttribute('opacity') === '0')])
  );
  const loops = parts.some((p) => Boolean(p.E.loop));
  const span = parts.length ? Math.max(...parts.map((p) => p.len)) : 0;

  const rest = new Map<SVGPathElement, string>();
  let clipRect: SVGRectElement | null = null;
  let clipId = '';
  const clipTo = (x?: number, y?: number): string => {
    if (!clipRect) {
      const NS = 'http://www.w3.org/2000/svg';
      const doc = svg.ownerDocument;
      const cp = doc.createElementNS(NS, 'clipPath');
      clipId = `kl-clip-${Math.random().toString(36).slice(2, 10)}`;
      cp.setAttribute('id', clipId);
      cp.setAttribute('clipPathUnits', 'userSpaceOnUse');
      clipRect = doc.createElementNS(NS, 'rect');
      clipRect.setAttribute('x', '-6');
      clipRect.setAttribute('y', '-6');
      cp.appendChild(clipRect);
      let defs = svg.querySelector('defs');
      if (!defs) {
        defs = doc.createElementNS(NS, 'defs');
        svg.insertBefore(defs, svg.firstChild);
      }
      defs.appendChild(cp);
    }
    clipRect.setAttribute('width', String(x == null ? 36 : f(Math.max(0, x + 6))));
    clipRect.setAttribute('height', String(y == null ? 36 : f(Math.max(0, y + 6))));
    return clipId;
  };

  function paint(t: number, done: boolean) {
    const pose: Record<string, Pose> = {};
    for (const p of parts) {
      p.gs.forEach((grp, i) => {
        let q: Pose = done ? {} : p.E.pose(p.spec, t, i, p.gs.length) || {};
        if (q.w != null && fill) q = { a: q.w, s: 0.7 + 0.3 * q.w };
        for (const n of grp) pose[n] = mergePose(pose[n] || {}, { ...q, o: p.o });
      });
    }
    const bend = new Map<SVGPathElement, { k: number; gx: number; gy: number; o: [number, number] }>();
    for (const n of names) {
      const q = pose[n] || {};
      for (const el of nodes[n]) {
        el.setAttribute('transform', transform(q));
        if (q.a != null || ghost[n]) el.setAttribute('opacity', String(f(clamp(q.a ?? 0))));
        else el.removeAttribute('opacity');
        if (q.w != null && !fill) {
          el.setAttribute('stroke-dasharray', `${f(clamp(q.w))} 2`);
          el.setAttribute('stroke-opacity', q.w < 0.01 ? '0' : '1');
        } else {
          el.removeAttribute('stroke-dasharray');
          el.removeAttribute('stroke-opacity');
        }
        const gx = q.gx ?? 1;
        const gy = q.gy ?? 1;
        const bent = Math.abs(gx - 1) > 1e-6 || Math.abs(gy - 1) > 1e-6;
        if (bent) {
          for (const p of pathsOf(el)) {
            let k = 0;
            for (let e: Node | null = p; e && e !== el; e = e.parentNode) k++;
            const b = bend.get(p);
            if (!b || k < b.k) bend.set(p, { k, gx, gy, o: q.o || [12, 12] });
          }
        }
        if (q.clip != null || q.clipY != null) el.setAttribute('clip-path', `url(#${clipTo(q.clip, q.clipY)})`);
        else el.removeAttribute('clip-path');
      }
    }
    for (const [p, b] of bend) {
      if (!rest.has(p)) rest.set(p, p.getAttribute('d') || '');
      const d = scalePath(rest.get(p) || '', b.gx, b.gy, b.o[0], b.o[1]);
      if (p.getAttribute('d') !== d) p.setAttribute('d', d);
    }
    for (const [p, d] of rest) {
      if (!bend.has(p) && p.getAttribute('d') !== d) p.setAttribute('d', d);
    }
  }

  let frame = 0;
  let t0 = 0;
  let running = false;
  let hovered = false;
  const stop = () => {
    caf(frame);
    running = false;
    paint(0, true);
  };
  const tick = (now: number) => {
    const t = now - t0;
    if (loops) {
      const P = span;
      if (!hovered && t >= Math.ceil(Math.max(t, 1) / P) * P - 16) {
        stop();
        return;
      }
      paint(t, false);
    } else {
      if (t >= span) {
        stop();
        return;
      }
      paint(t, false);
    }
    frame = raf(tick);
  };

  return {
    svg,
    play() {
      if (isReducedMotion() || !parts.length) return;
      if (running && loops) return;
      caf(frame);
      running = true;
      t0 = performance.now();
      frame = raf(tick);
    },
    hover(on: boolean) {
      hovered = Boolean(on);
      if (hovered) this.play();
    },
    at(t: number) {
      if (t >= span && !loops) paint(0, true);
      else paint(t, false);
    },
    rest: stop,
    destroy() {
      hovered = false;
      stop();
    },
    get length() {
      return span;
    },
    get loops() {
      return loops;
    },
  };
}

/**
 * Binds pointer hover, keyboard focus-visible, and touch tap on a host element to a line motion controller.
 */
export function bindParentTrigger(target: Element, ctl: KubaiLineController): () => void {
  let count = 0;
  let focused = false;
  let touchTimer: ReturnType<typeof setTimeout> | undefined;

  const enter = (e: Event) => {
    const pe = e as PointerEvent;
    if (!pe.pointerType || pe.pointerType === 'mouse') {
      count++;
      ctl.hover(true);
    }
  };

  const leave = (e: Event) => {
    const pe = e as PointerEvent;
    if (!pe.pointerType || pe.pointerType === 'mouse') {
      count = Math.max(0, count - 1);
      if (!count) ctl.hover(false);
    }
  };

  const focus = (e: Event) => {
    let visible = true;
    try {
      visible = (e.target as Element)?.matches(':focus-visible') ?? false;
    } catch {
      /* older browsers */
    }
    if (!visible || focused) return;
    focused = true;
    count++;
    ctl.hover(true);
  };

  const blur = () => {
    if (!focused) return;
    focused = false;
    count = Math.max(0, count - 1);
    if (!count) ctl.hover(false);
  };

  const click = (e: Event) => {
    const pe = e as PointerEvent;
    if (pe.pointerType && pe.pointerType !== 'mouse') {
      ctl.hover(true);
      clearTimeout(touchTimer);
      touchTimer = setTimeout(() => ctl.hover(false), Math.min(ctl.length || 600, 900));
    }
  };

  const handlers: Record<string, (e: Event) => void> = {
    pointerenter: enter,
    pointerleave: leave,
    focusin: focus,
    focusout: blur,
    click,
  };

  const off = () => {
    clearTimeout(touchTimer);
    for (const type of Object.keys(handlers)) {
      target.removeEventListener(type, run);
    }
  };

  const run = (e: Event) => {
    if (!ctl.svg.isConnected) {
      off();
      return;
    }
    handlers[e.type]?.(e);
  };

  for (const type of Object.keys(handlers)) {
    target.addEventListener(type, run);
  }

  return off;
}
