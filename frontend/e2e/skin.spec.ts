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
