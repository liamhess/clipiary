/**
 * Themes: v1's theme files (internal/themes; v1's Theme.swift) and how they
 * look in CSS. resolve() applies v1's defaults and fallbacks (its decoders and
 * resolved* accessors) and gives the CSS variables theme.css draws with;
 * applyTheme() puts them on the page.
 */

export interface Fill {
  color?: string;
  gradient?: string[];
  from?: string;
  to?: string;
  opacity?: number;
  mesh?: string[];
  meshColumns?: number;
  meshRows?: number;
}

export interface Border {
  color?: string;
  width?: number;
  opacity?: number;
  dash?: number[];
  /** "flash" (a brightness pulse) or "sweep" (drawn on from two corners) */
  animation?: string;
  animationDuration?: number;
}

export interface Glow {
  color?: string;
  radius?: number;
  opacity?: number;
  innerRadius?: number;
  innerOpacity?: number;
}

export interface InnerShadow {
  color?: string;
  radius?: number;
  opacity?: number;
  x?: number;
  y?: number;
}

export interface FontSpec {
  family?: string;
  size?: number;
  weight?: string;
}

type FillName = "panel" | "contentArea" | "tabBar" | "tabButtonSelected" | "rowSelected" | "rowHovered" | "card" | "overlay";
type BorderName = "panel" | "contentArea" | "selectedRow" | "card" | "searchField" | "tabBar";
type GlowName = "selectedRowGlow" | "hoveredRowGlow" | "panelGlow" | "selectedRowTextGlow" | "hoveredRowTextGlow" | "searchHighlightTextGlow" | "separatorGlow";
type ShadowName = "tabBarInnerShadow" | "contentAreaInnerShadow" | "searchFieldInnerShadow";

/** A theme file (every part optional: v1's decoders filled in its defaults). */
export interface ThemeFile {
  id: string;
  name: string;
  options?: {
    material?: string;
    useMaterial?: boolean;
    useSystemAccent?: boolean;
    appearance?: string;
    animatedPanel?: boolean;
    animatedPanelColor?: string;
    animatedPanelPeriod?: number;
    overlayBlurRadius?: number;
  };
  fills?: Partial<Record<FillName, Fill>>;
  colors?: Partial<Record<string, string | number>>;
  borders?: Partial<Record<BorderName, Border>>;
  effects?: Partial<Record<GlowName, Glow> & Record<ShadowName, InnerShadow>>;
  cornerRadii?: Partial<Record<string, number>>;
  spacing?: Partial<Record<string, number>>;
  fonts?: { row?: FontSpec; rowMono?: FontSpec };
  style?: Style;
}

/**
 * A theme's look beyond its colors (v2's, after kubewing's style tokens): shapes
 * and decorations theme.css draws from data attributes on the page's root.
 */
export interface Style {
  /** labels (the title, tabs, separators, sheet and section titles): a font, "upper" case, tracking in em */
  labelFont?: string;
  labelCase?: string;
  labelTracking?: number;
  /** "chamfer": tabs and rows with two corners cut */
  corners?: string;
  /** "brackets": corner brackets on the content area, menus and sheets; the selected tab lit */
  frame?: string;
  /** 0–1: brackets, the selected tab, menus and sheets glow in the accent */
  glow?: number;
  /** "grid": a faint grid over the panel */
  backdrop?: string;
  /** scanlines and a vignette over the panel */
  scanlines?: boolean;
  /** "edge": the selected row and menu entry with an accent edge on the left */
  selection?: string;
  /** "metal": brushed metal panel, bevelled tabs; "raised": the content area a card raised off the panel */
  surface?: string;
  /** surface metal: the metal's color and the text on it */
  metal?: string;
  metalText?: string;
  /** "lcd": the content area and search field as inset displays with glowing text */
  panels?: string;
}

/** internal/themes.Theme */
export interface Theme {
  id: string;
  name: string;
  custom?: boolean;
  data: ThemeFile;
}

/** A color: RGBA (0–255, alpha 0–1), or a CSS color the page knows (the system accent). */
type Color = [number, number, number, number] | string;

const SYSTEM_ACCENT = "var(--system-accent)";

