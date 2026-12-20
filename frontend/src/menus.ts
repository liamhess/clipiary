/**
 * The context menus (Spec.md §9) and the tab and favorite actions they run:
 * a row's (right click), the ⌘↩ keyboard menu (single-letter keys), a tab's.
 */
import { api, HistoryTab, type Row } from "./api";
import { run } from "./store/actions";
import { refresh, setOverlay, setTab, useApp, type MenuItem } from "./store/store";

const fail = () => {};

/** ⌘D, the star: with one favorite tab it toggles, with more the picker opens (v1). */
export function toggleFavorite(id: string) {
  const tabs = favoriteTabs();
  if (tabs.length === 1) {
    void api.toggleFavorite(id, tabs[0]!).catch(fail);
    return;
  }
  useApp.setState({ selected: id });
  setOverlay({ kind: "picker", id });
}

export function favoriteTabs(): string[] {
  return (useApp.getState().view?.tabs ?? []).slice(1).map((t) => t.name);
}

/** The row's menu: v1's .contextMenu. */
export function rowMenu(row: Row): MenuItem[] {
  const tab = useApp.getState().tab;
  const select = () => useApp.setState({ selected: row.id });
  const items: MenuItem[] = [];
  if (!row.separator) {
    items.push(
      { label: "Paste", run: () => (select(), void run({ kind: "paste", format: "default" })) },
      { label: "Paste as Plain Text", run: () => (select(), void api.paste(row.id, "plain").catch(fail)) },
    );
    if (row.format) {
      items.push(
        { label: "Paste as Markdown", run: () => (select(), void api.paste(row.id, "markdown").catch(fail)) },
        { label: "Paste Raw Source", run: () => (select(), void api.paste(row.id, "raw").catch(fail)) },
      );
    }
    items.push("separator");
    if (row.referenceURL) items.push({ label: "Open Reference URL", run: () => void api.openURL(row.referenceURL!).catch(fail) });
    items.push({ label: row.tabs.length ? "Remove from Favorites" : "Add to Favorites", run: () => (select(), toggleFavorite(row.id)) });
  }
  if (tab !== HistoryTab) {
    if (!row.separator) {
      items.push("separator", { label: "Insert Separator Below", run: () => void insertSeparator(row.id, tab) });
    } else {
      items.push(
        { label: "Rename Separator", run: () => useApp.setState({ selected: row.id, editingSeparator: row.id }) },
        { label: "Remove Separator", destructive: true, run: () => void api.delete(row.id) },
      );
    }
  }
  return items;
}

/** The ⌘↩ menu at the selected row: v1's NSMenu with single-letter keys, no separator actions. */
export function keyboardMenu(row: Row, richDefault: boolean): MenuItem[] {
  if (row.separator) return [];
  const items: MenuItem[] = [
    richDefault
      ? { label: "Paste (Rich Text)", key: "r", run: () => void api.paste(row.id, "rich").catch(fail) }
      : { label: "Paste (Plain Text)", run: () => void api.paste(row.id, "plain").catch(fail) },
    { label: "Paste as Plain Text", key: "p", run: () => void api.paste(row.id, "plain").catch(fail) },
  ];
  if (row.format) {
    items.push(
      { label: "Paste as Markdown", key: "m", run: () => void api.paste(row.id, "markdown").catch(fail) },
      { label: "Paste Raw Source", key: "s", run: () => void api.paste(row.id, "raw").catch(fail) },
    );
  }
  items.push("separator");
  if (row.referenceURL) items.push({ label: "Open Reference URL", key: "u", run: () => void api.openURL(row.referenceURL!).catch(fail) });
  items.push({ label: row.tabs.length ? "Remove from Favorites" : "Add to Favorites", key: "f", run: () => toggleFavorite(row.id) });
  return items;
}

async function insertSeparator(after: string, tab: string) {
  const id = await api.insertSeparator(after, tab);
  await refresh();
  // naming it starts at once (v1)
  useApp.setState({ selected: id, editingSeparator: id });
}

/** A tab's menu: add on every tab; rename, move and delete on favorite tabs (v1). */
export function tabMenu(name: string, isHistory: boolean): MenuItem[] {
  const items: MenuItem[] = [{ label: "Add New Tab...", run: promptAddTab }];
  if (isHistory) return items;
  const tabs = favoriteTabs();
  const i = tabs.indexOf(name);
  items.push(
    {
      label: "Rename...",
      run: () =>
        setOverlay({
          kind: "prompt",
          title: "Rename Tab",
          message: "Enter a new name:",
          value: name,
          action: "OK",
          run: async (v) => {
            try {
              const n = await api.renameTab(name, v);
              if (useApp.getState().tab === name) useApp.setState({ tab: n });
              return undefined;
            } catch (e) {
              return (e as Error).message;
            }
          },
        }),
    },
    { label: "Move Left", disabled: i <= 0, run: () => void api.moveTab(name, -1).catch(fail) },
    { label: "Move Right", disabled: i < 0 || i >= tabs.length - 1, run: () => void api.moveTab(name, 1).catch(fail) },
    "separator",
    {
      label: "Delete",
      destructive: true,
      run: () =>
        setOverlay({
          kind: "confirm",
          title: `Delete "${name}"?`,
          message: "Items in this tab will not be deleted, but they will lose their assignment to this tab.",
          action: "Delete",
          destructive: true,
          run: () => {
            if (useApp.getState().tab === name) setTab(HistoryTab);
            void api.deleteTab(name).catch(fail);
          },
        }),
    },
  );
  return items;
}

export function promptAddTab() {
  setOverlay({
    kind: "prompt",
    title: "Add New Tab",
    message: "Enter a name for the new tab:",
    value: "",
    action: "OK",
    run: async (v) => {
      try {
        await api.addTab(v);
        return undefined;
      } catch (e) {
        return (e as Error).message;
      }
    },
  });
}

/** The footer's Clear, after v1's confirmation. */
export function confirmClear() {
  setOverlay({
    kind: "confirm",
    title: "Clear History?",
    message: "This will remove all history items except favorites. This action cannot be undone.",
    action: "Clear",
    destructive: true,
    run: () => void api.clearHistory(),
  });
}
