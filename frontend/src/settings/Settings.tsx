import { useEffect, useRef, useState } from "react";
import { api, type LoginItem, type Settings, type Shortcut, type ThemeInfo } from "../api";
import { schemes } from "../bars";
import { display, shortcutOf } from "../keys/keys";
import { Gear } from "../components/icons";
import { useApp } from "../store/store";

/**
 * The settings window's page (?window=settings): v1's SettingsView — its
 * cards, labels and help texts. Every change is saved at once.
 */
export function SettingsWindow() {
  const s = useApp((st) => st.settings);
  const perms = useApp((st) => st.permissions);
  const tabs = useApp((st) => st.view?.tabs);
  const [recording, setRecording] = useState<keyof Settings>();
  const [size, setSize] = useState(0);
  useEffect(() => void api.historyFileSize().then(setSize), [s?.historyLimit]);

  // a shortcut being recorded takes the next key with a modifier (Esc cancels); meanwhile the global hotkeys are off
  useEffect(() => {
    if (!recording) return;
    void api.setRecording("settings", true);
    const onKey = (e: KeyboardEvent) => {
      e.preventDefault();
      e.stopPropagation();
      if (e.key === "Escape") return setRecording(undefined);
      if (["Shift", "Control", "Alt", "Meta", "CapsLock", "Fn"].includes(e.key)) return;
      const sc = shortcutOf(e);
      if (!sc || sc.modifiers === 0) return;
      set({ [recording]: sc } as Partial<Settings>);
      setRecording(undefined);
    };
    window.addEventListener("keydown", onKey, true);
    return () => {
      window.removeEventListener("keydown", onKey, true);
      void api.setRecording("settings", false);
    };
  }, [recording]);
  // Esc closes the window (when not recording, and not in a field's popover)
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (e.key === "Escape" && !recording && !document.querySelector("[data-popover]")) void api.closeSettings();
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [recording]);

  if (!s) return null;
  // shown at once, saved behind it (the backend's settings event confirms, normalized)
  const set = (patch: Partial<Settings>) => {
    const next = { ...useApp.getState().settings!, ...patch };
    useApp.setState({ settings: next });
    void api.setSettings(next);
  };
  const favoriteTabs = (tabs ?? []).slice(1).map((t) => t.name);
  const skipTabs = s.moveToTopSkipFavoriteTabs ?? [];

  return (
    <div className="cl-scroll cl-window h-full p-4 text-[12px] text-fg">
      <div className="grid grid-cols-[repeat(auto-fit,minmax(250px,1fr))] gap-3">
        <Card title="General">
          <LaunchAtLogin />
          <Check
            label="Show in app switcher and Dock"
            help="List Clipiary in the app switcher (Cmd+Tab); switching to it opens the panel. macOS shows every app in the switcher and in the Dock, too."
            value={s.showInAppSwitcher}
            set={(v) => set({ showInAppSwitcher: v })}
          />
          <Check label="Monitor clipboard" value={s.clipboardMonitoringEnabled} set={(v) => set({ clipboardMonitoringEnabled: v })} />
          <Check
            label="Move to top on paste"
            help="When you paste an item, move it to the top of your history so recent pastes are always first."
            value={s.moveToTopOnPaste}
            set={(v) => set({ moveToTopOnPaste: v })}
          >
            <Dependent on={s.moveToTopOnPaste}>
              <Check
                label="Not for favorites"
                help="Favorites in the selected tabs are not moved to the top when pasted."
                value={s.moveToTopSkipFavorites}
                // turning it on with no tab chosen yet chooses them all (v1)
                set={(v) => set({ moveToTopSkipFavorites: v, ...(v && !skipTabs.length ? { moveToTopSkipFavoriteTabs: favoriteTabs } : {}) })}
              >
                <Dependent on={s.moveToTopOnPaste && s.moveToTopSkipFavorites}>
                  {favoriteTabs.length === 0 ? <span className="px-2 text-[10px] text-fg-dim italic">no favorite tabs yet</span> : null}
                  {favoriteTabs.map((t) => (
                    <Check
                      key={t}
                      label={t}
                      value={skipTabs.includes(t)}
                      set={(v) => set({ moveToTopSkipFavoriteTabs: v ? [...skipTabs, t] : skipTabs.filter((x) => x !== t) })}
                    />
                  ))}
                </Dependent>
              </Check>
            </Dependent>
          </Check>
          <Metric
            label="History limit"
            help={`The maximum number of items to keep. Higher limits mostly affect search performance.${size ? `\n\nCurrent history file size: ${fileSize(size)}` : ""}`}
          >
            <Select value={s.historyLimit} options={[50, 100, 250, 500, 1000, 2500, 5000, 10000]} set={(v) => set({ historyLimit: v })} />
          </Metric>
          <Metric label="Ignored apps" help="Clipboard entries from these apps will not be captured. Applies to both clipboard monitoring and copy-on-select.">
            <ListField
              title="Ignored app bundle IDs"
              hint="Comma-separated list of app bundle identifiers to ignore."
              placeholder="com.agilebits.onepassword7, ..."
              value={s.ignoredBundleIDs.join(", ")}
              set={(v) => set({ ignoredBundleIDs: splitList(v) })}
            />
          </Metric>
          <ListLine items={s.ignoredBundleIDs} />
        </Card>

        <Card title="Copy on Select">
          <Check
            label="Enable globally (best effort)"
            help="Automatically capture text you select in any app, without pressing Cmd+C. Requires Accessibility access."
            value={s.copyOnSelectEnabled}
            set={(v) => set({ copyOnSelectEnabled: v })}
          >
            <Dependent on={s.copyOnSelectEnabled}>
              <Check
                label="Smart paste over selection"
                help="If copy-on-select put the current selection on your clipboard, pressing paste while that same text is still selected restores your previous clipboard instead."
                value={s.copyOnSelectSmartPasteEnabled}
                set={(v) => set({ copyOnSelectSmartPasteEnabled: v })}
              />
              {s.copyOnSelectSmartPasteEnabled && perms && !perms.inputMonitoring ? (
                <Grant onClick={() => void api.requestInputMonitoring()}>Grant Input Monitoring</Grant>
              ) : null}
              {perms && !perms.accessibility ? <Grant onClick={() => void api.openAccessibilitySettings()}>Grant Accessibility Access</Grant> : null}
              <Metric label="Minimum selection length" help="Ignore selections shorter than this many characters to avoid capturing accidental clicks.">
                <Stepper value={s.minimumSelectionLength} min={1} max={10} set={(v) => set({ minimumSelectionLength: v })} />
              </Metric>
              <Metric label="Cooldown" help="Wait this long after a selection changes before capturing it. Prevents flooding your history while you drag to select text.">
                <Select value={s.copyOnSelectCooldownMilliseconds} options={[100, 200, 350, 500, 750, 1000, 1500, 2000]} label={(v) => `${v} ms`} set={(v) => set({ copyOnSelectCooldownMilliseconds: v })} />
              </Metric>
              <Metric label="Keep unused items" help="How many copy-on-select items to keep if you never paste them. They are automatically removed once this limit is exceeded.">
                <Select value={s.copyOnSelectBufferLimit} options={[1, 2, 3, 5, 10]} set={(v) => set({ copyOnSelectBufferLimit: v })} />
              </Metric>
            </Dependent>
          </Check>
        </Card>

        <Card title="Rich Text">
          <Check
            label="Capture rich text (RTF/HTML)"
            help="When enabled, Clipiary also stores rich text formatting from the clipboard. Items with rich text show an RTF or HTML badge."
            value={s.isRichTextCaptureEnabled}
            set={(v) => set({ isRichTextCaptureEnabled: v })}
          >
            <Dependent on={s.isRichTextCaptureEnabled}>
              <Check
                label="Paste rich text by default"
                help="When pasting, use RTF/HTML formatting if available. Use the alternate paste shortcut to paste plain text instead."
                value={s.richTextPasteDefault}
                set={(v) => set({ richTextPasteDefault: v })}
              />
            </Dependent>
          </Check>
        </Card>
      </div>

      <div className="mt-4 grid grid-cols-[repeat(auto-fit,minmax(300px,1fr))] gap-3">
        <Card title="Appearance">
          <Metric
            label="Theme"
            help={"Your own themes are JSON files in v1's theme format (THEMES.md), in the themes folder; v1's came along. Clipiary reads the theme again whenever the panel opens, or with Ctrl+R in the panel."}
          >
            <ThemeSelect value={s.selectedThemeID} set={(v) => set({ selectedThemeID: v })} />
          </Metric>
          <button className="mx-2 mb-1 self-start text-[11px] font-medium text-accent" onClick={() => void api.openThemesFolder()}>
            Open Themes Folder
          </button>
          <Check label="Show item details" value={s.showItemDetails} set={(v) => set({ showItemDetails: v })} />
          <Check label="Show character count badge" help='Shows a badge (e.g. "1.2k") on items with the length of their text.' value={s.showCharCountBadge} set={(v) => set({ showCharCountBadge: v })} />
          <Check label="Show app icons" value={s.showAppIcons} set={(v) => set({ showAppIcons: v })} />
          <Check label="Show favorite tab badges" value={s.showFavoriteTabBadges} set={(v) => set({ showFavoriteTabBadges: v })} />
          <Check label="Always show search field" value={s.alwaysShowSearch} set={(v) => set({ alwaysShowSearch: v })} />
          <Metric label="Item line limit">
            <Select value={s.itemLineLimit} options={[1, 2, 3, 4]} set={(v) => set({ itemLineLimit: v })} />
          </Metric>
          <Metric label="Paste count bar" help="A colored bar on each item showing how often you paste it. Helps you spot your most-used clips.">
            <SchemeSelect value={s.pasteCountBarScheme} set={(v) => set({ pasteCountBarScheme: v })} />
          </Metric>
          <Metric label="Text size bar" help="A colored bar on each item indicating its rough character count. Hover for the exact count.">
            <ListField
              title="Size bar thresholds"
              hint="Comma-separated character counts for each segment."
              placeholder="100, 500, 2000, 5000, 10000"
              value={s.sizeBarThresholds}
              set={(v) => set({ sizeBarThresholds: v })}
            />
            <SchemeSelect value={s.sizeBarScheme} set={(v) => set({ sizeBarScheme: v })} />
          </Metric>
          <Metric label="Auto monospace from terminals/IDEs" help="Automatically use a monospace font for items copied from terminals and IDEs.">
            <input type="checkbox" aria-label="Auto monospace from terminals/IDEs" checked={s.autoMonospaceFromTerminals} onChange={(e) => set({ autoMonospaceFromTerminals: e.target.checked })} className="accent-accent" />
            <ListField
              title="Terminal/IDE bundle IDs"
              hint="Comma-separated list of app bundle identifiers."
              placeholder="com.apple.Terminal, ..."
              value={s.terminalBundleIDs}
              set={(v) => set({ terminalBundleIDs: v })}
            />
          </Metric>
          <ListLine items={splitList(s.terminalBundleIDs)} />
        </Card>

        <Card title="Shortcuts">
          {(
            [
              ["globalHotKey", "Open Clipiary"],
              ["quickPasteHotKey", "Quick paste previous", "Instantly paste the second-most-recent item in your history without opening Clipiary."],
              ["globalAltPasteHotKey", "Alt paste (global)", "Pastes the most-recent clipboard item in the opposite of your default format, without opening Clipiary."],
              ["localAltPasteHotKey", "Alt paste (in panel)", "While Clipiary is open, pastes the opposite of your default format (rich text ↔ plain text)."],
              ["localRawSourcePasteHotKey", "Paste raw source (in panel)", "While Clipiary is open, pastes the raw HTML or RTF markup of the selected rich text item as plain text."],
              ["localMarkdownPasteHotKey", "Paste as Markdown (in panel)", "While Clipiary is open, converts the selected HTML or RTF item to Markdown and pastes it as plain text."],
              ["localContextMenuHotKey", "Context menu (in panel)", "While Clipiary is open, opens the context menu for the selected item."],
            ] as [keyof Settings, string, string?][]
          ).map(([key, label, help]) => (
            <ShortcutRow
              key={key}
              label={label}
              help={help}
              value={s[key] as Shortcut}
              recording={recording === key}
              toggle={() => setRecording(recording === key ? undefined : key)}
            />
          ))}
        </Card>
      </div>
    </div>
  );
}

