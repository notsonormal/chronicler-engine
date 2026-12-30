import { mkdirSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import type { Page } from "@playwright/test";
import { acceptDialogs } from "./support/dialogs";
import type { Engine } from "./support/engine";
import { expect, gameOf, openDashboard, sendAction, test, waitForScreen } from "./support/fixtures";
import {
  askNow,
  bumpRevision,
  bumpStoryRevision,
  GAME_TAB_PARTS,
  holdRoutes,
  holdScreenLoads,
  keepTheTimer,
  OTHER_SECTION_PARTS,
  pollUntilContainText,
  pollUntilReady,
  pollUntilVisible,
  recordScreenLoads,
  slowTheTimer,
  waitUntilEngineIdle,
} from "./support/screen";
import { needsRealClicks } from "./support/chromium";

async function addSecondConnection(page: Page, engine: Engine, name = "Second Connection"): Promise<void> {
  const res = await page.request.post(engine.url + "/connections/add", {
    form: {
      conn_name: name,
      conn_provider: "openrouter",
      conn_model: "openai/gpt-4o-mini",
    },
  });
  expect(res.ok()).toBe(true);
}

async function postActionAndWaitIdle(page: Page, engine: Engine, command: string): Promise<void> {
  const game = await gameOf(page);
  const sent = await page.request.post(engine.url + "/action", {
    form: { command },
    headers: { "X-Chronicler-Game": game },
  });
  expect(sent.ok()).toBe(true);
  await waitUntilEngineIdle(page, engine);
}

function writeBothModePreset(dataDir: string, folder: string, id: string, name: string, presetType: string): void {
  const dir = join(dataDir, "prompt_presets", folder);
  mkdirSync(dir, { recursive: true });
  writeFileSync(
    join(dir, `${id}.json`),
    JSON.stringify({
      id,
      name,
      preset_type: presetType,
      role: `Role for ${name}.`,
      instructions: `Instructions for ${name}.`,
      allowed_modes: ["novel", "interactive_fiction"],
      is_default: false,
    }),
  );
}

// [docs/specs/browser_screen.md] SCENARIO: 1
test("a change loads the visible screen with one request", async ({ page, launch }) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);
  const loads = recordScreenLoads(page);

  await postActionAndWaitIdle(page, engine, "look around");
  await expect.poll(() => loads.length).toBe(0);

  await askNow(page);

  await expect.poll(() => loads.length).toBe(1);
  expect(loads[0].asked).toEqual(GAME_TAB_PARTS);
  await expect.poll(() => [...loads[0].written].sort()).toEqual([...GAME_TAB_PARTS].sort());
  await expect(page.locator("#story-log")).toContainText("look around");
  expect(loads, "the change loaded the screen once").toHaveLength(1);
});

// [docs/specs/browser_screen.md] SCENARIO: 2
test("an unchanged answer loads nothing", async ({ page, launch }) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);

  const loads = recordScreenLoads(page);
  let changesCount = 0;
  page.on("requestfinished", (req) => {
    if (new URL(req.url()).pathname === "/changes") changesCount += 1;
  });

  await askNow(page);

  await expect.poll(() => changesCount, "the page asked /changes").toBe(1);
  expect(loads, "no GET /screen was sent when revision did not move").toHaveLength(0);
});

// [docs/specs/browser_screen.md] SCENARIO: 3
test("a new server id loads the screen", async ({ page, launch }) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);
  const loads = recordScreenLoads(page);

  await page.route("**/changes*", async (route) => {
    const response = await route.fetch();
    const data = await response.json();
    await route.fulfill({
      response,
      contentType: "application/json",
      body: JSON.stringify({ server: "server-2", revision: data.revision }),
    });
  });
  await page.route("**/screen?*", async (route) => {
    const url = new URL(route.request().url());
    url.searchParams.delete("story_token");
    const response = await route.fetch({ url: url.toString() });
    const stamp = response.headers()["x-revision"] ?? ":1";
    const rev = stamp.slice(stamp.lastIndexOf(":") + 1);
    await route.fulfill({
      response,
      headers: { ...response.headers(), "x-revision": `server-2:${rev}` },
    });
  });

  await askNow(page);

  await expect.poll(() => loads.length).toBe(1);
  await expect.poll(() => [...loads[0].written].sort()).toEqual([...GAME_TAB_PARTS].sort());
  const server = await page.evaluate(() => document.documentElement.dataset.revision?.split(":")[0]);
  expect(server).toBe("server-2");
});

// [docs/specs/browser_screen.md] SCENARIO: 4
test("switching this tab's Game loads the new Game, updates the address, and names it", async ({ page, launch }) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);
  const firstGame = await gameOf(page);
  expect(firstGame).not.toBe("");

  const secondGame = await createExtraGame(page, engine, "Second Game");
  await askNow(page);

  await page.locator('[data-tab="games"]').click();
  await expect(page.locator(`.games-list button[hx-post="/games/${secondGame}/switch"]`)).toBeVisible();
  const loads = recordScreenLoads(page);
  await page.locator(`.games-list button[hx-post="/games/${secondGame}/switch"]`).click();

  await expect.poll(() => loads.length).toBe(1);
  await expect.poll(() => [...loads[0].written].sort()).toEqual([...GAME_TAB_PARTS].sort());
  await expect.poll(() => gameOf(page)).toBe(secondGame);
  expect(new URL(page.url()).searchParams.get("game")).toBe(secondGame);
});

// [docs/specs/browser_screen.md] SCENARIO: 5
test("a network error shows the Unreachable banner, and any answer clears it", async ({ page, launch }) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);

  const abortChanges = (route: import("@playwright/test").Route) => route.abort("failed");
  await page.route("**/changes*", abortChanges);

  await askNow(page);

  const banner = page.locator("#failure-banner");
  await expect(banner).toBeVisible();
  await expect(banner).toHaveAttribute("role", "alert");
  await expect(page.locator("#failure-banner-unreachable")).toContainText("The engine is unreachable");

  await page.unroute("**/changes*", abortChanges);
  await askNow(page);

  await expect(banner).toBeHidden();
  await expect(page.locator("#failure-banner-unreachable")).toHaveText("");
});

// [docs/specs/browser_screen.md] SCENARIO: 6
test("a non-2xx answer of the ask shows in the screen error, and a good ask clears it", async ({ page, launch }) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);

  const failChanges = (route: import("@playwright/test").Route) =>
    route.fulfill({ status: 500, body: "changes error" });
  await page.route("**/changes*", failChanges);

  await askNow(page);

  await expect(page.locator("#notice")).toBeVisible();
  await expect(page.locator("#notice")).toContainText("GET /changes answered 500");
  await expect(page.locator("#failure-banner")).toBeHidden();

  await page.unroute("**/changes*", failChanges);
  await askNow(page);

  await expect(page.locator("#notice")).toBeHidden();
});

