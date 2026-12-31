import { execFileSync } from "node:child_process";
import type { Page } from "@playwright/test";
import { needsLayout, needsRealClicks } from "./support/chromium";
import type { Engine } from "./support/engine";
import { expect, gameOf, openDashboard, test } from "./support/fixtures";
import { askNow, bumpRevision, recordScreenLoads, slowTheTimer, waitUntilEngineIdle } from "./support/screen";

interface SeedOptions {
  gameId: string;
  totalMessages: number;
  eventAtIndex?: number;
  memoryAtIndex?: number;
  longProse?: boolean;
  includeCut?: boolean;
}

function seedStoryMessages(dbPath: string, opts: SeedOptions): number[] {
  const script = `
import json, sqlite3, sys

db_path, game_id, total, event_idx, mem_idx, long_prose, include_cut = sys.argv[1:]
game_id = int(game_id)
total = int(total)
event_idx = int(event_idx)
mem_idx = int(mem_idx)
long_prose = long_prose == "1"
include_cut = include_cut == "1"

conn = sqlite3.connect(db_path, timeout=10.0)
conn.execute("PRAGMA foreign_keys = ON")

existing = conn.execute("SELECT id FROM messages WHERE game_id = ? ORDER BY id", (game_id,)).fetchall()
msg_ids = [r[0] for r in existing]

filler = (" word" * 160) if long_prose else ""

for idx in range(len(msg_ids) + 1, total + 1):
    ts = f"2026-12-20T12:{idx // 60:02d}:{idx % 60:02d}.000000000Z"
    if idx == event_idx:
        kind = "event_narration"
        text = f"Bell chimes at message {idx}.{filler}"
        has_event = 1
        ev_key = "bell"
        ev_name = "The Bell"
        ev_dir = "Ring the bell."
    elif idx % 2 == 0:
        kind = "typed_input"
        text = f"Player action {idx}.{filler}"
        has_event = 0
        ev_key = ""
        ev_name = ""
        ev_dir = ""
    else:
        kind = "narration"
        text = f"Scene passage {idx}.{filler}"
        has_event = 0
        ev_key = ""
        ev_name = ""
        ev_dir = ""

    room_id = "estate" if idx >= 51 else ("academy" if idx >= 30 else "dungeon")
    chars = ["alec", "fiona"] if idx >= 30 else ["alec"]
    state = json.dumps({
        "current_room_id": room_id,
        "added_rooms": {},
        "player_chosen_room": False,
        "characters_present": chars,
        "encounters": {},
        "fired_triggers": [],
        "loaded_entries": {"characters": {}, "lore": {}},
        "objectives": {},
    })

    cur = conn.execute(
        "INSERT INTO messages(game_id, kind, timestamp, active_swipe_index) VALUES(?, ?, ?, 0)",
        (game_id, kind, ts),
    )
    mid = cur.lastrowid
    conn.execute(
        "INSERT INTO swipes(message_id, idx, text, start_premise, authored, has_event, event_repeat, event_trigger_key, event_name, event_direction, guide_direction, impersonate_direction, state) "
        "VALUES(?, 0, ?, '', 0, ?, 0, ?, ?, ?, '', '', ?)",
        (mid, text, has_event, ev_key, ev_name, ev_dir, state),
    )
    msg_ids.append(mid)

if mem_idx > 0 and mem_idx <= len(msg_ids):
    owner_id = msg_ids[mem_idx - 1]
    first_id = msg_ids[0]
    last_id = msg_ids[min(mem_idx - 1, 2)]
    conn.execute(
        "INSERT INTO memory_entries(game_id, owning_message_id, owning_swipe_index, first_message_id, last_message_id, story_time, place, took_part, others, what_happened, position) "
        "VALUES(?, ?, 0, ?, ?, 'Morning', 'Estate Dungeon', ?, ?, 'Spoke in the dim dungeon.', 0)",
        (game_id, owner_id, first_id, last_id, json.dumps(["Leon", "Alec"]), json.dumps(["Fiona"])),
    )
    conn.execute(
        "INSERT INTO card_changes(game_id, owning_message_id, owning_swipe_index, origin, source_message_id, target_kind, target_id, target_name, field, partner_kind, partner_id, partner_name, replaced_text, new_text, created_at, undone) "
        "VALUES(?, ?, 0, 'memory_writer', ?, 'character', 'alec', 'Alec', 'scenario', '', '', '', 'Imprisoned.', 'Guarded closely.', '2026-12-20T12:10:00.000000000Z', 0)",
        (game_id, owner_id, first_id),
    )
    if include_cut and len(msg_ids) >= 3:
        conn.execute(
            "INSERT INTO history_cuts(game_id, owning_message_id, owning_swipe_index, first_left_message_id, last_left_message_id, dropped_lore_ids, dropped_character_ids, created_at) "
            "VALUES(?, ?, 0, ?, ?, ?, ?, '2026-12-20T12:10:00.000000000Z')",
            (game_id, owner_id, msg_ids[1], msg_ids[2], json.dumps(["missing_lore_key"]), json.dumps(["alec"])),
        )

conn.commit()
conn.close()
print(json.dumps(msg_ids))
`;
  const raw = execFileSync(
    "python3",
    [
      "-c",
      script,
      dbPath,
      opts.gameId,
      String(opts.totalMessages),
      String(opts.eventAtIndex ?? 0),
      String(opts.memoryAtIndex ?? 0),
      opts.longProse ? "1" : "0",
      opts.includeCut === false ? "0" : "1",
    ],
    { encoding: "utf8" },
  );
  return JSON.parse(raw.trim()) as number[];
}