export function splitList(v: string): string[] {
  return v
    .split(",")
    .map((x) => x.trim())
    .filter(Boolean);
}

export function fileSize(bytes: number): string {
  if (bytes < 1000) return `${bytes} bytes`;
  if (bytes < 1e6) return `${Math.round(bytes / 1e3)} KB`;
  return `${(bytes / 1e6).toFixed(1)} MB`;
}

function Card({ title, children }: { title: string; children: React.ReactNode }) {
  return (
    <section aria-label={title} className="flex flex-col gap-2">
      <h2 className="cl-label pl-1 text-[11px] font-semibold text-fg-muted">{title}</h2>
      <div className="cl-card flex flex-1 flex-col gap-0.5 p-2.5">{children}</div>
    </section>
  );
}

/** A "?" whose help shows in a popover (v1's HelpIconView). */
function Help({ text, of }: { text: string; of: string }) {
  const [open, setOpen] = useState(false);
  return (
    <span className="relative">
      <button aria-label={`Help: ${of}`} className="flex size-3.5 items-center justify-center rounded-full border border-fg-dim text-[9px] font-bold text-fg-muted hover:text-fg" onClick={() => setOpen(!open)}>
        ?
      </button>
      {open ? (
        <>
          <span className="fixed inset-0 z-10" onClick={() => setOpen(false)} />
          <span role="tooltip" className="cl-sheet absolute top-5 left-0 z-20 w-60 rounded-md bg-menu p-2 text-[11px] whitespace-pre-line text-fg shadow-[0_6px_20px_rgb(0_0_0/0.5),inset_0_0_0_0.5px_rgb(255_255_255/0.15)]">
            {text}
          </span>
        </>
      ) : null}
    </span>
  );
}

