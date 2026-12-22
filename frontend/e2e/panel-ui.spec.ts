import { expect, test, type Page } from "./fixtures";
import { BACKEND_PORT } from "./ports";

const items = (page: Page) => page.getByRole("listbox", { name: "Items" }).getByRole("option");
const selected = (page: Page) => page.locator('[role="option"][aria-selected="true"]');
const backendURL = (i: number) => `http://127.0.0.1:${BACKEND_PORT + i}`;

async function open(page: Page) {
  await page.goto("/");
  await expect(page.getByRole("textbox", { name: "Search clipboard history" })).toBeFocused();
  await expect(items(page).first()).toHaveAttribute("aria-selected", "true");
}

test.describe("keyboard", () => {
  test("arrows move the selection, ⌘↓/⌘↑ and End/Home jump", async ({ page }) => {
    await open(page);
    const first = await items(page).first().getAttribute("aria-label");
    await page.keyboard.press("ArrowDown");
    await expect(selected(page)).toHaveAttribute("aria-label", (await items(page).nth(1).getAttribute("aria-label"))!);
    await page.keyboard.press("Meta+ArrowDown");
    await expect(selected(page)).toHaveAttribute("aria-label", (await items(page).last().getAttribute("aria-label"))!);
    await page.keyboard.press("Home");
    await expect(selected(page)).toHaveAttribute("aria-label", first!);
    await page.keyboard.press("ArrowUp"); // at the top: stays
    await expect(selected(page)).toHaveAttribute("aria-label", first!);
  });

  test("separators are skipped", async ({ page }) => {
    await open(page);
    await page.getByRole("tab", { name: /^Snippets/ }).click();
    // the tab starts with its separator: the first item is selected, not the separator
    await expect(selected(page)).toContainText("ignore=true");
    await page.keyboard.press("ArrowUp");
    await expect(selected(page)).toContainText("ignore=true");
    await page.keyboard.press("ArrowDown");
    await expect(selected(page)).toContainText("operation=reconcile");
  });

  test("←/→ switch tabs with an empty search, move the caret otherwise", async ({ page }) => {
    await open(page);
    await page.keyboard.press("ArrowRight");
    await expect(page.getByRole("tab", { name: /^Snippets/ })).toHaveAttribute("aria-selected", "true");
    await page.keyboard.press("ArrowRight");
    await page.keyboard.press("ArrowRight"); // the last tab: stays
    await expect(page.getByRole("tab", { name: /^Clips/ })).toHaveAttribute("aria-selected", "true");
    await page.keyboard.press("ArrowLeft");
    await page.keyboard.press("ArrowLeft");
    await page.keyboard.type("gar");
    await page.keyboard.press("ArrowLeft");
    await expect(page.getByRole("tab", { name: /^History/ })).toHaveAttribute("aria-selected", "true");
  });

  test("Return pastes (rich by default), ⇧Return the other format", async ({ page, request }, info) => {
    await open(page);
    const url = backendURL(info.parallelIndex);
    const before = await (await request.get(`${url}/fake-pastes`)).json();
    await page.keyboard.type("Hello from Safari");
    await expect(items(page)).toHaveCount(1);
    await page.keyboard.press("Enter");
    await expect.poll(async () => (await (await request.get(`${url}/fake-clipboard`)).json()).HTML).toBe("<b>Hello</b> from Safari");
    await expect.poll(async () => await (await request.get(`${url}/fake-pastes`)).json()).toBe(before + 1);
    await page.keyboard.press("Shift+Enter");
    await expect.poll(async () => (await (await request.get(`${url}/fake-clipboard`)).json()).HTML).toBe("");
    // the paste was counted
    await expect(items(page).first().getByLabel(/x pasted/)).toHaveAttribute("aria-label", /^[0-9]+x pasted$/);
  });

  test("⌥Return pastes rich text as Markdown", async ({ page, request }, info) => {
    await open(page);
    await page.keyboard.type("Hello from Safari");
    await expect(items(page)).toHaveCount(1);
    await page.keyboard.press("Alt+Enter");
    await expect.poll(async () => (await (await request.get(`${backendURL(info.parallelIndex)}/fake-clipboard`)).json()).Text).toBe("**Hello** from Safari");
  });

  test("⌫ with an empty search deletes and selects the next item", async ({ page, request }, info) => {
    await open(page);
    const url = backendURL(info.parallelIndex);
    for (const t of [`del-b ${info.testId}`, `del-a ${info.testId}`]) {
      await request.post(`${url}/fake-copy`, { data: { HasText: true, Text: t } });
      await expect(items(page).first()).toContainText(t);
    }
    // a new item doesn't take the selection (v1): go to it
    await page.keyboard.press("Home");
    await expect(selected(page)).toContainText("del-a");
    await page.keyboard.press("Backspace");
    await expect(items(page).filter({ hasText: "del-a" })).toHaveCount(0);
    await expect(selected(page)).toContainText("del-b");
    await page.keyboard.press("Delete");
    await expect(items(page).filter({ hasText: "del-b" })).toHaveCount(0);
  });

  test("Esc: the search, then the preview, then (headless) nothing left", async ({ page }) => {
    await open(page);
    await page.keyboard.press("Space");
    const state = () => page.evaluate(() => (window as unknown as { __cl: { state: () => { preview: boolean; query: string } } }).__cl.state());
    expect((await state()).preview).toBe(true);
    await page.keyboard.type("x");
    await page.keyboard.press("Escape");
    expect((await state()).query).toBe("");
    expect((await state()).preview).toBe(true);
    await page.keyboard.press("Escape");
    expect((await state()).preview).toBe(false);
  });
});

