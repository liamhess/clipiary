import { describe, expect, it } from "vitest";
import { resolve, type ThemeFile } from "./theme";

// the built-in themes (internal/themes/builtin)
const builtins = Object.values(import.meta.glob<ThemeFile>("../../../internal/themes/builtin/*.json", { eager: true, import: "default" }));
const byId = (id: string) => builtins.find((t) => t.id === id)!;
const MINE = "5BD84CA3-0593-46F5-80DF-E444D413BAE5";

describe("themes", () => {
  it("resolves every built-in theme fully", () => {
    expect(builtins).toHaveLength(17);
    for (const t of builtins) {
      const { vars } = resolve(t, true);
      for (const [k, v] of Object.entries(vars)) {
        expect(v, `${t.name} ${k}`).not.toMatch(/undefined|NaN/);
        expect(v, `${t.name} ${k}`).not.toBe("");
      }
    }
  });

  it("resolves Mine as v2 drew it before themes", () => {
    const { vars, attrs } = resolve(byId(MINE), true);
    expect(vars["--panel-bg"]).toBe("linear-gradient(rgb(94 94 94 / 1), rgb(94 94 94 / 1))");
    expect(vars["--content-bg"]).toBe("linear-gradient(rgb(0 0 0 / 0.76), rgb(0 0 0 / 0.76))");
    expect(vars["--content-shadow"]).toBe("inset 3px 1px 3px rgb(0 0 0 / 0.8)");
    expect(vars["--search-bg"]).toBe(vars["--content-bg"]);
    expect(vars["--tabbar-shadow"]).toBe("inset 1px 1px 1px rgb(0 0 0 / 0.8)");
    expect(vars["--tab-bg"]).toBe("linear-gradient(rgb(255 255 255 / 0.27), rgb(255 255 255 / 0.27))");
    // a transparent fill: no glow, only the inner color's tint
    expect(vars["--row-selected-shadow"]).toBe("0 0 10px rgb(0 150 255 / 0), 0 0 3px rgb(0 150 255 / 0)");
    expect(vars["--row-selected-bg"]).toMatch(/^linear-gradient\(rgb\(0 150 255 \/ 0\.191\)/);
    expect(vars["--row-border-dash"]).toBe("6 1");
    expect(attrs["data-row-border"]).toBe("flash");
    expect(vars["--color-accent"]).toBe("var(--system-accent)");
    expect(vars["--highlight-shadow"]).toBe("0 0 5px rgb(255 204 0 / 0.8)");
    expect(vars["--radius-panel"]).toBe("14px");
    expect(vars["--row-spacing"]).toBe("1px");
  });

  it("resolves the style section (kubewing's themes) and has a plain look without one", () => {
    const plain = resolve(byId(MINE), true);
    expect(plain.attrs).toMatchObject({
      "data-label": "off",
      "data-corners": "round",
      "data-frame": "none",
      "data-glow": "off",
      "data-backdrop": "none",
      "data-scanlines": "off",
      "data-selection": "fill",
      "data-surface": "flat",
      "data-panels": "plain",
    });
    expect(plain.vars["--color-on-accent"]).toBe("rgb(255 255 255 / 1)");
    expect(plain.vars["--color-menu-hot"]).toBe("var(--system-accent)");
    expect(plain.vars["--color-menu"]).toBe("rgb(44 44 46 / 0.95)");
    // no text glow: the text's own (an LCD's)
    expect(plain.vars["--row-hovered-text-shadow"]).toBe("inherit");

    const blue = resolve(byId("cyberpunk-blue"), true);
    expect(blue.attrs).toMatchObject({ "data-label": "on", "data-corners": "chamfer", "data-frame": "brackets", "data-glow": "on", "data-backdrop": "grid", "data-scanlines": "on", "data-selection": "edge" });
    expect(blue.vars["--font-label"]).toBe("Avenir Next Condensed, DIN Condensed, Arial Narrow, var(--font-sans)");
    expect(blue.vars["--label-case"]).toBe("uppercase");
    expect(blue.vars["--label-tracking"]).toBe("0.12em");
    expect(blue.vars["--glow"]).toBe("0.6");
    expect(blue.vars["--color-on-accent"]).toBe("rgb(8 17 27 / 1)");
    expect(blue.vars["--color-menu-hot"]).toBe("rgb(22 48 74 / 1)");
    expect(blue.vars["--color-menu"]).toBe("rgb(13 26 41 / 0.949)");

    const space = resolve(byId("space-deck"), true);
    expect(space.attrs).toMatchObject({ "data-surface": "metal", "data-panels": "lcd", "data-frame": "none" });
    expect(space.vars["--metal"]).toBe("rgb(42 46 51 / 1)");
    expect(space.vars["--metal-fg"]).toBe("rgb(227 232 238 / 1)");
    expect(resolve(byId("elegant"), true).attrs["data-surface"]).toBe("raised");

    // unknown values: the plain look; glow kept within 0–1
    const odd = resolve({ id: "x", name: "X", style: { corners: "wavy", surface: "wood", glow: 3 } }, true);
    expect(odd.attrs["data-corners"]).toBe("round");
    expect(odd.attrs["data-surface"]).toBe("flat");
    expect(odd.vars["--glow"]).toBe("1");
  });

  it("follows v1's materials, appearances and fallbacks", () => {
    // a material theme: the window's vibrancy shows through, or a stand-in in the browser
    expect(resolve(byId("default"), true).vars["--panel-bg"]).toBe("transparent");
    expect(resolve(byId("default"), false).vars["--panel-bg"]).toMatch(/^linear-gradient\(rgb\(40 40 42\)/);
    // macOS Light: light, and its content area is the material too
    const light = resolve(byId("macos-light"), true);
    expect(light.dark).toBe(false);
    expect(light.vars["--content-bg"]).toBe("transparent");
    expect(light.vars["--color-fg"]).toBe("rgb(0 0 0 / 0.85)");
    // Rose: its own accent; the selected row's fill
    const rose = resolve(byId("rose"), true).vars;
    expect(rose["--color-accent"]).toBe("rgb(232 160 191 / 1)");
    expect(rose["--row-selected-bg"]).toBe("linear-gradient(rgb(232 160 191 / 0.16), rgb(232 160 191 / 0.16))");
    // Default: no row color, so the accent's
    expect(resolve(byId("default"), true).vars["--row-selected-bg"]).toBe("linear-gradient(color-mix(in srgb, var(--system-accent) 30%, transparent), color-mix(in srgb, var(--system-accent) 30%, transparent))");
    // Vapor: gradients, the animated panel; Neon Noir: the sweep
    const vapor = resolve(byId("vapor"), true);
    expect(vapor.vars["--panel-bg"]).toBe("linear-gradient(to bottom, rgb(26 16 40 / 0.95), rgb(34 14 56 / 0.95))");
    expect(vapor.vars["--tab-bg"]).toMatch(/^linear-gradient\(to right, /);
    expect(vapor.attrs["data-panel-anim"]).toBe("on");
    expect(resolve(byId("neon-noir"), true).attrs["data-row-border"]).toBe("sweep");
    // Deep Space: a mesh (no canvas here: v1's two-color fallback)
    expect(resolve(byId("deep-space"), true).vars["--panel-bg"]).toMatch(/^linear-gradient\(to bottom right, rgb\(32 0 16 \/ 0\.95\)/);
    // Metal: its mono font
    expect(resolve(byId("metal"), true).vars["--font-row-mono"]).toBe('"InconsolataGo Nerd Font", var(--font-mono)');
    // a bare file: v1's defaults throughout
    const bare = resolve({ id: "x", name: "X" }, true).vars;
    expect(bare["--panel-bg"]).toBe("transparent");
    expect(bare["--panel-padding"]).toBe("12px");
    expect(bare["--card-shadow"]).toBe("inset 0 0 0 1px rgb(255 255 255 / 0.08)");
  });
});
