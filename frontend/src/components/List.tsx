import { Fragment, useEffect, useRef, useState } from "react";
import { api, HistoryTab, type Row } from "../api";
import { barColors } from "../bars";
import { compact, highlight, terms, when } from "../format";
import { display } from "../keys/keys";
import { rowMenu, toggleFavorite } from "../menus";
import { run } from "../store/actions";
import { hover, more, setOverlay, useApp } from "../store/store";
import { CursorRays, Docs, Link, Photo, Star, XMark } from "./icons";

/** The selected tab's rows, or its empty state. More rows load as it scrolls down. */
export function List() {
  const view = useApp((s) => s.view);
  const tab = useApp((s) => s.tab);
  const end = useRef<HTMLDivElement>(null);
  useEffect(() => {
    const el = end.current;
    if (!el) return;
    const io = new IntersectionObserver((es) => es.some((e) => e.isIntersecting) && more(), { rootMargin: "600px" });
    io.observe(el);
    return () => io.disconnect();
  }, [view?.rows.length]);
  const [drag, setDrag] = useState<{ id: string; over?: number }>();
  if (!view) return null;
  if (view.rows.length === 0) return <EmptyState tab={tab} searching={view.query !== ""} />;
  // drag and drop reorders a favorite tab (its custom order), not History
  const reorder = tab !== HistoryTab;
  const dnd = (i: number) =>
    reorder
      ? {
          draggable: true,
          onDragStart: (e: React.DragEvent) => {
            e.dataTransfer.effectAllowed = "move";
            e.dataTransfer.setData("text/plain", view.rows[i]!.id);
            setDrag({ id: view.rows[i]!.id });
          },
          onDragOver: (e: React.DragEvent) => {
            if (!drag) return;
            e.preventDefault();
            const b = (e.currentTarget as HTMLElement).getBoundingClientRect();
            const over = e.clientY < b.top + b.height / 2 ? i : i + 1;
            if (over !== drag.over) setDrag({ ...drag, over });
          },
          onDrop: (e: React.DragEvent) => {
            e.preventDefault();
            if (drag?.over !== undefined) void api.moveItem(drag.id, tab, drag.over);
            setDrag(undefined);
          },
          onDragEnd: () => setDrag(undefined),
        }
      : {};
  const line = (i: number) => (drag?.over === i ? <div key={`drop${i}`} aria-hidden className="-my-px h-[2px] rounded bg-accent" /> : null);
  return (
    <div role="listbox" aria-label="Items" className="flex flex-col gap-[var(--row-spacing)]">
      {view.rows.map((r, i) => (
        <Fragment key={r.id}>
          {line(i)}
          <div {...dnd(i)}>{r.separator ? <Separator row={r} /> : <ItemRow row={r} />}</div>
        </Fragment>
      ))}
      {line(view.rows.length)}
      {/* the end of the list: a drop there moves to the end */}
      <div
        ref={end}
        className={reorder && drag ? "h-6" : "h-px"}
        onDragOver={(e) => {
          if (!drag) return;
          e.preventDefault();
          if (drag.over !== view.rows.length) setDrag({ ...drag, over: view.rows.length });
        }}
        onDrop={(e) => {
          e.preventDefault();
          if (drag) void api.moveItem(drag.id, tab, view.rows.length);
          setDrag(undefined);
        }}
      />
    </div>
  );
}

