import { expect, test, type Page } from "./fixtures";

export type State = { query: string; overlay?: { kind: string }; settings?: { alwaysShowSearch: boolean } };
export const state = (page: Page) => page.evaluate(() => (window as unknown as { __cl: { state: () => State } }).__cl.state());

/** Calls the backend like the frontend does (resetting what earlier tests left on this worker's backend). */
export async function backend(page: Page, method: string, ...args: unknown[]) {
  return page.evaluate(
    ([m, a]) => new Promise((resolve, reject) => {
      const ws = new WebSocket(`ws://${location.host}/cl-ws`);
      ws.onopen = () => ws.send(JSON.stringify({ id: 1, method: m, args: a }));
      ws.onmessage = (e) => {
        const msg = JSON.parse(e.data);
        if (msg.id !== 1) return;
        ws.close();
        if (msg.error) reject(new Error(msg.error));
        else resolve(msg.result);
      };
    }),
    [method, args] as const,
  );
}

test.describe("panel", () => {
  test("shows the header, the history and the footer", async ({ page }) => {
    await page.goto("/");
    await expect(page.getByText("Clipiary", { exact: true })).toBeVisible();
    await expect(page.getByRole("tab", { name: /History/ })).toHaveAttribute("aria-selected", "true");
    await expect(page.getByRole("listbox", { name: "Items" })).toBeVisible();
    await expect(page.getByLabel("Status")).toHaveText("Clipboard Monitoring");
    for (const b of ["Updates", "Settings", "Keyboard", "Clear", "Quit"]) await expect(page.getByRole("button", { name: b })).toBeVisible();
  });

  test("focuses the search on start, Esc clears it", async ({ page }) => {
    await page.goto("/");
    const search = page.getByRole("textbox", { name: "Search clipboard history" });
    await expect(search).toBeFocused();
    await page.keyboard.type("kube");
    await expect(search).toHaveValue("kube");
    expect((await state(page)).query).toBe("kube");
    await page.keyboard.press("Escape");
    await expect(search).toHaveValue("");
  });

  test("a hidden search field appears once typing starts", async ({ page }) => {
    await page.goto("/");
    const s = (await backend(page, "GetSettings")) as Record<string, unknown>;
    await backend(page, "SetSettings", { ...s, alwaysShowSearch: false });
    try {
      await page.reload();
      const search = page.getByRole("textbox", { name: "Search clipboard history" });
      await expect(search).toBeFocused();
      expect(await search.evaluate((el) => el.parentElement!.getBoundingClientRect().height)).toBe(0);
      await page.keyboard.type("x");
      await expect.poll(() => search.evaluate((el) => el.parentElement!.getBoundingClientRect().height)).toBe(30);
    } finally {
      await backend(page, "SetSettings", s);
    }
  });
});

test.describe("updates", () => {
  test.beforeEach(async ({ page }) => {
    await page.goto("/");
    await backend(page, "SkipUpdate", "");
    await backend(page, "AnnounceUpdate", "");
    await page.reload();
  });

  test("checks, shows the notes in between, skips", async ({ page }) => {
    // a check by an earlier test on this backend may have found the offer already
    await page.getByRole("button", { name: /^Update/ }).click();
    const dialog = page.getByRole("dialog", { name: "Updates" });
    await expect(dialog.getByText("Clipiary 2.1.0 is available — you have 2.0.0.")).toBeVisible();
    // the final's notes and the one in between; the release candidate is skipped
    await expect(dialog.getByRole("region", { name: /Clipiary/ })).toHaveCount(2);
    await expect(dialog.getByRole("region", { name: "Clipiary 2.1.0" }).getByRole("link", { name: "manual" })).toHaveAttribute(
      "href",
      "https://github.com/liamhess/clipiary/blob/v2.1.0/README.md#updates",
    );
    // a javascript: link is not a link
    await expect(dialog.getByText("elsewhere")).toBeVisible();
    await expect(dialog.getByRole("link", { name: "elsewhere" })).toHaveCount(0);
    // the headless backend can't install: the release page instead
    await expect(dialog.getByRole("button", { name: "Visit Website" })).toBeVisible();
    await expect(page.getByRole("button", { name: "Update Available" })).toBeVisible();
    await dialog.getByRole("button", { name: "Skip This Version" }).click();
    await expect(dialog).toHaveCount(0);
    await expect(page.getByRole("button", { name: "Updates" })).toBeVisible();
  });

  test("Esc closes the overlay before anything else", async ({ page }) => {
    await page.getByRole("button", { name: /^Update/ }).click();
    await expect(page.getByRole("dialog", { name: "Updates" })).toBeVisible();
    await page.keyboard.press("Escape");
    await expect(page.getByRole("dialog", { name: "Updates" })).toHaveCount(0);
    expect((await state(page)).overlay).toBeUndefined();
  });
});
