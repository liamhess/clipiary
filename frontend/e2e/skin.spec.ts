import { test } from "./fixtures";

// Not an assertion: screenshots of the panel to compare with docs/v2/mine-reference.png by eye.
test("skin screenshots", async ({ page }, info) => {
  await page.setViewportSize({ width: 767, height: 640 });
  await page.goto("/");
  await page.getByText("No clipboard history yet").waitFor();
  await page.screenshot({ path: info.outputPath("panel.png") });
});
