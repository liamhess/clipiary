import { api } from "./api";
import { Footer } from "./components/Footer";
import { Header } from "./components/Header";
import { List } from "./components/List";
import { Search } from "./components/Search";
import { setOverlay, setQuery, useApp } from "./store/store";
import { UpdateOverlay, useAnnounce } from "./update/UpdateOverlay";

/**
 * The panel: header (title, tabs), search, the list, overlays above the
 * footer. Layout and spacing as v1's PanelRootView with the Mine skin.
 */
export function App() {
  const overlay = useApp((s) => s.overlay);
  useAnnounce();
  return (
    <div
      className="cl-panel flex h-full flex-col gap-[var(--section-spacing)]"
      onKeyDown={(e) => {
        if (e.key !== "Escape" || e.defaultPrevented) return;
        e.preventDefault();
        escape();
      }}
    >
      <Header />
      <Search />
      <div className="cl-content relative flex min-h-0 flex-1 flex-col">
        <div className="cl-scroll min-h-0 flex-1 p-[var(--content-padding)]">
          <List />
        </div>
      </div>
      {overlay?.kind === "update" ? <UpdateOverlay /> : null}
      <Footer />
    </div>
  );
}

/** Esc: closes an overlay, else clears the search, else closes the panel (v1's order). */
export function escape() {
  const s = useApp.getState();
  if (s.overlay) {
    if (s.overlay.kind === "update" && s.update?.installing) return;
    setOverlay(undefined);
  } else if (s.query !== "") {
    setQuery("");
  } else {
    void api.hidePanel();
  }
}