// [docs/specs/browser_screen.md] SCENARIO: 7
test("a hidden page does not ask", async ({ page, launch }) => {
  const engine = await launch();
  await keepTheTimer(page);
  await page.clock.install();
  await page.goto(engine.url);
  await expect.poll(() => page.evaluate(() => document.documentElement.dataset.revision ?? "")).not.toBe("");

  await page.evaluate(() => {
    Object.defineProperty(document, "visibilityState", {
      configurable: true,
      get: () => "hidden",
    });
  });

  let asks = 0;
  page.on("request", (req) => {
    if (new URL(req.url()).pathname === "/changes") asks += 1;
  });

  await page.clock.runFor(5_000);
  expect(asks, "a hidden page must not ask across timer ticks").toBe(0);

  await page.evaluate(() => {
    Object.defineProperty(document, "visibilityState", {
      configurable: true,
      get: () => "visible",
    });
  });

  await page.clock.runFor(1_000);
  await expect.poll(() => asks).toBeGreaterThan(0);
});

// [docs/specs/browser_screen.md] SCENARIO: 8
test("a page that becomes visible asks at once", async ({ page, launch }) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);

  await page.evaluate(() => {
    Object.defineProperty(document, "visibilityState", {
      configurable: true,
      get: () => "hidden",
    });
  });

  await bumpStoryRevision(page, engine);
  const loads = recordScreenLoads(page);
  let asks = 0;
  page.on("request", (req) => {
    if (new URL(req.url()).pathname === "/changes") asks += 1;
  });

  await page.evaluate(() => {
    Object.defineProperty(document, "visibilityState", {
      configurable: true,
      get: () => "visible",
    });
    document.dispatchEvent(new Event("visibilitychange"));
  });

  await expect.poll(() => asks).toBe(1);
  await expect.poll(() => loads.length).toBe(1);
  await expect.poll(() => [...loads[0].written].sort()).toEqual([...GAME_TAB_PARTS].sort());
});

// [docs/specs/browser_screen.md] SCENARIO: 9
test("a load skips the entry in edit and shows the rest of the log", async ({ page, launch }) => {
  const engine = await launch({
    narration: [
      { text: "First narration during edit." },
      { text: "Second narration during edit." },
      { text: "Third narration during edit." },
    ],
  });
  await slowTheTimer(page);
  await openDashboard(page, engine);

  await page.locator(".log-entry.narration .edit-btn").first().click();
  const textarea = page.locator("#edit-textarea");
  await textarea.fill("typed into the edit");
  await textarea.focus();
  await page.evaluate(() => {
    (window as unknown as { __editTextarea: HTMLElement }).__editTextarea = document.getElementById("edit-textarea")!;
  });

  const loads = recordScreenLoads(page);
  for (const cmd of ["step one", "step two", "step three"]) {
    await postActionAndWaitIdle(page, engine, cmd);
    await askNow(page);
  }

  await expect.poll(() => loads.filter((l) => l.written.includes("story-log")).length).toBe(3);
  const intact = await page.evaluate(() => {
    const ta = document.getElementById("edit-textarea") as HTMLTextAreaElement | null;
    if (!ta) return "textarea gone";
    if (ta !== (window as unknown as { __editTextarea: HTMLElement }).__editTextarea) return "new textarea element";
    if (ta.value !== "typed into the edit") return "text changed: " + ta.value;
    if (document.activeElement !== ta) return "lost focus";
    return "";
  });
  expect(intact).toBe("");
  await expect(page.locator("#story-log")).toContainText("Third narration during edit.");

  await page.evaluate(() => (window as unknown as { cancelEdit(): void }).cancelEdit());
  await expect(page.locator("#edit-textarea")).toHaveCount(0);
});

// [docs/specs/browser_screen.md] SCENARIO: 10
test("a load that was in flight when an edit began skips the entry in edit", async ({ page, launch }) => {
  const engine = await launch({ narration: [{ text: "Narration from in-flight load." }] });
  await slowTheTimer(page);
  await openDashboard(page, engine);

  await postActionAndWaitIdle(page, engine, "look closely");

  const held = holdScreenLoads(page, { times: 1 });
  await held.start();
  const loads = recordScreenLoads(page);
  const askPromise = askNow(page);
  await held.waitForHeld();

  await page.locator(".log-entry.narration .edit-btn").first().click();
  await page.locator("#edit-textarea").fill("typed into the edit");
  await page.locator("#edit-textarea").focus();
  await page.evaluate(() => {
    (window as unknown as { __editTextarea: HTMLElement }).__editTextarea = document.getElementById("edit-textarea")!;
  });

  await held.release();
  await askPromise;

  await expect.poll(() => loads.filter((l) => l.written.includes("story-log")).length).toBe(1);
  const intact = await page.evaluate(() => {
    const ta = document.getElementById("edit-textarea") as HTMLTextAreaElement | null;
    if (!ta) return "textarea gone";
    if (ta !== (window as unknown as { __editTextarea: HTMLElement }).__editTextarea) return "new textarea element";
    if (ta.value !== "typed into the edit") return "text changed";
    if (document.activeElement !== ta) return "lost focus";
    return "";
  });
  expect(intact).toBe("");
  await expect(page.locator("#story-log")).toContainText("Narration from in-flight load.");
});

// [docs/specs/browser_screen.md] SCENARIO: 11
test("focus moves to a surviving row when a load removes the focused node", async ({ page, launch }) => {
  const engine = await launch({ narration: [{ text: "Newest entry to remove." }] });
  await slowTheTimer(page);
  await openDashboard(page, engine);

  await postActionAndWaitIdle(page, engine, "look around");
  await askNow(page);
  await expect(page.locator("#story-log")).toContainText("Newest entry to remove.");

  const entries = page.locator("#story-log .log-entry[data-id]");
  const count = await entries.count();
  expect(count).toBeGreaterThanOrEqual(2);
  const newestId = await entries.nth(count - 1).getAttribute("data-id");
  const survivingId = await entries.nth(count - 2).getAttribute("data-id");

  await entries.nth(count - 1).locator(".edit-btn").focus();
  await expect(entries.nth(count - 1).locator(".edit-btn")).toBeFocused();

  const game = await gameOf(page);
  const del = await page.request.post(engine.url + "/history/delete", {
    form: { message: newestId! },
    headers: { "X-Chronicler-Game": game },
  });
  expect(del.ok()).toBe(true);

  await askNow(page);

  await expect(page.locator(`#entry-${newestId}`)).toHaveCount(0);
  const focusedEntryId = await page.evaluate(() => {
    const active = document.activeElement;
    const entry = active && active.closest ? active.closest("#story-log .log-entry[data-id]") : null;
    return entry ? entry.getAttribute("data-id") : "";
  });
  expect(focusedEntryId).toBe(survivingId);
});