function shrinkNarratorHistorySpace(dbPath: string, maxHistoryTokens: number): void {
  const script = `
import sqlite3, sys
conn = sqlite3.connect(sys.argv[1], timeout=10.0)
conn.execute("UPDATE connections SET max_history_tokens = ? WHERE id = 'mock'", (int(sys.argv[2]),))
conn.commit()
conn.close()
`;
  execFileSync("python3", ["-c", script, dbPath, String(maxHistoryTokens)]);
}

async function openStoryHistoryTab(page: Page): Promise<void> {
  await page.locator('[data-tab="story-history"]').click();
  await expect(page.locator("#story-history-tab")).toHaveClass(/active/);
  await expect(page.locator('[data-part="story-history"] .story-history-scrubber')).toBeVisible();
}

// [docs/specs/browser_story_history.md] SCENARIO: 1
test("opening Story history renders scrubber, state headers with coloured tags, and no portraits or Lorebook strips", needsRealClicks, async ({
  page,
  launch,
}) => {
  const engine = await launch();
  await openDashboard(page, engine);
  const gameId = await gameOf(page);

  seedStoryMessages(engine.dbPath, { gameId, totalMessages: 4, eventAtIndex: 3 });
  await bumpRevision(page, engine);

  await openStoryHistoryTab(page);

  const panel = page.locator('[data-part="story-history"]');
  await expect(panel.locator(".story-history-band").first()).toBeVisible();
  await expect(panel.locator(".story-history-marker-event")).toHaveCount(1);
  await expect(panel.locator(".story-history-state-header").first()).toContainText("Estate Dungeon");
  await expect(panel.locator(".story-history-state-header").first()).toContainText("Story start");
  await expect(panel.locator(".story-history-char-tag .story-history-char-dot").first()).toBeVisible();
  await expect(panel.locator(".story-history-state-characters img")).toHaveCount(0);
  await expect(panel.locator(".lore-diff-strip")).toHaveCount(0);
  await expect(panel.locator(".story-history-msg")).toHaveCount(4);
  await expect(panel.locator(".story-history-msg :is(button, input, textarea, [contenteditable])")).toHaveCount(0);
  await expect(panel.locator(".story-history-msg.is-input").first()).toContainText("Player Input");
  await expect(panel).not.toContainText("Persona Input");
  await expect(panel.locator(".story-history-msg.is-event")).toContainText("The Bell");
});

