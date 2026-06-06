import { expect, test } from "@playwright/test";

test("renders the Trace workbench on desktop and mobile", async ({ page }) => {
  await page.goto("/");
  await expect(page.getByRole("heading", { name: "Trace" })).toBeVisible();
  await expect(page.getByRole("heading", { name: "Corpus" })).toBeVisible();
  await expect(
    page.getByRole("heading", { name: "Ask with citations" }),
  ).toBeVisible();
  await expect(
    page.getByRole("heading", { name: "Evaluation dashboard" }),
  ).toBeVisible();
});
