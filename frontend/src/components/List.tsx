import { useEffect, useRef, useState } from "react";
import { api, HistoryTab, type Row } from "../api";
import { more, useApp } from "../store/store";
import { CursorRays, Docs, Photo, Star, XMark } from "./icons";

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
  if (!view) return null;
  if (view.rows.length === 0) return <EmptyState tab={tab} searching={view.query !== ""} />;
  return (
    <div role="listbox" aria-label="Items" className="flex flex-col gap-[var(--row-spacing)]">
      {view.rows.map((r) => (r.separator ? <Separator key={r.id} row={r} /> : <ItemRow key={r.id} row={r} />))}
      <div ref={end} className="h-px" />
    </div>
  );
}

function ItemRow({ row }: { row: Row }) {
  const selected = useApp((s) => s.selected === row.id);
  const lines = useApp((s) => s.settings?.itemLineLimit ?? 2);
  const [hovered, setHovered] = useState(false);
  const favorite = row.tabs.length > 0;
  return (
    <div
      role="option"
      aria-selected={selected}
      aria-label={row.text}
      data-selected={selected ? "" : undefined}
      data-hovered={hovered ? "" : undefined}
      className="cl-row flex flex-col gap-[var(--row-details-spacing)]"
      onMouseEnter={() => setHovered(true)}
      onMouseLeave={() => setHovered(false)}
      onClick={() => {
        useApp.setState({ selected: row.id });
        void api.copy(row.id, false).catch(() => {});
      }}
    >
      {selected ? (
        <svg className="cl-row-border" aria-hidden>
          <rect x="0.5" y="0.5" rx="8" style={{ width: "calc(100% - 1px)", height: "calc(100% - 1px)" }} />
        </svg>
      ) : null}
      <div className="flex items-start gap-2">
        <div className="flex min-w-0 flex-1 items-center gap-2">
          <span className="flex size-4 shrink-0 items-center justify-center text-fg-muted">
            <Leading row={row} />
          </span>
          {row.image ? (
            <span className="flex items-center gap-[5px] text-[11px] font-medium text-fg-muted">
              <Photo size={11} className="text-image" />
              {row.text}
            </span>
          ) : (
            <div
              className={`min-w-0 overflow-hidden break-words leading-[1.22] text-fg ${row.monospace ? "font-mono text-[12px]" : "text-[13px]"}`}
              style={{ display: "-webkit-box", WebkitBoxOrient: "vertical", WebkitLineClamp: lines }}
            >
              {row.text || "Untitled"}
            </div>
          )}
        </div>
        <div className="ml-2 flex h-4 shrink-0 items-center gap-1.5">
          <button
            aria-label={favorite ? "Remove from favorites" : "Add to favorites"}
            className={favorite ? "text-star" : `text-fg-muted ${hovered ? "opacity-100" : "opacity-55"}`}
            onClick={(e) => e.stopPropagation()}
          >
            <Star size={13} filled={favorite} />
          </button>
          <button
            aria-label="Delete"
            className={`text-fg-muted ${hovered ? "opacity-100" : "opacity-45"}`}
            onClick={(e) => {
              e.stopPropagation();
              void api.delete(row.id);
            }}
          >
            <XMark size={11} />
          </button>
        </div>
      </div>
      {row.description ? <div className="truncate pl-[22px] text-[11px] leading-[13px] text-fg-muted">{row.description}</div> : null}
    </div>
  );
}

function Leading({ row }: { row: Row }) {
  if (row.image) return <Photo size={12} className="text-image" />;
  if (row.source === "copyOnSelect") return <CursorRays size={12} className="text-accent" />;
  return <Docs size={12} />;
}

function Separator({ row }: { row: Row }) {
  if (!row.text) return <div className="cl-separator my-2 h-[var(--separator-thickness)]!" aria-label="Separator" />;
  return (
    <div className="cl-separator flex items-center justify-center text-[10px] font-semibold text-fg-muted" aria-label={`Separator ${row.text}`}>
      {row.text}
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