// [docs/specs/browser_story_history.md] SCENARIO: 2
test("paging forward and backward across more than 50 Messages updates page status and scrubber bracket", needsRealClicks, async ({
  page,
  launch,
}) => {
  const engine = await launch();
  await openDashboard(page, engine);
  const gameId = await gameOf(page);

  seedStoryMessages(engine.dbPath, { gameId, totalMessages: 55 });
  await bumpRevision(page, engine);

  await openStoryHistoryTab(page);

  const panel = page.locator('[data-part="story-history"]');
  await expect(panel.locator(".story-history-page-status").first()).toContainText("Page 1 of 2 (Messages #1–#50)");
  await expect(panel.locator(".story-history-page-prev").first()).toHaveAttribute("aria-disabled", "true");
  await expect(panel.locator(".story-history-page-next").first()).not.toHaveAttribute("aria-disabled", "true");
  await expect(panel.locator(".story-history-msg")).toHaveCount(50);

  await panel.locator(".story-history-page-next").first().click();

  await expect(panel.locator(".story-history-page-status").first()).toContainText("Page 2 of 2 (Messages #51–#55)");
  await expect(panel.locator(".story-history-page-next").first()).toHaveAttribute("aria-disabled", "true");
  await expect(panel.locator(".story-history-page-prev").first()).not.toHaveAttribute("aria-disabled", "true");
  await expect(panel.locator(".story-history-msg")).toHaveCount(5);
  await expect(panel.locator('.story-history-msg[data-msg-index="51"]')).toBeVisible();
  await expect(panel.locator(".story-history-state-header").first()).toContainText("Blackwood Estate");
  await expect(panel.locator(".story-history-state-header").first()).not.toContainText("Room changed");

  await panel.locator(".story-history-page-prev").last().click();

  await expect(panel.locator(".story-history-page-status").first()).toContainText("Page 1 of 2 (Messages #1–#50)");
  await expect(panel.locator('.story-history-msg[data-msg-index="1"]')).toBeVisible();
});

// [docs/specs/browser_story_history.md] SCENARIO: 3
test("clicking timeline track, Event marker, and Memory marker jumps pages and scrolls to target", needsLayout, async ({
  page,
  launch,
}) => {
  const engine = await launch();
  await openDashboard(page, engine);
  const gameId = await gameOf(page);

  seedStoryMessages(engine.dbPath, {
    gameId,
    totalMessages: 80,
    eventAtIndex: 62,
    memoryAtIndex: 74,
  });
  await bumpRevision(page, engine);

  await openStoryHistoryTab(page);

  const panel = page.locator('[data-part="story-history"]');
  await expect(panel.locator(".story-history-page-status").first()).toContainText("Page 1 of 2");

  await panel.locator('.story-history-marker-event[data-jump-index="62"]').click();
  await expect(panel.locator(".story-history-page-status").first()).toContainText("Page 2 of 2");
  const evCard = panel.locator('.story-history-msg[data-msg-index="62"]');
  await expect(evCard).toBeInViewport();
  await expect(evCard).toHaveClass(/is-highlighted/);

  await panel.locator('.story-history-marker-memory[data-jump-memory="74"]').click();
  const mwCard = panel.locator('.story-history-memory-card[data-mw-index="74"]');
  await expect(mwCard).toBeInViewport();
  await expect(mwCard).toHaveClass(/is-highlighted/);

  const track = panel.locator(".story-history-scrubber-track");
  const box = await track.boundingBox();
  expect(box).not.toBeNull();
  await page.mouse.click(box!.x + box!.width * 0.05, box!.y + box!.height / 2);
  await expect(panel.locator(".story-history-page-status").first()).toContainText("Page 1 of 2");
  await expect(panel.locator('.story-history-msg[data-msg-index="1"]')).toBeVisible();
});

// [docs/specs/browser_story_history.md] SCENARIO: 4
test("expanding a Story memory write card reveals entries, Card changes, and History-cut drop-offs and survives reloads", needsRealClicks, async ({
  page,
  launch,
}) => {
  const engine = await launch();
  await openDashboard(page, engine);
  const gameId = await gameOf(page);

  seedStoryMessages(engine.dbPath, { gameId, totalMessages: 6, memoryAtIndex: 5, includeCut: true });
  await bumpRevision(page, engine);

  await openStoryHistoryTab(page);

  const mwCard = page.locator('[data-part="story-history"] .story-history-memory-card[data-mw-index="5"]');
  await expect(mwCard).toBeVisible();
  await expect(mwCard).not.toHaveAttribute("open", "");

  await mwCard.locator("summary").click();
  await expect(mwCard).toHaveAttribute("open", "");
  await expect(mwCard).toContainText("Spoke in the dim dungeon.");
  await expect(mwCard).toContainText("Alec");
  await expect(mwCard).toContainText("Imprisoned.");
  await expect(mwCard).toContainText("Guarded closely.");
  await expect(mwCard).toContainText("Left History space:");
  await expect(mwCard).toContainText("#2–#3 (2 Messages)");
  await expect(mwCard).toContainText("missing_lore_key");

  await bumpRevision(page, engine);
  await askNow(page);
  await expect(mwCard).toHaveAttribute("open", "");
});