// [docs/specs/browser_screen.md] SCENARIO: 12
test("a load keeps the engaged state of each part", async ({ page, launch }) => {
  const engine = await launch({
    options: [
      { text: "<Option>Examine the letter</Option><Option>Leave the hall</Option>" },
      { status: 500, body: "options failed" },
      { status: 500, body: "options failed" },
    ],
    quantifier: [
      { status: 500, body: "quantifier failed" },
      { status: 500, body: "quantifier failed" },
    ],
    narration: [{ status: 500, body: "narration failed" }],
  });
  await slowTheTimer(page);
  await openDashboard(page, engine);

  const loads = recordScreenLoads(page);
  async function assertSurvivesTwoMoves(
    partName: string,
    check: () => Promise<string>,
    bump: (p: Page, e: Engine) => Promise<void> = bumpRevision,
  ): Promise<void> {
    const start = loads.length;
    for (let move = 1; move <= 2; move += 1) {
      await bump(page, engine);
      await askNow(page);
      expect(await check(), `${partName} after move ${move}`).toBe("");
    }
    await expect.poll(() => loads.slice(start).filter((l) => l.written.includes(partName)).length).toBe(2);
  }

  await page.evaluate(() => {
    (window as unknown as { __headerNode: Element }).__headerNode = document.querySelector("#header > *")!;
  });
  await assertSurvivesTwoMoves("header", () =>
    page.evaluate(() =>
      document.querySelector("#header > *") === (window as unknown as { __headerNode: Element }).__headerNode
        ? ""
        : "header node replaced",
    ),
  );

  await page.locator(".log-entry.narration .edit-btn").first().click();
  await page.locator("#edit-textarea").fill("typed into the edit");
  await page.locator("#edit-textarea").focus();
  await page.evaluate(() => {
    (window as unknown as { __editTa: HTMLElement }).__editTa = document.getElementById("edit-textarea")!;
  });
  await assertSurvivesTwoMoves(
    "story-log",
    () =>
      page.evaluate(() => {
        const ta = document.getElementById("edit-textarea") as HTMLTextAreaElement | null;
        if (!ta || ta !== (window as unknown as { __editTa: HTMLElement }).__editTa) return "textarea replaced";
        if (ta.value !== "typed into the edit") return "text lost";
        return document.activeElement === ta ? "" : "focus lost";
      }),
    bumpStoryRevision,
  );
  await page.evaluate(() => (window as unknown as { cancelEdit(): void }).cancelEdit());
  // The cancel asks for a load of every part, which the count below must not take in.
  await expect(page.locator("html")).not.toHaveAttribute("data-screen-busy", "");

  const hasSelection = await page.evaluate(() => {
    const label = document.querySelector(".visual-sidebar .image-label");
    if (!label) return false;
    const range = document.createRange();
    range.selectNodeContents(label);
    const sel = window.getSelection()!;
    sel.removeAllRanges();
    sel.addRange(range);
    (window as unknown as { __sidebarLabel: Element }).__sidebarLabel = label;
    return sel.toString() !== "";
  });
  expect(hasSelection, "visual-sidebar has character label to select").toBe(true);
  await assertSurvivesTwoMoves("visual-sidebar", () =>
    page.evaluate(() => {
      const label = document.querySelector(".visual-sidebar .image-label");
      if (label !== (window as unknown as { __sidebarLabel: Element }).__sidebarLabel) return "label replaced";
      return window.getSelection()!.toString() === label!.textContent ? "" : "selection lost";
    }),
  );

  await sendAction(page, "/options");
  await pollUntilVisible(page, page.locator("#options-dock .option-btn").first());
  await pollUntilReady(page);
  await page.evaluate(() => {
    const btn = document.querySelector("#options-dock .option-btn") as HTMLElement;
    btn.focus();
    (window as unknown as { __optionBtn: Element }).__optionBtn = btn;
  });
  await assertSurvivesTwoMoves("options-dock", () =>
    page.evaluate(() => {
      const btn = document.querySelector("#options-dock .option-btn");
      if (btn !== (window as unknown as { __optionBtn: Element }).__optionBtn) return "option replaced";
      return document.activeElement === btn ? "" : "option focus lost";
    }),
  );

  await sendAction(page, "/options");
  await pollUntilVisible(page, page.locator("#options-dock details"));
  await pollUntilReady(page);
  await page.evaluate(() => {
    const details = document.querySelector("#options-dock details") as HTMLDetailsElement;
    details.open = true;
    (window as unknown as { __optDetails: Element }).__optDetails = details;
  });
  await assertSurvivesTwoMoves("options-dock", () =>
    page.evaluate(() => {
      const details = document.querySelector("#options-dock details") as HTMLDetailsElement | null;
      if (!details || details !== (window as unknown as { __optDetails: Element }).__optDetails) return "details replaced";
      return details.open ? "" : "details closed";
    }),
  );

  await sendAction(page, "look around");
  await pollUntilVisible(page, page.locator("#status-display .error-details-toggle"));
  await pollUntilVisible(page, page.locator("#failure-banner-degraded .error-details-toggle"));

  await page.locator("#status-display .error-details-toggle").click();
  await page.evaluate(() => {
    (window as unknown as { __statusPopover: Element }).__statusPopover = document.querySelector(
      "#status-display .error-detail-popover",
    )!;
  });
  await assertSurvivesTwoMoves("status-display", () =>
    page.evaluate(() => {
      const pop = document.querySelector("#status-display .error-detail-popover") as HTMLElement | null;
      if (!pop || pop !== (window as unknown as { __statusPopover: Element }).__statusPopover) return "popover replaced";
      return pop.hidden ? "popover closed" : "";
    }),
  );

  await page.locator('[data-tab="llm-messages"]').click();
  await expect(page.locator(".llm-message-open").first()).toBeVisible();
  await page.evaluate(() => {
    const open = document.querySelector(".llm-message-open") as HTMLElement;
    open.focus();
    (window as unknown as { __llmOpen: Element }).__llmOpen = open;
  });
  await assertSurvivesTwoMoves("llm-messages", () =>
    page.evaluate(() => {
      const open = document.querySelector(".llm-message-open");
      if (open !== (window as unknown as { __llmOpen: Element }).__llmOpen) return "open button replaced";
      return document.activeElement === open ? "" : "focus moved";
    }),
  );

  await page.locator("#failure-banner-degraded .error-details-toggle").click();
  await page.locator("#failure-banner-degraded .error-details-toggle").focus();
  await page.evaluate(() => {
    (window as unknown as { __bannerToggle: Element; __bannerPopover: Element }).__bannerToggle =
      document.querySelector("#failure-banner-degraded .error-details-toggle")!;
    (window as unknown as { __bannerPopover: Element }).__bannerPopover =
      document.getElementById("failure-banner-popover")!;
  });
  await assertSurvivesTwoMoves("failure-banner", () =>
    page.evaluate(() => {
      const toggle = document.querySelector("#failure-banner-degraded .error-details-toggle");
      const popover = document.getElementById("failure-banner-popover") as HTMLElement | null;
      const w = window as unknown as { __bannerToggle: Element; __bannerPopover: Element };
      if (toggle !== w.__bannerToggle) return "toggle replaced";
      if (popover !== w.__bannerPopover) return "popover replaced";
      if (!popover || popover.hidden) return "popover closed";
      if (toggle!.getAttribute("aria-expanded") !== "true") return "aria-expanded lost";
      if (!popover.style.left) return "popover position lost";
      return document.activeElement === toggle ? "" : "toggle focus lost";
    }),
  );

  await page.locator('[data-tab="settings"]').click();
  await expect(page.locator("#subtab-text-check")).toBeVisible();
  await page.locator("#subtab-text-check").click();
  await page.evaluate(() => {
    (window as unknown as { __subtab: Element; __textPanel: Element }).__subtab =
      document.getElementById("subtab-text-check")!;
    (window as unknown as { __textPanel: Element }).__textPanel =
      document.getElementById("settings-text-check")!;
  });
  await assertSurvivesTwoMoves("settings", () =>
    page.evaluate(() => {
      const tab = document.getElementById("subtab-text-check");
      const panel = document.getElementById("settings-text-check") as HTMLElement | null;
      const w = window as unknown as { __subtab: Element; __textPanel: Element };
      if (tab !== w.__subtab) return "subtab replaced";
      if (panel !== w.__textPanel) return "panel replaced";
      if (tab!.getAttribute("aria-selected") !== "true") return "aria-selected lost";
      if (panel!.hidden) return "text-check panel hidden";
      return (document.getElementById("settings-connections") as HTMLElement).hidden ? "" : "connections panel shown";
    }),
  );
});

