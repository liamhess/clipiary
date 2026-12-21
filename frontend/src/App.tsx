import { useEffect } from "react";
import { Footer } from "./components/Footer";
import { Header } from "./components/Header";
import { List } from "./components/List";
import { Overlays } from "./components/Overlays";
import { Search } from "./components/Search";
import { api } from "./api";
import { onKeyDown, onMouseUp } from "./store/actions";
import { useApp } from "./store/store";
import { UpdateOverlay, useAnnounce } from "./update/UpdateOverlay";

/**
 * The panel: header (title, tabs), search, the list, overlays above the
 * footer. Layout as v1's PanelRootView; the look is the theme's (theme.css).
 */
export function App() {
  const overlay = useApp((s) => s.overlay);
  useAnnounce();
  usePreview();
  useEffect(() => {
    window.addEventListener("keydown", onKeyDown, true);
    window.addEventListener("mouseup", onMouseUp);
    return () => {
      window.removeEventListener("keydown", onKeyDown, true);
      window.removeEventListener("mouseup", onMouseUp);
    };
  }, []);
  return (
    <div className="cl-panel relative flex h-full flex-col gap-[var(--section-spacing)]">
      <Header />
      <Search />
      <div className="cl-content relative flex min-h-0 flex-1 flex-col">
        <div data-list-scroll className="cl-scroll min-h-0 flex-1 p-[var(--content-padding)]">
          <List />
        </div>
      </div>
      {overlay?.kind === "update" ? <UpdateOverlay /> : null}
      <Footer />
      <Overlays />
    </div>
  );
}

/** The preview follows the selection while it's on (Space); Go places it beside the row. */
function usePreview() {
  const on = useApp((s) => s.preview);
  const selected = useApp((s) => s.selected);
  const generation = useApp((s) => s.view?.generation);
  useEffect(() => {
    if (!on || !selected) {
      void api.hidePreview();
      return;
    }
    const el = document.querySelector<HTMLElement>('[role="option"][aria-selected="true"]');
    if (!el) return;
    const r = el.getBoundingClientRect();
    void api.showPreview(selected, { x: r.left, y: r.top, w: r.width, h: r.height });
  }, [on, selected, generation]);
}