function Check({ label, help, value, set, children }: { label: string; help?: string; value: boolean; set: (v: boolean) => void; children?: React.ReactNode }) {
  return (
    <div className="flex flex-col">
      <div className="flex items-center gap-1.5 px-2 py-[5px]">
        <label className="flex items-center gap-1.5">
          <input type="checkbox" checked={value} onChange={(e) => set(e.target.checked)} className="accent-accent" />
          <span>{label}</span>
        </label>
        {help ? <Help text={help} of={label} /> : null}
      </div>
      {children}
    </div>
  );
}

/** Settings that depend on the one above: dimmed and inert while it's off, an L-bracket on their left (v1's DependentGroup). */
function Dependent({ on, children }: { on: boolean; children: React.ReactNode }) {
  return (
    <div className="ml-[14px] flex gap-1.5">
      <span aria-hidden className="mb-[11px] w-1.5 shrink-0 rounded-bl-[3px] border-b-[1.5px] border-l-[1.5px] border-ink/22" />
      <div aria-disabled={!on || undefined} className={`flex flex-1 flex-col ${on ? "" : "pointer-events-none opacity-60"}`}>
        {children}
      </div>
    </div>
  );
}

/** Launch at login: macOS keeps it, so it's read again when the window comes back (changed in System Settings meanwhile). */
function LaunchAtLogin() {
  const [item, setItem] = useState<LoginItem>({ on: false });
  const [error, setError] = useState("");
  const load = () => void api.loginItem().then(setItem);
  useEffect(() => {
    load();
    window.addEventListener("focus", load);
    return () => window.removeEventListener("focus", load);
  }, []);
  const set = (on: boolean) => {
    setItem({ ...item, on });
    setError("");
    api.setLoginItem(on).then(setItem, (e: unknown) => {
      setError(e instanceof Error ? e.message : String(e));
      load();
    });
  };
  return (
    <Check label="Launch at login" help="Start Clipiary in the menu bar when you log in to your Mac." value={item.on} set={set}>
      {item.denied ? <Grant onClick={() => set(true)}>Allow in System Settings</Grant> : null}
      {error ? (
        <div role="alert" className="px-2 text-[10px] text-danger">
          {error}
        </div>
      ) : null}
    </Check>
  );
}

