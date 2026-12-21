import { display } from "../keys/keys";
import { setOverlay, useApp } from "../store/store";

/** The keyboard shortcuts (the footer's "Keyboard"; v1's cheatsheet popover), with the configured ones. */
export function Cheatsheet() {
  const s = useApp((st) => st.settings);
  if (!s) return null;
  const rows: [string, string][] = [
    ["Open Clipiary", display(s.globalHotKey)],
    ["Quick paste previous", display(s.quickPasteHotKey)],
    ["Global alternate paste", display(s.globalAltPasteHotKey)],
    ["Settings", "⌘,"],
    ["Focus search", "⌘F"],
    ["Favorite", "⌘D"],
    ["Move selection", "↑ / ↓"],
    ["Switch tabs", "← / →"],
    ["Paste", "Return"],
    ["Alternate paste format", display(s.localAltPasteHotKey)],
    ["Paste raw source", display(s.localRawSourcePasteHotKey)],
    ["Paste as Markdown", display(s.localMarkdownPasteHotKey)],
    ["Context menu", display(s.localContextMenuHotKey)],
    ["Preview", "Space"],
    ["Delete", "⌫"],
    ["Close", "Esc"],
  ];
  return (
    <div className="absolute inset-0 z-30" onMouseDown={() => setOverlay(undefined)}>
      <div
        role="dialog"
        aria-label="Keyboard shortcuts"
        className="cl-sheet absolute right-3 bottom-9 w-[260px] rounded-[10px] bg-sheet p-3 text-[11px] shadow-[0_8px_30px_rgb(0_0_0/0.6),inset_0_0_0_0.5px_rgb(255_255_255/0.15)]"
        onMouseDown={(e) => e.stopPropagation()}
      >
        <div className="cl-label mb-1.5 text-[12px] font-semibold">Keyboard Shortcuts</div>
        {rows.map(([what, keys]) => (
          <div key={what} className="flex items-center justify-between py-[2px]">
            <span className="text-fg-muted">{what}</span>
            <span className="cl-key px-1.5 py-px font-mono text-[10px] font-semibold text-fg">{keys}</span>
          </div>
        ))}
      </div>
    </div>
  );
}
