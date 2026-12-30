import { useEffect, useLayoutEffect, useMemo, useRef, useState } from "react";
import { api, type ItemDetails } from "../api";
import { display, shortcutOf } from "../keys/keys";
import { setOverlay, useApp } from "../store/store";

const close = () => setOverlay(undefined);

/**
 * v1's favorites picker beside the selected row (v1: 320 wide; v2 grows with the panel, up to 560): the tabs to toggle (it
 * stays open), the item's text, description, reference URL, console font
 * and global shortcut. Letters jump to a field (E, D, U, M, S), as in v1.
 */
export function Picker({ id }: { id: string }) {
  const generation = useApp((s) => s.view?.generation);
  // a stable selection (a new array each time would re-render without end), the names derived from it
  const allTabs = useApp((s) => s.view?.tabs);
  const tabs = useMemo(() => (allTabs ?? []).slice(1).map((t) => t.name), [allTabs]);
  const [d, setD] = useState<ItemDetails>();
  const [hot, setHot] = useState(0);
  const [recording, setRecording] = useState(false);
  const [error, setError] = useState<string>();
  const [pos, setPos] = useState<{ top: number; left: number }>();
  const card = useRef<HTMLDivElement>(null);
  const fields = { e: useRef<HTMLTextAreaElement>(null), d: useRef<HTMLInputElement>(null), u: useRef<HTMLInputElement>(null) };

  useEffect(() => {
    void api.itemDetails(id).then(setD, close);
  }, [id, generation]);
  // while recording, the global hotkeys are off: pressing one records it instead of running it
  useEffect(() => {
    if (!recording) return;
    void api.setRecording("item", true);
    return () => void api.setRecording("item", false);
  }, [recording]);

  // beside the selected row: below if it fits, else above, else where there's more room (v1)
  useLayoutEffect(() => {
    const row = document.querySelector<HTMLElement>('[role="option"][aria-selected="true"]')?.getBoundingClientRect();
    const c = card.current?.getBoundingClientRect();
    if (!c) return;
    const h = c.height;
    const r = row ?? { top: innerHeight / 3, bottom: innerHeight / 3, left: 0, width: innerWidth };
    let top: number;
    if (r.bottom + 4 + h <= innerHeight - 8) top = r.bottom + 4;
    else if (r.top - 4 - h >= 8) top = r.top - 4 - h;
    else top = innerHeight - r.bottom > r.top ? Math.max(8, innerHeight - 8 - h) : 8;
    const left = Math.max(8, Math.min(r.left + 24, innerWidth - c.width - 8));
    setPos({ top, left });
  }, [!!d]);
  // focus once placed: hidden until then, and a hidden element takes no focus
  useEffect(() => card.current?.focus(), [!!pos]);

  const toggle = (tab: string) => {
    if (!d || d.lockedTabs.includes(tab)) return;
    void api.toggleFavorite(id, tab).catch(() => {});
  };

  const onKeyDown = (e: React.KeyboardEvent) => {
    e.stopPropagation();
    if (recording) {
      e.preventDefault();
      if (e.key === "Escape") return setRecording(false);
      const sc = shortcutOf(e);
      if (!sc || ["Shift", "Control", "Alt", "Meta", "CapsLock"].includes(e.key)) return;
      void api.setItemShortcut(id, sc).then(
        () => (setRecording(false), setError(undefined)),
        (err: Error) => setError(err.message),
      );
      return;
    }
    const inField = e.target instanceof HTMLInputElement || e.target instanceof HTMLTextAreaElement;
    if (e.key === "Escape") {
      e.preventDefault();
      // from a text field back to the picker, for its letters (leaving "Edit text" saves it); from there, close
      if (Object.values(fields).some((f) => f.current === e.target)) return card.current?.focus();
      return close();
    }
    if (inField) {
      if (e.target === fields.e.current && e.key === "Enter" && !e.shiftKey) {
        e.preventDefault();
        commitText();
        card.current?.focus();
      }
      return;
    }
    if (e.metaKey || e.ctrlKey || e.altKey) return;
    const k = e.key.toLowerCase();
    const act: Record<string, () => void> = {
      arrowdown: () => setHot((h) => Math.min(h + 1, tabs.length - 1)),
      arrowup: () => setHot((h) => Math.max(h - 1, 0)),
      enter: () => tabs[hot] !== undefined && toggle(tabs[hot]!),
      " ": () => tabs[hot] !== undefined && toggle(tabs[hot]!),
      e: () => fields.e.current?.focus(),
      d: () => fields.d.current?.focus(),
      u: () => fields.u.current?.focus(),
      m: () => void api.toggleItemMonospace(id),
      s: () => (setRecording(true), setError(undefined)),
      backspace: () => d?.shortcut && void api.setItemShortcut(id, null),
      delete: () => d?.shortcut && void api.setItemShortcut(id, null),
    };
    const f = act[k];
    if (f) {
      e.preventDefault();
      f();
    }
  };

  const [text, setText] = useState<string>();
  const commitText = () => {
    if (text !== undefined && d && text.trim() !== "" && text !== d.text) void api.setItemText(id, text);
    setText(undefined);
  };

  if (!d) return null;
  return (
    <div className="cl-overlay-backdrop absolute inset-0 z-30 rounded-[var(--radius-panel)]" onMouseDown={close}>
      <div
        ref={card}
        role="dialog"
        aria-label="Favorites"
        tabIndex={-1}
        onKeyDown={onKeyDown}
        onMouseDown={(e) => e.stopPropagation()}
        className="cl-sheet absolute flex w-[clamp(320px,55vw,560px)] flex-col gap-2.5 rounded-[10px] bg-sheet p-3 text-[11px] shadow-[0_8px_30px_rgb(0_0_0/0.6),inset_0_0_0_0.5px_rgb(255_255_255/0.15)] outline-none"
        style={pos ?? { visibility: "hidden" }}
      >
        <div className="cl-label text-[12px] font-semibold">Add to favorites</div>
        <div role="listbox" aria-label="Tabs" className="flex flex-col">
          {tabs.map((t, i) => {
            const on = d.tabs.includes(t);
            const locked = d.lockedTabs.includes(t);
            return (
              <div
                key={t}
                role="option"
                aria-selected={on}
                aria-disabled={locked || undefined}
                title={locked ? "From the tab's configuration: it stays in this tab" : undefined}
                className={`flex items-center justify-between rounded-[var(--radius-picker-row)] px-2 py-1 text-[12px] ${i === hot ? "bg-ink/10" : ""} ${locked ? "text-fg-muted" : ""}`}
                onMouseEnter={() => setHot(i)}
                onClick={() => toggle(t)}
              >
                <span>{t}</span>
                {on ? <span className="text-[10px] font-bold text-accent">✓</span> : null}
              </div>
            );
          })}
        </div>
        {!d.image ? (
          <Field label="Edit text" k="E">
            <textarea
              ref={fields.e}
              aria-label="Edit text"
              value={text ?? d.text}
              onChange={(e) => setText(e.target.value)}
              onBlur={commitText}
              className={`h-[clamp(60px,12vh,120px)] w-full resize-none rounded-md bg-well px-2 py-1 text-fg outline-none focus:ring-2 focus:ring-accent/60 ${d.monospace ? "font-mono" : ""}`}
            />
          </Field>
        ) : null}
        <Field label="Description (optional)" k="D">
          <LiveInput ref={fields.d} label="Description" value={d.description} placeholder="" save={(v) => api.setItemDescription(id, v)} />
        </Field>
        <Field label="Reference URL (optional)" k="U">
          <LiveInput ref={fields.u} label="Reference URL" value={d.referenceURL} placeholder="https://…" save={(v) => api.setItemReferenceURL(id, v)} />
        </Field>
        <label className="flex items-center gap-1.5">
          <input type="checkbox" checked={d.monospace} onChange={() => void api.toggleItemMonospace(id)} className="accent-accent" />
          <span>Console font</span>
          <Key>M</Key>
        </label>
        <div className="flex items-center gap-1.5" aria-label="Global shortcut">
          {recording ? (
            <>
              <span className="text-accent">Press shortcut...</span>
              <Key>Esc</Key>
            </>
          ) : d.shortcut ? (
            <>
              <span>Global shortcut:</span>
              <span className="font-mono font-medium">{display(d.shortcut)}</span>
              <button className="text-fg-muted hover:text-fg" onClick={() => void api.setItemShortcut(id, null)}>
                Remove
              </button>
              <Key>Del</Key>
              <button className="text-fg-muted hover:text-fg" onClick={() => (setRecording(true), setError(undefined))}>
                Change
              </button>
              <Key>S</Key>
            </>
          ) : (
            <button className="flex items-center gap-1.5" onClick={() => (setRecording(true), setError(undefined))}>
              <span>Set global shortcut</span>
              <Key>S</Key>
            </button>
          )}
        </div>
        {error ? (
          <div role="alert" className="text-[10px] text-danger">
            {error}
          </div>
        ) : null}
      </div>
    </div>
  );
}