// [docs/specs/browser_screen.md] SCENARIO: 13
test("at page start the screen of the Game tab loads exactly once", async ({ page, launch }) => {
  const engine = await launch();
  await slowTheTimer(page);
  const loads = recordScreenLoads(page);

  await page.goto(engine.url);
  await waitForScreen(page);
  await page.waitForLoadState("networkidle");

  expect(loads, "the page asked once, with the timer ten minutes away").toHaveLength(1);
  expect(loads[0].asked).toEqual(GAME_TAB_PARTS);
  await expect.poll(() => [...loads[0].written].sort()).toEqual([...GAME_TAB_PARTS].sort());
  for (const part of OTHER_SECTION_PARTS) {
    const holds = await page.locator(`[data-part="${part}"]`).evaluate((element) => element.childNodes.length);
    expect(holds, `${part} holds no content while its tab is closed`).toBe(0);
  }
});

// [docs/specs/browser_screen.md] SCENARIO: 14
test("a request asks at once when it ends", needsRealClicks, async ({ page, launch }) => {
  const engine = await launch({
    narration: [
      { text: "Slow generation.", delay_ms: 60_000 },
      { text: "Second entry to delete." },
      { text: "Entry for retry failure." },
    ],
  });
  await slowTheTimer(page);
  await openDashboard(page, engine);

  let asks = 0;
  page.on("requestfinished", (req) => {
    if (new URL(req.url()).pathname === "/changes") asks += 1;
  });

  await sendAction(page, "slow move");
  await expect(page.locator("#stop-btn")).toBeVisible();
  const asksBeforeStop = asks;
  await page.locator("#stop-btn").click();
  await expect.poll(() => asks).toBeGreaterThan(asksBeforeStop);
  await expect(page.locator("#status-display")).toHaveText("Ready");

  await sendAction(page, "entry to delete");
  await pollUntilContainText(page, page.locator("#story-log"), "Second entry to delete.");
  await pollUntilReady(page);
  const entryCountBefore = await page.locator("#story-log .log-entry[data-id]").count();
  await acceptDialogs(page);
  const asksBeforeDelete = asks;
  await page.locator("#story-log .log-entry[data-id] .delete-btn").last().click();
  await expect.poll(() => asks).toBeGreaterThan(asksBeforeDelete);
  await expect(page.locator("#story-log .log-entry[data-id]")).toHaveCount(entryCountBefore - 1);

  await sendAction(page, "for retry");
  await pollUntilContainText(page, page.locator("#story-log"), "Entry for retry failure.");
  await pollUntilReady(page);

  await page.route("**/swipe/new", (route) => route.fulfill({ status: 500, body: "Retry failed." }), { times: 1 });
  const loads = recordScreenLoads(page);
  const asksBeforeFail = asks;
  await page.locator('#story-log .swipe-btn[hx-post="/swipe/new"]').click();
  await expect.poll(() => asks).toBeGreaterThan(asksBeforeFail);
  await expect.poll(() => loads.length).toBe(1);
});

// [docs/specs/browser_screen.md] SCENARIO: 15
test("a tab change empties the closing tab and loads the opening tab once", async ({ page, launch }) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);

  const loads = recordScreenLoads(page);
  await page.locator('[data-tab="games"]').click();
  await expect(page.locator("#games-tab .games-section").first()).toBeVisible();

  await expect.poll(() => loads.length).toBe(1);
  expect(loads[0].asked).toEqual(["header", "failure-banner", "games"]);
  await expect.poll(() => loads[0].written).toEqual(["header", "failure-banner", "games"]);
  for (const part of ["story-log", "visual-sidebar", "options-dock", "status-display"]) {
    const childCount = await page.locator(`[data-part="${part}"]`).evaluate((el) => el.childNodes.length);
    expect(childCount, `${part} holds no content while Game tab is closed`).toBe(0);
  }

  await bumpRevision(page, engine);
  await askNow(page);
  await expect.poll(() => loads.length).toBe(2);
  expect(loads.filter((l) => l.asked.includes("story-log"))).toHaveLength(0);

  await page.locator('[data-tab="game"]').click();
  await expect(page.locator("#story-log .log-entry[data-id]").first()).toBeVisible();
  await expect.poll(() => loads.filter((l) => l.written.includes("story-log")).length).toBe(1);
  const gamesChildren = await page.locator('[data-part="games"]').evaluate((el) => el.childNodes.length);
  expect(gamesChildren).toBe(0);
});

