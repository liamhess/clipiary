/**
 * The backend's API (internal/app.App) and its types, as the Go side
 * serializes them. Every call goes through the transport set by connect().
 */
import type { Theme } from "./theme/theme";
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
  /** in ⌘Tab's app switcher and the Dock */
  showInAppSwitcher: boolean;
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
  /** the theme's id (Themes()); an unknown one shows the default */
  selectedThemeID: string;
}

/** internal/themes.Info: a theme in Settings' picker. */
export interface ThemeInfo {
  id: string;
  name: string;
  /** a file in the themes folder (the user's own) */
  custom?: boolean;
}

export interface Info {
  version: string;
  locale: Locale;
  headless: boolean;
}

export interface Permissions {
  accessibility: boolean;
  inputMonitoring: boolean;
  /** another Clipiary runs (v1, another build) */
  otherInstance?: boolean;
  /** one of them started first: this one's global hotkeys are off */
  hotKeysYielded?: boolean;
}

/** internal/app.LoginItem: whether macOS starts Clipiary at login */
export interface LoginItem {
  on: boolean;
  /** turned off in System Settings, where only the user can turn it on again */
  denied?: boolean;
}

/** internal/app.Preview */
export interface Preview extends Row {
  fullText: string;
  truncated?: boolean;
  imageFile?: string;
}

/** internal/app.Locale: how the user's region writes numbers and times. */
export interface Locale {
  id: string;
  grouping: string;
  decimal: string;
  hour24: boolean;
}

/** internal/app.ItemDetails: what the favorites picker edits. */
export interface ItemDetails {
  id: string;
  text: string;
  tabs: string[];
  /** tabs the item's config entry keeps it in */
  lockedTabs: string[];
  monospace: boolean;
  description: string;
  referenceURL: string;
  shortcut?: Shortcut;
  image?: boolean;
}

export interface Rect {
  x: number;
  y: number;
  w: number;
  h: number;
}

/** internal/app.PreviewState: the item the preview window shows ("" none). */
export interface PreviewState {
  id: string;
  seq: number;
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

/** internal/app.Row: an item as the list shows it. */
export interface Row {
  id: string;
  /** the first 300 characters, on one line */
  text: string;
  /** the text around the search's matches (one or two pieces), when the row's lines don't show them */
  match?: string[];
  source: "clipboard" | "copyOnSelect" | "restored";
  appName: string;
  bundleID?: string;
  createdAt: string;
  tabs: string[];
  monospace?: boolean;
  image?: boolean;
  format?: "rtf" | "html";
  chars: number;
  pasteCount: number;
  wasPasted?: boolean;
  shortcut?: Shortcut;
  description?: string;
  referenceURL?: string;
  separator?: boolean;
}

/** internal/app.View */
export interface View {
  generation: number;
  tab: string;
  query: string;
  total: number;
  rows: Row[];
  tabs: { name: string; count: number }[];
  maxPasteCount: number;
}

/** The History tab's name in View(); favorite tabs go by their names. */
export const HistoryTab = "";

/** Event names (internal/app, internal/update). */
export const Events = {
  history: "cl:history",
  permissions: "cl:permissions",
  preview: "cl:preview",
  settings: "cl:settings",
  panel: "cl:panel",
  update: "cl:update",
  command: "cl:command",
  theme: "cl:theme",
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
  /** width: about how many characters a row's line shows (lineChars) */
  view: (tab: string, query: string, limit: number, width: number) => call<View>("View", tab, query, limit, width),
  copy: (id: string, plain: boolean) => call<void>("Copy", id, plain),
  paste: (id: string, format: string) => call<void>("Paste", id, format),
  itemPreview: (id: string) => call<Preview>("ItemPreview", id),
  showPreview: (id: string, row: Rect) => call<void>("ShowPreview", id, row),
  previewSized: (seq: number, w: number, h: number) => call<void>("PreviewSized", seq, w, h),
  hidePreview: () => call<void>("HidePreview"),
  previewState: () => call<PreviewState>("PreviewState"),
  permissions: () => call<Permissions>("Permissions"),
  openAccessibilitySettings: () => call<void>("OpenAccessibilitySettings"),
  requestInputMonitoring: () => call<void>("RequestInputMonitoring"),
  loginItem: () => call<LoginItem>("LoginItem"),
  /** turning it on while it's denied opens System Settings' Login Items */
  setLoginItem: (on: boolean) => call<LoginItem>("SetLoginItem", on),
  addTab: (name: string) => call<string>("AddTab", name),
  renameTab: (old: string, name: string) => call<string>("RenameTab", old, name),
  moveTab: (name: string, delta: number) => call<void>("MoveTab", name, delta),
  deleteTab: (name: string) => call<void>("DeleteTab", name),
  toggleFavorite: (id: string, tab: string) => call<void>("ToggleFavorite", id, tab),
  itemDetails: (id: string) => call<ItemDetails>("ItemDetails", id),
  setItemText: (id: string, text: string) => call<void>("SetItemText", id, text),
  setItemDescription: (id: string, text: string) => call<void>("SetItemDescription", id, text),
  setItemReferenceURL: (id: string, url: string) => call<void>("SetItemReferenceURL", id, url),
  toggleItemMonospace: (id: string) => call<void>("ToggleItemMonospace", id),
  setItemShortcut: (id: string, sc: Shortcut | null) => call<void>("SetItemShortcut", id, sc),
  insertSeparator: (after: string, tab: string) => call<string>("InsertSeparator", after, tab),
  renameSeparator: (id: string, name: string) => call<void>("RenameSeparator", id, name),
  moveItem: (id: string, tab: string, to: number) => call<void>("MoveItem", id, tab, to),
  /** a shortcut is being recorded: the global hotkeys are off meanwhile */
  setRecording: (reason: string, on: boolean) => call<void>("SetRecording", reason, on),
  delete: (id: string) => call<void>("Delete", id),
  clearHistory: () => call<void>("ClearHistory"),
  hidePanel: () => call<void>("HidePanel"),
  keepPanelOpen: (reason: string, on: boolean) => call<void>("KeepPanelOpen", reason, on),
  quit: () => call<void>("Quit"),
  openSettings: () => call<void>("OpenSettings"),
  closeSettings: () => call<void>("CloseSettings"),
  historyFileSize: () => call<number>("HistoryFileSize"),
  updateStatus: () => call<UpdateStatus>("UpdateStatus"),
  checkUpdate: () => call<UpdateStatus>("CheckUpdate"),
  skipUpdate: (v: string) => call<UpdateStatus>("SkipUpdate", v),
  announceUpdate: (v: string) => call<boolean>("AnnounceUpdate", v),
  installUpdate: () => call<void>("InstallUpdate"),
  openURL: (u: string) => call<void>("OpenURL", u),
  themes: () => call<ThemeInfo[]>("Themes"),
  theme: () => call<Theme>("Theme"),
  /** reads the selected theme's file again: a changed one comes as the theme event */
  reloadTheme: () => call<void>("ReloadTheme"),
  openThemesFolder: () => call<void>("OpenThemesFolder"),
};
