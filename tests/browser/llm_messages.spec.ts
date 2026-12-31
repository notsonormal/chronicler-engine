import { execFileSync } from "node:child_process";
import type { Page } from "@playwright/test";
import { expect, gameOf, openDashboard, sendAction, test } from "./support/fixtures";
import { needsRealClicks } from "./support/chromium";

async function openLLMMessages(page: Page): Promise<void> {
  await page.locator('[data-tab="llm-messages"]').click();
  await expect(page.locator("#llm-messages-game-filter")).toBeVisible();
}

function seedMessagesAndKeepGameOne(dbPath: string, game1: string, game2: string): void {
  const script = `
import sqlite3, sys
conn = sqlite3.connect(sys.argv[1], timeout=10.0)
conn.execute("UPDATE active_game SET game_id = ? WHERE id = 1", (int(sys.argv[2]),))
rows = [
    (int(sys.argv[2]), "narrator", "narration", "Mock", "Mock", "active-model", "2026-12-20T12:00:01.000000000Z"),
    (int(sys.argv[3]), "options", "options", "Mock", "Mock", "second-model", "2026-12-20T12:00:02.000000000Z"),
    (None, "quantifier", "quantifier", "Mock", "Mock", "deleted-model", "2026-12-20T12:00:03.000000000Z"),
]
conn.executemany(
    "INSERT INTO llm_messages(game_id, role, kind, connection_name, provider, model, called_at, raw_request, raw_response, parsed_text, error_text, unprompted_entries) "
    "VALUES(?, ?, ?, ?, ?, ?, ?, NULL, NULL, '', '', NULL)",
    rows,
)
conn.commit()
conn.close()
`;
  execFileSync("python3", ["-c", script, dbPath, game1, game2]);
}

// [docs/specs/browser_llm_messages.md] SCENARIO: 1
test("a new LLM message appears after any number of opens and closes", async ({ page, launch }) => {
  const engine = await launch({ narration: [{ text: "The first reply." }, { text: "The second reply." }] });
  await openDashboard(page, engine);
  const game = await gameOf(page);

  await sendAction(page, "look around");
  await expect(page.locator("#story-log")).toContainText("look around");
  await expect(page.locator("#story-log .log-entry[data-pending]")).toHaveCount(0);
  await expect(page.locator("#status-display")).toHaveText("Ready");

  await openLLMMessages(page);
  await expect(page.locator(".llm-message-card").first()).toBeVisible();
  const initialCount = await page.locator(".llm-message-card").count();
  expect(initialCount).toBeGreaterThan(0);

  await page.evaluate(() => {
    (window as unknown as { __samePage?: boolean }).__samePage = true;
  });

  const openNarration = page.locator(".llm-message-card").filter({ hasText: "Narration" }).locator(".llm-message-open");
  const record = page.locator("#edit-dialog .llm-message-record");
  for (let i = 0; i < 2; i += 1) {
    await openNarration.press("Enter");
    await expect(record).toContainText("The first reply.");
    await page.locator("#edit-dialog [data-close-dialog]").click();
    await expect(page.locator("#edit-dialog")).toBeHidden();
    await expect(page.locator("#edit-dialog-body > *")).toHaveCount(0);
  }

  await openNarration.press("Enter");
  await expect(record).toContainText("The first reply.");
  const opened = await record.innerText();

  const second = await page.request.post(engine.url + "/action", {
    form: { command: "wait" },
    headers: { "X-Chronicler-Game": game },
  });
  expect(second.ok()).toBe(true);

  await expect
    .poll(() => page.locator(".llm-message-card").count())
    .toBeGreaterThan(initialCount);
  await expect(record).toBeVisible();
  expect(await record.innerText()).toBe(opened);
  expect(await page.evaluate(() => (window as unknown as { __samePage?: boolean }).__samePage)).toBe(true);
});

