import { test } from "./fixtures";

// Not an assertion: screenshots of the panel to compare with docs/v2/mine-reference.png by eye.
test("skin screenshots", async ({ page }, info) => {
  await page.setViewportSize({ width: 767, height: 640 });
  await page.goto("/");
  await page.getByRole("listbox", { name: "Items" }).waitFor();
  await page.screenshot({ path: info.outputPath("history.png") });
  await page.getByRole("tab", { name: /^Snippets/ }).click();
  await page.getByLabel("Separator Annotations").waitFor();
  await page.getByRole("option").nth(1).hover();
  await page.screenshot({ path: info.outputPath("snippets.png") });
});

test("preview screenshot", async ({ page, context }, info) => {
  const preview = await context.newPage();
  await preview.setViewportSize({ width: 520, height: 400 });
  await preview.goto("/?window=preview");
  await page.goto("/");
  await page.getByRole("option").filter({ hasText: "line one" }).click();
  await page.keyboard.press("Space");
  await preview.getByRole("dialog", { name: "Preview" }).waitFor();
  await preview.screenshot({ path: info.outputPath("preview.png") });
});

test("picker and menu screenshots", async ({ page }, info) => {
  await page.setViewportSize({ width: 767, height: 640 });
  await page.goto("/");
  await page.getByRole("option").first().waitFor();
  await page.getByRole("option").nth(1).click();
  await page.keyboard.press("Meta+d");
  await page.getByRole("dialog", { name: "Favorites" }).waitFor();
  await page.waitForTimeout(100);
  await page.screenshot({ path: info.outputPath("picker.png") });
  await page.keyboard.press("Escape");
  await page.getByRole("option").nth(1).click({ button: "right" });
  await page.getByRole("menu").waitFor();
  await page.screenshot({ path: info.outputPath("menu.png") });
});

test("settings screenshot", async ({ page }, info) => {
  await page.setViewportSize({ width: 840, height: 725 });
  await page.goto("/?window=settings");
  await page.getByRole("region", { name: "Shortcuts" }).waitFor();
  await page.screenshot({ path: info.outputPath("settings.png") });
});
