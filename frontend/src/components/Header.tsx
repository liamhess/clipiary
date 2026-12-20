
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

function TabBar() {
  // phase 1: History only; favorite tabs and counts come with the history (phase 2–4)
  const tabs = [{ name: "History", count: 0 }];
  const selected = "History";
  return (
    <div className="cl-tabbar flex gap-1.5 p-1" role="tablist">
      {tabs.map((t) => (
        <button
          key={t.name}
          role="tab"
          aria-selected={t.name === selected}
          data-selected={t.name === selected ? "" : undefined}
          className="cl-tab flex flex-1 items-center justify-center gap-1.5 px-2.5 py-1.5 text-[11px] font-semibold text-fg-muted"
        >
          <span>{t.name}</span>
          <span className={t.name === selected ? "text-fg/70" : "text-fg-muted"}>{formatCount(t.count)}</span>
        </button>
      ))}
    </div>
  );
}

/** A count in the user's format (v1: 2.500 with a German region). */
export function formatCount(n: number): string {
  return new Intl.NumberFormat().format(n);
}
