import { useEffect, useLayoutEffect, useRef, useState } from "react";
import { setOverlay, useApp, type MenuItem, type Overlay } from "../store/store";
import { Cheatsheet } from "./Cheatsheet";
import { Picker } from "./Picker";

/** The overlay in front of the panel, if any (the update overlay sits above the footer instead). */
export function Overlays() {
  const o = useApp((s) => s.overlay);
  if (!o) return null;
  switch (o.kind) {
    case "menu":
      return <Menu o={o} />;
    case "confirm":
      return <Confirm o={o} />;
    case "prompt":
      return <Prompt o={o} />;
    case "picker":
      return <Picker id={o.id} />;
    case "keyboard":
      return <Cheatsheet />;
    default:
      return null;
  }
}

const close = () => setOverlay(undefined);

/** A context menu at a point, as macOS draws them; keys: ↑↓, Return, Esc, and single letters when it has them. */
function Menu({ o }: { o: Extract<Overlay, { kind: "menu" }> }) {
  const el = useRef<HTMLDivElement>(null);
  const [pos, setPos] = useState({ x: o.x, y: o.y });
  const enabled = o.items.map((it, i) => (it !== "separator" && !it.disabled ? i : -1)).filter((i) => i >= 0);
  const [hot, setHot] = useState<number | undefined>(o.keys ? enabled[0] : undefined);
  useLayoutEffect(() => {
    const m = el.current!.getBoundingClientRect();
    setPos({ x: Math.max(4, Math.min(o.x, innerWidth - m.width - 4)), y: Math.max(4, Math.min(o.y, innerHeight - m.height - 4)) });
    el.current!.focus();
  }, [o.x, o.y]);
  const choose = (it: MenuItem) => {
    if (it === "separator" || it.disabled) return;
    close();
    it.run();
  };
  return (
    <div className="absolute inset-0 z-40" onMouseDown={close} onContextMenu={(e) => (e.preventDefault(), close())}>
      <div
        ref={el}
        role="menu"
        aria-label={o.label}
        tabIndex={-1}
        className="cl-sheet absolute min-w-[200px] rounded-md bg-menu p-1 text-[13px] shadow-[0_6px_24px_rgb(0_0_0/0.5),inset_0_0_0_0.5px_rgb(255_255_255/0.15)] outline-none backdrop-blur"
        style={{ left: pos.x, top: pos.y }}
        onMouseDown={(e) => e.stopPropagation()}
        onKeyDown={(e) => {
          e.stopPropagation();
          const at = hot === undefined ? -1 : enabled.indexOf(hot);
          if (e.key === "ArrowDown") setHot(enabled[Math.min(at + 1, enabled.length - 1)]);
          else if (e.key === "ArrowUp") setHot(enabled[Math.max(at - 1, 0)]);
          else if (e.key === "Enter" || e.key === " ") hot !== undefined && choose(o.items[hot]!);
          else if (e.key === "Escape") close();
          else if (o.keys && !e.metaKey && !e.ctrlKey && !e.altKey) {
            const it = o.items.find((x) => x !== "separator" && x.key === e.key.toLowerCase());
            if (it) choose(it);
            else return;
          } else return;
          e.preventDefault();
        }}
      >
        {o.items.map((it, i) =>
          it === "separator" ? (
            <div key={i} role="separator" className="mx-2 my-1 h-px bg-ink/12" />
          ) : (
            <div
              key={i}
              role="menuitem"
              aria-disabled={it.disabled || undefined}
              className={`flex items-center justify-between gap-6 rounded px-2.5 py-[3px] ${it.disabled ? "text-fg-dim" : i === hot ? "cl-menu-hot bg-menu-hot text-menu-hot-fg" : it.destructive ? "text-danger" : "text-fg"}`}
              onMouseEnter={() => !it.disabled && setHot(i)}
              onClick={() => choose(it)}
            >
              <span>{it.label}</span>
              {it.key ? <span className={i === hot ? "text-menu-hot-fg/80" : "text-fg-muted"}>{it.key}</span> : null}
            </div>
          ),
        )}
      </div>
    </div>
  );
}

function Dialog({ title, message, children }: { title: string; message: string; children: React.ReactNode }) {
  return (
    <div className="cl-overlay-backdrop absolute inset-0 z-40 flex items-start justify-center rounded-[var(--radius-panel)] pt-24" onMouseDown={close}>
      <div
        role="alertdialog"
        aria-label={title}
        className="cl-sheet relative w-[280px] rounded-xl bg-menu p-4 text-center shadow-[0_8px_30px_rgb(0_0_0/0.6),inset_0_0_0_0.5px_rgb(255_255_255/0.15)]"
        onMouseDown={(e) => e.stopPropagation()}
        onKeyDown={(e) => {
          e.stopPropagation();
          if (e.key === "Escape") (e.preventDefault(), close());
        }}
      >
        <div className="cl-label text-[13px] font-semibold">{title}</div>
        <div className="mt-1 text-[11px] text-fg-muted">{message}</div>
        {children}
      </div>
    </div>
  );
}

function Buttons({ action, destructive, onAction, disabled }: { action: string; destructive?: boolean; onAction: () => void; disabled?: boolean }) {
  return (
    <div className="mt-3 flex gap-2 text-[12px]">
      <button type="button" className="flex-1 rounded-md bg-ink/12 py-1 hover:bg-ink/18" onClick={close}>
        Cancel
      </button>
      <button type="submit" disabled={disabled} className={`flex-1 rounded-md py-1 font-medium disabled:opacity-50 ${destructive ? "bg-danger text-white" : "bg-accent text-on-accent"}`} onClick={onAction}>
        {action}
      </button>
    </div>
  );
}

function Confirm({ o }: { o: Extract<Overlay, { kind: "confirm" }> }) {
  const ok = useRef<HTMLDivElement>(null);
  useEffect(() => ok.current?.querySelector<HTMLButtonElement>("button[type=submit]")?.focus(), []);
  return (
    <Dialog title={o.title} message={o.message}>
      <div ref={ok}>
        <Buttons action={o.action} destructive={o.destructive} onAction={() => (close(), o.run())} />
      </div>
    </Dialog>
  );
}

function Prompt({ o }: { o: Extract<Overlay, { kind: "prompt" }> }) {
  const [value, setValue] = useState(o.value);
  const [error, setError] = useState<string>();
  const input = useRef<HTMLInputElement>(null);
  useEffect(() => input.current?.select(), []);
  const submit = async () => {
    const err = await o.run(value);
    if (err) setError(err);
    else close();
  };
  return (
    <Dialog title={o.title} message={o.message}>
      <form
        onSubmit={(e) => {
          e.preventDefault();
          void submit();
        }}
      >
        <input
          ref={input}
          aria-label={o.title}
          value={value}
          onChange={(e) => (setValue(e.target.value), setError(undefined))}
          className="mt-3 w-full rounded-md bg-well px-2 py-1 text-[12px] text-fg outline-none focus:ring-2 focus:ring-accent/60"
        />
        {error ? (
          <div role="alert" className="mt-1.5 text-[11px] text-danger">
            {error}
          </div>
        ) : null}
        <Buttons action={o.action} onAction={() => {}} disabled={value.trim() === ""} />
      </form>
    </Dialog>
  );
}
