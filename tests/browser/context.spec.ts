import { readFileSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import type { Page } from "@playwright/test";
import { needsLayout } from "./support/chromium";
import { expect, gameOf, openDashboard, sendAction, test } from "./support/fixtures";
import { askNow, bumpRevision, pollUntilReady, shortenTheTimer } from "./support/screen";

async function openContextTab(page: Page): Promise<void> {
  await page.locator('[data-tab="context"]').click();
  await expect(page.locator('#context-tab [data-part="context"] .context-view')).toBeVisible();
}

function prepareContextWorld(dir: string): void {
  const settingsPath = join(dir, "settings.json");
  const settings = JSON.parse(readFileSync(settingsPath, "utf8"));
  settings.connections[0].max_history_tokens = 400;
  writeFileSync(settingsPath, JSON.stringify(settings));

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
    "Notes",
    "Instructions",
  ]);
  await expect(page.locator("#context-window-bar .context-seg-free")).toContainText("Free");
  await expect(page.locator("#context-window-bar .context-seg-reply")).toContainText("Kept for reply");
  await expect(page.locator("#context-not-in-prompt-btn")).toContainText("Not in prompt");
  await expect(page.locator("#context-history-meter")).toContainText("History space");
  await expect(page.locator("#context-history-meter")).toContainText("est. tokens");
  await expect(page.locator("#context-memory-meter")).toContainText("Story memory");
  await expect(page.locator("#context-memory-meter")).toContainText("est. tokens");

  const forbidden = await page.locator('#context-tab [data-part="context"]').evaluate((panel) => {
    const inputs = panel.querySelectorAll("input, textarea, select").length;
    const buttons = Array.from(panel.querySelectorAll("button")).map((b) => b.textContent?.trim() ?? "");
    return { inputs, buttons };
  });
  expect(forbidden.inputs).toBe(0);
  for (const label of forbidden.buttons) {
    expect(label).not.toMatch(/\b(Edit|Save|Cancel|Undo|Reset|Filter|Search|Hide)\b/i);
  }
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
  await expect(outPanel.locator('[data-out-group="objectives"]')).toContainText("open_treasury");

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
        const settingsPath = join(dir, "settings.json");
        const settings = JSON.parse(readFileSync(settingsPath, "utf8"));
        settings.connections[0].max_context_tokens = 2000;
        settings.connections[0].max_history_tokens = 800;
        settings.connections[0].max_output_tokens = 400;
        writeFileSync(settingsPath, JSON.stringify(settings));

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

  // Switch to the first/other Game via the Games tab.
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