test.describe("rows", () => {
  test("show pills, bars, details and highlights", async ({ page }) => {
    await open(page);
    const safari = items(page).filter({ hasText: "Hello from Safari" });
    await expect(safari.getByText("HTML", { exact: true })).toBeVisible();
    await expect(items(page).filter({ hasText: "line one" }).getByText("RTF", { exact: true })).toBeVisible();
    // favorite tab badges on History
    await expect(items(page).filter({ hasText: "ignore=true" }).getByText("Snippets", { exact: true })).toBeVisible();
    // the size bar's tooltip
    await expect(safari.getByLabel("33 characters")).toBeVisible();
    // the details line (imported showItemDetails: true)
    await expect(safari).toContainText("(via Clipboard)");
    await expect(items(page).filter({ hasText: "selected words" })).toContainText("(via Selection)");
    await page.keyboard.type("safari hel");
    await expect(safari.locator("mark")).toHaveText(["Hel", "Safari", "Safari"]);
  });
});

test.describe("preview", () => {
  test("Space shows the selected item in the preview window, following the selection", async ({ page, context }) => {
    const preview = await context.newPage();
    await preview.goto("/?window=preview");
    await open(page);
    await page.keyboard.type("line one");
    await expect(items(page)).toHaveCount(1);
    await page.keyboard.press("Escape");
    // Space with an empty search
    await page.keyboard.type("line");
    await page.keyboard.press("Escape");
    await page.getByRole("option").filter({ hasText: "line one" }).click();
    await page.keyboard.press("Space");
    const card = preview.getByRole("dialog", { name: "Preview" });
    await expect(card).toContainText("line two");
    await expect(card).toContainText("RTF");
    await page.keyboard.press("ArrowUp");
    await expect(card).not.toContainText("line two");
    await page.keyboard.press("Space");
    await expect(card).toHaveCount(0);
  });
});

test.describe("focus", () => {
  test("typing searches after a click on a row, a tab or a button", async ({ page }) => {
    await open(page);
    const search = page.getByRole("textbox", { name: "Search clipboard history" });
    await items(page).nth(1).click();
    await expect(search).toBeFocused();
    await page.keyboard.type("safari");
    await expect(search).toHaveValue("safari");
    await page.keyboard.press("Escape");
    await page.getByRole("tab", { name: /^Clips/ }).click();
    await page.getByRole("tab", { name: /^History/ }).click();
    await page.keyboard.type("line");
    await expect(search).toHaveValue("line");
    await page.keyboard.press("Escape");
    // focus elsewhere all the same (the end of a drag, a click outside the rows): typing still goes to the search
    await page.getByRole("button", { name: "Keyboard" }).focus();
    await page.keyboard.type("hel");
    await expect(search).toHaveValue("hel");
    await expect(search).toBeFocused();
    await page.getByRole("button", { name: "Keyboard" }).focus();
    await page.keyboard.press("Backspace");
    await expect(search).toHaveValue("he");
  });
});

test.describe("scrolling", () => {
  test("first and last keep the list's padding around the selected row", async ({ page }) => {
    await page.setViewportSize({ width: 376, height: 330 }); // the list scrolls
    await open(page);
    const gap = () =>
      page.evaluate(() => {
        const list = document.querySelector("[data-list-scroll]")!.getBoundingClientRect();
        const row = document.querySelector('[role="option"][aria-selected="true"]')!.getBoundingClientRect();
        return { top: row.top - list.top, bottom: list.bottom - row.bottom };
      });
    await page.keyboard.press("End");
    await expect.poll(async () => (await gap()).bottom).toBeGreaterThanOrEqual(7.5);
    await page.keyboard.press("Home");
    await expect.poll(async () => (await gap()).top).toBeGreaterThanOrEqual(7.5);
  });
});

test.describe("hover", () => {
  test("only one row is highlighted, also when the browser doesn't say that the pointer left", async ({ page }) => {
    await open(page);
    const hovered = page.locator('[role="option"][data-hovered]');
    // entering without a leave before it, as WebKit does it when the panel hides under the pointer
    await items(page).nth(1).dispatchEvent("mouseover");
    await expect(items(page).nth(1)).toHaveAttribute("data-hovered");
    await items(page).nth(2).dispatchEvent("mouseover");
    await expect(items(page).nth(2)).toHaveAttribute("data-hovered");
    await expect(hovered).toHaveCount(1);
  });

  test("a row that a search hid under the pointer isn't highlighted when it's back", async ({ page }) => {
    await open(page);
    const hovered = page.locator('[role="option"][data-hovered]');
    await items(page).nth(1).dispatchEvent("mouseover");
    await expect(hovered).toHaveCount(1);
    await page.keyboard.type("no such item");
    await expect(items(page)).toHaveCount(0);
    await page.keyboard.press("Escape");
    await expect(items(page).nth(1)).toBeVisible();
    await expect(hovered).toHaveCount(0);
  });
});
