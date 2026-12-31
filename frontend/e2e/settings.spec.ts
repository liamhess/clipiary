import { expect, test } from "./fixtures";
import { backend } from "./helpers";

type S = Record<string, unknown>;

test.describe("settings", () => {
  test("changes save at once; dependents are off with their setting; shortcuts record", async ({ page }) => {
    await page.goto("/?window=settings");
    const before = (await backend(page, "GetSettings")) as S;
    try {
      const card = (name: string) => page.getByRole("region", { name });
      await expect(card("General")).toBeVisible();
      // a checkbox
      await card("Appearance").getByRole("checkbox", { name: "Show app icons" }).uncheck();
      await expect.poll(async () => ((await backend(page, "GetSettings")) as S).showAppIcons).toBe(false);
      // a menu
      await card("General").getByRole("combobox").selectOption("250");
      await expect.poll(async () => ((await backend(page, "GetSettings")) as S).historyLimit).toBe(250);
      // the stepper
      const cos = card("Copy on Select");
      await cos.getByRole("checkbox", { name: "Enable globally (best effort)" }).check();
      await cos.getByRole("button", { name: "More" }).click();
      await expect.poll(async () => ((await backend(page, "GetSettings")) as S).minimumSelectionLength).toBe(3);
      // off: its dependents are inert
      await cos.getByRole("checkbox", { name: "Enable globally (best effort)" }).uncheck();
      await expect(cos.locator("[aria-disabled=true]")).toBeVisible();
      // a list
      await card("General").getByRole("button", { name: "Ignored app bundle IDs" }).click();
      await page.getByRole("textbox", { name: "Ignored app bundle IDs" }).fill(" com.a , com.b ,");
      await page.keyboard.press("Enter");
      await expect(card("General")).toContainText("com.a, com.b");
      await expect.poll(async () => ((await backend(page, "GetSettings")) as S).ignoredBundleIDs).toEqual(["com.a", "com.b"]);
      // a shortcut: Esc cancels, a key with a modifier records
      const open = page.getByLabel("Shortcut Open Clipiary");
      await open.getByRole("button", { name: "Record" }).click();
      await expect(open).toContainText("Press keys...");
      await page.keyboard.press("Escape");
      await expect(open).toContainText("^V");
      await open.getByRole("button", { name: "Record" }).click();
      await page.keyboard.press("k"); // no modifier: ignored
      await page.keyboard.press("Alt+Space");
      await expect(open).toContainText("⌥Space");
      await expect.poll(async () => ((await backend(page, "GetSettings")) as S).globalHotKey).toEqual({ keyCode: 49, modifiers: 1 << 19 });
    } finally {
      await backend(page, "SetSettings", before);
    }
  });

  test("launch at login turns on and off, and follows a change made in System Settings", async ({ page }) => {
    await page.goto("/?window=settings");
    const box = page.getByRole("region", { name: "General" }).getByRole("checkbox", { name: "Launch at login" });
    await expect(box).not.toBeChecked();
    try {
      await box.check();
      await expect.poll(() => backend(page, "LoginItem")).toEqual({ on: true });
      await box.uncheck();
      await expect.poll(() => backend(page, "LoginItem")).toEqual({ on: false });
      // changed elsewhere: shown when the window comes back
      await backend(page, "SetLoginItem", true);
      await page.evaluate(() => window.dispatchEvent(new Event("focus")));
      await expect(box).toBeChecked();
    } finally {
      await backend(page, "SetLoginItem", false);
    }
  });

  test("the app switcher option is off by default and saves", async ({ page }) => {
    await page.goto("/?window=settings");
    const before = (await backend(page, "GetSettings")) as S;
    const box = page.getByRole("region", { name: "General" }).getByRole("checkbox", { name: "Show in app switcher and Dock" });
    await expect(box).not.toBeChecked();
    try {
      await box.check();
      await expect.poll(async () => ((await backend(page, "GetSettings")) as S).showInAppSwitcher).toBe(true);
    } finally {
      await backend(page, "SetSettings", before);
    }
  });

  test("the history limit's help says the file size", async ({ page }) => {
    await page.goto("/?window=settings");
    await page.getByRole("region", { name: "General" }).getByRole("button", { name: "Help: History limit" }).click();
    await expect(page.getByRole("tooltip")).toContainText("Higher limits mostly affect search performance");
  });
});

test("every control stays inside its card, wide or narrow", async ({ page }) => {
  for (const width of [840, 540]) {
    await page.setViewportSize({ width, height: 725 });
    await page.goto("/?window=settings");
    await page.getByRole("region", { name: "Shortcuts" }).waitFor();
    const outside = await page.evaluate(() =>
      [...document.querySelectorAll("section")].flatMap((sec) => {
        const card = sec.querySelector(".cl-card")!.getBoundingClientRect();
        return [...sec.querySelectorAll("select, input, button")]
          .filter((el) => el.getBoundingClientRect().right > card.right + 0.5)
          .map((el) => `${sec.getAttribute("aria-label")}: ${el.getAttribute("aria-label") ?? el.textContent}`);
      }),
    );
    expect(outside, `at ${width}px`).toEqual([]);
  }
});

test("the cheatsheet lists the shortcuts", async ({ page }) => {
  await page.goto("/");
  await page.getByRole("button", { name: "Keyboard" }).click();
  const sheet = page.getByRole("dialog", { name: "Keyboard shortcuts" });
  await expect(sheet).toContainText("Open Clipiary");
  await expect(sheet).toContainText("^V");
  await expect(sheet).toContainText("Paste as Markdown");
  await page.keyboard.press("Escape");
  await expect(sheet).toHaveCount(0);
});