function ItemRow({ row }: { row: Row }) {
  const selected = useApp((s) => s.selected === row.id);
  const settings = useApp((s) => s.settings);
  const locale = useApp((s) => s.info?.locale);
  const query = useApp((s) => s.view?.query ?? "");
  const historyTab = useApp((s) => s.tab === HistoryTab);
  const maxPastes = useApp((s) => s.view?.maxPasteCount ?? 0);
  const hovered = useApp((s) => s.hovered === row.id);
  const el = useRef<HTMLDivElement>(null);
  useEffect(() => {
    if (!selected || !el.current) return;
    const center = useApp.getState().center;
    el.current.scrollIntoView({ block: center ? "center" : "nearest" });
    if (center) useApp.setState({ center: false });
  }, [selected]);
  // a row that goes away under the pointer (a search, another tab) gets no mouseleave
  useEffect(() => () => hover(row.id, false), [row.id]);
  const ts = terms(query);
  const favorite = row.tabs.length > 0;
  const lines = settings?.itemLineLimit ?? 2;
  // a match the lines don't show takes the last one (a second one, if there's only one)
  const match = row.match;
  return (
    <div
      ref={el}
      role="option"
      aria-selected={selected}
      aria-label={[row.text || "Untitled", ...(match ?? [])].join(" … ")}
      data-selected={selected ? "" : undefined}
      data-hovered={hovered ? "" : undefined}
      className="cl-row flex flex-col gap-[var(--row-details-spacing)]"
      onMouseEnter={() => hover(row.id, true)}
      onMouseMove={() => hover(row.id, true)}
      onMouseLeave={() => hover(row.id, false)}
      onClick={(e) => {
        if (e.detail > 1) return;
        useApp.setState({ selected: row.id });
        // a click copies, without pasting or counting (v1)
        void api.copy(row.id, false).catch(() => {});
      }}
      onDoubleClick={() => {
        useApp.setState({ selected: row.id });
        void run({ kind: "paste", format: "default" });
      }}
      onContextMenu={(e) => {
        e.preventDefault();
        setOverlay({ kind: "menu", x: e.clientX, y: e.clientY, items: rowMenu(row), label: "Item" });
      }}
    >
      {selected ? (
        <svg className="cl-row-border" aria-hidden>
          <rect className="cl-base" x="0.5" y="0.5" style={{ width: "calc(100% - 1px)", height: "calc(100% - 1px)" }} />
          <rect className="cl-sweep" pathLength={100} x="0.5" y="0.5" style={{ width: "calc(100% - 1px)", height: "calc(100% - 1px)" }} />
        </svg>
      ) : null}
      <div className="flex items-start gap-2">
        <div className="flex min-w-0 flex-1 items-center gap-2">
          <Leading row={row} icons={settings?.showAppIcons ?? true} />
          {row.image ? (
            <span className="flex items-center gap-[5px] text-[11px] font-medium text-fg-muted">
              <Photo size={11} className="text-image" />
              {row.text}
            </span>
          ) : (
            <div data-mono={row.monospace ? "" : undefined} className="cl-row-text min-w-0 leading-[1.22] text-fg">
              <div className="overflow-hidden break-words" style={{ display: "-webkit-box", WebkitBoxOrient: "vertical", WebkitLineClamp: match ? Math.max(1, lines - 1) : lines }}>
                {row.text ? <Highlighted text={row.text} terms={ts} /> : "Untitled"}
              </div>
              {match ? (
                <div data-match className="truncate text-fg-muted">
                  {match.map((m, i) => (
                    <Fragment key={i}>
                      <span className="text-fg-dim">{i ? " ⋯ " : "⋯ "}</span>
                      <Highlighted text={m} terms={ts} />
                    </Fragment>
                  ))}
                </div>
              ) : null}
            </div>
          )}
        </div>
        <div className="ml-2 flex min-h-4 shrink-0 items-center gap-1.5">
          {historyTab && (settings?.showFavoriteTabBadges ?? true)
            ? [...row.tabs].sort().map((t) => (
                <Pill key={t}>{t}</Pill>
              ))
            : null}
          {row.format ? <Pill>{row.format.toUpperCase()}</Pill> : null}
          {row.shortcut ? <Pill mono>{display(row.shortcut)}</Pill> : null}
          {!row.image && settings && settings.sizeBarScheme !== "none" ? <SizeBar chars={row.chars} thresholds={thresholds(settings.sizeBarThresholds)} scheme={settings.sizeBarScheme} /> : null}
          {!row.image && settings?.showCharCountBadge ? <Pill>{compact(row.chars, locale)}</Pill> : null}
          {settings && settings.pasteCountBarScheme !== "none" ? <PasteBar count={row.pasteCount} max={maxPastes} scheme={settings.pasteCountBarScheme} /> : null}
          <button
            aria-label={favorite ? "Remove from favorites" : "Add to favorites"}
            className={favorite ? "text-star" : `text-fg-muted ${hovered ? "opacity-100" : "opacity-55"}`}
            onClick={(e) => {
              e.stopPropagation();
              toggleFavorite(row.id);
            }}
          >
            <Star size={13} filled={favorite} />
          </button>
          <button
            aria-label="Delete"
            className={`text-fg-muted ${hovered ? "opacity-100" : "opacity-45"}`}
            onClick={(e) => {
              e.stopPropagation();
              useApp.setState({ selected: row.id });
              void run({ kind: "delete" });
            }}
          >
            <XMark size={11} strokeWidth={2} />
          </button>
        </div>
      </div>
      {row.description ? (
        <div className="truncate pl-[22px] text-[11px] leading-[13px] text-fg-muted">
          <Highlighted text={row.description} terms={ts} />
        </div>
      ) : null}
      {row.referenceURL ? (
        <button
          className="flex min-w-0 items-center gap-1 pl-[22px] text-left text-[10px] text-accent"
          title={row.referenceURL}
          onClick={(e) => {
            e.stopPropagation();
            void api.openURL(row.referenceURL!).catch(() => {});
          }}
        >
          <Link size={9} className="shrink-0" />
          <span className="min-w-0 truncate [direction:rtl] text-left">{middleTruncated(row.referenceURL)}</span>
        </button>
      ) : null}
      {settings?.showItemDetails ? (
        <div className="flex gap-1.5 pl-[22px] text-[10px] font-medium text-fg-dim">
          <span>{when(row.createdAt, locale)}</span>
          <span>·</span>
          <Highlighted text={row.appName} terms={ts} />
          <span>{row.source === "copyOnSelect" ? "(via Selection)" : "(via Clipboard)"}</span>
          <span>·&nbsp; {compact(row.chars, locale)} chars</span>
        </div>
      ) : null}
    </div>
  );
}

