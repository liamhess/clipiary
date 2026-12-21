/**
 * Keys as macOS sees them: the settings store shortcuts as virtual key codes
 * with NSEvent modifier bits (v1's values), so the browser's KeyboardEvent.code
 * is mapped to those, and shortcuts display as v1 showed them.
 */
import type { Shortcut } from "../api";

export const SHIFT = 1 << 17;
export const CONTROL = 1 << 18;
export const OPTION = 1 << 19;
export const COMMAND = 1 << 20;

/** KeyboardEvent.code → macOS virtual key code (ANSI layout positions, as the codes are). */
export const keyCodes: Record<string, number> = {
  KeyA: 0, KeyS: 1, KeyD: 2, KeyF: 3, KeyH: 4, KeyG: 5, KeyZ: 6, KeyX: 7, KeyC: 8, KeyV: 9, IntlBackslash: 10,
  KeyB: 11, KeyQ: 12, KeyW: 13, KeyE: 14, KeyR: 15, KeyY: 16, KeyT: 17, Digit1: 18, Digit2: 19, Digit3: 20,
  Digit4: 21, Digit6: 22, Digit5: 23, Equal: 24, Digit9: 25, Digit7: 26, Minus: 27, Digit8: 28, Digit0: 29,
  BracketRight: 30, KeyO: 31, KeyU: 32, BracketLeft: 33, KeyI: 34, KeyP: 35, Enter: 36, KeyL: 37, KeyJ: 38,
  Quote: 39, KeyK: 40, Semicolon: 41, Backslash: 42, Comma: 43, Slash: 44, KeyN: 45, KeyM: 46, Period: 47,
  Tab: 48, Space: 49, Backquote: 50, Backspace: 51, Escape: 53, NumpadEnter: 76,
  F5: 96, F6: 97, F7: 98, F3: 99, F8: 100, F9: 101, F11: 103, F10: 109, F12: 111,
  Home: 115, PageUp: 116, Delete: 117, F4: 118, End: 119, F2: 120, PageDown: 121, F1: 122,
  ArrowLeft: 123, ArrowRight: 124, ArrowDown: 125, ArrowUp: 126,
};

/** v1's key names (GlobalShortcut.keyNames). */
const keyNames: Record<number, string> = {
  0: "A", 1: "S", 2: "D", 3: "F", 4: "H", 5: "G", 6: "Z", 7: "X", 8: "C", 9: "V", 11: "B", 12: "Q", 13: "W",
  14: "E", 15: "R", 16: "Y", 17: "T", 18: "1", 19: "2", 20: "3", 21: "4", 22: "6", 23: "5", 24: "=", 25: "9",
  26: "7", 27: "-", 28: "8", 29: "0", 30: "]", 31: "O", 32: "U", 33: "[", 34: "I", 35: "P", 37: "L", 38: "J",
  39: "'", 40: "K", 41: ";", 42: "\\", 43: ",", 44: "/", 45: "N", 46: "M", 47: ".", 49: "Space", 50: "`",
  36: "Return", 48: "Tab", 51: "Delete", 53: "Esc", 123: "Left", 124: "Right", 125: "Down", 126: "Up",
};

export interface KeyLike {
  code: string;
  shiftKey: boolean;
  ctrlKey: boolean;
  altKey: boolean;
  metaKey: boolean;
}

/** An event's modifiers as NSEvent bits. */
export function modifiers(e: KeyLike): number {
  return (e.shiftKey ? SHIFT : 0) | (e.ctrlKey ? CONTROL : 0) | (e.altKey ? OPTION : 0) | (e.metaKey ? COMMAND : 0);
}

/** An event as a shortcut (undefined: a key without a macOS code). */
export function shortcutOf(e: KeyLike): Shortcut | undefined {
  const keyCode = keyCodes[e.code];
  return keyCode === undefined ? undefined : { keyCode, modifiers: modifiers(e) };
}

/** The event is the shortcut, with exactly its modifiers. */
export function matches(e: KeyLike, s: Shortcut | undefined): boolean {
  const k = keyCodes[e.code];
  return !!s && k !== undefined && (k === s.keyCode || (s.keyCode === 36 && k === 76)) && modifiers(e) === s.modifiers;
}

/** How v1 displayed a shortcut: ^⌥⇧⌘ then the key's name. */
export function display(s: Shortcut): string {
  const m = s.modifiers;
  return (m & CONTROL ? "^" : "") + (m & OPTION ? "⌥" : "") + (m & SHIFT ? "⇧" : "") + (m & COMMAND ? "⌘" : "") + (keyNames[s.keyCode] ?? `Key ${s.keyCode}`);
}

/**
 * The row to select after moving by delta from current in rows (v1's
 * moveSelection): clamped to the list, skipping separators. On a separator
 * at either end it steps back to the nearest item before it (v1 stayed put
 * then, so a page down at a tab ending in a separator did nothing).
 * separators: whether each row is one.
 */
export function moveIndex(separators: boolean[], current: number, delta: number): number {
  const n = separators.length;
  if (n === 0) return -1;
  if (current < 0) return delta >= 0 ? first(separators) : last(separators);
  let i = Math.min(Math.max(current + delta, 0), n - 1);
  const step = delta > 0 ? 1 : -1;
  while (i > 0 && i < n - 1 && separators[i]) i += step;
  while (separators[i] && i !== current) i -= step;
  return i;
}

export const first = (separators: boolean[]) => separators.findIndex((s) => !s);
export const last = (separators: boolean[]) => separators.findLastIndex((s) => !s);
