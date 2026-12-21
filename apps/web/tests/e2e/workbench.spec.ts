import { expect, test } from "@playwright/test";

test("indexes a file, cites the selected strategy, evaluates and deletes", async ({
  page,
}, testInfo) => {
  const errors: string[] = [];
  page.on("pageerror", (error) => errors.push(error.message));
  await page.goto("/");
  const upload = page.getByLabel("Upload document");
  await expect(upload).toBeEnabled();
  await expect(page.getByText("No documents indexed yet.")).toBeVisible();
  const file = {
    name: `orchard-${testInfo.project.name}.md`,
    mimeType: "text/markdown",
    buffer: Buffer.from("# Apples\nThe orchard has 17 apple trees."),
  };
  await upload.setInputFiles(file);
  const remove = page.getByRole("button", { name: `Delete ${file.name}` });
  await expect(remove).toBeVisible();
  await page.getByLabel("Question", { exact: true }).fill("How many trees?");
  const ask = page.getByRole("button", { name: "Ask", exact: true });
  await expect(ask).toBeEnabled();

  await page.getByRole("tab", { name: /sentence/i }).click();
  await expect(ask).toBeDisabled();
  await upload.setInputFiles(file);
  await expect(
    page.getByText("1 document · 2 chunks", { exact: false }),
  ).toBeVisible();
  await page.getByRole("combobox", { name: "Top K" }).selectOption("1");
  await ask.click();
  await expect(
    page.getByText("17 apple trees [1]", { exact: true }),
  ).toBeVisible();
  await expect(
    page.getByText(`[1] ${file.name}`, { exact: true }),
  ).toBeVisible();
  await page.getByLabel(/Reference answer/).fill("17");
  await page.getByRole("button", { name: "Run evaluation" }).click();
  await expect(page.getByText("Latest run · sentence · K = 1")).toBeVisible();
  await expect(
    page.getByText("Word overlap scored", { exact: false }).first(),
  ).toBeVisible();
  await expect(
    page.locator("dl > div").filter({ hasText: "Precision at K" }).first(),
  ).toContainText("100%");
  expect(
    await page.evaluate(
      () => document.documentElement.scrollWidth <= innerWidth,
    ),
  ).toBe(true);
  page.once("dialog", (dialog) => dialog.accept());
  await remove.click();
  await expect(page.getByText("No documents indexed yet.")).toBeVisible();
  await expect(page.getByText("Retrieved passages")).toHaveCount(0);
  await expect(ask).toBeDisabled();
  await expect(page.getByRole("main").getByRole("alert")).toHaveCount(0);
  expect(errors).toEqual([]);
});