// [docs/specs/browser_screen.md] SCENARIO: 16
test("an error or refusal keeps the dialog open with its draft", async ({ page, launch }) => {
  const engine = await launch(undefined, {
    prepareData(dataDir) {
      writeBothModePreset(dataDir, "quantifier", "quantifier_both", "Both Quantifier", "Quantifier");
    },
  });
  await slowTheTimer(page);
  await openDashboard(page, engine);
  const id = await gameOf(page);

  await page.locator('[data-tab="games"]').click();
  await page.locator(`#game-rename-open-${id}`).click();
  await expect(page.locator("#edit-dialog .game-settings-form form")).toBeVisible();

  const form = page.locator("#edit-dialog .game-settings-form form");
  await form.locator('input[name="display_name"]').fill("Draft Game Name");
  await form.locator('select[name="narrator_mode"]').selectOption("interactive_fiction");
  await form.locator('select[name="narrative_perspective"]').selectOption("third");
  await form.locator("details.game-settings-advanced summary").click();
  await form.locator('select[name="quantifier_preset_id"]').selectOption("quantifier_both");
  await form.locator('select[name="options_preset_id"]').selectOption("options_roadway_domains");
  await form.locator('input[name="display_name"]').focus();
  await page.evaluate(() => {
    const f = document.querySelector("#edit-dialog .game-settings-form form") as HTMLFormElement;
    (window as unknown as { __gsForm: HTMLFormElement; __gsFocus: Element | null }).__gsForm = f;
    (window as unknown as { __gsFocus: Element | null }).__gsFocus = document.activeElement;
  });

  const failSave = (route: import("@playwright/test").Route) =>
    route.fulfill({ status: 500, body: "The Game settings were not saved.\nDisk full." });
  await page.route(`**/games/${id}/settings`, failSave);
  await form.evaluate((f: HTMLFormElement) => f.requestSubmit());

  await expect(page.locator("#notice")).toBeVisible();
  await expect(page.locator("#notice .error-disclosure-text")).toHaveText("The Game settings were not saved.");
  await expect(page.locator("#edit-dialog-status")).toHaveText("The Game settings were not saved.");
  const keptAfter500 = await page.evaluate(() => {
    const f = document.querySelector("#edit-dialog .game-settings-form form") as HTMLFormElement | null;
    const w = window as unknown as { __gsForm: HTMLFormElement; __gsFocus: Element | null };
    if (!document.getElementById("edit-dialog")?.hasAttribute("open")) return "dialog closed";
    if (f !== w.__gsForm) return "form replaced";
    if (document.activeElement !== w.__gsFocus) return "focus moved";
    if ((f.elements.namedItem("display_name") as HTMLInputElement).value !== "Draft Game Name") return "name lost";
    if ((f.elements.namedItem("narrator_mode") as HTMLSelectElement).value !== "interactive_fiction") return "mode lost";
    if ((f.elements.namedItem("narrative_perspective") as HTMLSelectElement).value !== "third") return "perspective lost";
    if ((f.elements.namedItem("quantifier_preset_id") as HTMLSelectElement).value !== "quantifier_both")
      return "quantifier preset lost";
    if ((f.elements.namedItem("options_preset_id") as HTMLSelectElement).value !== "options_roadway_domains")
      return "options preset lost";
    return "";
  });
  expect(keptAfter500).toBe("");

  await page.unroute(`**/games/${id}/settings`, failSave);
  await page.route(
    `**/games/${id}/settings`,
    (route) =>
      route.fulfill({
        status: 409,
        body: "The Game is busy, so the Game settings were not saved.\nStill thinking.",
      }),
    { times: 1 },
  );
  await form.evaluate((f: HTMLFormElement) => f.requestSubmit());
  await expect(page.locator("#notice .error-disclosure-text")).toHaveText(
    "The Game is busy, so the Game settings were not saved.",
  );
  await expect(page.locator("#edit-dialog-status")).toHaveText(
    "The Game is busy, so the Game settings were not saved.",
  );
  await expect(form.locator('input[name="display_name"]')).toHaveValue("Draft Game Name");
  await page.locator("#edit-dialog [data-close-dialog]").click();
  await expect(page.locator("#edit-dialog")).toBeHidden();

  await page.route("**/prompt-presets", (route) =>
    route.fulfill({ status: 400, body: "Invalid preset type." }),
  );

  await page.locator('[data-tab="prompt-presets"]').click();
  await page.locator("#preset-add-open-system").click();
  await expect(page.locator("#edit-dialog .preset-add-form")).toBeVisible();
  await page.locator('#edit-dialog .preset-add-form input[name="name"]').fill("Bad Type");
  await page.evaluate(() => {
    (window as unknown as { __presetAddForm: HTMLFormElement }).__presetAddForm = document.querySelector(
      "#edit-dialog .preset-add-form form",
    ) as HTMLFormElement;
  });
  await page.locator('#edit-dialog .preset-add-form button[type="submit"]').click();

  const inlineSlot = page.locator('#edit-dialog form [data-error-slot="preset-add-system"]');
  await expect(inlineSlot).toBeVisible();
  await expect(inlineSlot).toContainText("Invalid preset type.");
  await expect(page.locator("#notice")).toBeHidden();
  await expect(page.locator("#edit-dialog-status")).toHaveText("");
  const keptPreset = await page.evaluate(() => {
    const now = document.querySelector("#edit-dialog .preset-add-form form") as HTMLFormElement | null;
    return (
      document.getElementById("edit-dialog")?.hasAttribute("open") &&
      now === (window as unknown as { __presetAddForm: HTMLFormElement }).__presetAddForm &&
      (now.querySelector('input[name="name"]') as HTMLInputElement).value === "Bad Type"
    );
  });
  expect(keptPreset).toBe(true);
});

// [docs/specs/browser_screen.md] SCENARIO: 17
test("a control that saves on change goes back to its rendered value when the save fails", async ({
  page,
  launch,
}) => {
  const engine = await launch();
  await slowTheTimer(page);
  await addSecondConnection(page, engine);
  await openDashboard(page, engine);

  await page.locator('[data-tab="settings"]').click();
  await expect(page.locator("#role-select-quantifier")).toBeVisible();

  const stored = await page.locator("#role-select-quantifier").inputValue();
  const other = await page.evaluate(() => {
    const sel = document.getElementById("role-select-quantifier") as HTMLSelectElement;
    return Array.from(sel.options).find((o) => o.value !== sel.value)!.value;
  });

  await page.route("**/connections/set-quantifier", (route) =>
    route.fulfill({ status: 500, body: "The Quantifier was not changed.\nSave failed." }),
  );

  await page.locator("#role-select-quantifier").selectOption(other);

  await expect(page.locator("#notice")).toBeVisible();
  await expect(page.locator("#notice .error-disclosure-text")).toHaveText("The Quantifier was not changed.");
  await expect(page.locator("#role-select-quantifier")).toHaveValue(stored);
});

// [docs/specs/browser_screen.md] SCENARIO: 18
test("a load keeps the notice of a request", async ({ page, launch }) => {
  const engine = await launch();
  await slowTheTimer(page);
  await addSecondConnection(page, engine);
  await openDashboard(page, engine);

  await page.locator('[data-tab="settings"]').click();
  await expect(page.locator("#role-select-quantifier")).toBeVisible();

  const other = await page.evaluate(() => {
    const sel = document.getElementById("role-select-quantifier") as HTMLSelectElement;
    return Array.from(sel.options).find((o) => o.value !== sel.value)!.value;
  });

  await page.route(
    "**/connections/set-quantifier",
    (route) => route.fulfill({ status: 500, body: "The Quantifier was not changed.\nSave failed." }),
    { times: 1 },
  );
  await page.locator("#role-select-quantifier").selectOption(other);
  await expect(page.locator("#notice .error-disclosure-text")).toHaveText("The Quantifier was not changed.");
  const noticeBefore = await page.locator("#notice .notice-report").innerHTML();
  // The page asks for the screen after the failed request. A load of that ask that is still on
  // its way is not recorded below, and it can carry the change that the next load has to bring.
  await expect(page.locator("html")).not.toHaveAttribute("data-screen-busy", "");

  const loads = recordScreenLoads(page);
  await bumpRevision(page, engine);
  await askNow(page);

  await expect.poll(() => loads.filter((l) => l.written.includes("settings")).length).toBe(1);
  await expect(page.locator("#notice")).toBeVisible();
  expect(await page.locator("#notice .notice-report").innerHTML()).toBe(noticeBefore);

  await page.locator("#role-select-quantifier").selectOption(other);
  await expect(page.locator("#notice")).toBeHidden();
});