export function parseHex(h: string | undefined): Color | undefined {
  if (!h) return undefined;
  const s = h.trim().replace(/^#/, "");
  if (!/^[0-9a-fA-F]+$/.test(s) || (s.length !== 6 && s.length !== 8)) return undefined;
  const n = (i: number) => parseInt(s.slice(i, i + 2), 16);
  return [n(0), n(2), n(4), s.length === 8 ? n(6) / 255 : 1];
}

const round = (x: number) => Math.round(x * 1000) / 1000;

/** c with its alpha times a. */
export function css(c: Color, a = 1): string {
  if (typeof c === "string") return a >= 1 ? c : `color-mix(in srgb, ${c} ${round(a * 100)}%, transparent)`;
  return `rgb(${c[0]} ${c[1]} ${c[2]} / ${round(Math.max(0, Math.min(1, c[3] * a)))})`;
}

const alphaOf = (c: Color) => (typeof c === "string" ? 1 : c[3]);

const px = (n: number) => `${round(n)}px`;

/** A fill as background layers (each an image, so that layers combine), and how opaque it is on average. */
interface Layers {
  bg: string;
  alpha: number;
}

const solid = (c: string) => `linear-gradient(${c}, ${c})`;

const POINTS: Record<string, [number, number]> = {
  top: [0.5, 0],
  bottom: [0.5, 1],
  leading: [0, 0.5],
  trailing: [1, 0.5],
  topLeading: [0, 0],
  topTrailing: [1, 0],
  bottomLeading: [0, 1],
  bottomTrailing: [1, 1],
  center: [0.5, 0.5],
};

/** SwiftUI's start and end points as a CSS gradient direction (corner to corner as SwiftUI's in a non-square box). */
function direction(from = "top", to = "bottom"): string {
  const [x0, y0] = POINTS[from] ?? POINTS.top!;
  const [x1, y1] = POINTS[to] ?? POINTS.bottom!;
  const dx = Math.sign(x1 - x0);
  const dy = Math.sign(y1 - y0);
  const v = dy < 0 ? "top" : dy > 0 ? "bottom" : "";
  const h = dx < 0 ? "left" : dx > 0 ? "right" : "";
  return v || h ? `to ${[v, h].filter(Boolean).join(" ")}` : "to bottom";
}

/** v1's ThemeFill.resolved: a mesh, else a gradient, else the color (or the fallback). */
export function fill(f: Fill | undefined, fallback: Color, defaultOpacity: number): Layers {
  const op = f?.opacity ?? defaultOpacity;
  const mesh = f?.mesh?.map(parseHex);
  const cols = f?.meshColumns ?? 0;
  const rows = f?.meshRows ?? 0;
  if (mesh && cols * rows === mesh.length && mesh.length > 0) {
    if (mesh.every((c) => c !== undefined)) {
      const cs = mesh as [number, number, number, number][];
      const alpha = op * (cs.reduce((s, c) => s + c[3], 0) / cs.length);
      const img = meshImage(cs, cols, rows, op);
      if (img) return { bg: `url("${img}") center / 100% 100% no-repeat`, alpha };
      // no canvas (tests): v1's fallback before macOS 15, the first color to the last
      return { bg: `linear-gradient(to bottom right, ${css(cs[0]!, op)}, ${css(cs[cs.length - 1]!, op)})`, alpha };
    }
    return { bg: solid(css(fallback, op)), alpha: op * alphaOf(fallback) };
  }
  if (f?.gradient && f.gradient.length >= 2) {
    const cs = f.gradient.map(parseHex);
    if (cs.every((c) => c !== undefined) && cs.length >= 2) {
      const alpha = op * (cs.reduce((s, c) => s + alphaOf(c!), 0) / cs.length);
      return { bg: `linear-gradient(${direction(f.from, f.to)}, ${cs.map((c) => css(c!, op)).join(", ")})`, alpha };
    }
    return { bg: solid(css(fallback, op)), alpha: op * alphaOf(fallback) };
  }
  const c = parseHex(f?.color) ?? fallback;
  return { bg: solid(css(c, op)), alpha: op * alphaOf(c) };
}

const meshCache = new Map<string, string>();

/** A mesh gradient (v1's SwiftUI MeshGradient on a regular grid) as an image: smoothly blended between the points. */
function meshImage(cs: [number, number, number, number][], cols: number, rows: number, op: number): string | undefined {
  if (typeof document === "undefined") return undefined;
  const key = JSON.stringify([cs, cols, rows, op]);
  const hit = meshCache.get(key);
  if (hit) return hit;
  const size = 64;
  const canvas = document.createElement("canvas");
  canvas.width = canvas.height = size;
  const ctx = canvas.getContext("2d");
  if (!ctx) return undefined;
  const img = ctx.createImageData(size, size);
  const ease = (t: number) => t * t * (3 - 2 * t);
  for (let y = 0; y < size; y++) {
    for (let x = 0; x < size; x++) {
      // the point's place among the grid's cells, eased so that the colors meet softly
      const gx = cols > 1 ? (x / (size - 1)) * (cols - 1) : 0;
      const gy = rows > 1 ? (y / (size - 1)) * (rows - 1) : 0;
      const cx = Math.min(Math.floor(gx), Math.max(cols - 2, 0));
      const cy = Math.min(Math.floor(gy), Math.max(rows - 2, 0));
      const tx = cols > 1 ? ease(gx - cx) : 0;
      const ty = rows > 1 ? ease(gy - cy) : 0;
      const at = (i: number, j: number) => cs[Math.min(j, rows - 1) * cols + Math.min(i, cols - 1)]!;
      const o = (y * size + x) * 4;
      for (let k = 0; k < 4; k++) {
        const top = at(cx, cy)[k]! * (1 - tx) + at(cx + 1, cy)[k]! * tx;
        const bottom = at(cx, cy + 1)[k]! * (1 - tx) + at(cx + 1, cy + 1)[k]! * tx;
        const v = top * (1 - ty) + bottom * ty;
        img.data[o + k] = k === 3 ? Math.round(v * op * 255) : Math.round(v);
      }
    }
  }
  ctx.putImageData(img, 0, 0);
  const url = canvas.toDataURL();
  meshCache.set(key, url);
  return url;
}

interface ResolvedGlow {
  color: Color;
  alpha: number;
  radius: number;
  inner?: { color: Color; alpha: number; radius: number };
}

/** v1's resolvedGlow: none without a valid color. */
export function glow(g: Glow | undefined): ResolvedGlow | undefined {
  const c = parseHex(g?.color);
  if (!g || !c) return undefined;
  return {
    color: c,
    alpha: g.opacity ?? 0.5,
    radius: g.radius ?? 8,
    inner: g.innerRadius !== undefined ? { color: c, alpha: g.innerOpacity ?? 0.8, radius: g.innerRadius } : undefined,
  };
}

interface ResolvedBorder {
  color: string;
  /** brightened as SwiftUI's brightness(amount) does it (toward white), fully opaque: the border's animations */
  bright: (amount: number) => string;
  width: number;
  dash: number[];
  animation?: string;
  duration: number;
}

/** v1's resolvedBorder. */
function border(b: Border | undefined, fallbackColor: Color = [0, 0, 0, 0], fallbackWidth = 0): ResolvedBorder {
  const bright = (c: Color) => (amount: number) =>
    typeof c === "string" ? `color-mix(in srgb, ${c}, white ${amount * 100}%)` : css([0, 1, 2].map((i) => Math.min(255, Math.round(c[i]! + amount * 255))).concat(1) as Color);
  if (!b) return { color: css(fallbackColor), bright: bright(fallbackColor), width: fallbackWidth, dash: [], duration: 0.6 };
  return {
    color: css(parseHex(b.color) ?? fallbackColor, b.opacity ?? 1),
    bright: bright(parseHex(b.color) ?? fallbackColor),
    width: b.width ?? fallbackWidth,
    dash: b.dash ?? [],
    animation: b.animation,
    duration: b.animationDuration ?? 0.6,
  };
}

/** A border as a box-shadow (inside the shape, as v1's stroke was clipped to it); none when it has no width. */
const borderShadow = (b: ResolvedBorder) => (b.width > 0 ? `inset 0 0 0 ${px(b.width)} ${b.color}` : "");

/** v1's innerShadow: a blurred stroke inside the shape, offset by x, y. */
function innerShadow(s: InnerShadow | undefined): string {
  if (!s) return "";
  const c = parseHex(s.color) ?? [0, 0, 0, 1];
  return `inset ${px(s.x ?? 0)} ${px(s.y ?? 0)} ${px(s.radius ?? 4)} ${css(c, s.opacity ?? 0.4)}`;
}

/** Box shadows as a list; an empty one still combines with others (theme.css adds the window's edge). */
const shadows = (...s: string[]) => s.filter(Boolean).join(", ") || "0 0 transparent";

/** v1's materials (SwiftUI's) when the page has no native vibrancy behind it (the browser): a near color. */
const MATERIAL_STANDIN = { dark: "rgb(40 40 42)", light: "rgb(236 236 236)" };

const WEIGHTS: Record<string, number> = { medium: 500, semibold: 600, bold: 700 };

export interface Resolved {
  /** CSS variables for the page's root */
  vars: Record<string, string>;
  /** data attributes for the page's root: the parts CSS chooses between */
  attrs: Record<string, string>;
  dark: boolean;
}

/**
 * Resolves a theme into CSS variables. native: the window draws the material
 * (the app); else (the browser) a stand-in color does. systemDark: the system's
 * appearance, for themes that follow it.
 */
export function resolve(t: ThemeFile, native: boolean, systemDark = true): Resolved {
  const o = t.options ?? {};
  const material = o.material !== undefined ? (o.material === "none" ? undefined : o.material) : o.useMaterial === false ? undefined : "regular";
  const appearance = o.appearance ?? "dark";
  const dark = appearance === "light" ? false : appearance === "dark" ? true : systemDark;
  const label: Color[] = dark
    ? [
        [255, 255, 255, 0.85],
        [255, 255, 255, 0.55],
        [255, 255, 255, 0.25],
      ]
    : [
        [0, 0, 0, 0.85],
        [0, 0, 0, 0.5],
        [0, 0, 0, 0.26],
      ];
  const controlBackground: Color = dark ? [30, 30, 30, 1] : [255, 255, 255, 1];
  const colors = t.colors ?? {};
  const hex = (k: string) => parseHex(typeof colors[k] === "string" ? (colors[k] as string) : undefined);
  const num = (k: string) => (typeof colors[k] === "number" ? (colors[k] as number) : undefined);
  const accent: Color = (o.useSystemAccent ?? true) ? SYSTEM_ACCENT : (hex("accent") ?? SYSTEM_ACCENT);
  const accentText = hex("accentText") ?? [255, 255, 255, 1];
  const textPrimary = hex("textPrimary") ?? label[0]!;
  const textSecondary = hex("textSecondary") ?? label[1]!;
  const textTertiary = hex("textTertiary") ?? label[2]!;
  const cardStroke = hex("cardStroke") ?? [255, 255, 255, 1];
  const cardStrokeOpacity = num("cardStrokeOpacity") ?? 0.08;

  const fills = t.fills ?? {};
  const panelFill = fill(fills.panel ?? { color: "#1E1E1E", opacity: 0.85 }, controlBackground, 0.85);
  const contentSource = fills.contentArea ?? fills.panel;
  const contentFill = fill(contentSource ?? { color: "#1E1E1E", opacity: 0.85 }, controlBackground, 0.85);
  // a material theme's content area without a color of its own: the same material
  const contentIsMaterial = material !== undefined && !contentSource?.color && !contentSource?.gradient && !contentSource?.mesh;
  const standin = MATERIAL_STANDIN[dark ? "dark" : "light"];
  const materialBg = native ? "transparent" : solid(standin);
  const panelBg = material !== undefined ? materialBg : panelFill.bg;
  // (over the panel's, which is the same material)
  const contentBg = contentIsMaterial ? "transparent" : contentFill.bg;

  const b = t.borders ?? {};
  const e = t.effects ?? {};
  const panelGlow = glow(e.panelGlow);

  // rows: the fill, the glow as the fill's shadow (so it's as strong as the fill is opaque),
  // and the glow's inner color as a faint tint over it (v1's blurred, screen-blended overlay)
  const row = (f: Fill | undefined, def: number, g: ResolvedGlow | undefined, text: ResolvedGlow | undefined) => {
    const base = fill(f ?? { opacity: def }, accent, def);
    const layers = [base.bg];
    const sh: string[] = [];
    if (g) {
      sh.push(`0 0 ${px(g.radius)} ${css(g.color, g.alpha * base.alpha)}`);
      if (g.inner) {
        sh.push(`0 0 ${px(g.inner.radius)} ${css(g.inner.color, g.inner.alpha * base.alpha)}`);
        layers.unshift(solid(css(g.inner.color, g.inner.alpha * 0.25 * 0.9)));
      }
    }
    // no glow: the text's own (an LCD's)
    return { bg: layers.join(", "), shadow: shadows(...sh), text: text ? `0 0 ${px(text.radius)} ${css(text.color, text.alpha)}` : "inherit" };
  };
  const selected = row(fills.rowSelected, 0.18, glow(e.selectedRowGlow), glow(e.selectedRowTextGlow));
  const hovered = row(fills.rowHovered, 0.09, glow(e.hoveredRowGlow), glow(e.hoveredRowTextGlow));
  const rowBorder = border(b.selectedRow);

  const separatorColor = css(hex("separator") ?? cardStroke, (hex("separator") ? 1 : cardStrokeOpacity) * (num("separatorOpacity") ?? 0.35));
  const sepGlow = glow(e.separatorGlow);
  const sepLayers = [solid(separatorColor)];
  const sepShadow: string[] = [];
  if (sepGlow) {
    if (sepGlow.inner) {
      sepLayers.push(solid(css(sepGlow.inner.color, sepGlow.inner.alpha)));
      sepShadow.push(`0 0 ${px(sepGlow.inner.radius * 0.5)} ${css(sepGlow.inner.color, sepGlow.inner.alpha)}`);
    }
    sepLayers.push(solid(css(sepGlow.color, sepGlow.alpha)));
    sepShadow.push(`0 0 ${px(sepGlow.radius * 0.6)} ${css(sepGlow.color, sepGlow.alpha)}`);
  }

  const highlightBg = hex("searchHighlightBackground");
  const highlightGlow = glow(e.searchHighlightTextGlow);

  const r = { panel: 14, contentArea: 12, card: 10, tabBar: 10, row: 8, searchField: 8, tabButton: 8, pickerRow: 6, shortcutRecordField: 6, keyBadge: 3, separator: 6, gauge: 1, ...t.cornerRadii };
  const sp = {
    panelPadding: 12,
    sectionSpacing: 12,
    rowHorizontalPadding: 8,
    rowVerticalPadding: 8,
    contentAreaPadding: 10,
    rowSpacing: 2,
    rowDetailsSpacing: 3,
    separatorThickness: 3,
    separatorInset: 12,
    separatorHeight: 22,
    ...t.spacing,
  };
  const font = (f: FontSpec | undefined, size: number, base: string) => ({
    family: f?.family ? `"${f.family.replace(/"/g, "")}", ${base}` : base,
    size: px(f?.size ?? size),
    weight: String(WEIGHTS[f?.weight ?? ""] ?? 400),
  });
  const rowFont = font(t.fonts?.row, 13, "var(--font-sans)");
  const monoFont = font(t.fonts?.rowMono, 12, "var(--font-mono)");
  const cardFill = fill(fills.card ?? { color: "#000000", opacity: 0.15 }, [0, 0, 0, 1], 0.15);
  const overlayFill = fill(fills.overlay ?? { color: "#000000", opacity: 0.15 }, [0, 0, 0, 1], 0.15);
  const tabFill = fills.tabButtonSelected ? fill(fills.tabButtonSelected, controlBackground, 1) : panelFill;
  const animated = o.animatedPanel ? (parseHex(o.animatedPanelColor) ?? accent) : undefined;
  const st = style(t.style, textPrimary);

  const vars: Record<string, string> = {
    "color-scheme": dark ? "dark" : "light",
    "--color-fg": css(textPrimary),
    "--color-fg-muted": css(textSecondary),
    "--color-fg-dim": css(textTertiary),
    "--color-accent": css(accent),
    "--color-star": css(accent),
    "--color-image": css(hex("imageIndicator") ?? [255, 149, 0, 1]),
    "--color-ready": css(hex("statusReady") ?? [52, 199, 89, 1]),
    "--color-warning": css(hex("statusWarning") ?? [255, 149, 0, 1]),
    "--color-highlight": css(hex("searchHighlight") ?? accent),
    "--color-ink": dark ? "#ffffff" : "#000000",
    "--color-well": dark ? "rgb(0 0 0 / 0.4)" : "rgb(0 0 0 / 0.06)",
    "--color-menu": css(hex("menuBackground") ?? (dark ? [44, 44, 46, 0.95] : [246, 246, 246, 0.97])),
    "--color-sheet": css(hex("sheetBackground") ?? (dark ? [38, 38, 38, 1] : [244, 244, 244, 1])),
    "--color-on-accent": css(accentText),
    "--color-menu-hot": css(hex("menuSelection") ?? accent),
    "--color-menu-hot-fg": css(hex("menuSelectionText") ?? accentText),

    "--panel-bg": panelBg,
    "--panel-shadow": shadows(borderShadow(border(b.panel)), panelGlow ? `0 0 ${px(panelGlow.radius)} ${css(panelGlow.color, panelGlow.alpha)}` : ""),
    "--panel-anim": animated ? css(animated, 0.22) : "transparent",
    "--panel-anim-clear": animated ? css(animated, 0) : "transparent",
    "--panel-anim-period": `${o.animatedPanelPeriod ?? 8}s`,
    "--content-bg": contentBg,
    "--content-shadow": shadows(innerShadow(e.contentAreaInnerShadow), borderShadow(border(b.contentArea))),
    // the search field is filled like the content area (v1's panelFill)
    "--search-bg": contentBg,
    "--search-shadow": shadows(innerShadow(e.searchFieldInnerShadow), borderShadow(border(b.searchField))),
    "--tabbar-bg": fill(fills.tabBar ?? { color: "#000000", opacity: 0.05 }, [0, 0, 0, 1], 0.05).bg,
    "--tabbar-shadow": shadows(innerShadow(e.tabBarInnerShadow), borderShadow(border(b.tabBar))),
    "--tab-bg": tabFill.bg,
    "--row-selected-bg": selected.bg,
    "--row-selected-shadow": selected.shadow,
    "--row-selected-text-shadow": selected.text,
    "--row-hovered-bg": hovered.bg,
    "--row-hovered-shadow": hovered.shadow,
    "--row-hovered-text-shadow": hovered.text,
    "--row-border-color": rowBorder.color,
    "--row-border-width": px(rowBorder.width),
    "--row-border-dash": rowBorder.dash.length ? rowBorder.dash.join(" ") : "none",
    "--row-border-duration": `${rowBorder.duration}s`,
    "--row-border-flash": rowBorder.bright(1),
    "--row-border-sweep": rowBorder.bright(0.7),
    "--card-bg": cardFill.bg,
    "--card-shadow": shadows(borderShadow(border(b.card, css(cardStroke, cardStrokeOpacity), 1))),
    "--overlay-bg": overlayFill.bg,
    "--overlay-blur": px(o.overlayBlurRadius ?? 0),
    "--pill-bg": css(hex("pillBackground") ?? textSecondary, num("pillBackgroundOpacity") ?? 0.12),
    "--key-bg": css(hex("shortcutKeyBackground") ?? [0, 0, 0, 1], num("shortcutKeyBackgroundOpacity") ?? 0.06),
    "--gauge-off": css(hex("gaugeUnfilled") ?? textSecondary, num("gaugeUnfilledOpacity") ?? 0.15),
    "--highlight-bg": highlightBg ? css(highlightBg, num("searchHighlightBackgroundOpacity") ?? 0.15) : "transparent",
    "--highlight-shadow": highlightGlow ? `0 0 ${px(highlightGlow.radius)} ${css(highlightGlow.color, highlightGlow.alpha)}` : "inherit",
    "--separator-bg": sepLayers.join(", "),
    "--separator-shadow": shadows(...sepShadow),
    "--separator-fg": css(hex("separatorTextColor") ?? textSecondary, num("separatorTextOpacity") ?? 1),
    // the settings window: the panel's background, on an opaque one (a window isn't see-through)
    "--window-bg": `${material !== undefined ? solid(standin) : panelFill.bg}, ${solid(css(controlBackground))}`,

    "--radius-panel": px(r.panel),
    "--radius-content": px(r.contentArea),
    "--radius-tabbar": px(r.tabBar),
    "--radius-tab": px(r.tabButton),
    "--radius-row": px(r.row),
    "--radius-card": px(r.card),
    "--radius-search": px(r.searchField),
    "--radius-key": px(r.keyBadge),
    "--radius-picker-row": px(r.pickerRow),
    "--radius-record": px(r.shortcutRecordField),
    "--radius-separator": px(r.separator),
    "--radius-gauge": px(r.gauge),

    "--panel-padding": px(sp.panelPadding),
    "--content-padding": px(sp.contentAreaPadding),
    "--section-spacing": px(sp.sectionSpacing),
    "--row-pad-y": px(sp.rowVerticalPadding),
    "--row-pad-x": px(sp.rowHorizontalPadding),
    "--row-spacing": px(sp.rowSpacing),
    "--row-details-spacing": px(sp.rowDetailsSpacing),
    "--separator-height": px(sp.separatorHeight),
    "--separator-inset": px(sp.separatorInset),
    "--separator-thickness": px(sp.separatorThickness),

    "--font-row": rowFont.family,
    "--font-row-size": rowFont.size,
    "--font-row-weight": rowFont.weight,
    "--font-row-mono": monoFont.family,
    "--font-row-mono-size": monoFont.size,
    "--font-row-mono-weight": monoFont.weight,
    ...st.vars,
  };
  const attrs: Record<string, string> = {
    "data-theme": t.id,
    "data-appearance": dark ? "dark" : "light",
    "data-row-border": rowBorder.width > 0 ? (rowBorder.animation === "flash" || rowBorder.animation === "sweep" ? rowBorder.animation : "plain") : "none",
    "data-panel-anim": animated ? "on" : "off",
    ...st.attrs,
  };
  return { vars, attrs, dark };
}

/**
 * The style section as variables and attributes; every attribute always has a
 * value (applyTheme doesn't remove the last theme's), an unknown one the plain look.
 */
export function style(s: Style | undefined, textPrimary: Color): { vars: Record<string, string>; attrs: Record<string, string> } {
  const one = (v: string | undefined, of: string[], none: string) => (v !== undefined && of.includes(v) ? v : none);
  const glow = Math.max(0, Math.min(1, s?.glow ?? 0));
  const label = !!(s?.labelFont || s?.labelCase === "upper" || s?.labelTracking);
  return {
    vars: {
      "--font-label": s?.labelFont ? `${s.labelFont}, var(--font-sans)` : "var(--font-sans)",
      "--label-case": s?.labelCase === "upper" ? "uppercase" : "none",
      "--label-tracking": s?.labelTracking ? `${round(s.labelTracking)}em` : "normal",
      "--glow": String(round(glow)),
      "--metal": css(parseHex(s?.metal) ?? [59, 64, 71, 1]),
      "--metal-fg": css(parseHex(s?.metalText) ?? textPrimary),
    },
    attrs: {
      "data-label": label ? "on" : "off",
      "data-corners": one(s?.corners, ["chamfer"], "round"),
      "data-frame": one(s?.frame, ["brackets"], "none"),
      "data-glow": glow > 0 ? "on" : "off",
      "data-backdrop": one(s?.backdrop, ["grid"], "none"),
      "data-scanlines": s?.scanlines ? "on" : "off",
      "data-selection": one(s?.selection, ["edge"], "fill"),
      "data-surface": one(s?.surface, ["metal", "raised"], "flat"),
      "data-panels": one(s?.panels, ["lcd"], "plain"),
    },
  };
}

let applied: string[] = [];
let current: { t: ThemeFile; native: boolean } | undefined;

/** Puts the theme on the page (its root's variables and data attributes); again when the system's appearance changes. */
export function applyTheme(t: ThemeFile, native: boolean) {
  if (!current) window.matchMedia?.("(prefers-color-scheme: dark)").addEventListener?.("change", () => current && applyTheme(current.t, current.native));
  current = { t, native };
  const root = document.documentElement;
  const systemDark = window.matchMedia?.("(prefers-color-scheme: dark)").matches ?? true;
  const { vars, attrs } = resolve(t, native, systemDark);
  for (const k of applied) root.style.removeProperty(k);
  for (const [k, v] of Object.entries(vars)) root.style.setProperty(k, v);
  applied = Object.keys(vars);
  for (const [k, v] of Object.entries(attrs)) root.setAttribute(k, v);
}
