/**
 * The backend's API (internal/app.App) and its types, as the Go side
 * serializes them. Every call goes through the transport set by connect().
 */
import type { Transport } from "./transport";

export interface Shortcut {
  keyCode: number;
  /** NSEvent modifier bits: ⇧ 1<<17, ⌃ 1<<18, ⌥ 1<<19, ⌘ 1<<20 */
  modifiers: number;
}

/** internal/settings.Settings */
export interface Settings {
  clipboardMonitoringEnabled: boolean;
  copyOnSelectEnabled: boolean;
  copyOnSelectSmartPasteEnabled: boolean;
  minimumSelectionLength: number;
  copyOnSelectCooldownMilliseconds: number;
  copyOnSelectBufferLimit: number;
  ignoredBundleIDs: string[];
  historyLimit: number;
  globalHotKey: Shortcut;
  quickPasteHotKey: Shortcut;
  globalAltPasteHotKey: Shortcut;
  localAltPasteHotKey: Shortcut;
  localRawSourcePasteHotKey: Shortcut;
  localMarkdownPasteHotKey: Shortcut;
  localContextMenuHotKey: Shortcut;
  panelWidth: number;
  panelHeight: number;
  moveToTopOnPaste: boolean;
  moveToTopSkipFavorites: boolean;
  moveToTopSkipFavoriteTabs: string[] | null;
  showItemDetails: boolean;
  showCharCountBadge: boolean;
  sizeBarScheme: string;
  sizeBarThresholds: string;
  alwaysShowSearch: boolean;
  showAppIcons: boolean;
  pasteCountBarScheme: string;
  itemLineLimit: number;
  showFavoriteTabBadges: boolean;
  autoMonospaceFromTerminals: boolean;
  terminalBundleIDs: string;
  isRichTextCaptureEnabled: boolean;
  richTextPasteDefault: boolean;
}

export interface Info {
  version: string;
  headless: boolean;
}

export interface PanelState {
  open: boolean;
  opened: number;
}

/** internal/update.Note */
export interface UpdateNote {
  version: string;
  date?: string;
  prerelease?: boolean;
  body: string;
  url?: string;
}

/** internal/update.Status */
export interface UpdateStatus {
  current: string;
  released: boolean;
  checkDays: number;
  checking?: boolean;
  offer?: { version: string; prerelease?: boolean; notes: UpdateNote[]; url: string; size: number };
  skipped?: string;
  announced?: string;
  lastCheck?: string;
  error?: string;
  cannotInstall?: string;
  installing?: "download" | "verify" | "install" | "restart";
  progress?: number;
}

/** Event names (internal/app, internal/update). */
export const Events = {
  settings: "cl:settings",
  panel: "cl:panel",
  update: "cl:update",
  command: "cl:command",
} as const;

let t: Transport | undefined;

export function setTransport(tr: Transport) {
  t = tr;
}

export function transport(): Transport {
  if (!t) throw new Error("not connected");
  return t;
}

const call = <T>(method: string, ...args: unknown[]) => transport().call<T>(method, ...args);

export const api = {
  info: () => call<Info>("Info"),
  getSettings: () => call<Settings>("GetSettings"),
  setSettings: (s: Settings) => call<Settings>("SetSettings", s),
  panelState: () => call<PanelState>("PanelState"),
  hidePanel: () => call<void>("HidePanel"),
  keepPanelOpen: (reason: string, on: boolean) => call<void>("KeepPanelOpen", reason, on),
  quit: () => call<void>("Quit"),
  updateStatus: () => call<UpdateStatus>("UpdateStatus"),
  checkUpdate: () => call<UpdateStatus>("CheckUpdate"),
  skipUpdate: (v: string) => call<UpdateStatus>("SkipUpdate", v),
  announceUpdate: (v: string) => call<boolean>("AnnounceUpdate", v),
  installUpdate: () => call<void>("InstallUpdate"),
  openURL: (u: string) => call<void>("OpenURL", u),
};