/** A label (wrapping when the card is narrow), its help, and its control at the right, never past the card. */
function Metric({ label, help, children }: { label: string; help?: string; children: React.ReactNode }) {
  return (
    <div className="flex items-center gap-2 px-2 py-[5px]">
      <span className="flex min-w-0 flex-1 items-center gap-2">
        <span className="min-w-0">{label}</span>
        {help ? <Help text={help} of={label} /> : null}
      </span>
      <span className="flex shrink-0 items-center gap-2">{children}</span>
    </div>
  );
}

function Select<T extends number>({ value, options, set, label }: { value: T; options: T[]; set: (v: T) => void; label?: (v: T) => string }) {
  return (
    <select value={value} onChange={(e) => set(Number(e.target.value) as T)} className="rounded-md bg-ink/12 px-1.5 py-0.5 text-[12px] outline-none">
      {options.map((o) => (
        <option key={o} value={o}>
          {label ? label(o) : o}
        </option>
      ))}
    </select>
  );
}

/** The themes: built in, then the user's own; read again when the window comes back (a file added meanwhile). */
function ThemeSelect({ value, set }: { value: string; set: (v: string) => void }) {
  const [themes, setThemes] = useState<ThemeInfo[]>([]);
  useEffect(() => {
    const load = () => void api.themes().then(setThemes);
    load();
    window.addEventListener("focus", load);
    return () => window.removeEventListener("focus", load);
  }, []);
  const own = themes.filter((t) => t.custom);
  const option = (t: ThemeInfo) => (
    <option key={t.id} value={t.id}>
      {t.name}
    </option>
  );
  // an unknown one (deleted) shows as the default does, which the panel shows too
  const shown = themes.some((t) => t.id === value) ? value : DEFAULT_THEME;
  return (
    <select aria-label="Theme" value={shown} onChange={(e) => set(e.target.value)} className="max-w-[180px] rounded-md bg-ink/12 px-1.5 py-0.5 text-[12px] outline-none">
      {themes.filter((t) => !t.custom).map(option)}
      {own.length ? <optgroup label="Your themes">{own.map(option)}</optgroup> : null}
    </select>
  );
}