function Key({ children }: { children: React.ReactNode }) {
  return <span className="cl-key px-1 font-mono text-[9px] font-semibold text-fg-muted">{children}</span>;
}

function Field({ label, k, children }: { label: string; k: string; children: React.ReactNode }) {
  return (
    <div className="flex flex-col gap-1">
      <div className="flex items-center gap-1.5">
        <span>{label}</span>
        <Key>{k}</Key>
      </div>
      {children}
    </div>
  );
}

/** A field saved as it's typed (v1: description and URL save live). */
function LiveInput({ value, save, label, placeholder, ref }: { value: string; save: (v: string) => Promise<void>; label: string; placeholder: string; ref: React.Ref<HTMLInputElement> }) {
  const [v, setV] = useState(value);
  const editing = useRef(false);
  useEffect(() => {
    if (!editing.current) setV(value);
  }, [value]);
  return (
    <input
      ref={ref}
      aria-label={label}
      value={v}
      placeholder={placeholder}
      onFocus={() => (editing.current = true)}
      onBlur={() => (editing.current = false)}
      onChange={(e) => {
        setV(e.target.value);
        void save(e.target.value);
      }}
      className="w-full rounded-md bg-well px-2 py-1 text-fg outline-none placeholder:text-fg-dim focus:ring-2 focus:ring-accent/60"
    />
  );
}
