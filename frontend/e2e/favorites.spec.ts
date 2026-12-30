import { expect, test, type Page } from "./fixtures";
import { BACKEND_PORT } from "./ports";

const items = (page: Page) => page.getByRole("listbox", { name: "Items" }).getByRole("option");
const backendURL = (i: number) => `http://127.0.0.1:${BACKEND_PORT + i}`;

async function open(page: Page) {
  await page.goto("/");
  await expect(page.getByRole("textbox", { name: "Search clipboard history" })).toBeFocused();
  await expect(items(page).first()).toHaveAttribute("aria-selected", "true");
}

async function tabMenu(page: Page, tab: RegExp, entry: string) {
  await page.getByRole("tab", { name: tab }).click({ button: "right" });
  await page.getByRole("menu").getByRole("menuitem", { name: entry }).click();
}

test.describe("tabs", () => {
  test("add (names checked), rename, move, delete", async ({ page }, info) => {
    await open(page);
    const name = `T${info.testId.slice(0, 6)}`;
    await tabMenu(page, /^History/, "Add New Tab...");
    const prompt = page.getByRole("alertdialog", { name: "Add New Tab" });
    await prompt.getByRole("textbox").fill("Snippets");
    await prompt.getByRole("button", { name: "OK" }).click();
    await expect(prompt.getByRole("alert")).toHaveText("There is already a tab with that name.");
    await prompt.getByRole("textbox").fill(` ${name} `);
    await page.keyboard.press("Enter");
    await expect(prompt).toHaveCount(0);
    const tab = page.getByRole("tab", { name: new RegExp(`^${name}`) });
    await expect(tab).toBeVisible();
    // the last tab: Move Right is off
    await tab.click({ button: "right" });
    await expect(page.getByRole("menuitem", { name: "Move Right" })).toHaveAttribute("aria-disabled", "true");
    await page.getByRole("menuitem", { name: "Move Left" }).click();
    await expect(page.getByRole("tab").nth(2)).toHaveText(new RegExp(`^${name}`));
    await tab.click();
    await tabMenu(page, new RegExp(`^${name}`), "Rename...");
    const rename = page.getByRole("alertdialog", { name: "Rename Tab" });
    await rename.getByRole("textbox").fill(`${name}x`);
    await page.keyboard.press("Enter");
    // the renamed tab stays selected
    await expect(page.getByRole("tab", { name: new RegExp(`^${name}x`) })).toHaveAttribute("aria-selected", "true");
    await tabMenu(page, new RegExp(`^${name}x`), "Delete");
    await page.getByRole("alertdialog", { name: `Delete "${name}x"?` }).getByRole("button", { name: "Delete" }).click();
    await expect(page.getByRole("tab", { name: new RegExp(`^${name}x`) })).toHaveCount(0);
    await expect(page.getByRole("tab", { name: /^History/ })).toHaveAttribute("aria-selected", "true");
  });
});

test.describe("picker", () => {
  test("⌘D opens it; tabs toggle, fields save, the shortcut records", async ({ page, request }, info) => {
    await open(page);
    const text = `pick ${info.testId}`;
    await request.post(`${backendURL(info.parallelIndex)}/fake-copy`, { data: { HasText: true, Text: text } });
    await expect(items(page).first()).toContainText(text);
    await page.keyboard.press("Home");
    await page.keyboard.press("Meta+d");
    const picker = page.getByRole("dialog", { name: "Favorites" });
    await expect(picker).toBeFocused();
    // Return toggles the first tab, the picker stays
    await page.keyboard.press("Enter");
    await expect(picker.getByRole("option", { name: "Snippets" })).toHaveAttribute("aria-selected", "true");
    await picker.getByRole("option", { name: "Clips" }).click();
    await expect(picker.getByRole("option", { name: "Clips" })).toHaveAttribute("aria-selected", "true");
    // D: the description, saved as typed
    await page.keyboard.press("d");
    await expect(picker.getByLabel("Description")).toBeFocused();
    await page.keyboard.type("my note");
    // Esc leaves the field, not the picker: the letters work again
    await page.keyboard.press("Escape");
    await expect(picker).toBeFocused();
    await page.keyboard.press("m");
    await expect(picker.getByRole("checkbox")).toBeChecked();
    // S: record ⌘⌥K
    await page.keyboard.press("s");
    await expect(picker.getByText("Press shortcut...")).toBeVisible();
    await page.keyboard.press("Meta+Alt+k");
    await expect(picker.getByLabel("Global shortcut")).toContainText("⌥⌘K");
    // the open shortcut is taken (the fixture's, imported from v1: ⌃V)
    await page.keyboard.press("s");
    await page.keyboard.press("Control+v");
    await expect(picker.getByRole("alert")).toHaveText("Already used to open Clipiary");
    await page.keyboard.press("Escape"); // ends recording
    await expect(picker).toBeVisible();
    await page.keyboard.press("Backspace");
    await expect(picker.getByText("Set global shortcut")).toBeVisible();
    await page.keyboard.press("Escape");
    await expect(picker).toHaveCount(0);
    const row = items(page).filter({ hasText: text });
    await expect(row).toContainText("my note");
    await expect(row.getByText("Snippets", { exact: true })).toBeVisible();
    await expect(row.getByText("Clips", { exact: true })).toBeVisible();
    // clean up
    await row.click();
    await page.keyboard.press("Backspace");
  });

  test("E edits the text: Return and Esc keep it", async ({ page, request }, info) => {
    await open(page);
    const text = `edit ${info.testId}`;
    await request.post(`${backendURL(info.parallelIndex)}/fake-copy`, { data: { HasText: true, Text: text } });
    await items(page).filter({ hasText: text }).click();
    await page.keyboard.press("Meta+d");
    await expect(page.getByRole("dialog", { name: "Favorites" })).toBeFocused();
    await page.keyboard.press("e");
    await expect(page.getByRole("textbox", { name: "Edit text" })).toBeFocused();
    await page.keyboard.press("Meta+a");
    await page.keyboard.type(`${text} edited`);
    await page.keyboard.press("Enter");
    const picker = page.getByRole("dialog", { name: "Favorites" });
    await expect(picker).toBeFocused();
    await expect(items(page).filter({ hasText: `${text} edited` })).toBeVisible();
    await page.keyboard.press("e");
    await page.keyboard.press("Meta+a");
    await page.keyboard.type(`${text} edited twice`);
    await page.keyboard.press("Escape");
    await expect(picker).toBeFocused();
    await page.keyboard.press("Escape");
    await expect(picker).toHaveCount(0);
    await expect(items(page).filter({ hasText: `${text} edited twice` })).toBeVisible();
    await items(page).filter({ hasText: `${text} edited twice` }).click();
    await page.keyboard.press("Backspace");
  });
});

