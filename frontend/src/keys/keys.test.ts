import { describe, expect, it } from "vitest";
import type { Settings } from "../api";
import { keyAction } from "./actions";
import { COMMAND, CONTROL, display, matches, moveIndex, OPTION, SHIFT } from "./keys";

const key = (code: string, m: Partial<{ shift: boolean; ctrl: boolean; alt: boolean; meta: boolean }> = {}) => ({
  code,
  shiftKey: !!m.shift,
  ctrlKey: !!m.ctrl,
  altKey: !!m.alt,
  metaKey: !!m.meta,
});

const settings = {
  localAltPasteHotKey: { keyCode: 36, modifiers: SHIFT },
  localRawSourcePasteHotKey: { keyCode: 36, modifiers: OPTION | SHIFT },
  localMarkdownPasteHotKey: { keyCode: 36, modifiers: OPTION },
  localContextMenuHotKey: { keyCode: 36, modifiers: COMMAND },
} as Settings;

describe("shortcuts", () => {
  it("display as v1 did", () => {
    expect(display({ keyCode: 9, modifiers: COMMAND | SHIFT })).toBe("⇧⌘V");
    expect(display({ keyCode: 35, modifiers: CONTROL | OPTION | COMMAND })).toBe("^⌥⌘P");
    expect(display({ keyCode: 36, modifiers: OPTION })).toBe("⌥Return");
    expect(display({ keyCode: 99, modifiers: COMMAND })).toBe("⌘Key 99");
  });
  it("match with exact modifiers", () => {
    expect(matches(key("Enter", { shift: true }), settings.localAltPasteHotKey)).toBe(true);
    expect(matches(key("Enter", { shift: true, alt: true }), settings.localAltPasteHotKey)).toBe(false);
    expect(matches(key("NumpadEnter", { alt: true }), settings.localMarkdownPasteHotKey)).toBe(true);
  });
});

describe("moveIndex", () => {
  const rows = [true, false, false, true, false, true];
  it("skips separators and stays at the ends", () => {
    expect(moveIndex(rows, 2, 1)).toBe(4);
    expect(moveIndex(rows, 4, -1)).toBe(2);
    expect(moveIndex(rows, 1, -1)).toBe(1); // a separator at the top: stays
    expect(moveIndex(rows, 4, 1)).toBe(4); // and at the bottom
    expect(moveIndex(rows, 1, 10)).toBe(4);
    expect(moveIndex(rows, -1, 1)).toBe(1);
    expect(moveIndex([], 0, 1)).toBe(-1);
  });
});

describe("keyAction", () => {
  const ctx = { settings, searchEmpty: true, selectedRich: true };
  it("maps the panel's keys", () => {
    expect(keyAction(key("ArrowDown"), ctx)).toEqual({ kind: "move", delta: 1 });
    expect(keyAction(key("ArrowUp", { meta: true }), ctx)).toEqual({ kind: "first" });
    expect(keyAction(key("ArrowDown", { alt: true }), ctx)).toEqual({ kind: "last" });
    expect(keyAction(key("Enter"), ctx)).toEqual({ kind: "paste", format: "default" });
    expect(keyAction(key("Enter", { shift: true }), ctx)).toEqual({ kind: "paste", format: "alt" });
    expect(keyAction(key("Enter", { alt: true }), ctx)).toEqual({ kind: "paste", format: "markdown" });
    expect(keyAction(key("Enter", { alt: true, shift: true }), ctx)).toEqual({ kind: "paste", format: "raw" });
    expect(keyAction(key("Enter", { meta: true }), ctx)).toEqual({ kind: "contextMenu" });
    expect(keyAction(key("KeyD", { meta: true }), ctx)).toEqual({ kind: "favorite" });
    expect(keyAction(key("KeyC", { meta: true }), ctx)).toBeUndefined();
    expect(keyAction(key("Space"), ctx)).toEqual({ kind: "preview" });
    expect(keyAction(key("ArrowRight"), ctx)).toEqual({ kind: "tab", delta: 1 });
    expect(keyAction(key("Backspace"), ctx)).toEqual({ kind: "delete" });
    expect(keyAction(key("KeyA"), ctx)).toBeUndefined();
  });
  it("leaves text editing keys to a non-empty search", () => {
    const typing = { ...ctx, searchEmpty: false };
    for (const c of ["Space", "ArrowLeft", "ArrowRight", "Backspace"]) expect(keyAction(key(c), typing)).toBeUndefined();
    expect(keyAction(key("ArrowDown"), typing)).toEqual({ kind: "move", delta: 1 });
  });
  it("needs a rich item for raw source and Markdown", () => {
    expect(keyAction(key("Enter", { alt: true }), { ...ctx, selectedRich: false })).toBeUndefined();
  });
});
