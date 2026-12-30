import { readFileSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import type { Page } from "@playwright/test";
import { needsRealClicks } from "./support/chromium";
import { expect, openDashboard, sendAction, test, waitForScreen } from "./support/fixtures";
import { pollUntilReady } from "./support/screen";

function prepareSmallHistoryWindow(dir: string): void {
  const settingsPath = join(dir, "settings.json");
  const settings = JSON.parse(readFileSync(settingsPath, "utf8"));
  settings.connections[0].max_context_tokens = 32768;
  settings.connections[0].max_history_tokens = 400;
  writeFileSync(settingsPath, JSON.stringify(settings));
}

async function openCharactersList(page: Page): Promise<void> {
  await page.locator("#sidebar-characters-btn").click();
  const dialog = page.locator("#edit-dialog");
  await expect(dialog).toBeVisible();
  await expect(dialog.locator("#edit-dialog-title")).toHaveText("Characters");
}

// [docs/specs/browser_game_characters.md] SCENARIO: 1
test("clicking Characters opens list with Persona first and cards omit Name, Key, and Inventory", async ({ page, launch }) => {
  const engine = await launch();
  await openDashboard(page, engine);
  await openCharactersList(page);

  const dialog = page.locator("#edit-dialog");
  const items = dialog.locator(".game-char-list .game-char-open");
  await expect(items.first()).toHaveId("game-character-open-persona");
  await expect(items.first()).toContainText("Leon");
  await expect(dialog.locator("#game-character-open-alec")).toBeVisible();
  await expect(dialog.locator("#game-character-open-fiona")).toBeVisible();

  await items.first().click();
  await expect(dialog.locator("#edit-dialog-title")).toHaveText("Leon");
  for (const name of ["description", "personality", "scenario", "example_dialogue", "secrets"]) {
    await expect(dialog.locator(`textarea[name="${name}"]`)).toBeVisible();
  }
  await expect(dialog.locator("#game-card-tab-btn-rel")).toBeVisible();
  for (const omitted of ["name", "id", "key", "inventory"]) {
    await expect(dialog.locator(`[name="${omitted}"]`)).toHaveCount(0);
  }

  await dialog.locator("#game-card-back-btn").click();
  await expect(dialog.locator("#edit-dialog-title")).toHaveText("Characters");
  await dialog.locator("#game-character-open-alec").click();
  await expect(dialog.locator("#edit-dialog-title")).toHaveText("Alec");
  for (const omitted of ["name", "id", "key", "inventory"]) {
    await expect(dialog.locator(`[name="${omitted}"]`)).toHaveCount(0);
  }
});

// [docs/specs/browser_game_characters.md] SCENARIO: 2
test("clicking a Character portrait in the sidebar opens that Character card directly", async ({ page, launch }) => {
  const engine = await launch();
  await openDashboard(page, engine);

  const portrait = page.locator("#sidebar-portrait-alec");
  await expect(portrait).toBeVisible();
  await portrait.click();

  const dialog = page.locator("#edit-dialog");
  await expect(dialog).toBeVisible();
  await expect(dialog.locator("#edit-dialog-title")).toHaveText("Alec");
  await expect(dialog.locator("#game-card-scenario")).toContainText("Royal Academy");
});

// Real clicks: save Character dialog and switch to LLM Messages tab to verify prompt text.
// [docs/specs/browser_game_characters.md] SCENARIO: 3
test("editing an absent Character persists across reload and reaches the next Narration", needsRealClicks, async ({ page, launch }) => {
  const engine = await launch({
    narration: [{ text: "Alec says Fiona left a clue." }],
    quantifier: [{ text: '{"characters_present":["alec"],"movement":{"destination":null}}' }],
  });
  await openDashboard(page, engine);
  await openCharactersList(page);

  const dialog = page.locator("#edit-dialog");
  await dialog.locator("#game-character-open-fiona").click();
  await expect(dialog.locator("#edit-dialog-title")).toHaveText("Fiona");

  await dialog.locator("#game-card-scenario").fill("Fiona waits outside the Blackwood gate.");
  await dialog.locator("#game-card-secrets").fill("Fiona carries a silver locket.");
  await dialog.locator('button[type="submit"]').click();
  await expect(dialog).toBeHidden();

  await page.reload();
  await waitForScreen(page);
  await openCharactersList(page);
  await expect(dialog.locator("#game-character-open-fiona")).toContainText("Changed by you");
  await dialog.locator("#game-character-open-fiona").click();
  await expect(dialog.locator("#game-card-scenario")).toHaveValue("Fiona waits outside the Blackwood gate.");
  await expect(dialog.locator("#game-card-secrets")).toHaveValue("Fiona carries a silver locket.");
  await expect(dialog.locator('[data-game-field="secrets"] .game-char-badge')).toHaveText("Changed by you");
  await dialog.locator("[data-close-dialog]").click();
  await expect(dialog).toBeHidden();

  await sendAction(page, "Ask Alec about Fiona.");
  await pollUntilReady(page);

  await page.locator('[data-tab="llm-messages"]').click();
  const openBtn = page.locator('#llm-messages-tab .llm-message-card:has-text("Narration") [id^="llm-msg-open-"]').first();
  await expect(openBtn).toBeVisible();
  await openBtn.click();
  await expect(dialog).toBeVisible();
  await expect(dialog).toContainText("Fiona carries a silver locket.");
});

// [docs/specs/browser_game_characters.md] SCENARIO: 4
test("undoing and redoing a story Card change updates the card in place", async ({ page, launch }) => {
  const longFiller = Array.from({ length: 60 }, (_, i) => `Sentence ${i} in the dungeon hall with stone walls and torches.`).join(" ");
  const memReply = JSON.stringify({
    entries: [{
      from: 1,
      to: 1,
      time: "Night",
      place: "Estate Dungeon",
      took_part: ["Alec", "Leon Blackwood"],
      others: [],
      what_happened: "Alec escaped from the dungeon.",
    }],
    card_changes: [{
      card: "Alec",
      field: "scenario",
      with: "",
      replaces: "Two days ago Thorns trainees abducted him.",
      text: "Alec escaped the dungeon at midnight.",
      message: 1,
    }],
  });
  const engine = await launch(
    {
      narration: [{ text: longFiller }],
      quantifier: [{ text: '{"characters_present":["alec"],"movement":{"destination":null}}' }],
      memory: [{ text: memReply }],
    },
    { prepareData: prepareSmallHistoryWindow },
  );
  await openDashboard(page, engine);
  await sendAction(page, "Talk to Alec.");
  await pollUntilReady(page);

  await page.locator("#sidebar-portrait-alec").click();
  const dialog = page.locator("#edit-dialog");
  const scenarioField = dialog.locator('[data-game-field="scenario"]');
  await expect(scenarioField.locator(".game-char-badge")).toHaveText("Changed by the story");
  await expect(dialog.locator("#game-card-scenario")).toHaveValue(/Alec escaped the dungeon at midnight\./);
  await expect(scenarioField.locator(".game-card-prior")).toContainText("Two days ago Thorns trainees abducted him.");
  await expect(scenarioField.locator('button:has-text("Undo")')).toBeVisible();
  await expect(scenarioField.locator('button:has-text("Use the World\'s text")')).toBeVisible();

  await scenarioField.locator('button:has-text("Undo")').click();
  await expect(dialog).toBeVisible();
  await expect(dialog.locator("#game-card-scenario")).toHaveValue(/Two days ago Thorns trainees abducted him\./);
  await expect(scenarioField.locator('button:has-text("Redo")')).toBeVisible();

  await scenarioField.locator('button:has-text("Redo")').click();
  await expect(dialog).toBeVisible();
  await expect(dialog.locator("#game-card-scenario")).toHaveValue(/Alec escaped the dungeon at midnight\./);
  await expect(scenarioField.locator(".game-char-badge")).toHaveText("Changed by the story");
});

// [docs/specs/browser_game_characters.md] SCENARIO: 5
test("clicking Use the World's text restores the World's text in place", async ({ page, launch }) => {
  const engine = await launch();
  await openDashboard(page, engine);
  await page.locator("#sidebar-portrait-alec").click();

  const dialog = page.locator("#edit-dialog");
  await dialog.locator("#game-card-secrets").fill("Temporary secret in this Game.");
  await dialog.locator('button[type="submit"]').click();
  await expect(dialog).toBeHidden();

  await page.locator("#sidebar-portrait-alec").click();
  const secretsField = dialog.locator('[data-game-field="secrets"]');
  await expect(secretsField.locator(".game-char-badge")).toHaveText("Changed by you");
  await expect(dialog.locator("#game-card-secrets")).toHaveValue("Temporary secret in this Game.");

  await secretsField.locator('button:has-text("Use the World\'s text")').click();
  await expect(dialog).toBeVisible();
  await expect(dialog.locator("#game-card-secrets")).toHaveValue("");
  await expect(secretsField.locator(".game-char-badge")).toHaveCount(0);
});

// [docs/specs/browser_game_characters.md] SCENARIO: 6
test("a conflict on Save shows the new current text beside the typed draft without losing the draft", async ({ page, launch }) => {
  const engine = await launch();
  await openDashboard(page, engine);
  await page.locator("#sidebar-portrait-alec").click();

  const dialog = page.locator("#edit-dialog");
  await expect(dialog.locator("#game-card-secrets")).toBeVisible();

  // Simulate the World's author updating Alec while the dialog is open.
  const worldEditResp = await page.request.post(engine.url + "/worlds/death_flag/characters/alec", {
    multipart: {
      id: "alec",
      name: "Alec",
      description: "Alec is Alec Elberg.",
      personality: "Good-hearted.",
      scenario: "Updated World Alec scenario.",
      example_dialogue: "\"…You?\"",
      secrets: "World secret added by author.",
      headshot_image: "data/images/death_flag/alec_headshot.png",
      profile_image: "data/images/death_flag/alec.png",
      inventory: "",
      relationships_json: "[]",
    },
  });
  expect(worldEditResp.ok()).toBe(true);

  await dialog.locator("#game-card-secrets").fill("Player draft secret.");
  await dialog.locator('button[type="submit"]').click();

  await expect(dialog).toBeVisible();
  const secretsField = dialog.locator('[data-game-field="secrets"]');
  await expect(secretsField).toHaveClass(/is-conflicted/);
  await expect(secretsField.locator(".game-card-conflict-current")).toHaveText("World secret added by author.");
  await expect(dialog.locator("#game-card-secrets")).toHaveValue("Player draft secret.");

  await dialog.locator('button[type="submit"]').click();
  await expect(dialog).toBeHidden();

  await page.locator("#sidebar-portrait-alec").click();
  await expect(dialog.locator("#game-card-secrets")).toHaveValue("Player draft secret.");
});

// [docs/specs/browser_game_characters.md] SCENARIO: 7
test("saving while the Game is busy shows the inline error slot and keeps the typed draft", async ({ page, launch }) => {
  const engine = await launch({ narration: [{ text: "Slow reply.", hold: true }] });
  await openDashboard(page, engine);

  await sendAction(page, "Wait.");
  await expect(page.locator("#send-control #stop-btn")).toBeVisible();

  await page.locator("#sidebar-portrait-alec").click();
  const dialog = page.locator("#edit-dialog");
  await dialog.locator("#game-card-secrets").fill("Draft typed while busy.");
  await dialog.locator('button[type="submit"]').click();

  const errorSlot = dialog.locator('[data-error-slot="game-character-form"]');
  await expect(errorSlot).toBeVisible();
  await expect(errorSlot).toContainText("The Game is busy, so the card changes were not saved.");
  await expect(dialog).toBeVisible();
  await expect(dialog.locator("#game-card-secrets")).toHaveValue("Draft typed while busy.");

  await engine.release("narration");
});