// [docs/specs/browser_screen.md] SCENARIO: 19
test("a preset form in the dialog survives a Prompt Presets load, and Cancel sends no request", async ({
  page,
  launch,
}) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);

  const created = await page.request.post(`${engine.url}/prompt-presets`, {
    form: { preset_type: "system", name: "Custom Ref", role: "Write." },
  });
  expect(created.status()).toBe(200);

  await page.locator('[data-tab="prompt-presets"]').click();
  const card = page.locator(".preset-card", { hasText: "Custom Ref" });
  await expect(card).toBeVisible();
  const cardId = await card.getAttribute("id");
  const presetId = cardId!.replace(/^preset-card-/, "");

  await page.locator(`#preset-edit-open-${presetId}`).click();
  const nameInput = page.locator(`#edit-name-${presetId}`);
  await expect(nameInput).toBeVisible();

  await nameInput.fill("A typed preset name");
  await nameInput.focus();
  await page.evaluate((inputId) => {
    (window as unknown as { __presetForm: Element; __presetInput: Element }).__presetForm =
      document.querySelector("#edit-dialog .preset-form")!;
    (window as unknown as { __presetInput: Element }).__presetInput =
      document.getElementById(inputId)!;
  }, `edit-name-${presetId}`);

  const loads = recordScreenLoads(page);
  await bumpRevision(page, engine);
  await askNow(page);

  await expect.poll(() => loads.filter((l) => l.written.includes("prompt-presets")).length).toBe(1);
  const intact = await page.evaluate((inputId) => {
    const form = document.querySelector("#edit-dialog .preset-form");
    const input = document.getElementById(inputId) as HTMLInputElement | null;
    const w = window as unknown as { __presetForm: Element; __presetInput: Element };
    if (!document.getElementById("edit-dialog")?.hasAttribute("open")) return "dialog closed";
    if (form !== w.__presetForm) return "form replaced";
    if (input !== w.__presetInput) return "input replaced";
    if (input.value !== "A typed preset name") return "name lost";
    return document.activeElement === input ? "" : "focus lost";
  }, `edit-name-${presetId}`);
  expect(intact).toBe("");

  let cancelRequests = 0;
  page.on("request", () => {
    cancelRequests += 1;
  });
  await page.locator("#edit-dialog [data-close-dialog]").click();
  await expect(page.locator("#edit-dialog")).toBeHidden();
  await expect.poll(() => cancelRequests, "Cancel sent no request").toBe(0);
});

// [docs/specs/browser_screen.md] SCENARIO: 20
test("a load skips a select whose request is in flight", async ({ page, launch }) => {
  const engine = await launch();
  await slowTheTimer(page);
  await addSecondConnection(page, engine);
  await openDashboard(page, engine);

  await page.locator('[data-tab="settings"]').click();
  await expect(page.locator("#role-select-quantifier")).toBeVisible();

  const stored = await page.locator("#role-select-quantifier").inputValue();
  const other = await page.evaluate(() => {
    const sel = document.getElementById("role-select-quantifier") as HTMLSelectElement;
    return Array.from(sel.options).find((o) => o.value !== sel.value)!.value;
  });

  const held = holdRoutes(page, "**/connections/set-quantifier");
  await held.start();
  await page.locator("#role-select-quantifier").selectOption(other);
  await held.waitForHeld();
  await expect(page.locator("#role-select-quantifier")).toHaveClass(/htmx-request/);

  const serverHtml = await (await page.request.get(engine.url + "/screen?parts=settings")).text();
  expect(serverHtml).toContain(`value="${stored}" selected`);

  const loads = recordScreenLoads(page);
  await bumpRevision(page, engine);
  await askNow(page);

  await expect.poll(() => loads.filter((l) => l.written.includes("settings")).length).toBe(1);
  await expect(page.locator("#role-select-quantifier")).toHaveValue(other);
  await expect(page.locator("#role-select-quantifier")).toHaveClass(/htmx-request/);

  const engineStamp = await (await page.request.get(engine.url + "/changes")).json();
  expect(await page.evaluate(() => document.documentElement.dataset.revision)).toBe(
    `${engineStamp.server}:${engineStamp.revision}`,
  );

  await held.release();
});

// [docs/specs/browser_screen.md] SCENARIO: 21
test("after the save, the next load sets the select to the server value", async ({ page, launch }) => {
  const engine = await launch();
  await slowTheTimer(page);
  await addSecondConnection(page, engine);
  await openDashboard(page, engine);

  await page.locator('[data-tab="settings"]').click();
  await expect(page.locator("#role-select-quantifier")).toBeVisible();

  const stored = await page.locator("#role-select-quantifier").inputValue();
  const other = await page.evaluate(() => {
    const sel = document.getElementById("role-select-quantifier") as HTMLSelectElement;
    return Array.from(sel.options).find((o) => o.value !== sel.value)!.value;
  });

  // Intercept save so it returns 200 while the engine keeps its stored value.
  const held = holdRoutes(page, "**/connections/set-quantifier", { times: 1 });
  await held.start();
  await page.locator("#role-select-quantifier").selectOption(other);
  await held.waitForHeld();
  await expect(page.locator("#role-select-quantifier")).toHaveClass(/htmx-request/);

  const engineStamp = await (await page.request.get(engine.url + "/changes")).json();
  held.setFulfill(200, "", { "x-revision": `${engineStamp.server}:${engineStamp.revision}` });

  const loads = recordScreenLoads(page);
  await held.release();

  await expect.poll(() => loads.filter((l) => l.written.includes("settings")).length).toBeGreaterThanOrEqual(1);
  await expect(page.locator("#role-select-quantifier")).not.toHaveClass(/htmx-request/);
  await expect(page.locator("#role-select-quantifier")).toHaveValue(stored);
});