/** internal/themes.Default: Mine */
const DEFAULT_THEME = "5BD84CA3-0593-46F5-80DF-E444D413BAE5";

function SchemeSelect({ value, set }: { value: string; set: (v: string) => void }) {
  return (
    <select aria-label="Scheme" value={value} onChange={(e) => set(e.target.value)} className="rounded-md bg-ink/12 px-1.5 py-0.5 text-[12px] outline-none">
      {schemes.map((s) => (
        <option key={s.id} value={s.id}>
          {s.label}
        </option>
      ))}
    </select>
  );
}

function Stepper({ value, min, max, set }: { value: number; min: number; max: number; set: (v: number) => void }) {
  return (
    <span className="flex items-center gap-1">
      <span className="w-5 text-center tabular-nums">{value}</span>
      <span className="flex flex-col overflow-hidden rounded bg-ink/12 text-[8px] leading-[9px]">
        <button aria-label="More" disabled={value >= max} className="px-1 disabled:opacity-40" onClick={() => set(value + 1)}>
          ▲
        </button>
        <button aria-label="Less" disabled={value <= min} className="px-1 disabled:opacity-40" onClick={() => set(value - 1)}>
          ▼
        </button>
      </span>
    </span>
  );
}

/** A gear opening a text field for a comma-separated list (v1's ConfigButtons). */
function ListField({ title, hint, placeholder, value, set }: { title: string; hint: string; placeholder: string; value: string; set: (v: string) => void }) {
  const [open, setOpen] = useState(false);
  const [v, setV] = useState(value);
  const input = useRef<HTMLInputElement>(null);
  useEffect(() => {
    if (open) {
      setV(value);
      input.current?.focus();
    }
  }, [open]);
  const close = () => {
    if (v !== value) set(v);
    setOpen(false);
  };
  return (
    <span className="relative">
      <button aria-label={title} title={title} className="flex items-center p-0.5 text-fg-muted hover:text-fg" onClick={() => (open ? close() : setOpen(true))}>
        <Gear size={14} />
      </button>
      {open ? (
        <>
          <span className="fixed inset-0 z-10" onClick={close} />
          <span data-popover role="dialog" aria-label={title} className="cl-sheet absolute top-5 right-0 z-20 flex w-[300px] flex-col gap-1.5 rounded-md bg-menu p-2.5 shadow-[0_6px_20px_rgb(0_0_0/0.5),inset_0_0_0_0.5px_rgb(255_255_255/0.15)]">
            <span className="text-[11px] font-semibold text-fg-muted">{title}</span>
            <input
              ref={input}
              aria-label={title}
              value={v}
              placeholder={placeholder}
              onChange={(e) => setV(e.target.value)}
              onKeyDown={(e) => {
                if (e.key === "Enter" || e.key === "Escape") {
                  e.preventDefault();
                  e.stopPropagation();
                  close();
                }
              }}
              className="rounded-md bg-well px-2 py-1 font-mono text-[11px] outline-none focus:ring-2 focus:ring-accent/60"
            />
            <span className="text-[10px] text-fg-dim">{hint}</span>
          </span>
        </>
      ) : null}
    </span>
  );
}