/** A long URL with its middle left out (v1: truncationMode .middle). */
function middleTruncated(u: string, max = 80): string {
  return u.length <= max ? u : `${u.slice(0, max / 2 - 1)}…${u.slice(-(max / 2 - 1))}`;
}

function Highlighted({ text, terms }: { text: string; terms: string[] }) {
  return (
    <>
      {highlight(text, terms).map((s, i) =>
        s.hit ? (
          <mark key={i} className="cl-highlight font-semibold">
            {s.text}
          </mark>
        ) : (
          <Fragment key={i}>{s.text}</Fragment>
        ),
      )}
    </>
  );
}

function Pill({ children, mono }: { children: React.ReactNode; mono?: boolean }) {
  return <span className={`cl-pill px-[5px] py-[2px] text-[9px] leading-none font-semibold whitespace-nowrap text-fg-muted ${mono ? "font-mono" : ""}`}>{children}</span>;
}

function thresholds(text: string): number[] {
  const t = [...new Set(text.split(",").map((x) => parseInt(x.trim(), 10)).filter((n) => n > 0))].sort((a, b) => a - b);
  return t.length ? t : [100, 500, 2000, 5000, 10000];
}

function Segments({ filled, colors, n }: { filled: number; colors: string[]; n: number }) {
  return (
    <>
      {Array.from({ length: n }, (_, i) => (
        <span key={i} className="cl-gauge h-[10px] w-[3px]" style={i < filled ? { background: colors[i % Math.max(colors.length, 1)] } : undefined} />
      ))}
    </>
  );
}

/** One segment per threshold the text reaches (v1's text size bar). */
function SizeBar({ chars, thresholds, scheme }: { chars: number; thresholds: number[]; scheme: string }) {
  return (
    <span className="flex gap-[1.5px] py-1" title={`${chars} characters`} aria-label={`${chars} characters`}>
      <Segments filled={thresholds.filter((t) => chars >= t).length} colors={barColors(scheme)} n={thresholds.length} />
    </span>
  );
}

