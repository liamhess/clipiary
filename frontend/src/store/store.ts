/**
 * The frontend's state: what Go pushes (settings, panel, updater) and the
 * panel's own UI state. connect() wires the transport's events into it.
 */
import { create } from "zustand";
import { api, Events, HistoryTab, setTransport, type Info, type PanelState, type Permissions, type Settings, type UpdateStatus, type View } from "../api";
import { lineChars } from "../format";
import type { Transport } from "../transport";
import { applyTheme, type Theme } from "../theme/theme";

/** A context menu's entry. */
export type MenuItem =
  | { label: string; run: () => void; key?: string; disabled?: boolean; destructive?: boolean }
  | "separator";

/** An overlay over the list; at most one at a time. */
export type Overlay =
  | { kind: "update" }
  | { kind: "keyboard" }
  | { kind: "confirm"; title: string; message: string; action: string; destructive?: boolean; run: () => void }
  /** run returns an error to show (the prompt stays), or nothing (it closes) */
  | { kind: "prompt"; title: string; message: string; value: string; action: string; run: (value: string) => Promise<string | undefined> }
  /** at x,y in the panel; keys: single-letter keys choose (the ⌘↩ menu) */
  | { kind: "menu"; x: number; y: number; items: MenuItem[]; keys?: boolean; label: string }
  | { kind: "picker"; id: string };

export interface AppState {
  info?: Info;
  permissions?: Permissions;
  settings?: Settings;
  panel: PanelState;
  update?: UpdateStatus;
  overlay?: Overlay;
  query: string;
  /** Counts requests to focus the search field (the panel opened, ⌘F). */
  focusSearch: number;
  /** The selected tab: HistoryTab or a favorite tab's name. */
  tab: string;
  view?: View;
  /** How many rows to ask for: grows as the list scrolls down. */
  limit: number;
  selected?: string;
  /** The row under the pointer. One id, not a flag per row: WebKit doesn't always say that the pointer left (the panel hiding). */
  hovered?: string;
  /** The preview of the selected item shows (Space). */
  preview: boolean;
  /** The next selection scrolls to the middle (after switching tabs). */
  center: boolean;
  /** The separator being named (inline). */
  editingSeparator?: string;
}

/** Rows asked for at first, and added when the list nears its end. */
export const PAGE = 200;

export const useApp = create<AppState>(() => ({ panel: { open: false, opened: 0 }, query: "", focusSearch: 0, tab: HistoryTab, limit: PAGE, preview: false, center: false }));

/**
 * Back to the start, as v1 did on every opening (History, first item, no
 * search). Done as the panel hides, so it doesn't show the last search for a
 * moment when it opens again.
 */
export function panelClosed() {
  useApp.setState((s) => ({
    query: "",
    tab: HistoryTab,
    limit: PAGE,
    selected: undefined,
    hovered: undefined,
    preview: false,
    editingSeparator: undefined,
    overlay: s.overlay?.kind === "update" ? s.overlay : undefined,
  }));
  void refresh();
}

/** The panel opened: the reset already happened when it hid; the first item (new ones may have come meanwhile). */
export function panelOpened() {
  useApp.setState((s) => ({
    query: "",
    tab: HistoryTab,
    limit: PAGE,
    hovered: undefined,
    preview: false,
    center: true,
    editingSeparator: undefined,
    overlay: s.overlay?.kind === "update" ? s.overlay : undefined,
    focusSearch: s.focusSearch + 1,
  }));
  void refresh(true);
  // a theme file edited meanwhile shows now (v1 watched the folder)
  void api.reloadTheme().catch(() => {});
}

/** The pointer is on row id, or left it (on: false); a leave that comes after another row's enter changes nothing. */
export function hover(id: string, on: boolean) {
  const { hovered } = useApp.getState();
  if (on ? hovered !== id : hovered === id) useApp.setState({ hovered: on ? id : undefined });
}

/** How many characters a row's line shows (0, no matching lines, without a page: unit tests). */
function rowWidth(): number {
  if (typeof window === "undefined") return 0;
  return lineChars(window.innerWidth, parseFloat(document.documentElement.style.getPropertyValue("--font-row-size")));
}

let asked = 0;

/** Fetches the view for the current tab, search and limit; a newer request wins. first: select the first row. */
export async function refresh(first = false) {
  const { tab, query, limit } = useApp.getState();
  const n = ++asked;
  const view = await api.view(tab, query, limit, rowWidth());
  if (n !== asked) return;
  useApp.setState((s) => ({ view, selected: keepSelection(first ? undefined : s.selected, view) }));
}

/** The selection stays on its item while it's visible, else the first row (no separators). */
function keepSelection(id: string | undefined, v: View): string | undefined {
  if (id && v.rows.some((r) => r.id === id && !r.separator)) return id;
  return v.rows.find((r) => !r.separator)?.id;
}

export function setQuery(query: string) {
  useApp.setState({ query, limit: PAGE });
  void refresh();
}

export function setTab(tab: string) {
  useApp.setState((s) => ({ tab, limit: PAGE, selected: undefined, preview: false, center: true, focusSearch: s.focusSearch + 1 }));
  void refresh();
}

/** The list scrolled near its end: more rows, if there are. */
export function more() {
  const { view, limit } = useApp.getState();
  if (!view || view.total <= limit) return;
  useApp.setState({ limit: limit + PAGE });
  void refresh();
}

export function setOverlay(overlay: Overlay | undefined) {
  const before = useApp.getState().overlay;
  useApp.setState({ overlay });
  // the update overlay keeps the panel open when it loses focus (v1 did the same)
  const was = before?.kind === "update";
  const is = overlay?.kind === "update";
  if (was !== is) void api.keepPanelOpen("update", is);
}

/** Shows the theme, and every one chosen later (all windows: the panel, the settings, the preview). */
export async function themed(t: Transport, native: boolean) {
  t.on<Theme>(Events.theme, (th) => applyTheme(th.data, native));
  const th = await api.theme();
  applyTheme(th.data, native);
}

export async function connect(t: Transport) {
  setTransport(t);
  t.on<Settings>(Events.settings, (settings) => useApp.setState({ settings }));
  t.on<number>(Events.history, () => void refresh());
  t.on<Permissions>(Events.permissions, (permissions) => useApp.setState({ permissions }));
  t.on<UpdateStatus>(Events.update, (update) => useApp.setState({ update }));
  t.on<PanelState>(Events.panel, (panel) => {
    const prev = useApp.getState().panel;
    useApp.setState({ panel });
    if (panel.open && panel.opened !== prev.opened) panelOpened();
    else if (!panel.open && prev.open) panelClosed();
  });
  t.on<string>(Events.command, (cmd) => {
    if (cmd === "checkUpdates") {
      setOverlay({ kind: "update" });
      void api.checkUpdate().catch(() => {});
    }
  });
  const [info, settings, panel, update, permissions] = await Promise.all([api.info(), api.getSettings(), api.panelState(), api.updateStatus(), api.permissions()]);
  await themed(t, !info.headless);
  useApp.setState({ info, settings, panel, update, permissions });
  panelOpened();
}
