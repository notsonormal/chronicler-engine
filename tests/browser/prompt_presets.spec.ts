import type { Locator, Page } from "@playwright/test";
import { expect, openDashboard, test, waitForScreen } from "./support/fixtures";
import { needsRealClicks } from "./support/chromium";

async function openPromptPresets(page: Page): Promise<void> {
  await page.locator("#tab-prompt-presets").click();
  await expect(page.locator("#preset-card-system_default")).toBeVisible();
}

function presetCardByTitle(page: Page, title: string): Locator {
  return page.locator(".preset-card").filter({
    has: page.locator(`.card-title:text-is(${JSON.stringify(title)})`),
  });
}

// [docs/specs/browser_prompt_presets.md] SCENARIO: 1
test("duplicating, editing and saving a preset through its buttons", needsRealClicks, async ({ page, launch }) => {
  const engine = await launch();
  const seed = await page.request.post(engine.url + "/prompt-presets", {
    form: {
      name: "Novel Only Preset",
      preset_type: "system",
      instructions: "Seed instructions for the preset test.",
      output_format: "Length: {{response_length}}",
      allowed_mode_novel: "true",
    },
  });
  expect(seed.ok()).toBe(true);

  await openDashboard(page, engine);
  await openPromptPresets(page);

  const seedCard = presetCardByTitle(page, "Novel Only Preset");
  await expect(seedCard).toBeVisible();
  await seedCard.locator('button:has-text("Duplicate")').click();

  const copyCard = presetCardByTitle(page, "Novel Only Preset (Copy)");
  await expect(copyCard).toBeVisible();
  await expect(copyCard).toContainText("Make Novel default");
  await expect(copyCard).not.toContainText("Make Interactive Fiction default");

  await copyCard.locator('button:has-text("Edit")').click();
  const editForm = page.locator("#edit-dialog .edit-form");
  await expect(editForm).toBeVisible();
  await expect(editForm.locator('input[name="allowed_mode_novel"]')).toBeChecked();
  await expect(editForm.locator('input[name="allowed_mode_if"]')).not.toBeChecked();

  await editForm.locator('input[name="allowed_mode_novel"]').uncheck();
  await editForm.locator('button:has-text("Save")').click();
  await expect(page.locator("#edit-dialog")).toBeVisible();
  await expect(editForm.locator("[data-error-slot]")).toContainText("Choose at least one mode");

  await editForm.locator('input[name="allowed_mode_novel"]').check();
  await editForm.locator('input[name="allowed_mode_if"]').check();
  await editForm.locator('select[name="response_length"]').selectOption("short");
  await editForm.locator('input[name="speaker_markup"]').check();
  await editForm.locator('button:has-text("Save")').click();

  await expect(page.locator("#edit-dialog")).toBeHidden();
  await expect(copyCard).toBeVisible();
  await expect(copyCard).toContainText("Make Interactive Fiction default");

  await page.reload();
  await waitForScreen(page);
  await openPromptPresets(page);

  await expect(copyCard).toBeVisible();
  await expect(copyCard).toContainText("Make Novel default");
  await expect(copyCard).toContainText("Make Interactive Fiction default");

  await copyCard.locator('button:has-text("Edit")').click();
  await expect(editForm).toBeVisible();
  await expect(editForm.locator('select[name="response_length"]')).toHaveValue("short");
  await expect(editForm.locator('input[name="speaker_markup"]')).toBeChecked();
});

// [docs/specs/browser_prompt_presets.md] SCENARIO: 2
test("the panel marks the presets the active Game uses, and reloads when Game settings or the active Game changes", async ({
  page,
  launch,
}) => {
  const engine = await launch();
  await openDashboard(page, engine);
  await openPromptPresets(page);

  const defaultCard = page.locator("#preset-card-system_default");
  await defaultCard.locator('button:has-text("Duplicate")').click();

  const copyCard = presetCardByTitle(page, "Default (Copy)");
  await expect(copyCard).toBeVisible();
  await expect(defaultCard.locator('.badge:text-is("Built-in")')).toBeVisible();
  await expect(defaultCard.locator('.badge.primary:text-is("Novel default")')).toHaveAttribute(
    "title",
    "New Novel Games, and Games switched to Novel, start with this preset.",
  );
  await expect(defaultCard).toContainText("Used by this Game");
  await expect(copyCard).toContainText("Make Novel default");
  await expect(copyCard).not.toContainText("Used by this Game");

  await page.locator('[data-tab="games"]').click();
  await page.locator("#game-new-open").click();
  await expect(page.locator("#edit-dialog .game-settings-form")).toBeVisible();
  await page.locator('#edit-dialog .game-settings-form button[type="submit"]').click();
  await expect(page.locator("#edit-dialog")).toBeHidden();

  await page.locator('[data-tab="games"]').click();
  const inactiveSwitch = page.locator('.game-item:not(.active) [hx-post*="/switch"]');
  await expect(inactiveSwitch).toBeVisible();
  const switchPost = (await inactiveSwitch.getAttribute("hx-post")) ?? "";
  const match = /\/games\/(\d+)\/switch/.exec(switchPost);
  expect(match).not.toBeNull();
  const firstGameId = match![1];

  await page.locator('.game-item.active [id^="game-settings-open-"]').click();
  const settingsForm = page.locator("#edit-dialog .game-settings-form form");
  await expect(settingsForm).toBeVisible();
  const advanced = settingsForm.locator("details.game-settings-advanced");
  if (!(await advanced.evaluate((el: HTMLDetailsElement) => el.open))) {
    await advanced.locator("summary").click();
  }
  await settingsForm.locator('select[name="system_preset_id"]').selectOption({ label: "Default (Copy)" });
  await settingsForm.locator('button[type="submit"]').click();
  await expect(page.locator("#edit-dialog")).toBeHidden();

  await openPromptPresets(page);
  await expect(copyCard).toContainText("Used by this Game");
  await expect(copyCard).toContainText("Make Novel default");
  await expect(defaultCard).toContainText("Novel default");
  await expect(defaultCard).not.toContainText("Used by this Game");

  await page.reload();
  await waitForScreen(page);
  await openPromptPresets(page);
  await expect(copyCard).toContainText("Used by this Game");
  await expect(defaultCard).not.toContainText("Used by this Game");

  await page.locator('[data-tab="games"]').click();
  await page.locator(`.games-list button[hx-post="/games/${firstGameId}/switch"]`).click();
  await openPromptPresets(page);
  await expect(defaultCard).toContainText("Used by this Game");
  await expect(copyCard).not.toContainText("Used by this Game");
});