/** How often it was pasted, against the most pasted item in the list (v1's paste count bar). */
function PasteBar({ count, max, scheme }: { count: number; max: number; scheme: string }) {
  const filled = count > 0 ? Math.max(1, Math.round((count / Math.max(max, 1)) * 5)) : 0;
  const tip = count > 0 ? `${count}x pasted` : "Not yet pasted";
  return (
    <span className={`flex gap-[1.5px] py-1 ${count > 0 ? "" : "opacity-75"}`} title={tip} aria-label={tip}>
      <Segments filled={filled} colors={barColors(scheme)} n={5} />
    </span>
  );
}

function Separator({ row }: { row: Row }) {
  const editing = useApp((s) => s.editingSeparator === row.id);
  const menu = (e: React.MouseEvent) => {
    e.preventDefault();
    setOverlay({ kind: "menu", x: e.clientX, y: e.clientY, items: rowMenu(row), label: "Separator" });
  };
  const rename = () => useApp.setState({ selected: row.id, editingSeparator: row.id });
  if (editing) return <SeparatorName row={row} />;
  if (!row.text)
    return (
      <div className="flex h-[var(--separator-height)] items-center" aria-label="Separator" onContextMenu={menu} onDoubleClick={rename}>
        <div data-unnamed className="cl-separator flex-1" />
      </div>
    );
  return (
    <div className="cl-separator cl-label flex items-center justify-center text-[10px] font-semibold" aria-label={`Separator ${row.text}`} onContextMenu={menu} onDoubleClick={rename}>
      {row.text}
    </div>
  );
}

/** Naming a separator in place: Return keeps the name, Esc the old one (v1). */
function SeparatorName({ row }: { row: Row }) {
  const [v, setV] = useState(row.text);
  const done = () => useApp.setState((s) => ({ editingSeparator: undefined, focusSearch: s.focusSearch + 1 }));
  return (
    <div className="cl-separator flex items-center justify-center">
      <input
        autoFocus
        aria-label="Separator name"
        value={v}
        placeholder="Separator name"
        onChange={(e) => setV(e.target.value)}
        onBlur={done}
        onKeyDown={(e) => {
          if (e.key === "Enter") {
            e.preventDefault();
            void api.renameSeparator(row.id, v);
            done();
          } else if (e.key === "Escape") {
            e.preventDefault();
            e.stopPropagation();
            done();
          }
        }}
        className="w-full bg-transparent text-center text-[10px] font-semibold text-fg outline-none placeholder:text-fg-dim"
      />
    </div>
  );
}

function EmptyState({ tab, searching }: { tab: string; searching: boolean }) {
  const [title, text] = searching
    ? ["No matches", "Nothing in this tab matches the search."]
    : tab === HistoryTab
      ? ["No clipboard history yet", "Copy something, or enable copy-on-select to capture highlighted text."]
      : ["No favorites yet", `Mark items as ${tab} so they stay separate from the stream.`];
  return (
    <div className="flex flex-col items-center gap-1.5 px-6 py-10 text-center">
      <div className="text-[13px] font-semibold text-fg">{title}</div>
      <div className="text-[12px] text-fg-muted">{text}</div>
    </div>
  );
}

/** The app's icon (v1: when "show app icons" is on and the app is known), else what kind of item it is. */
function Leading({ row, icons }: { row: Row; icons: boolean }) {
  const [failed, setFailed] = useState(false);
  const symbol = row.image ? <Photo size={12} className="text-image" /> : row.source === "copyOnSelect" ? <CursorRays size={12} className="text-accent" /> : <Docs size={12} />;
  const icon = icons && row.bundleID && !failed;
  return (
    <span className="relative flex size-4 shrink-0 items-center justify-center text-fg-muted">
      {icon ? <img src={`/cl-icon/${encodeURIComponent(row.bundleID!)}`} alt="" className="size-4" onError={() => setFailed(true)} /> : symbol}
      {icon && row.source === "copyOnSelect" ? <CursorRays size={7} className="absolute -right-1 -bottom-1 text-accent" /> : null}
    </span>
  );
}
