// Copyright (c) 2026 Kubai087. Licensed under the MIT License.
// The line style (线性) SVG markup renderer, bound to Cool Platform theme CSS variables.

import type { KubaiLineIconDef, KubaiLineLayer } from './menu-icons.data';

export type KubaiLineVariant = 'outline' | 'line-duo' | 'fill' | 'solid-tint';

export const LINE_VIEWBOX = '0 0 24 24';
export const LINE_VARIANTS: readonly KubaiLineVariant[] = ['outline', 'line-duo', 'fill', 'solid-tint'];
export const LINE_STROKE = { min: 0.25, max: 3, step: 0.25, regular: 2 } as const;

const n = (v: number): number => +(+v).toFixed(3);
const gapOf = (s: number): number => n(0.5 * s + 0.75);

// Resolve color-mix dynamically at each icon node so local `--kl-bg` overrides take effect.
const BG = 'var(--kl-bg, var(--canvas, #FFFFFF))';
const LIGHT = `var(--kl-light, color-mix(in srgb, currentColor var(--kl-light-mix, 42%), ${BG}))`;
const FILL = `var(--kl-fill, color-mix(in srgb, currentColor var(--kl-fill-mix, 20%), ${BG}))`;

let uidCounter = 0;
export function nextIconUid(): string {
  uidCounter += 1;
  return `ki${uidCounter.toString(36)}`;
}

export function lineStroke(s?: number): number {
  const v = Number(s);
  return Number.isFinite(v) && v > 0 ? n(v) : LINE_STROKE.regular;
}

export function lineVariant(v?: string): KubaiLineVariant {
  return LINE_VARIANTS.includes(v as KubaiLineVariant) ? (v as KubaiLineVariant) : 'outline';
}

const tagged = (l: KubaiLineLayer, svg: string): string =>
  `<g data-l="${l.key}"${l.ghost ? ' opacity="0"' : ''}>${svg}</g>`;
const box = 'maskUnits="userSpaceOnUse" x="-6" y="-6" width="36" height="36"><rect x="-6" y="-6" width="36" height="36" fill="#fff"/>';