// [docs/specs/browser_screen.md] SCENARIO: 22
test("no part of any tab holds a draft control", async ({ page, launch }) => {
  const engine = await launch({ options: [{ text: "<Option>Look around</Option><Option>Wait</Option>" }] });
  await slowTheTimer(page);
  await openDashboard(page, engine);
  await sendAction(page, "/options");
  await pollUntilVisible(page, page.locator("#options-dock .option-btn").first());
  await pollUntilReady(page);

  const implementedTabs = new Set(["game", "context", "story-history", "settings", "games", "llm-messages"]);
  for (const tab of ["game", "context", "story-history", "settings", "prompt-presets", "worlds", "games", "llm-messages"]) {
    await page.locator(`[data-tab="${tab}"]`).click();
    await expect(page.locator(`#${tab}-tab`)).toHaveClass(/active/);
    await expect
      .poll(() => page.evaluate(() => document.documentElement.hasAttribute("data-screen-busy")))
      .toBe(false);

    if (implementedTabs.has(tab)) {
      const allPartsPopulated = await page.evaluate((name) => {
        const parts = Array.from(
          document.querySelectorAll(`#${name}-tab [data-part]:not([hidden]):not([data-part="autoplay-controls"])`),
        );
        return parts.length > 0 && parts.every((part) => part.childNodes.length > 0);
      }, tab);
      expect(allPartsPopulated, `the parts of ${tab} are populated`).toBe(true);
    }

    const drafts = await page.evaluate((name) => {
      const controls = "input:not([type=hidden]):not([type=button]):not([type=submit]), textarea, select";
      const savesOnChange = (control: Element) =>
        control.matches('[hx-trigger="change"]') ||
        control.matches("[data-screen-filter]") ||
        !!control.closest('form[hx-trigger="change"]');
      return Array.from(document.querySelectorAll(`#${name}-tab [data-part]`))
        .flatMap((part) => Array.from(part.querySelectorAll(controls)))
        .filter((control) => !savesOnChange(control))
        .filter((control) => !(control as HTMLInputElement).disabled && !(control as HTMLInputElement).readOnly)
        .map((control) => control.outerHTML.slice(0, 120));
    }, tab);

    expect(drafts, `${tab} holds no draft controls inside a part`).toEqual([]);
  }
});

async function createExtraGame(page: Page, engine: Engine, displayName: string): Promise<string> {
  const res = await page.request.post(engine.url + "/games", {
    form: {
      world_key: "death_flag",
      persona_key: "leon_blackwood",
      display_name: displayName,
      narrator_mode: "novel",
      narrative_perspective: "second",
      narrative_tense: "past",
      system_preset_id: "system_default",
      quantifier_preset_id: "quantifier_default",
      impersonate_preset_id: "impersonate_default",
      options_preset_id: "options_default",
    },
  });
  expect(res.ok()).toBe(true);
  return res.headers()["x-game"] ?? "";
}

// [docs/specs/browser_screen.md] SCENARIO: 45
test("two tabs play two Games side by side with overlapping Jobs", async ({ page, context, launch }) => {
  const engine = await launch({
    narration: [
      { text: "Narration for one.", hold: true },
      { text: "Narration for two.", hold: true },
    ],
  });
  await openDashboard(page, engine);
  const g1 = await gameOf(page);
  const g2 = await createExtraGame(page, engine, "Tab Two Story");
  expect(g2).not.toBe(g1);

  const tab2 = await context.newPage();
  await tab2.goto(`${engine.url}/?game=${g2}`);
  await waitForScreen(tab2);
  expect(await gameOf(tab2)).toBe(g2);

  await sendAction(page, "action for one");
  await expect(page.locator('#story-log .log-entry[data-pending="input"]')).toContainText("action for one");
  await expect(page.locator("#send-control #stop-btn")).toBeVisible();

  await sendAction(tab2, "action for two");
  await expect(tab2.locator('#story-log .log-entry[data-pending="input"]')).toContainText("action for two");
  await expect(tab2.locator("#send-control #stop-btn")).toBeVisible();

  await expect(page.locator("#story-log")).not.toContainText("action for two");
  await expect(tab2.locator("#story-log")).not.toContainText("action for one");

  await engine.release("narration");
  await engine.release("narration");

  await pollUntilContainText(page, page.locator("#story-log"), "Narration for one.");
  await pollUntilReady(page);
  await pollUntilContainText(tab2, tab2.locator("#story-log"), "Narration for two.");
  await pollUntilReady(tab2);

  await expect(page.locator("#story-log")).not.toContainText("Narration for two.");
  await expect(tab2.locator("#story-log")).not.toContainText("Narration for one.");

  await page.reload();
  await waitForScreen(page);
  await tab2.reload();
  await waitForScreen(tab2);
  expect(await gameOf(page)).toBe(g1);
  expect(await gameOf(tab2)).toBe(g2);
  await expect(page.locator("#story-log")).toContainText("Narration for one.");
  await expect(page.locator("#story-log")).not.toContainText("Narration for two.");
  await expect(tab2.locator("#story-log")).toContainText("Narration for two.");
  await expect(tab2.locator("#story-log")).not.toContainText("Narration for one.");
});

// [docs/specs/browser_screen.md] SCENARIO: 46
test("one Game open in two tabs stays in sync and guards against concurrent sends", async ({ page, context, launch }) => {
  const engine = await launch({
    narration: [{ text: "Shared reply.", hold: true }],
  });
  await openDashboard(page, engine);
  const g1 = await gameOf(page);

  const tab2 = await context.newPage();
  await tab2.goto(`${engine.url}/?game=${g1}`);
  await waitForScreen(tab2);
  expect(await gameOf(tab2)).toBe(g1);

  await sendAction(page, "shared step");
  await pollUntilContainText(tab2, tab2.locator("#story-log"), "shared step");
  await expect(tab2.locator("#status-display")).toContainText("Generating narration");

  const busy = await tab2.request.post(engine.url + "/action", {
    form: { command: "second send" },
    headers: { "X-Chronicler-Game": g1 },
  });
  expect(busy.status()).toBe(409);
  expect(await busy.text()).toContain("The Game is busy");

  await engine.release("narration");
  await pollUntilContainText(page, page.locator("#story-log"), "Shared reply.");
  await pollUntilContainText(tab2, tab2.locator("#story-log"), "Shared reply.");
});