function ListLine({ items }: { items: string[] }) {
  return <div className={`truncate px-2 text-[10px] text-fg-dim ${items.length ? "" : "italic"}`}>{items.length ? items.join(", ") : "none"}</div>;
}

function Grant({ onClick, children }: { onClick: () => void; children: React.ReactNode }) {
  return (
    <button className="mx-2 my-1 flex items-center gap-1.5 self-start rounded-md bg-ink/12 px-2 py-0.5 hover:bg-ink/18" onClick={onClick}>
      <span className="size-1.5 rounded-full bg-warning" />
      {children}
    </button>
  );
}

function ShortcutRow({ label, help, value, recording, toggle }: { label: string; help?: string; value: Shortcut; recording: boolean; toggle: () => void }) {
  return (
    <div className="flex flex-col gap-1 px-2 py-[5px]" aria-label={`Shortcut ${label}`}>
      <div className="flex items-center gap-1.5">
        <span>{label}</span>
        {help ? <Help text={help} of={label} /> : null}
      </div>
      <div className="flex items-center gap-2">
        <span className={`flex-1 rounded-[var(--radius-record)] px-2 py-1 text-center font-mono text-[11px] font-medium ${recording ? "bg-accent/12 text-accent" : "bg-well"}`}>{recording ? "Press keys..." : display(value)}</span>
        <button className="text-[11px] font-medium text-accent" onClick={toggle}>
          {recording ? "Cancel" : "Record"}
        </button>
      </div>
    </div>
  );
}