// [docs/specs/browser_story_history.md] SCENARIO: 5
test("quiet History-space divider marks first kept Message only when Messages left History space", async ({
  page,
  launch,
}) => {
  const engine = await launch();
  await openDashboard(page, engine);
  const gameId = await gameOf(page);

  await openStoryHistoryTab(page);
  const panel = page.locator('[data-part="story-history"]');
  await expect(panel.locator(".story-history-cutoff")).toHaveCount(0);

  seedStoryMessages(engine.dbPath, { gameId, totalMessages: 12, longProse: true });
  shrinkNarratorHistorySpace(engine.dbPath, 500);
  await bumpRevision(page, engine);
  await askNow(page);

  await expect(panel.locator(".story-history-cutoff")).toHaveCount(1);
  await expect(panel.locator(".story-history-cutoff")).toContainText("Narrator History space starts here");
});

// [docs/specs/browser_story_history.md] SCENARIO: 6
test("appending a new Message while reading an older page keeps the player on their current page", async ({
  page,
  launch,
}) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);
  const gameId = await gameOf(page);

  seedStoryMessages(engine.dbPath, { gameId, totalMessages: 55, memoryAtIndex: 10 });
  await bumpRevision(page, engine);

  await openStoryHistoryTab(page);
  const panel = page.locator('[data-part="story-history"]');
  await expect(panel.locator(".story-history-page-status").first()).toContainText("Page 1 of 2 (Messages #1–#50)");

  const mwCard = panel.locator('.story-history-memory-card[data-mw-index="10"]');
  await mwCard.locator("summary").click();
  await expect(mwCard).toHaveAttribute("open", "");

  const postRes = await page.request.post(engine.url + "/action", {
    form: { command: "wait quietly" },
    headers: { "X-Chronicler-Game": gameId },
  });
  expect(postRes.ok()).toBe(true);
  await waitUntilEngineIdle(page, engine);

  const loads = recordScreenLoads(page);
  await askNow(page);
  await expect.poll(() => loads.filter((l) => l.written.includes("story-history")).length).toBe(1);

  await expect(panel.locator(".story-history-page-status").first()).toContainText("Page 1 of 2 (Messages #1–#50)");
  await expect(panel.locator('.story-history-msg[data-msg-index="1"]')).toBeVisible();
  await expect(mwCard).toHaveAttribute("open", "");
});

// [docs/specs/browser_story_history.md] SCENARIO: 7
test("switching the active Game resets history_page back to page 1", async ({ page, launch }) => {
  const engine = await launch();
  await openDashboard(page, engine);
  const game1 = await gameOf(page);

  seedStoryMessages(engine.dbPath, { gameId: game1, totalMessages: 55 });
  await bumpRevision(page, engine);

  const createRes = await page.request.post(engine.url + "/games", {
    form: {
      world_key: "death_flag",
      persona_key: "leon_blackwood",
      display_name: "Second Story Game",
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
  const headerRes = await page.request.get(engine.url + "/screen?parts=header");
  const game2 = headerRes.headers()["x-game"];
  expect(game2).toBeTruthy();
  expect(game2).not.toBe(game1);

  const switch1 = await page.request.post(engine.url + `/games/${game1}/switch`);
  expect(switch1.ok()).toBe(true);
  await page.goto(engine.url + `/?game=${game1}`);
  await expect(page.locator("#status-display")).toHaveText("Ready");

  await openStoryHistoryTab(page);
  const panel = page.locator('[data-part="story-history"]');
  await panel.locator(".story-history-page-next").first().click();
  await expect(panel.locator(".story-history-page-status").first()).toContainText("Page 2 of 2");
  await expect.poll(() => page.evaluate(() => document.documentElement.dataset.historyPage)).toBe("2");

  await page.locator('[data-tab="games"]').click();
  await page.locator(`.games-list button[hx-post="/games/${game2}/switch"]`).click();
  await expect.poll(() => gameOf(page)).toBe(game2);
  await expect.poll(() => page.evaluate(() => document.documentElement.dataset.historyPage ?? "")).toBe("");

  await openStoryHistoryTab(page);
  await expect(panel.locator(".story-history-page-status").first()).toContainText("Page 1 of 1 (Messages #1–#1)");
});
