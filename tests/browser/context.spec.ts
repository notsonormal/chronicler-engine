import { execFileSync } from "node:child_process";
import { readFileSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import type { Page } from "@playwright/test";
import { needsLayout, needsRealClicks } from "./support/chromium";
import { expect, gameOf, openDashboard, sendAction, test } from "./support/fixtures";
import { askNow, bumpRevision, pollUntilReady, recordScreenLoads, shortenTheTimer } from "./support/screen";

async function openContextTab(page: Page): Promise<void> {
  await page.locator('[data-tab="context"]').click();
  await expect(page.locator('#context-tab [data-part="context"] .context-view')).toBeVisible();
}

function prepareContextWorld(dir: string): void {
  const connectionsPath = join(dir, "connections.json");
  const connections = JSON.parse(readFileSync(connectionsPath, "utf8"));
  connections.connections[0].max_history_tokens = 400;
  writeFileSync(connectionsPath, JSON.stringify(connections));

  const worldDir = join(dir, "worlds/death_flag");
  writeFileSync(
    join(worldDir, "lorebook.json"),
    JSON.stringify({
      character_modes: [
        { character_id: "alec", mode: "always_on", keys: ["Alec"] },
        { character_id: "fiona", mode: "keyed", keys: ["silver_holy_amulet"] },
      ],
      entries: [
        {
          key: "estate_always",
          name: "Estate Grounds",
          mode: "always_on",
          keys: [],
          text: "House Blackwood sits at the edge of the capital.",
        },
        {
          key: "obj_vault",
          name: "Dungeon Vault",
          mode: "keyed",
          keys: ["iron vault"],
          text: "A hidden vault lies beneath the dungeon floor.",
        },
        {
          key: "unloaded_vault",
          name: "Secret Treasury",
          mode: "keyed",
          keys: ["golden seal"],
          text: "Duke Blackwood hides the ledgers behind the seal.",
        },
      ],
    }),
  );
  writeFileSync(
    join(worldDir, "objectives.json"),
    JSON.stringify([
      {
        key: "check_dungeon",
        direction: "Inspect the dungeon cells.",
        done_when: "The cell door is checked.",
        needs: [],
        material: ["obj_vault"],
      },
      {
        key: "open_treasury",
        direction: "Find the hidden ledgers.",
        done_when: "The ledgers are recovered.",
        needs: ["check_dungeon"],
        material: [],
      },
    ]),
  );
}

// [docs/specs/browser_context.md] SCENARIO: 1
test("Context shows ordered window segments, companion meters, forecast notice, and no edit or filter controls", async ({
  page,
  launch,
}) => {
  const engine = await launch();
  await openDashboard(page, engine);
  await openContextTab(page);

  const notice = page.locator("#context-forecast-notice");
  await expect(notice).toBeVisible();
  await expect(notice).toContainText("estimates");
  await expect(notice).toContainText("Lore");
  await expect(notice).toContainText("History space");

  const segNames = await page.locator("#context-window-bar .context-seg .context-seg-name").allTextContents();
  expect(segNames).toEqual([
    "Characters & Persona",
    "Lore",
    "Objectives",
    "Story memory",
    "Messages",
    "World & State",
    "Instructions",
  ]);
  await expect(page.locator("#context-window-bar .context-seg-free")).toContainText("Free");
  await expect(page.locator("#context-window-bar .context-seg-reply")).toContainText("Reserved for reply");
  await expect(page.locator("#context-window-summary")).toContainText("reserved for reply");
  await expect(page.locator("#context-not-in-prompt-btn")).toContainText("Not in prompt");
  await expect(page.locator("#context-history-meter")).toContainText("History space");
  await expect(page.locator("#context-history-meter")).toContainText("est. tokens");
  await expect(page.locator("#context-history-meter")).toContainText("Recent Messages sent verbatim");
  await expect(page.locator("#context-memory-meter")).toContainText("Story memory");
  await expect(page.locator("#context-memory-meter")).toContainText("est. tokens");
  await expect(page.locator("#context-memory-meter")).toContainText("Summaries of older Messages");

  await expect(page.locator("#context-edit-persona")).toBeVisible();
  await expect(page.locator("#context-edit-character-alec")).toBeVisible();

  const forbidden = await page.locator('#context-tab [data-part="context"]').evaluate((panel) => {
    const inputs = panel.querySelectorAll("input, textarea, select").length;
    const buttons = Array.from(panel.querySelectorAll("button")).map((b) => b.textContent?.trim() ?? "");
    return { inputs, buttons };
  });
  expect(forbidden.inputs).toBe(0);
  for (const label of forbidden.buttons) {
    expect(label).not.toMatch(/\b(Save|Cancel|Undo|Reset|Filter|Search|Hide)\b/i);
  }
  await page.locator("#context-mode-sent").click();
  await expect(page.locator("#context-tab .context-item-edit-btn")).toHaveCount(0);
});

// [docs/specs/browser_context.md] SCENARIO: 2
test("clicking Context segments switches slices and expanding a row shows structured fields with Card changes", async ({
  page,
  launch,
}) => {
  const memoryReply = JSON.stringify({
    entries: [
      {
        from: 1,
        to: 1,
        time: "Night",
        place: "Dungeon",
        took_part: ["Alec"],
        others: [],
        what_happened: "Leon stood before Alec's cell.",
      },
    ],
    card_changes: [
      {
        card: "Alec",
        field: "scenario",
        with: "",
        replaces: "Two days ago Thorns trainees abducted him.",
        text: "Alec broke free of his chains in the dungeon.",
        message: 1,
      },
    ],
  });
  const engine = await launch(
    {
      narration: [{ text: "You step closer to the iron bars." }],
      memory: [{ text: memoryReply }],
    },
    { prepareData: prepareContextWorld },
  );
  await openDashboard(page, engine);

  await sendAction(page, "look at the cell");
  await pollUntilReady(page);

  await openContextTab(page);

  const charPanel = page.locator('[data-context-panel="characters"]');
  await expect(charPanel).toBeVisible();
  const alecDetails = charPanel.locator("details", { hasText: "Alec" }).first();
  await expect(alecDetails).toContainText("Engine Card change");
  await alecDetails.locator("summary").click();
  await expect(alecDetails).toHaveAttribute("open", "");
  await expect(alecDetails.locator(".context-field.is-card-change")).toContainText("Alec broke free of his chains");
  await expect(alecDetails.locator(".context-field.is-card-change")).toContainText("Engine Card change");

  await page.locator('[data-context-slice="lore"]').click();
  await expect(charPanel).toBeHidden();
  const lorePanel = page.locator('[data-context-panel="lore"]');
  await expect(lorePanel).toBeVisible();
  await expect(lorePanel).toContainText("Dungeon Vault");
  await expect(lorePanel).toContainText("Loaded by Objective");

  await page.locator('[data-context-slice="messages"]').click();
  await expect(lorePanel).toBeHidden();
  const messagesPanel = page.locator('[data-context-panel="messages"]');
  await expect(messagesPanel).toBeVisible();
  await expect(messagesPanel).toContainText("your next Action");
  await expect(messagesPanel).not.toContainText("xxxx");
});

// [docs/specs/browser_context.md] SCENARIO: 3
test("Not in prompt groups excluded items by type with a reason on every line", async ({ page, launch }) => {
  const engine = await launch({}, { prepareData: prepareContextWorld });
  await openDashboard(page, engine);
  await openContextTab(page);

  await page.locator("#context-not-in-prompt-btn").click();
  const outPanel = page.locator('[data-context-panel="not-in-prompt"]');
  await expect(outPanel).toBeVisible();

  await expect(outPanel.locator('[data-out-group="lore"]')).toContainText("Secret Treasury");
  await expect(outPanel.locator('[data-out-group="characters"]')).toContainText("Fiona");
  await expect(outPanel.locator('[data-out-group="objectives"]')).toContainText("Open treasury");

  const reasons = await outPanel.locator(".context-excluded-reason").allTextContents();
  expect(reasons.length).toBeGreaterThanOrEqual(3);
  for (const r of reasons) {
    expect(r.trim().length).toBeGreaterThan(0);
  }
});

// [docs/specs/browser_context.md] SCENARIO: 4
test("an overflowing prompt still opens Context and names the oversized part", async ({ page, launch }) => {
  const engine = await launch(
    {},
    {
      prepareData: (dir) => {
        const connectionsPath = join(dir, "connections.json");
        const connections = JSON.parse(readFileSync(connectionsPath, "utf8"));
        connections.connections[0].max_context_tokens = 2000;
        connections.connections[0].max_history_tokens = 800;
        connections.connections[0].max_output_tokens = 400;
        writeFileSync(connectionsPath, JSON.stringify(connections));

        const charPath = join(dir, "characters/death_flag/alec.json");
        const alec = JSON.parse(readFileSync(charPath, "utf8"));
        alec.description = "Alec stands guard inside the dungeon. ".repeat(240);
        writeFileSync(charPath, JSON.stringify(alec));
      },
    },
  );
  await openDashboard(page, engine);
  await openContextTab(page);

  const overflow = page.locator("#context-overflow-notice");
  await expect(overflow).toBeVisible();
  await expect(overflow).toContainText("Characters & Persona");
  await expect(page.locator('[data-context-slice="characters"]')).toHaveClass(/is-too-large/);
  await expect(page.locator('[data-context-panel="characters"] .context-badge-too-large')).toHaveText("Too large");
});

// [docs/specs/browser_context.md] SCENARIO: 5
test("GET /screen refreshes preserve the selected slice and open disclosures while switching Games resets them", async ({
  page,
  launch,
}) => {
  const engine = await launch({}, { prepareData: prepareContextWorld });
  const createRes = await page.request.post(engine.url + "/games", {
    form: {
      world_key: "death_flag",
      persona_key: "leon_blackwood",
      display_name: "Second Context Game",
      narrator_mode: "novel",
      narrative_perspective: "second",
      narrative_tense: "past",
      system_preset_id: "system_default",
      quantifier_preset_id: "quantifier_default",
      impersonate_preset_id: "impersonate_default",
      options_preset_id: "options_default",
    },
  });
  expect(createRes.ok()).toBe(true);

  await openDashboard(page, engine);
  const firstGame = await gameOf(page);
  await openContextTab(page);

  await page.locator('[data-context-slice="notes"]').click();
  const notesPanel = page.locator('[data-context-panel="notes"]');
  await expect(notesPanel).toBeVisible();
  const firstDetail = notesPanel.locator(".context-item-details").first();
  await firstDetail.locator("summary").click();
  await expect(firstDetail).toHaveAttribute("open", "");

  await bumpRevision(page, engine);
  await askNow(page);
  await expect(notesPanel).toBeVisible();
  await expect(page.locator('[data-context-slice="notes"]')).toHaveAttribute("aria-pressed", "true");
  await expect(firstDetail).toHaveAttribute("open", "");

  await page.locator('[data-tab="games"]').click();
  const switchBtn = page.locator('.games-list button[hx-post*="/switch"]').first();
  await expect(switchBtn).toBeVisible();
  await switchBtn.click();
  await expect.poll(() => gameOf(page)).not.toBe(firstGame);

  await openContextTab(page);
  await expect(page.locator('[data-context-slice="characters"]')).toHaveAttribute("aria-pressed", "true");
  await expect(page.locator('[data-context-panel="characters"]')).toBeVisible();
  await expect(page.locator('[data-context-panel="notes"]')).toBeHidden();
  await expect(page.locator('#context-tab .context-item-details[open]')).toHaveCount(0);
});

// [docs/specs/browser_context.md] SCENARIO: 6
test("two tabs show independent Game Contexts and layout fits cleanly at 1280px, 768px, and 375px", needsLayout, async ({
  browser,
  launch,
}) => {
  const engine = await launch();

  const ctx1 = await browser.newContext();
  const ctx2 = await browser.newContext();
  await shortenTheTimer(ctx1);
  await shortenTheTimer(ctx2);
  const page1 = await ctx1.newPage();
  const page2 = await ctx2.newPage();

  try {
    const createRes = await page1.request.post(engine.url + "/games", {
      form: {
        world_key: "death_flag",
        persona_key: "leon_blackwood",
        display_name: "Other Tab Game",
        narrator_mode: "novel",
        narrative_perspective: "second",
        narrative_tense: "past",
        system_preset_id: "system_default",
        quantifier_preset_id: "quantifier_default",
        impersonate_preset_id: "impersonate_default",
        options_preset_id: "options_default",
      },
    });
    expect(createRes.ok()).toBe(true);
    const gamesHTML = await (await page1.request.get(engine.url + "/screen?parts=games")).text();
    const ids = Array.from(gamesHTML.matchAll(/hx-post="\/games\/(\d+)\/switch"/g)).map((m) => m[1]);
    expect(ids.length).toBeGreaterThan(0);

    await page1.goto(engine.url);
    await expect(page1.locator("#status-display")).toHaveText("Ready");
    const game1 = await gameOf(page1);
    const otherGame = ids.find((id) => id !== game1)!;
    expect(otherGame).toBeTruthy();

    await page2.goto(`${engine.url}/?game=${otherGame}`);
    await expect(page2.locator("#status-display")).toHaveText("Ready");
    expect(await gameOf(page2)).toBe(otherGame);

    await openContextTab(page1);
    await openContextTab(page2);
    await expect(page1.locator(".context-game-name")).toContainText("Other Tab Game");
    await expect(page2.locator(".context-game-name")).not.toContainText("Other Tab Game");

    await page1.locator('[data-context-slice="messages"]').click();
    await expect(page1.locator('[data-context-panel="messages"]')).toBeVisible();

    for (const vp of [
      { width: 1280, height: 720 },
      { width: 768, height: 720 },
      { width: 375, height: 844 },
    ]) {
      await page1.setViewportSize(vp);
      const overflows = await page1.evaluate(() => {
        const root = document.documentElement;
        return document.body.scrollWidth > root.clientWidth || document.body.clientWidth > root.clientWidth;
      });
      expect(overflows, `horizontal overflow at ${vp.width}x${vp.height}`).toBe(false);
    }
  } finally {
    await ctx1.close();
    await ctx2.close();
  }
});

function setLatestNarrationUsage(dbPath: string, inputTokens: number, outputTokens: number): void {
  const script = `
import json, sqlite3, sys
db_path, inp, out = sys.argv[1], int(sys.argv[2]), int(sys.argv[3])
conn = sqlite3.connect(db_path, timeout=10.0)
row = conn.execute("SELECT id FROM llm_messages WHERE kind = 'narration' ORDER BY id DESC LIMIT 1").fetchone()
assert row is not None
conn.execute("UPDATE llm_messages SET raw_response = ? WHERE id = ?", (json.dumps({"usage": {"prompt_tokens": inp, "completion_tokens": out}}), row[0]))
conn.commit()
conn.close()
`;
  execFileSync("python3", ["-c", script, dbPath, String(inputTokens), String(outputTokens)]);
}

// [docs/specs/browser_context.md] SCENARIO: 7
test("switching between Next prompt and Last prompt sent displays call metadata and resets slices", needsRealClicks, async ({
  page,
  launch,
}) => {
  const engine = await launch({
    narration: [{ text: "Alec steps into the candlelit hall." }],
  });
  await openDashboard(page, engine);

  await sendAction(page, "Look down the hall.");
  await pollUntilReady(page);
  setLatestNarrationUsage(engine.dbPath, 412, 73);

  await openContextTab(page);
  const loads = recordScreenLoads(page);

  await page.locator('[data-context-slice="notes"]').click();
  await expect(page.locator('[data-context-panel="notes"]')).toBeVisible();
  const noteDetails = page.locator('[data-context-panel="notes"] .context-item-details').first();
  await noteDetails.locator("summary").click();
  await expect(noteDetails).toHaveAttribute("open", "");

  await page.locator("#context-mode-sent").click();
  await expect(page.locator("#context-mode-sent")).toHaveAttribute("aria-pressed", "true");
  await expect(page.locator("#context-sent-meta")).toBeVisible();
  await expect(page.locator("#context-sent-provider")).toHaveText("Mock");
  await expect(page.locator("#context-sent-model")).toHaveText("mock-1");
  await expect(page.locator("#context-sent-time")).toContainText("UTC");
  await expect(page.locator("#context-sent-provider-tokens")).toContainText("412 input");
  await expect(page.locator("#context-sent-provider-tokens")).toContainText("73 output");
  await expect(page.locator('[data-context-slice="characters"]')).toHaveAttribute("aria-pressed", "true");
  await expect(page.locator('[data-context-panel="characters"]')).toBeVisible();
  await expect(page.locator('#context-tab .context-item-details[open]')).toHaveCount(0);

  const sentLoads = loads.filter((l) => l.written.includes("context"));
  expect(sentLoads.length).toBeGreaterThanOrEqual(1);
  expect(await page.evaluate(() => document.documentElement.dataset.contextMode)).toBe("sent");

  for (const vp of [
    { width: 1280, height: 720 },
    { width: 768, height: 720 },
    { width: 375, height: 844 },
  ]) {
    await page.setViewportSize(vp);
    const overflows = await page.evaluate(() => {
      const root = document.documentElement;
      return document.body.scrollWidth > root.clientWidth || document.body.clientWidth > root.clientWidth;
    });
    expect(overflows, `sent mode horizontal overflow at ${vp.width}x${vp.height}`).toBe(false);
  }
  await page.setViewportSize({ width: 1280, height: 720 });

  await page.locator("#context-mode-next").click();
  await expect(page.locator("#context-mode-next")).toHaveAttribute("aria-pressed", "true");
  await expect(page.locator("#context-forecast-notice")).toBeVisible();
  expect(await page.evaluate(() => document.documentElement.dataset.contextMode)).toBeUndefined();
});

// [docs/specs/browser_context.md] SCENARIO: 8
test("changing a Character card after a call keeps old text in Last prompt sent and marks Changed since call", async ({
  page,
  launch,
}) => {
  const engine = await launch({
    narration: [{ text: "Alec leans against the stone wall." }],
  });
  await openDashboard(page, engine);

  await sendAction(page, "Speak with Alec.");
  await pollUntilReady(page);

  await openContextTab(page);
  await page.locator("#context-edit-character-alec").click();
  const dialog = page.locator("#edit-dialog");
  await expect(dialog).toBeVisible();
  await expect(dialog.locator("#edit-dialog-title")).toHaveText("Alec");
  await dialog.locator("#game-card-description").fill("Alec now wears a crimson cloak.");
  await dialog.locator('button[type="submit"]').click();
  await expect(dialog).toBeHidden();

  const nextAlec = page.locator("#ctx-character-alec");
  await nextAlec.locator("summary").click();
  await expect(nextAlec).toContainText("Alec now wears a crimson cloak.");

  await page.locator("#context-mode-sent").click();
  await expect(page.locator("#context-mode-sent")).toHaveAttribute("aria-pressed", "true");
  const sentAlec = page.locator("#ctx-sent-character-alec");
  await expect(sentAlec).toContainText("Changed since call");
  await sentAlec.locator("summary").click();
  await expect(sentAlec).not.toContainText("Alec now wears a crimson cloak.");
  await expect(sentAlec).toContainText("Royal Academy");
});

// [docs/specs/browser_context.md] SCENARIO: 9
test("Retry and SwitchSwipe back to Swipe 0 shows Swipe 0's call in Last prompt sent", async ({
  page,
  launch,
}) => {
  const engine = await launch({
    narration: [
      { text: "Swipe zero courtyard reply." },
      { text: "Swipe one courtyard reply." },
    ],
  });
  await openDashboard(page, engine);

  await sendAction(page, "Observe the courtyard.");
  await pollUntilReady(page);

  await openContextTab(page);
  await page.locator("#context-edit-character-alec").click();
  const dialog = page.locator("#edit-dialog");
  await expect(dialog).toBeVisible();
  await dialog.locator("#game-card-description").fill("Alec holds a brass key on retry.");
  await dialog.locator('button[type="submit"]').click();
  await expect(dialog).toBeHidden();
  await page.locator('[data-tab="game"]').click();

  const lastNarration = page.locator("#story-log .log-entry.narration").last();
  await lastNarration.locator('.swipe-btn[aria-label="Retry"]').click();
  await pollUntilReady(page);
  await expect(lastNarration.locator(".swipe-counter")).toHaveText("2 / 2");

  await openContextTab(page);
  await page.locator("#context-mode-sent").click();
  const sentAlecOnSwipe1 = page.locator("#ctx-sent-character-alec");
  await sentAlecOnSwipe1.locator("summary").click();
  await expect(sentAlecOnSwipe1).toContainText("Alec holds a brass key on retry.");
  await expect(sentAlecOnSwipe1).not.toContainText("Changed since call");

  await page.locator('[data-tab="game"]').click();
  await lastNarration.locator('.swipe-btn[aria-label="Previous swipe"]').click();
  await expect(lastNarration.locator(".swipe-counter")).toHaveText("1 / 2");

  await openContextTab(page);
  await expect(page.locator("#context-mode-sent")).toHaveAttribute("aria-pressed", "true");
  const sentAlecOnSwipe0 = page.locator("#ctx-sent-character-alec");
  await expect(sentAlecOnSwipe0).toContainText("Changed since call");
  await sentAlecOnSwipe0.locator("summary").click();
  await expect(sentAlecOnSwipe0).not.toContainText("Alec holds a brass key on retry.");
});

// [docs/specs/browser_context.md] SCENARIO: 10
test("edited reply shows edited notice in Last prompt sent while keeping the call's prompt", async ({
  page,
  launch,
}) => {
  const engine = await launch({
    narration: [{ text: "Original generated narration." }],
  });
  await openDashboard(page, engine);

  await sendAction(page, "Check the doorway.");
  await pollUntilReady(page);

  const lastNarration = page.locator("#story-log .log-entry.narration").last();
  await lastNarration.locator(".edit-btn").click();
  await page.locator("#edit-textarea").fill("Player-edited narration text.");
  await lastNarration.locator(".save-btn").click();
  await expect(lastNarration).toContainText("Player-edited narration text.");

  await openContextTab(page);
  await page.locator("#context-mode-sent").click();
  await expect(page.locator("#context-sent-edited-notice")).toBeVisible();
  await expect(page.locator("#context-sent-edited-notice")).toContainText("edited");
  await expect(page.locator("#context-window-bar")).toBeVisible();
});

// [docs/specs/browser_context.md] SCENARIO: 11
test("prompt storing off shows parts and sizes in Last prompt sent without prompt text", async ({
  page,
  launch,
}) => {
  const engine = await launch({
    narration: [{ text: "Quiet stored-off reply." }],
  });
  await openDashboard(page, engine);

  await page.locator('[data-tab="settings"]').click();
  await page.locator("#subtab-prompt-storage").click();
  await page.locator("#stop-storing-prompts-switch").click();
  await expect(page.locator("#prompt-storage-confirm-keep")).toBeVisible();
  await page.locator("#prompt-storage-confirm-keep").click();
  await expect(page.locator("#edit-dialog")).toBeHidden();
  await expect(page.locator("#stop-storing-prompts-switch")).toHaveAttribute("aria-checked", "true");

  const secretAction = "SECRET-BROWSER-SENTINEL-4491";
  await page.locator('[data-tab="game"]').click();
  await sendAction(page, secretAction);
  await pollUntilReady(page);

  await openContextTab(page);
  await page.locator("#context-mode-sent").click();
  await expect(page.locator("#context-sent-notice")).toBeVisible();
  await expect(page.locator("#context-sent-notice")).toContainText("Prompt storing was off");
  await expect(page.locator("#context-window-bar .context-seg")).toHaveCount(7);

  const sentAlec = page.locator("#ctx-sent-character-alec");
  await sentAlec.locator("summary").click();
  await expect(sentAlec).toContainText("bytes");
  await expect(page.locator('#context-tab [data-part="context"]')).not.toContainText(secretAction);
  await expect(page.locator('#context-tab [data-part="context"]')).not.toContainText("Royal Academy");
});

// [docs/specs/browser_context.md] SCENARIO: 12
test("switching Games resets context_mode back to Next prompt", async ({ page, launch }) => {
  const engine = await launch({
    narration: [{ text: "First game narration." }],
  });
  const createRes = await page.request.post(engine.url + "/games", {
    form: {
      world_key: "death_flag",
      persona_key: "leon_blackwood",
      display_name: "Second Mode Reset Game",
      narrator_mode: "novel",
      narrative_perspective: "second",
      narrative_tense: "past",
      system_preset_id: "system_default",
      quantifier_preset_id: "quantifier_default",
      impersonate_preset_id: "impersonate_default",
      options_preset_id: "options_default",
    },
  });
  expect(createRes.ok()).toBe(true);

  await openDashboard(page, engine);
  const firstGame = await gameOf(page);
  await sendAction(page, "Start first game.");
  await pollUntilReady(page);

  await openContextTab(page);
  await page.locator("#context-mode-sent").click();
  await expect(page.locator("#context-mode-sent")).toHaveAttribute("aria-pressed", "true");
  expect(await page.evaluate(() => document.documentElement.dataset.contextMode)).toBe("sent");

  await page.locator('[data-tab="games"]').click();
  const switchBtn = page.locator('.games-list button[hx-post*="/switch"]').first();
  await expect(switchBtn).toBeVisible();
  await switchBtn.click();
  await expect.poll(() => gameOf(page)).not.toBe(firstGame);

  expect(await page.evaluate(() => document.documentElement.dataset.contextMode)).toBeUndefined();

  await openContextTab(page);
  await expect(page.locator("#context-mode-next")).toHaveAttribute("aria-pressed", "true");
  await expect(page.locator("#context-forecast-notice")).toBeVisible();
});

// [docs/specs/browser_context.md] SCENARIO: 13
test("missing Narrator Connection still renders editable Character and Persona cards below the failure notice", async ({
  page,
  launch,
}) => {
  const engine = await launch();
  execFileSync("python3", [
    "-c",
    `import sqlite3, sys; c = sqlite3.connect(sys.argv[1], timeout=10.0); c.execute("UPDATE settings SET slot_narration = ''"); c.commit(); c.close()`,
    engine.dbPath,
  ]);
  await openDashboard(page, engine);
  await openContextTab(page);

  await expect(page.locator("#context-missing-failure")).toBeVisible();
  const charPanel = page.locator('[data-context-panel="characters"]');
  await expect(charPanel).toBeVisible();
  await expect(page.locator("#context-edit-persona")).toBeVisible();
  await expect(page.locator("#context-edit-character-alec")).toBeVisible();

  await page.locator("#context-edit-character-alec").click();
  const dialog = page.locator("#edit-dialog");
  await expect(dialog).toBeVisible();
  await expect(dialog.locator("#edit-dialog-title")).toHaveText("Alec");
});
