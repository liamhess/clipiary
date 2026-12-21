/**
 * The panel's actions (keys, clicks): selection, tabs, paste, delete, the
 * Esc chain. Selection rules as v1's AppState (Spec.md §6.2).
 */
import { api, HistoryTab } from "../api";
import { keyAction, type Action } from "../keys/actions";
import { first, last, moveIndex, type KeyLike } from "../keys/keys";
import { keyboardMenu, toggleFavorite } from "../menus";
import { more, PAGE, refresh, setOverlay, setQuery, setTab, useApp } from "./store";

const rows = () => useApp.getState().view?.rows ?? [];
const separators = () => rows().map((r) => !!r.separator);
const selectedIndex = () => rows().findIndex((r) => r.id === useApp.getState().selected);

function select(i: number) {
  const r = rows()[i];
  if (!r) return;
  useApp.setState({ selected: r.id });
  // near the end of what's loaded: load more
  if (i >= rows().length - 5) more();
}

/** Rows a page holds: the list's height over the selected row's (v1's visiblePageSize). */
function pageSize(): number {
  const list = document.querySelector<HTMLElement>("[data-list-scroll]");
  const row = document.querySelector<HTMLElement>('[role="option"][aria-selected="true"]');
  if (!list || !row || row.offsetHeight === 0) return 10;
  return Math.max(1, Math.floor((list.clientHeight - 16) / (row.offsetHeight + 1)));
}

/** All rows of a long list, for End / ⌘↓. */
async function loadAll() {
  const { view, limit } = useApp.getState();
  if (view && view.total > limit) {
    useApp.setState({ limit: view.total });
    await refresh();
  }
}

export function selectedRow() {
  const { view, selected } = useApp.getState();
  return view?.rows.find((r) => r.id === selected);
}

export async function run(a: Action) {
  const s = useApp.getState();
  switch (a.kind) {
    case "move":
      return select(moveIndex(separators(), selectedIndex(), a.delta));
    case "page":
      return select(moveIndex(separators(), selectedIndex(), a.delta * pageSize()));
    case "first":
      return select(first(separators()));
    case "last":
      await loadAll();
      return select(last(separators()));
    case "tab": {
      const tabs = s.view?.tabs ?? [];
      const ids = tabs.map((t, i) => (i === 0 ? HistoryTab : t.name));
      const i = Math.min(Math.max(ids.indexOf(s.tab) + a.delta, 0), ids.length - 1);
      if (ids[i] !== undefined && ids[i] !== s.tab) setTab(ids[i]);
      return;
    }
    case "preview":
      return useApp.setState({ preview: !s.preview && !!selectedRow() });
    case "paste": {
      const r = selectedRow();
      if (!r) return;
      useApp.setState({ preview: false });
      return api.paste(r.id, a.format).catch(() => {});
    }
    case "delete": {
      const i = selectedIndex();
      const r = rows()[i];
      if (!r) return;
      // the selection goes to the next item, else the previous one (v1)
      const seps = separators();
      let next = moveIndex(seps, i, 1);
      if (next === i) next = moveIndex(seps, i, -1);
      const to = next === i ? undefined : rows()[next]?.id;
      useApp.setState({ selected: to });
      return api.delete(r.id);
    }
    case "escape":
      return escape();
    case "focusSearch":
      return useApp.setState({ focusSearch: s.focusSearch + 1 });
    case "favorite": {
      const r = selectedRow();
      if (r && !r.separator) toggleFavorite(r.id);
      return;
    }
    case "contextMenu": {
      const r = selectedRow();
      const el = document.querySelector<HTMLElement>('[role="option"][aria-selected="true"]');
      if (!r || r.separator || !el) return;
      const b = el.getBoundingClientRect();
      // y = the row's top, as v1's NSMenu dropped down from there
      setOverlay({ kind: "menu", x: b.left + 24, y: b.top, items: keyboardMenu(r, s.settings?.richTextPasteDefault ?? true), keys: true, label: "Item" });
      return;
    }
    case "settings":
      return void api.openSettings();
    case "reloadTheme":
      return void api.reloadTheme();
  }
}

/** Esc: an overlay closes, else the search clears, else the preview closes, else the panel (v1's order). */
export function escape() {
  const s = useApp.getState();
  if (s.overlay) {
    if (s.overlay.kind === "update" && s.update?.installing) return;
    setOverlay(undefined);
  } else if (s.query !== "") {
    setQuery("");
  } else if (s.preview) {
    useApp.setState({ preview: false });
  } else {
    void api.hidePanel();
  }
}

const isSearch = (el: Element | null) => el?.getAttribute("aria-label") === "Search clipboard history";

/**
 * Typing searches wherever the focus is (v1: the search field kept it): a
 * character, or ⌫, typed while something else has the focus (a clicked row,
 * a button) goes to the search field.
 */
function typeToSearch(e: KeyboardEvent) {
  if (isSearch(document.activeElement) || e.metaKey || e.ctrlKey || e.altKey) return;
  const s = useApp.getState();
  if (e.key.length === 1) {
    e.preventDefault();
    setQuery(s.query + e.key);
  } else if (e.key === "Backspace" && s.query !== "") {
    e.preventDefault();
    setQuery(s.query.slice(0, -1));
  } else return;
  useApp.setState({ focusSearch: s.focusSearch + 1 });
}

/**
 * After a click in the panel the focus goes back to the search field, unless
 * the click was in a field or an overlay (they keep theirs).
 */
export function onMouseUp(e: MouseEvent) {
  const s = useApp.getState();
  const t = e.target as HTMLElement | null;
  if (s.overlay || s.editingSeparator || !t || t.closest("input, textarea, [role=dialog], [role=alertdialog], [role=menu]")) return;
  if (window.getSelection()?.toString()) return; // selecting text to copy
  useApp.setState({ focusSearch: s.focusSearch + 1 });
}

/** The panel's key handler (window, capture phase): an action, or the key goes on to the field. */
export function onKeyDown(e: KeyboardEvent) {
  const s = useApp.getState();
  if (e.isComposing) return;
  // menus, the picker and dialogs have their own keys (Esc too); the update overlay and the cheatsheet only Esc
  if (s.overlay && ((s.overlay.kind !== "update" && s.overlay.kind !== "keyboard") || e.code !== "Escape")) return;
  // a field other than the search (naming a separator) keeps its keys
  const t = e.target as HTMLElement | null;
  if (t && t !== document.body && (t.tagName === "INPUT" || t.tagName === "TEXTAREA") && t.getAttribute("aria-label") !== "Search clipboard history") return;
  const r = selectedRow();
  const a = keyAction(e as KeyLike, { settings: s.settings, searchEmpty: s.query === "", selectedRich: !!r?.format });
  if (!a) {
    typeToSearch(e);
    return;
  }
  e.preventDefault();
  e.stopPropagation();
  void run(a);
}

export { PAGE };
