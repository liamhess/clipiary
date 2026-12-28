/**
 * Numbers, dates and search highlights as v1 wrote them, in the user's
 * region (the backend's Locale: macOS' own, not the webview's language).
 */
import type { Locale } from "./api";

/** A count with the region's grouping separator (2.500 in Germany). */
export function count(n: number, l?: Locale): string {
  const sep = l?.grouping ?? ",";
  return String(Math.trunc(n)).replace(/\B(?=(\d{3})+(?!\d))/g, sep);
}

/** v1's compactCharCount: 999, 1.2k / 2k, 12k. */
export function compact(n: number, l?: Locale): string {
  if (n < 1000) return String(n);
  if (n < 10_000) {
    const k = n / 1000;
    return Number.isInteger(k) ? `${k}k` : `${(Math.floor(k * 10) / 10).toFixed(1).replace(".", l?.decimal ?? ".")}k`;
  }
  return `${Math.floor(n / 1000)}k`;
}

const sameDay = (a: Date, b: Date) => a.getFullYear() === b.getFullYear() && a.getMonth() === b.getMonth() && a.getDate() === b.getDate();

function time(d: Date, l?: Locale): string {
  return new Intl.DateTimeFormat(l?.id, { hour: "numeric", minute: "2-digit", hour12: l ? !l.hour24 : undefined }).format(d);
}

/** The details line's date: "Today, 15:45", else the short date and time (v1). */
export function when(iso: string, l?: Locale, now = new Date()): string {
  const d = new Date(iso);
  if (sameDay(d, now)) return `Today, ${time(d, l)}`;
  return `${new Intl.DateTimeFormat(l?.id, { day: "numeric", month: "short", year: "numeric" }).format(d)}, ${time(d, l)}`;
}

/** A span of text, highlighted or not. */
export interface Span {
  text: string;
  hit?: boolean;
}

/**
 * The search terms' matches in s, case-insensitive (v1's buildHighlightAttrs):
 * at most 10 per string, 3 for a one-character term, terms in their order.
 */
export function highlight(s: string, terms: string[]): Span[] {
  if (terms.length === 0 || s === "") return [{ text: s }];
  const lower = s.toLowerCase();
  // lowercasing can change lengths (İ): highlight only where it doesn't
  if (lower.length !== s.length) return [{ text: s }];
  const marks = new Uint8Array(s.length);
  let total = 0;
  for (const t of terms) {
    const cap = t.length === 1 ? 3 : 10;
    let n = 0;
    let from = 0;
    for (;;) {
      if (total >= 10 || n >= cap) break;
      const i = lower.indexOf(t, from);
      if (i < 0) break;
      marks.fill(1, i, i + t.length);
      total++;
      n++;
      from = i + t.length;
    }
    if (total >= 10) break;
  }
  const out: Span[] = [];
  let start = 0;
  for (let i = 1; i <= s.length; i++) {
    if (i === s.length || marks[i] !== marks[start]) {
      out.push(marks[start] ? { text: s.slice(start, i), hit: true } : { text: s.slice(start, i) });
      start = i;
    }
  }
  return out;
}

/** The query's terms as the backend matches them: lowercased, split on whitespace. */
export function terms(query: string): string[] {
  return query.toLowerCase().split(/\s+/).filter(Boolean);
}

/**
 * About how many characters a line of a row's text shows in a panel this wide:
 * rather too few, so that a match is never taken for visible when it isn't.
 * A guess, as measuring the rows would cost a layout on every keystroke.
 */
export function lineChars(panel: number, fontSize: number): number {
  // the paddings, the icon and the row's usual badges and buttons
  const text = panel - 190;
  return Math.max(12, Math.floor(text / ((fontSize || 13) * 0.6)));
}
