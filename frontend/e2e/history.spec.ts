import { expect, test, type Page } from "./fixtures";
import { BACKEND_PORT } from "./ports";

/** The worker's backend, directly (the fake pasteboard isn't the frontend's API). */
const backendURL = (i: number) => `http://127.0.0.1:${BACKEND_PORT + i}`;

const items = (page: Page) => page.getByRole("listbox", { name: "Items" }).getByRole("option");

test.describe("history", () => {
  test("v1's history, tabs and settings are imported", async ({ page }) => {
    await page.goto("/");
    // History has no separators; each tab its own count
    await expect(page.getByRole("tab", { name: /^Snippets/ })).toHaveText(/Snippets\s*3/);
    await expect(page.getByRole("tab", { name: /^Clips/ })).toHaveText(/Clips\s*1/);
    await expect(items(page).filter({ hasText: "resources.gardener.cloud/ignore=true" })).toBeVisible();
    await expect(items(page).filter({ hasText: "Image 4×3" })).toBeVisible();
    // newest first, the first selected
    await expect(items(page).first()).toHaveAttribute("aria-selected", "true");
  });

  test("a favorite tab is in its custom order, with its separator", async ({ page }) => {
    await page.goto("/");
    await page.getByRole("tab", { name: /^Snippets/ }).click();
    const list = page.getByRole("listbox", { name: "Items" });
    await expect(list.getByLabel("Separator Annotations")).toBeVisible();
    await expect(items(page)).toHaveText([/resources\.gardener/, /operation=reconcile/]);
    await expect(items(page).first()).toContainText("annotation for different managed resources");
  });

  test("search filters every tab, all terms must match", async ({ page }) => {
    await page.goto("/");
    await expect(page.getByRole("textbox", { name: "Search clipboard history" })).toBeFocused();
    await page.keyboard.type("gardener reconcile");
    await expect(items(page)).toHaveCount(1);
    await expect(page.getByRole("tab", { name: /^History/ })).toHaveText(/History\s*1/);
    await expect(page.getByRole("tab", { name: /^Snippets/ })).toHaveText(/Snippets\s*1/);
    await page.keyboard.press("Escape");
    await expect(items(page).filter({ hasText: "Hello from Safari" })).toBeVisible();
    // descriptions and app names are searched too
    await page.keyboard.type("managed resources");
    await expect(items(page)).toHaveText([/ignore=true/]);
  });

  test("a copy elsewhere comes in at the top; a click copies it back; ✕ deletes", async ({ page, request }, info) => {
    await page.goto("/");
    const text = `copied in test ${info.testId}`;
    await request.post(`${backendURL(info.parallelIndex)}/fake-copy`, { data: { HasText: true, Text: text } });
    const row = items(page).filter({ hasText: text });
    await expect(row).toBeVisible();
    await expect(items(page).first()).toContainText(text);
    // whitespace only: nothing
    await request.post(`${backendURL(info.parallelIndex)}/fake-copy`, { data: { HasText: true, Text: "  \n" } });
    // a password manager's: nothing
    await request.post(`${backendURL(info.parallelIndex)}/fake-copy`, { data: { HasText: true, Text: "s3cret", Types: ["org.nspasteboard.ConcealedType"] } });
    await items(page).filter({ hasText: "Hello from Safari" }).click();
    await expect.poll(async () => (await (await request.get(`${backendURL(info.parallelIndex)}/fake-clipboard`)).json()).HTML).toBe("<b>Hello</b> from Safari");
    await expect(items(page).filter({ hasText: "s3cret" })).toHaveCount(0);
    await row.hover();
    await row.getByRole("button", { name: "Delete" }).click();
    await expect(row).toHaveCount(0);
  });
});
