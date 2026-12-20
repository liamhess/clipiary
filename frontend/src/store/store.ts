/**
 * The frontend's state: what Go pushes (settings, panel, updater) and the
 * panel's own UI state. connect() wires the transport's events into it.
 */
import { create } from "zustand";
import { api, Events, setTransport, type Info, type PanelState, type Settings, type UpdateStatus } from "../api";
import type { Transport } from "../transport";

/** An overlay over the list; at most one at a time. */
export type Overlay = { kind: "update" } | { kind: "keyboard" } | { kind: "confirmClear" };

export interface AppState {
  info?: Info;
  settings?: Settings;
  panel: PanelState;
  update?: UpdateStatus;
  overlay?: Overlay;
  query: string;
  /** Counts requests to focus the search field (the panel opened, ⌘F). */
  focusSearch: number;
}

export const useApp = create<AppState>(() => ({ panel: { open: false, opened: 0 }, query: "", focusSearch: 0 }));

/** The panel opened: back to the start, as v1 did on every opening. */
export function panelOpened() {
  useApp.setState((s) => ({ query: "", overlay: s.overlay?.kind === "update" ? s.overlay : undefined, focusSearch: s.focusSearch + 1 }));
}

export function setOverlay(overlay: Overlay | undefined) {
  const before = useApp.getState().overlay;
  useApp.setState({ overlay });
  // the update overlay keeps the panel open when it loses focus (v1 did the same)
  const was = before?.kind === "update";
  const is = overlay?.kind === "update";
  if (was !== is) void api.keepPanelOpen("update", is);
}

export async function connect(t: Transport) {
  setTransport(t);
  t.on<Settings>(Events.settings, (settings) => useApp.setState({ settings }));
  t.on<UpdateStatus>(Events.update, (update) => useApp.setState({ update }));
  t.on<PanelState>(Events.panel, (panel) => {
    const prev = useApp.getState().panel;
    useApp.setState({ panel });
    if (panel.open && panel.opened !== prev.opened) panelOpened();
  });
  t.on<string>(Events.command, (cmd) => {
    if (cmd === "checkUpdates") {
      setOverlay({ kind: "update" });
      void api.checkUpdate().catch(() => {});
    }
  });
  const [info, settings, panel, update] = await Promise.all([api.info(), api.getSettings(), api.panelState(), api.updateStatus()]);
  useApp.setState({ info, settings, panel, update });
  panelOpened();
}