test.describe("separators", () => {
  test("insert below, name, rename, remove", async ({ page }) => {
    await open(page);
    await page.getByRole("tab", { name: /^Snippets/ }).click();
    await items(page).filter({ hasText: "operation=reconcile" }).click({ button: "right" });
    await page.getByRole("menuitem", { name: "Insert Separator Below" }).click();
    const name = page.getByRole("textbox", { name: "Separator name" });
    await expect(name).toBeFocused();
    await page.keyboard.type("Ops");
    await page.keyboard.press("Enter");
    const sep = page.getByLabel("Separator Ops");
    await expect(sep).toBeVisible();
    await sep.dblclick();
    await page.getByRole("textbox", { name: "Separator name" }).fill("Ops2");
    await page.keyboard.press("Enter");
    await expect(page.getByLabel("Separator Ops2")).toBeVisible();
    await page.getByLabel("Separator Ops2").click({ button: "right" });
    await page.getByRole("menuitem", { name: "Remove Separator" }).click();
    await expect(page.getByLabel("Separator Ops2")).toHaveCount(0);
    // in History there are no separators, nor this menu entry
    await page.getByRole("tab", { name: /^History/ }).click();
    await items(page).first().click({ button: "right" });
    await expect(page.getByRole("menuitem", { name: "Insert Separator Below" })).toHaveCount(0);
  });
});

test.describe("menus", () => {
  test("⌘↩ opens the item menu: a letter chooses", async ({ page, request }, info) => {
    await open(page);
    await page.keyboard.type("Hello from Safari");
    await expect(items(page)).toHaveCount(1);
    await page.keyboard.press("Meta+Enter");
    const menu = page.getByRole("menu", { name: "Item" });
    await expect(menu).toBeFocused();
    await expect(menu.getByRole("menuitem")).toHaveText([/Paste \(Rich Text\)\s*r/, /Paste as Plain Text\s*p/, /Paste as Markdown\s*m/, /Paste Raw Source\s*s/, /Add to Favorites\s*f/]);
    await page.keyboard.press("s");
    await expect(menu).toHaveCount(0);
    await expect.poll(async () => (await (await request.get(`${backendURL(info.parallelIndex)}/fake-clipboard`)).json()).Text).toBe("<b>Hello</b> from Safari");
  });

  test("Clear asks first", async ({ page }) => {
    await open(page);
    await page.getByRole("button", { name: "Clear" }).click();
    const dialog = page.getByRole("alertdialog", { name: "Clear History?" });
    await expect(dialog).toContainText("except favorites");
    await page.keyboard.press("Escape");
    await expect(dialog).toHaveCount(0);
    await expect(items(page).first()).toBeVisible();
  });
});

test.describe("reorder", () => {
  test("dragging reorders a favorite tab", async ({ page }) => {
    await open(page);
    await page.getByRole("tab", { name: /^Snippets/ }).click();
    // the tab's own rows, not History's still showing
    await expect(page.getByLabel("Separator Annotations")).toBeVisible();
    await expect(items(page)).toHaveText([/ignore=true/, /operation=reconcile/]);
    // drag the second onto the top half of the first
    await items(page).filter({ hasText: "reconcile" }).dragTo(items(page).filter({ hasText: "ignore=true" }), { targetPosition: { x: 40, y: 4 } });
    await expect(items(page)).toHaveText([/operation=reconcile/, /ignore=true/]);
    // the separator stays on top
    await expect(page.getByRole("listbox", { name: "Items" }).locator("[aria-label^=Separator]").first()).toBeVisible();
    // and back, for the other tests
    await items(page).filter({ hasText: "ignore=true" }).dragTo(items(page).filter({ hasText: "reconcile" }), { targetPosition: { x: 40, y: 4 } });
    await expect(items(page)).toHaveText([/ignore=true/, /operation=reconcile/]);
  });
});