// [docs/specs/browser_screen.md] SCENARIO: 47
test("deleting or resetting a Game updates another tab showing it, and a gone URL shows Game not found", async ({
  page,
  context,
  launch,
}) => {
  const engine = await launch();
  await openDashboard(page, engine);
  const g1 = await gameOf(page);
  const g2 = await createExtraGame(page, engine, "Tab Two Story");

  const tab2 = await context.newPage();
  await tab2.goto(`${engine.url}/?game=${g2}`);
  await waitForScreen(tab2);

  await tab2.locator('[data-tab="games"]').click();
  await acceptDialogs(tab2);
  await tab2.locator(`#game-row-${g1} button[hx-post="/games/${g1}/delete"]`).click();
  await expect(tab2.locator(`#game-row-${g1}`)).toHaveCount(0);

  await pollUntilContainText(page, page.locator("#header .game-name"), "Game not found");
  await expect(page.locator("#story-log")).toBeEmpty();
  await expect(page.locator("#notice")).toBeVisible();
  await expect(page.locator("#notice .error-disclosure-text")).toHaveText("This Game no longer exists.");

  await page.locator('[data-tab="games"]').click();
  await page.locator(`.games-list button[hx-post="/games/${g2}/switch"]`).click();
  await expect.poll(() => gameOf(page)).toBe(g2);
  await expect(page.locator("#notice")).toBeHidden();
  await expect(page.locator("#game-tab")).toHaveClass(/active/);
  await expect(page.locator("#story-log .log-entry[data-id]")).not.toHaveCount(0);

  await acceptDialogs(tab2);
  await tab2.locator(`#game-row-${g2} .btn-reset-small`).click();
  await expect.poll(() => gameOf(tab2)).not.toBe(g2);
  const g2Reset = await gameOf(tab2);

  await pollUntilContainText(page, page.locator("#header .game-name"), "Game not found");
  await expect(page.locator("#story-log")).toBeEmpty();
  await expect(page.locator("#notice")).toBeVisible();
  await expect(page.locator("#notice .error-disclosure-text")).toHaveText("This Game no longer exists.");

  const goneTab = await context.newPage();
  await goneTab.goto(`${engine.url}/?game=999999`);
  await waitForScreen(goneTab);
  await expect(goneTab.locator("#header .game-name")).toHaveText("Game not found");
  await expect(goneTab.locator("#story-log")).toBeEmpty();
  await goneTab.locator('[data-tab="games"]').click();
  await expect(goneTab.locator(`#game-row-${g2Reset}`)).toBeVisible();
});

// [docs/specs/browser_screen.md] SCENARIO: 48
test("Settings and Worlds stay shared across tabs", async ({ page, context, launch }) => {
  const engine = await launch();
  await openDashboard(page, engine);
  const g1 = await gameOf(page);
  const g2 = await createExtraGame(page, engine, "Second Tab Game");

  const tab2 = await context.newPage();
  await tab2.goto(`${engine.url}/?game=${g2}`);
  await waitForScreen(tab2);
  expect(await gameOf(page)).toBe(g1);
  expect(await gameOf(tab2)).toBe(g2);

  await page.locator('[data-tab="settings"]').click();
  await page.locator("#subtab-text-check").click();
  await expect(page.locator("#check_mode")).toBeVisible();
  await page.locator("#check_mode").selectOption("spell");

  await tab2.locator('[data-tab="settings"]').click();
  await tab2.locator("#subtab-text-check").click();
  await expect(tab2.locator("#check_mode")).toHaveValue("spell");

  await page.locator('[data-tab="worlds"]').click();
  const editWorld = page.locator('#worlds-tab button[hx-get^="/worlds/"][hx-get$="/edit"]').first();
  await expect(editWorld).toBeVisible();
  await editWorld.click();
  await expect(page.locator("#edit-dialog form")).toBeVisible();
  await page.locator('#edit-dialog input[name="name"]').fill("Shared Renamed World");
  await page.locator('#edit-dialog button[type="submit"]').click();
  await expect(page.locator("#edit-dialog")).toBeHidden();

  await tab2.locator('[data-tab="worlds"]').click();
  await pollUntilContainText(tab2, tab2.locator("#worlds-tab"), "Shared Renamed World");
});

// [docs/specs/browser_screen.md] SCENARIO: 49
test("status-only updates skip morphing story-log when story_token matches", async ({ page, launch }) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);
  const loads = recordScreenLoads(page);

  await page.evaluate(() => {
    const log = document.getElementById("story-log")!;
    (window as unknown as { __storyEvents: string[]; __firstEntry: Element | null }).__storyEvents = [];
    (window as unknown as { __firstEntry: Element | null }).__firstEntry = log.querySelector(".log-entry[data-id]");
    document.addEventListener("screen:loaded", (evt) => {
      const detail = (evt as CustomEvent<{ parts: string[] }>).detail;
      if (detail.parts.includes("story-log")) {
        (window as unknown as { __storyEvents: string[] }).__storyEvents.push("loaded");
      }
    });
  });

  await bumpRevision(page, engine);
  await askNow(page);

  await expect.poll(() => loads.length).toBe(1);
  expect(loads[0].storyToken).not.toBe("");
  await expect.poll(() => loads[0].unchanged).toEqual(["story-log"]);
  expect(loads[0].written).not.toContain("story-log");
  expect(loads[0].written).toContain("status-display");

  const result = await page.evaluate(() => {
    const log = document.getElementById("story-log")!;
    const w = window as unknown as { __storyEvents: string[]; __firstEntry: Element | null };
    return {
      events: w.__storyEvents.length,
      sameEntry: log.querySelector(".log-entry[data-id]") === w.__firstEntry,
    };
  });
  expect(result).toEqual({ events: 0, sameEntry: true });
});

// [docs/specs/browser_screen.md] SCENARIO: 50
test("ending an inline edit clears the cached story_token so the entry restores from server HTML", async ({
  page,
  launch,
}) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);

  const original = await page.locator("#entry-1 .text").innerText();
  await page.locator("#entry-1 .edit-btn").click();
  await page.locator("#edit-textarea").fill("Temporary draft");

  const loads = recordScreenLoads(page);
  await bumpRevision(page, engine);
  await askNow(page);
  await expect.poll(() => loads.length).toBe(1);
  await expect.poll(() => loads[0].unchanged).toEqual(["story-log"]);

  await page.locator("[data-editing] .cancel-btn").click();
  await expect.poll(() => loads.length).toBe(2);
  expect(loads[1].storyToken).toBe("");
  await expect.poll(() => loads[1].written).toContain("story-log");
  expect(await page.locator("#entry-1 .text").innerText()).toBe(original);
});

// [docs/specs/browser_screen.md] SCENARIO: 51
test("leaving the Game tab or switching Games clears the cached story_token", async ({ page, launch }) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);
  const secondGame = await createExtraGame(page, engine, "Second Token Game");

  const loads = recordScreenLoads(page);
  await page.locator('[data-tab="games"]').click();
  await expect(page.locator("#games-tab .games-section").first()).toBeVisible();

  await page.locator('[data-tab="game"]').click();
  await expect(page.locator("#story-log .log-entry[data-id]").first()).toBeVisible();
  const returnLoad = loads.find((l) => l.asked.includes("story-log"))!;
  expect(returnLoad.storyToken).toBe("");
  await expect.poll(() => returnLoad.written).toContain("story-log");

  await page.locator('[data-tab="games"]').click();
  await expect(page.locator(`.games-list button[hx-post="/games/${secondGame}/switch"]`)).toBeVisible();
  const beforeSwitch = loads.length;
  await page.locator(`.games-list button[hx-post="/games/${secondGame}/switch"]`).click();
  await expect.poll(() => loads.slice(beforeSwitch).some((l) => l.written.includes("story-log"))).toBe(true);
  const switchLoad = loads.slice(beforeSwitch).find((l) => l.asked.includes("story-log"))!;
  expect(switchLoad.storyToken).toBe("");
  await expect.poll(() => gameOf(page)).toBe(secondGame);
});
