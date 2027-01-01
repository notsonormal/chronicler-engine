import { readFileSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import type { Page } from "@playwright/test";
import { needsRealClicks } from "./support/chromium";
import { expect, openDashboard, sendAction, test, waitForScreen } from "./support/fixtures";
import { pollUntilReady } from "./support/screen";

function prepareSmallHistoryWindow(dir: string): void {
  const connectionsPath = join(dir, "connections.json");
  const connections = JSON.parse(readFileSync(connectionsPath, "utf8"));
  connections.connections[0].max_context_tokens = 32768;
  connections.connections[0].max_history_tokens = 400;
  writeFileSync(connectionsPath, JSON.stringify(connections));
}

function prepareKeyedFiona(dir: string): void {
  writeFileSync(
    join(dir, "worlds/death_flag/lorebook.json"),
    JSON.stringify({
      character_modes: [
        { character_id: "alec", mode: "always_on", keys: ["Alec"] },
        { character_id: "fiona", mode: "keyed", keys: ["silver_amulet"] },
      ],
      entries: [],
    }),
  );
}

function prepareAlecPreviewWithSecretsAndInventory(dir: string): void {
  const charPath = join(dir, "characters/death_flag/alec.json");
  const alec = JSON.parse(readFileSync(charPath, "utf8"));
  alec.secrets = "Alec hides a royal signet.";
  alec.inventory = ["Red Skies sword", "Silver locket for {{user}}"];
  writeFileSync(charPath, JSON.stringify(alec));
}

async function openContextTab(page: Page): Promise<void> {
  await page.locator('[data-tab="context"]').click();
  await expect(page.locator('#context-tab [data-part="context"] .context-view')).toBeVisible();
}

async function openContextCardEditor(page: Page, editButtonId: string, notInPrompt = false): Promise<void> {
  await openContextTab(page);
  if (notInPrompt) {
    await page.locator("#context-not-in-prompt-btn").click();
  }
  const btn = page.locator(`#${editButtonId}`);
  await expect(btn).toBeVisible();
  await btn.click();
  const dialog = page.locator("#edit-dialog");
  await expect(dialog).toBeVisible();
}

// [docs/specs/browser_game_characters.md] SCENARIO: 1
test("clicking Edit on Context opens Persona or Character card without Name, Key, or Inventory", async ({ page, launch }) => {
  const engine = await launch();
  await openDashboard(page, engine);

  await expect(page.locator("#sidebar-characters-btn")).toHaveCount(0);

  const dialog = page.locator("#edit-dialog");
  await openContextCardEditor(page, "context-edit-persona");
  await expect(dialog.locator("#edit-dialog-title")).toHaveText("Leon");
  for (const name of ["description", "personality", "scenario", "example_dialogue", "secrets"]) {
    await expect(dialog.locator(`textarea[name="${name}"]`)).toBeVisible();
  }
  await expect(dialog.locator("#game-card-tab-btn-rel")).toBeVisible();
  for (const omitted of ["name", "id", "key", "inventory"]) {
    await expect(dialog.locator(`[name="${omitted}"]`)).toHaveCount(0);
  }

  await dialog.locator("[data-close-dialog]").click();
  await expect(dialog).toBeHidden();

  await page.locator("#context-edit-character-alec").click();
  await expect(dialog).toBeVisible();
  await expect(dialog.locator("#edit-dialog-title")).toHaveText("Alec");
  for (const omitted of ["name", "id", "key", "inventory"]) {
    await expect(dialog.locator(`[name="${omitted}"]`)).toHaveCount(0);
  }
});

// [docs/specs/browser_game_characters.md] SCENARIO: 2
test("clicking a Character portrait in the sidebar opens the read-only preview with image and non-spoiler fields", async ({ page, launch }) => {
  const engine = await launch({}, { prepareData: prepareAlecPreviewWithSecretsAndInventory });
  await openDashboard(page, engine);

  const portrait = page.locator("#sidebar-portrait-alec");
  await expect(portrait).toBeVisible();
  await portrait.click();

  const dialog = page.locator("#edit-dialog");
  await expect(dialog).toBeVisible();
  await expect(dialog.locator("#game-character-preview")).toBeVisible();
  await expect(dialog.locator("#edit-dialog-title")).toHaveText("Alec");
  await expect(dialog.locator(".character-preview-image")).toHaveAttribute("src", "/data/images/death_flag/alec.png");
  await expect(dialog).toContainText("Alec Elberg");
  await expect(dialog).toContainText("Tries to see the best in everybody, including Leon and Lysander.");
  await expect(dialog).toContainText("Red Skies sword");
  await expect(dialog).toContainText("Silver locket for Leon");

  await expect(dialog).not.toContainText("Alec hides a royal signet.");
  await expect(dialog).not.toContainText("Alec protects Fiona.");
  await expect(dialog).not.toContainText("Royal Academy");
  await expect(dialog).not.toContainText("I don't understand.");
  await expect(dialog.locator('button[type="submit"]')).toHaveCount(0);
  await expect(dialog.locator("textarea")).toHaveCount(0);
});

// [docs/specs/browser_game_characters.md] SCENARIO: 3
test("editing an absent Character from Context persists across reload and reaches the next Narration", needsRealClicks, async ({ page, launch }) => {
  const engine = await launch(
    {
      narration: [{ text: "Alec says Fiona left a clue." }],
      quantifier: [{ text: '{"characters_present":["alec"],"movement":{"destination":null}}' }],
    },
    { prepareData: prepareKeyedFiona },
  );
  await openDashboard(page, engine);
  await openContextCardEditor(page, "context-edit-character-fiona", true);

  const dialog = page.locator("#edit-dialog");
  await expect(dialog.locator("#edit-dialog-title")).toHaveText("Fiona");

  await dialog.locator("#game-card-scenario").fill("Fiona waits outside the Blackwood gate.");
  await dialog.locator("#game-card-secrets").fill("Fiona carries a silver locket.");
  await dialog.locator('button[type="submit"]').click();
  await expect(dialog).toBeHidden();

  await page.reload();
  await waitForScreen(page);
  await openContextCardEditor(page, "context-edit-character-fiona", true);
  await expect(dialog.locator("#game-card-scenario")).toHaveValue("Fiona waits outside the Blackwood gate.");
  await expect(dialog.locator("#game-card-secrets")).toHaveValue("Fiona carries a silver locket.");
  await expect(dialog.locator('[data-game-field="secrets"] .game-char-badge')).toHaveText("Changed by you");
  await dialog.locator("[data-close-dialog]").click();
  await expect(dialog).toBeHidden();

  await page.locator('[data-tab="game"]').click();
  await sendAction(page, "Ask Alec about the silver_amulet.");
  await pollUntilReady(page);

  await page.locator('[data-tab="llm-messages"]').click();
  const openBtn = page.locator('#llm-messages-tab .llm-message-card:has-text("Narration") [id^="llm-msg-open-"]').first();
  await expect(openBtn).toBeVisible();
  await openBtn.click();
  await expect(dialog).toBeVisible();
  await expect(dialog).toContainText("Fiona carries a silver locket.");
});

// [docs/specs/browser_game_characters.md] SCENARIO: 4
test("undoing and redoing a Card change updates the card in place", async ({ page, launch }) => {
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

  await openContextCardEditor(page, "context-edit-character-alec");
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
  await openContextCardEditor(page, "context-edit-character-alec");

  const dialog = page.locator("#edit-dialog");
  await dialog.locator("#game-card-secrets").fill("Temporary secret in this Game.");
  await dialog.locator('button[type="submit"]').click();
  await expect(dialog).toBeHidden();

  await page.locator("#context-edit-character-alec").click();
  await expect(dialog).toBeVisible();
  const secretsField = dialog.locator('[data-game-field="secrets"]');
  await expect(secretsField.locator(".game-char-badge")).toHaveText("Changed by you");
  await expect(dialog.locator("#game-card-secrets")).toHaveValue("Temporary secret in this Game.");

  await secretsField.locator('button:has-text("Use the World\'s text")').click();
  await expect(dialog).toBeVisible();
  await expect(dialog.locator("#game-card-secrets")).toHaveValue("");
  await expect(secretsField.locator(".game-char-badge")).toHaveCount(0);
});

// [docs/specs/browser_game_characters.md] SCENARIO: 6
test("a conflict on Save shows the new current text beside the typed unsaved text without losing it", async ({ page, launch }) => {
  const engine = await launch();
  await openDashboard(page, engine);
  await openContextCardEditor(page, "context-edit-character-alec");

  const dialog = page.locator("#edit-dialog");
  await expect(dialog.locator("#game-card-secrets")).toBeVisible();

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

  await dialog.locator("#game-card-secrets").fill("Player unsaved secret.");
  await dialog.locator('button[type="submit"]').click();

  await expect(dialog).toBeVisible();
  const secretsField = dialog.locator('[data-game-field="secrets"]');
  await expect(secretsField).toHaveClass(/is-conflicted/);
  await expect(secretsField.locator(".game-card-conflict-current")).toHaveText("World secret added by author.");
  await expect(dialog.locator("#game-card-secrets")).toHaveValue("Player unsaved secret.");

  await dialog.locator('button[type="submit"]').click();
  await expect(dialog).toBeHidden();

  await page.locator("#context-edit-character-alec").click();
  await expect(dialog).toBeVisible();
  await expect(dialog.locator("#game-card-secrets")).toHaveValue("Player unsaved secret.");
});

// [docs/specs/browser_game_characters.md] SCENARIO: 7
test("saving while the Game is busy shows the inline error slot and keeps the typed unsaved text", async ({ page, launch }) => {
  const engine = await launch({ narration: [{ text: "Slow reply.", hold: true }] });
  await openDashboard(page, engine);

  await sendAction(page, "Wait.");
  await expect(page.locator("#send-control #stop-btn")).toBeVisible();

  await openContextCardEditor(page, "context-edit-character-alec");
  const dialog = page.locator("#edit-dialog");
  await dialog.locator("#game-card-secrets").fill("Unsaved text typed while busy.");
  await dialog.locator('button[type="submit"]').click();

  const errorSlot = dialog.locator('[data-error-slot="game-character-form"]');
  await expect(errorSlot).toBeVisible();
  await expect(errorSlot).toContainText("The Game is busy, so your changes to the card were not saved.");
  await expect(dialog).toBeVisible();
  await expect(dialog.locator("#game-card-secrets")).toHaveValue("Unsaved text typed while busy.");

  await engine.release("narration");
});
