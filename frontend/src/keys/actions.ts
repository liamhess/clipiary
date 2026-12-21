/**
 * What a key in the panel does (v1's AppDelegate key monitor, Spec.md §6.2),
 * as a pure function of the key and the panel's state.
 */
import type { Settings } from "../api";
import { COMMAND, CONTROL, matches, modifiers, OPTION, type KeyLike } from "./keys";

export type Action =
  | { kind: "move"; delta: number }
  | { kind: "page"; delta: number }
  | { kind: "first" }
  | { kind: "last" }
  | { kind: "tab"; delta: number }
  | { kind: "preview" }
  | { kind: "paste"; format: "default" | "alt" | "raw" | "markdown" }
  | { kind: "delete" }
  | { kind: "escape" }
  | { kind: "focusSearch" }
  | { kind: "favorite" }
  | { kind: "settings" }
  | { kind: "reloadTheme" }
  | { kind: "contextMenu" };

export interface KeyContext {
  settings?: Settings;
  /** the search field is empty (←/→, Space, ⌫ act on the list then) */
  searchEmpty: boolean;
  /** the selected item has a rich form (raw source and Markdown need one) */
  selectedRich: boolean;
}

export function keyAction(e: KeyLike, ctx: KeyContext): Action | undefined {
  const s = ctx.settings;
  // the configurable in-panel shortcuts first, with their exact modifiers
  if (s) {
    if (matches(e, s.localAltPasteHotKey)) return { kind: "paste", format: "alt" };
    if (matches(e, s.localRawSourcePasteHotKey)) return ctx.selectedRich ? { kind: "paste", format: "raw" } : undefined;
    if (matches(e, s.localMarkdownPasteHotKey)) return ctx.selectedRich ? { kind: "paste", format: "markdown" } : undefined;
    if (matches(e, s.localContextMenuHotKey)) return { kind: "contextMenu" };
  }
  const mods = modifiers(e);
  if (mods === COMMAND || mods === OPTION) {
    if (e.code === "ArrowUp") return { kind: "first" };
    if (e.code === "ArrowDown") return { kind: "last" };
  }
  if (mods === COMMAND) {
    if (e.code === "KeyF") return { kind: "focusSearch" };
    if (e.code === "KeyD") return { kind: "favorite" };
    if (e.code === "Comma") return { kind: "settings" };
  }
  // v1's ⌃R: the theme's file again (one being edited)
  if (mods === CONTROL && e.code === "KeyR") return { kind: "reloadTheme" };
  // anything else with ⌘, ⌥ or ⌃ is the system's (text editing, quitting)
  if (e.metaKey || e.altKey || e.ctrlKey) return undefined;
  if (e.shiftKey && e.code !== "Space") return undefined;
  switch (e.code) {
    case "Escape":
      return { kind: "escape" };
    case "ArrowDown":
      return { kind: "move", delta: 1 };
    case "ArrowUp":
      return { kind: "move", delta: -1 };
    case "PageDown":
      return { kind: "page", delta: 1 };
    case "PageUp":
      return { kind: "page", delta: -1 };
    case "Home":
      return { kind: "first" };
    case "End":
      return { kind: "last" };
    case "Enter":
    case "NumpadEnter":
      return { kind: "paste", format: "default" };
  }
  if (!ctx.searchEmpty) return undefined;
  switch (e.code) {
    case "Space":
      return e.shiftKey ? undefined : { kind: "preview" };
    case "ArrowLeft":
      return { kind: "tab", delta: -1 };
    case "ArrowRight":
      return { kind: "tab", delta: 1 };
    case "Backspace":
    case "Delete":
      return { kind: "delete" };
  }
  return undefined;
}