export function lineMarkup(
  def: KubaiLineIconDef,
  {
    s = LINE_STROKE.regular,
    variant = 'outline',
    colors,
  }: { s?: number; variant?: KubaiLineVariant; colors?: { dark?: string; light?: string; fill?: string; badge?: string } } = {}
): string {
  const stroke = lineStroke(s);
  const resolvedVariant = lineVariant(variant);
  const geos = Object.keys(def.w).map(Number);
  const geo = geos.reduce((a, b) => (Math.abs(b - stroke) < Math.abs(a - stroke) ? b : a));
  const snap = def.w[String(geo)];
  const fill = resolvedVariant === 'fill';
  const duo = resolvedVariant === 'solid-tint';
  const two = resolvedVariant === 'line-duo';
  const L = fill ? snap.f : snap.o;
  const dark = colors?.dark ?? 'currentColor';
  const light = colors?.light ?? LIGHT;
  const area = colors?.fill ?? FILL;

  const ink = (l: KubaiLineLayer): string => {
    const c = two && l.lit ? light : dark;
    if (l.key !== 'badge') return c;
    return colors ? (colors.badge ?? c) : `var(--ki-b, ${c})`;
  };

  const byName: Record<string, KubaiLineLayer> = {};
  for (const l of L) {
    if (!/^\d+$/.test(l.key)) byName[l.key] = l;
  }

  const depth = (j: KubaiLineLayer, i: KubaiLineLayer): number | null => {
    if (!fill) return null;
    let d = 0;
    let cur: KubaiLineLayer | undefined = j;
    while (cur && cur.on && d < 8) {
      d++;
      cur = byName[cur.on];
      if (cur === i) return d;
    }
    return null;
  };

  const solidForm = (l: KubaiLineLayer): boolean => l.k === 'solid' || (l.k === 'shell' && fill);

  const shape = (l: KubaiLineLayer, c: string, extra = 0, filled = solidForm(l)): string => {
    const t = l.tf ? ` transform="${l.tf}"` : '';
    const sw = n((stroke + extra) / (l.sc ?? 1));
    const cap = l.cap === 'butt' && !extra ? 'butt' : 'round';
    if (!filled) {
      return `<path d="${l.d}" fill="none" stroke="${c}" stroke-width="${sw}" stroke-linecap="${cap}" stroke-linejoin="round" pathLength="1"${t}/>`;
    }
    if (l.k === 'solid' && !extra) {
      return `<path d="${l.d}" fill="${c}"${t}/>`;
    }
    const w = l.k === 'solid' ? n(extra / (l.sc ?? 1)) : sw;
    return `<path d="${l.d}" fill="${c}" stroke="${c}" stroke-width="${w}" stroke-linejoin="round" pathLength="1"${t}/>`;
  };

  const byKey: Record<string, KubaiLineLayer> = {};
  for (const l of L) byKey[l.key] = l;

  const bands = (i: number, bandInk: string): string[] => {
    const l = L[i];
    const B: string[] = [];
    L.forEach((m, j) => {
      if (j <= i || m.part === l.part || depth(m, l)) return;
      if (m.cutD) B.push(tagged(m, `<path d="${m.cutD}" fill="${bandInk}"${m.tf ? ` transform="${m.tf}"` : ''}/>`));
      else if (m.cut) B.push(tagged(m, `<path d="${m.cut.d}" fill="none" stroke="${bandInk}" stroke-width="${n(m.cut.w)}" stroke-linecap="round" pathLength="1"/>`));
      else if (m.gap || m.occ) B.push(tagged(m, shape(m, bandInk, 2 * gapOf(stroke), m.occ ? true : solidForm(m))));
    });
    return B;
  };

  const clipMask = ([key, k, d]: [string, string, string?]): string => {
    const m = byKey[key];
    const t = m.tf ? ` transform="${m.tf}"` : '';
    if (k === 'strip') return tagged(m, `<path d="${d ?? ''}" fill="#000"${t}/>`) + bands(L.indexOf(m), '#fff').join('');
    const keep = k === 'in' ? m.d : k === 'out' ? `M-12 -12H36V36H-12Z${m.d}` : (d ?? '');
    return (
      tagged(
        m,
        `<path d="${m.d}" fill="none" stroke="#000" stroke-width="${n((2 * stroke + 0.5) / (m.sc ?? 1))}" stroke-linecap="round" stroke-linejoin="round"${t}/>`
      ) +
      tagged(m, `<path d="${keep}" fill="#fff" fill-rule="evenodd"${t}/>`) +
      bands(L.indexOf(m), '#fff').join('')
    );
  };

  const defs: string[] = [];
  const out: string[] = [];
  const under: string[] = [];
  const back: string[] = [];

  L.forEach((l, i) => {
    const c = ink(l);
    const host = fill && l.on ? byName[l.on] : null;
    const skip = Boolean(host && ink(host) === c);
    const cuts: string[] = [];
    L.forEach((m, j) => {
      if (j <= i) return;
      const d = depth(m, l);
      if (d) cuts.push(tagged(m, shape(m, d % 2 ? '#000' : '#fff')));
    });
    cuts.push(...bands(i, '#000'));
    if (skip) return;

    if (duo && l.tint) {
      const holes = L.filter((m, j) => j > i && m.on === l.key && m.k !== 'line').map((m) =>
        tagged(m, shape(m, '#000', 0, true))
      );
      let tint = `<g data-l="${l.key}"${l.ghost ? ' opacity="0"' : ''}><path d="${l.d}" fill="${area}"${l.tf ? ` transform="${l.tf}"` : ''}/></g>`;
      if (cuts.length || holes.length) {
        defs.push(`<mask id="__K__-t${i}" ${box}${cuts.join('')}${holes.join('')}</mask>`);
        tint = `<g mask="url(#__K__-t${i})">${tint}</g>`;
      }
      under.push(tint);
    }

    let piece = `<g data-l="${l.key}"${l.ghost ? ' opacity="0"' : ''}${l.vc != null ? ` data-vc="${l.vc}"` : ''}>${shape(l, c)}</g>`;
    if (cuts.length) {
      defs.push(`<mask id="__K__-m${i}" ${box}${cuts.join('')}</mask>`);
      piece = `<g mask="url(#__K__-m${i})">${piece}</g>`;
    }
    if (two && l.lit && l.clip) {
      l.clip.forEach((clipItem, j) => {
        defs.push(`<mask id="__K__-c${i}-${j}" ${box}${clipMask(clipItem)}</mask>`);
        piece = `<g mask="url(#__K__-c${i}-${j})">${piece}</g>`;
      });
    }
    (two && l.lit ? back : out).push(piece);
  });

  if (duo) {
    for (const l of [...(snap.x || []), ...(snap.a || [])]) {
      under.push(
        `<g data-l="${l.key}"><path d="${l.d}" fill="${area}"${l.tf ? ` transform="${l.tf}"` : ''}/></g>`
      );
    }
  }

  return (
    (defs.length ? `<defs>${defs.join('')}</defs>` : '') +
    `<g data-l="all">${under.join('')}${back.join('')}${out.join('')}</g>`
  );
}
