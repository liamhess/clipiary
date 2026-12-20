import { HistoryTab } from "../api";
import { tabMenu } from "../menus";
import { setOverlay, setTab, useApp } from "../store/store";

/** "Clipiary" (the drag handle: the panel moves by it) and the tab bar. */
export function Header() {
  return (
    <div className="flex flex-col gap-1.5 px-0.5 pt-0.5">
      <div className="flex items-center text-[13px] font-semibold" style={{ "--wails-draggable": "drag" } as React.CSSProperties}>
        Clipiary
      </div>
      <TabBar />
    </div>
  );
}

/** History and the favorite tabs, each with how many items match the search. */
function TabBar() {
  const tabs = useApp((s) => s.view?.tabs) ?? [{ name: "History", count: 0 }];
  const selected = useApp((s) => s.tab);
  return (
    <div className="cl-tabbar flex gap-1.5 p-1" role="tablist">
      {tabs.map((t, i) => {
        const id = i === 0 ? HistoryTab : t.name;
        const on = id === selected;
        return (
          <button
            key={t.name + i}
            role="tab"
            aria-selected={on}
            data-selected={on ? "" : undefined}
            className="cl-tab flex min-w-0 flex-1 items-center justify-center gap-1.5 px-2.5 py-1.5 text-[11px] font-semibold text-fg-muted"
            onClick={() => setTab(id)}
            onContextMenu={(e) => {
              e.preventDefault();
              setOverlay({ kind: "menu", x: e.clientX, y: e.clientY, items: tabMenu(t.name, i === 0), label: `Tab ${t.name}` });
            }}
          >
            <span className="truncate">{t.name}</span>
            <span className={on ? "text-fg/70" : "text-fg-muted"}>{formatCount(t.count)}</span>
          </button>
        );
      })}
    </div>
  );
}

/** A count in the user's format (v1: 2.500 with a German region). */
export function formatCount(n: number): string {
  return new Intl.NumberFormat().format(n);
}
