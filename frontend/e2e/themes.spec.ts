import { backend } from "./helpers";
import { expect, test } from "./fixtures";

type S = Record<string, unknown>;
type Info = { id: string; name: string };

test("choosing a theme in the settings restyles the panel", async ({ page, context }) => {
  await page.goto("/");
  await page.getByRole("option").first().waitFor();
  const before = (await backend(page, "GetSettings")) as S;
  const settings = await context.newPage();
  try {
    await expect(page.locator("html")).toHaveAttribute("data-theme", "5BD84CA3-0593-46F5-80DF-E444D413BAE5");
    await settings.goto("/?window=settings");
    const picker = settings.getByRole("combobox", { name: "Theme" });
    await expect(picker).toHaveValue("5BD84CA3-0593-46F5-80DF-E444D413BAE5");
    // v1's twelve, Mine and kubewing's four, then v1's own (imported; not v1's copy of a built-in)
    await expect(picker.locator("option")).toHaveCount(18);
    await expect(picker.locator("optgroup[label='Your themes'] option")).toHaveText(["Nebula"]);
    await picker.selectOption({ label: "Nord" });
    await expect.poll(async () => ((await backend(page, "GetSettings")) as S).selectedThemeID).toBe("nord");
    // every window takes it: the panel's accent and fills, the settings' own
    await expect(page.locator("html")).toHaveAttribute("data-theme", "nord");
    await expect(page.locator("html")).toHaveCSS("--color-accent", "rgb(136 192 208 / 1)");
    await expect(page.locator(".cl-content")).toHaveCSS("background-color", "rgba(0, 0, 0, 0)");
    await expect(settings.locator("html")).toHaveAttribute("data-theme", "nord");
    // a light theme turns the page light
    await picker.selectOption({ label: "macOS Light" });
    await expect(page.locator("html")).toHaveAttribute("data-appearance", "light");
    await expect(page.locator("html")).toHaveCSS("color-scheme", "light");
  } finally {
    await backend(page, "SetSettings", before);
  }
});

// Not an assertion: each theme's panel, to compare with v1 by eye.
test("theme screenshots", async ({ page }, info) => {
  await page.setViewportSize({ width: 420, height: 560 });
  await page.goto("/");
  await page.getByRole("option").first().waitFor();
  const before = (await backend(page, "GetSettings")) as S;
  try {
    for (const t of (await backend(page, "Themes")) as Info[]) {
      await backend(page, "SetSettings", { ...before, selectedThemeID: t.id });
      await expect(page.locator("html")).toHaveAttribute("data-theme", t.id);
      await page.getByRole("option").nth(1).hover();
      await page.waitForTimeout(700); // the selected row's border animation
      await page.screenshot({ path: info.outputPath(`theme-${t.name.replace(/\W+/g, "-")}.png`) });
    }
  } finally {
    await backend(page, "SetSettings", before);
  }
});

test("the selected row's border flashes, then rests at the theme's color", async ({ page }) => {
  await page.goto("/");
  await page.getByRole("option").first().waitFor();
  await page.keyboard.press("ArrowDown");
  const rect = page.locator('[role="option"][aria-selected="true"] .cl-row-border rect.cl-base');
  const stroke = () => rect.evaluate((r) => `${getComputedStyle(r).stroke} ${getComputedStyle(r).strokeOpacity}`);
  const early = await stroke();
  await page.waitForTimeout(800);
  const late = await stroke();
  // bright at first (v1: brightness 1, white), then the theme's
  expect(early).toMatch(/^rgb\(2[0-9][0-9], 2[0-9][0-9], 2[0-9][0-9]\) 1$/);
  expect(late).toBe("rgba(255, 255, 255, 0.4) 1");
});

test("the list's scrollbar shows only while it scrolls, over its right edge, and drags", async ({ page }) => {
  await page.setViewportSize({ width: 420, height: 300 });
  await page.goto("/");
  await page.getByRole("option").first().waitFor();
  const list = page.locator("[data-list-scroll]");
  const thumb = page.locator(".cl-thumb");
  await expect(thumb).toHaveCount(0);
  await list.evaluate((el) => el.scrollBy(0, 40));
  await expect(thumb).toHaveCSS("opacity", "1");
  const l = (await list.boundingBox())!;
  const t = (await thumb.boundingBox())!;
  expect(t.x + t.width).toBeGreaterThan(l.x + l.width - 4);
  expect(t.x + t.width).toBeLessThanOrEqual(l.x + l.width);
  // clear of the content pane's rounded corners
  const radius = await page.locator(".cl-content").evaluate((el) => parseFloat(getComputedStyle(el).borderTopRightRadius));
  expect(t.y).toBeGreaterThanOrEqual(l.y + radius - 0.5);
  expect(t.y + t.height).toBeLessThanOrEqual(l.y + l.height - radius + 0.5);
  // dragging it scrolls the list
  const before = await list.evaluate((el) => el.scrollTop);
  await page.mouse.move(t.x + t.width / 2, t.y + 4);
  await page.mouse.down();
  await page.mouse.move(t.x + t.width / 2, t.y + 40);
  await page.mouse.up();
  expect(await list.evaluate((el) => el.scrollTop)).toBeGreaterThan(before);
  // at rest it's gone
  await expect(thumb).toHaveCSS("opacity", "0", { timeout: 3000 });
});
