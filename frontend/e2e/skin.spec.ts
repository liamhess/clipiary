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
