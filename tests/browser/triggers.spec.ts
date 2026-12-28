import type { Page } from "@playwright/test";
import { needsLayout } from "./support/chromium";
import { acceptDialogs } from "./support/dialogs";
import { expect, openDashboard, test, waitForScreen } from "./support/fixtures";
import { slowTheTimer } from "./support/screen";

async function openWorldsTab(page: Page): Promise<void> {
  await page.locator('[data-tab="worlds"]').click();
  await expect(page.locator("#world-new-open")).toBeVisible();
  await expect(page.locator("html")).not.toHaveAttribute("data-screen-busy", "");
}

// [docs/specs/browser_triggers.md] SCENARIO: 1
test("creating, editing, reordering, and deleting a Trigger from the Worlds tab updates the tree and preview", needsLayout, async ({
  page,
  launch,
}) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);
  await openWorldsTab(page);

  await page.locator("#world-redmist_estate summary.world-tree-chev").click();
  await page.locator('[data-worlds-sel="world:redmist_estate:triggers"]').click();
  await expect(page.locator("#trigger-new-open-redmist_estate")).toBeVisible();

  await page.locator("#trigger-new-open-redmist_estate").click();
  const dialog = page.locator("#edit-dialog");
  const form = dialog.locator("form[data-trigger-form]");
  await expect(form).toBeVisible();

  await form.locator('input[name="name"]').fill("Merchant Warning");
  await expect(form.locator('input[name="key"]')).toHaveValue("merchant_warning");

  await form.locator('select[name="character_id"]').selectOption("gabriella");
  await form.locator('select[name="operator"]').selectOption("Eq");
  await form.locator('input[name="threshold"]').fill("2");
  await form.locator('select[name="room_id"]').selectOption("front_gates");
  await form.locator('input[name="repeat"]').check();
  await form.locator('textarea[name="narration_prompt"]').fill("A merchant warns you at the gates.");
  await form.locator('button[type="submit"]').click();
  await expect(dialog).toBeHidden();

  const treeLeaf = page.locator('.world-tree [data-worlds-sel="world:redmist_estate:trigger:merchant_warning"]');
  const previewRow = page.locator("#world-trigger-row-redmist_estate-merchant_warning");
  await expect(treeLeaf).toBeVisible();
  await expect(treeLeaf).toContainText("Merchant Warning");
  await expect(previewRow).toBeVisible();
  await expect(previewRow).toContainText("Merchant Warning");

  await page.locator("#trigger-row-edit-open-redmist_estate-merchant_warning").click();
  await expect(form).toBeVisible();
  await expect(form.locator('input[name="key"]')).toHaveJSProperty("readOnly", true);

  await form.locator('select[name="operator"]').selectOption("Lt");
  await form.locator('input[name="threshold"]').fill("0");
  await form.locator('button[type="submit"]').click();

  await expect(dialog).toBeVisible();
  const errorSlot = form.locator('[data-error-slot="trigger-form"]');
  await expect(errorSlot).toBeVisible();
  await expect(errorSlot).toContainText("fewer than 0 times");
  await expect(form.locator('select[name="operator"]')).toHaveValue("Lt");
  await expect(form.locator('input[name="threshold"]')).toHaveValue("0");

  await form.locator('select[name="operator"]').selectOption("Gte");
  await form.locator('input[name="threshold"]').fill("1");
  await form.locator('button[type="submit"]').click();
  await expect(dialog).toBeHidden();
  await expect(previewRow).toContainText("at least 1 time");

  await previewRow.locator('button[aria-label="Move up"]').click();
  await expect(page.locator(".world-triggers-list > li").first()).toHaveAttribute(
    "id",
    "world-trigger-row-redmist_estate-merchant_warning",
  );
  await expect(previewRow.locator('button[aria-label="Move up"]')).toBeDisabled();

  await treeLeaf.click();
  await expect(page.locator(".world-pane-head h2")).toHaveText("Merchant Warning");
  await acceptDialogs(page, { once: true });
  await page.locator("#trigger-delete-redmist_estate-merchant_warning").click();
  await waitForScreen(page);

  await expect(treeLeaf).toHaveCount(0);
  await expect(page.locator(".world-pane-head h2")).toHaveText("Redmist Estate");
});

// [docs/specs/browser_triggers.md] SCENARIO: 2
test("typing a Trigger name auto-fills the key until the author edits it", needsLayout, async ({ page, launch }) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);
  await openWorldsTab(page);

  await page.locator("#world-redmist_estate summary.world-tree-chev").click();
  await page.locator('[data-worlds-sel="world:redmist_estate:triggers"]').click();
  await page.locator("#trigger-new-open-redmist_estate").click();

  const dialog = page.locator("#edit-dialog");
  const nameInput = dialog.locator('input[name="name"]');
  const keyInput = dialog.locator('input[name="key"]');
  await expect(nameInput).toBeVisible();

  await nameInput.fill("Café Éclair!");
  await expect(keyInput).toHaveValue("cafe_eclair");

  await nameInput.fill("12345");
  await expect(keyInput).toHaveValue("");
  await nameInput.fill("99 Gatekeepers");
  await expect(keyInput).toHaveValue("gatekeepers");

  await nameInput.fill(`${"a".repeat(63)} bbbb`);
  await expect(keyInput).toHaveValue("a".repeat(63));

  await nameInput.fill(`${"a".repeat(65)} c`);
  await expect(keyInput).toHaveValue("a".repeat(64));

  await keyInput.fill("custom_trigger_key");
  await nameInput.fill("Changed Trigger Name");
  await expect(keyInput).toHaveValue("custom_trigger_key");
});