// Real clicks: the LLM Messages tab.
// [docs/specs/browser_llm_messages.md] SCENARIO: 2
test("the Game filter switches between Games and All Games, and rows show their call kind", needsRealClicks, async ({
  page,
  launch,
}) => {
  const engine = await launch();

  const screen1 = await page.request.get(engine.url + "/screen?parts=header");
  expect(screen1.ok()).toBe(true);
  const game1 = screen1.headers()["x-game"];
  expect(game1).toBeTruthy();

  const createRes = await page.request.post(engine.url + "/games", {
    form: {
      world_key: "death_flag",
      persona_key: "leon_blackwood",
      display_name: "Second Game",
      narrator_mode: "novel",
      narrative_perspective: "second",
      narrative_tense: "present",
      system_preset_id: "system_default",
      quantifier_preset_id: "quantifier_default",
      impersonate_preset_id: "impersonate_default",
      options_preset_id: "options_default",
    },
  });
  expect(createRes.ok()).toBe(true);
  const screen2 = await page.request.get(engine.url + "/screen?parts=header");
  expect(screen2.ok()).toBe(true);
  const game2 = screen2.headers()["x-game"];
  expect(game2).toBeTruthy();
  expect(game1).not.toBe(game2);

  seedMessagesAndKeepGameOne(engine.dbPath, game1, game2);

  await openDashboard(page, engine);
  expect(await gameOf(page)).toBe(game1);

  await openLLMMessages(page);

  await expect(page.locator("#llm-messages-game-filter")).toHaveValue(game1);
  const list = page.locator(".llm-message-list");
  await expect(list).toContainText("active-model");
  await expect(list).toContainText("Narration");
  await expect(list).not.toContainText("second-model");
  await expect(list).not.toContainText("deleted-model");

  await page.locator("#llm-messages-game-filter").selectOption(game2);
  await expect(list).toContainText("second-model");
  await expect(list).toContainText("Options");
  await expect(list).not.toContainText("active-model");
  await expect(list).not.toContainText("deleted-model");

  await page.locator("#llm-messages-game-filter").selectOption("all");
  await expect(list).toContainText("active-model");
  await expect(list).toContainText("Narration");
  await expect(list).toContainText("second-model");
  await expect(list).toContainText("Options");
  await expect(list).toContainText("deleted-model");
  await expect(list).toContainText("Quantifier");

  await page.locator('[data-tab="games"]').click();
  await page.locator(`.games-list button[hx-post="/games/${game2}/switch"]`).click();
  await expect.poll(() => gameOf(page)).toBe(game2);
  await openLLMMessages(page);

  await expect(page.locator("#llm-messages-game-filter")).toHaveValue(game2);
  await expect(list).toContainText("second-model");
  await expect(list).not.toContainText("active-model");
  await expect(list).not.toContainText("deleted-model");
});

// [docs/specs/browser_llm_messages.md] SCENARIO: 3
test("the LLM Messages tab shows the non-storage notice when and only when Stop storing prompts is on", async ({
  page,
  launch,
}) => {
  const engine = await launch();
  await openDashboard(page, engine);

  await openLLMMessages(page);
  await expect(page.locator("#llm-messages-notice")).toHaveCount(0);

  await page.locator('[data-tab="settings"]').click();
  await expect(page.locator("#subtab-prompt-storage")).toBeVisible();
  await page.locator("#subtab-prompt-storage").click();
  await page.locator("#stop-storing-prompts-switch").click();
  await page.locator("#prompt-storage-confirm-keep").click();
  await expect(page.locator("#edit-dialog")).toBeHidden();
  await expect(page.locator("#stop-storing-prompts-switch")).toHaveAttribute("aria-checked", "true");

  await openLLMMessages(page);
  const notice = page.locator("#llm-messages-notice");
  await expect(notice).toBeVisible();
  await expect(notice).toContainText("Prompts and replies are not stored.");
  await expect(notice).toContainText("story itself");

  await page.locator('[data-tab="settings"]').click();
  await page.locator("#subtab-prompt-storage").click();
  await page.locator("#stop-storing-prompts-switch").click();
  await expect(page.locator("#stop-storing-prompts-switch")).toHaveAttribute("aria-checked", "false");

  await openLLMMessages(page);
  await expect(page.locator("#llm-messages-notice")).toHaveCount(0);
});
