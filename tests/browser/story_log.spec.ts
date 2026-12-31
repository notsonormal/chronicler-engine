import { readFileSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import type { Page } from "@playwright/test";
import type { Engine } from "./support/engine";
import { needsLayout } from "./support/chromium";
import { acceptDialogs } from "./support/dialogs";
import { expect, gameOf, openDashboard, sendAction, test, waitForScreen } from "./support/fixtures";
import {
  askNow,
  bumpRevision,
  bumpStoryRevision,
  holdRoutes,
  holdScreenLoads,
  POLL,
  pollUntilCount,
  pollUntilReady,
  recordScreenLoads,
  slowTheTimer,
  waitUntilEngineIdle,
  keepTheTimer,
} from "./support/screen";

const ENTRIES = "#story-log .log-entry[data-id]";
const SLOW_IMAGE_URL = "**/data/images/death_flag/game.png";
const SLOW_IMAGE_SELECTOR = 'img[src="data/images/death_flag/game.png"]';

interface Scroll {
  overflows: boolean;
  bottomGap: number;
  scrollTop: number;
  entries: number;
  newestInView: boolean;
  newestTailBelowView: boolean;
}

async function readScroll(page: Page): Promise<Scroll> {
  return page.evaluate((entries) => {
    const log = document.getElementById("story-log")!;
    const all = log.querySelectorAll(entries);
    const newest = all[all.length - 1]?.getBoundingClientRect();
    const view = log.getBoundingClientRect();
    return {
      overflows: log.scrollHeight > log.clientHeight,
      bottomGap: log.scrollHeight - log.scrollTop - log.clientHeight,
      scrollTop: log.scrollTop,
      entries: all.length,
      newestInView: !!newest && newest.bottom > view.top && newest.top < view.bottom,
      newestTailBelowView: !!newest && newest.bottom > view.bottom,
    };
  }, ENTRIES);
}

async function waitForLoadedImages(page: Page): Promise<void> {
  await page.waitForFunction(
    (entries) => [...document.querySelectorAll(entries + " img")].every((img) => (img as HTMLImageElement).complete),
    ENTRIES,
  );
}

async function scrollStoryLogAndSettle(page: Page, position: number | "bottom"): Promise<void> {
  await page.evaluate((pos) => {
    return new Promise<void>((resolve) => {
      const log = document.getElementById("story-log")!;
      log.scrollTop = pos === "bottom" ? log.scrollHeight : pos;
      requestAnimationFrame(() => requestAnimationFrame(() => resolve()));
    });
  }, position);
}

async function postExternalAction(page: Page, engineUrl: string, command: string): Promise<void> {
  const game = await gameOf(page);
  const sent = await page.request.post(engineUrl + "/action", {
    form: { command },
    headers: { "X-Chronicler-Game": game },
  });
  expect(sent.ok()).toBe(true);
}

async function enterEdit(page: Page, entrySelector: string): Promise<void> {
  await page.locator(`${entrySelector} .edit-btn`).click();
  await expect(page.locator("#edit-textarea")).toBeVisible();
}

async function editMarks(page: Page): Promise<[boolean, boolean]> {
  return page.evaluate(() => [
    !!document.querySelector("#story-log .log-entry[data-editing]"),
    document.getElementById("story-log")!.hasAttribute("data-editing-entry"),
  ]);
}

async function waitTwoFrames(page: Page): Promise<void> {
  await page.evaluate(
    () => new Promise<void>((resolve) => requestAnimationFrame(() => requestAnimationFrame(() => resolve()))),
  );
}

// [docs/specs/browser_story_log.md] SCENARIO: 1
test("clicking the edit button activates edit mode", async ({ page, launch }) => {
  const engine = await launch();
  await openDashboard(page, engine);

  await page.locator(`${ENTRIES} .edit-btn`).first().click();
  await expect(page.locator("#edit-textarea")).toBeVisible();
});

// [docs/specs/browser_story_log.md] SCENARIO: 2
test("cancelling edit restores the original text", async ({ page, launch }) => {
  const engine = await launch();
  await openDashboard(page, engine);

  const textLocator = page.locator(".log-entry.narration .text").first();
  const original = await textLocator.innerText();
  expect(original.length).toBeGreaterThan(0);

  await enterEdit(page, "#entry-1");
  await page.locator("#edit-textarea").fill("Modified text for testing");
  await page.locator("[data-editing] .cancel-btn").click();

  await expect(page.locator("#edit-textarea")).toHaveCount(0);
  expect(await textLocator.innerText()).toBe(original);
});

// [docs/specs/browser_story_log.md] SCENARIO: 3
test("an entry in edit survives loads of the story log, and the rest of the log loads", async ({ page, launch }) => {
  const engine = await launch({ narration: [{ text: "Narration that arrived during the edit." }] });
  await slowTheTimer(page);
  await openDashboard(page, engine);

  await enterEdit(page, "#entry-1");
  await page.locator("#edit-textarea").fill("A draft that a load must not erase");

  await postExternalAction(page, engine.url, "look around");
  await waitUntilEngineIdle(page, engine);
  await askNow(page);

  await expect(page.locator("#story-log")).toContainText("Narration that arrived during the edit.");
  await expect(page.locator("#edit-textarea")).toBeVisible();
  await expect(page.locator("#edit-textarea")).toHaveValue("A draft that a load must not erase");
  expect(await editMarks(page)).toEqual([true, true]);
  await expect(page.locator("#entry-1[data-editing]")).toHaveCount(1);
});

// [docs/specs/browser_story_log.md] SCENARIO: 4
test("a failed save restores the entry and unlocks the log", async ({ page, launch }) => {
  const engine = await launch({ narration: [{ text: "First response." }] });
  await openDashboard(page, engine);
  await sendAction(page, "look around");
  await expect(page.locator(ENTRIES)).toHaveCount(3);
  await expect(page.locator("#status-display")).toHaveText("Ready");

  const original = await page.locator("#entry-3 .text").innerText();
  await enterEdit(page, "#entry-3");
  expect(await editMarks(page)).toEqual([true, true]);

  const otherLocked = await page.evaluate(() => {
    const other = document.querySelector("#entry-2 .edit-btn")!;
    const style = getComputedStyle(other);
    return style.pointerEvents === "none" && Number(style.opacity) < 1;
  });
  expect(otherLocked).toBe(true);

  await page.route(
    "**/history/*",
    (route) => route.fulfill({ status: 500, body: "The edit was not saved.\nSave failed." }),
    { times: 1 },
  );

  await page.locator("#edit-textarea").fill("Modified text that fails to save");
  await page.locator("[data-editing] .save-btn").click();

  await expect(page.locator("#edit-textarea")).toHaveCount(0);
  expect(await page.locator("#entry-3 .text").innerText()).toBe(original);

  const controlsRestored = await page.evaluate(() => {
    const entry = document.getElementById("entry-3")!;
    const edit = entry.querySelector(".edit-btn")!;
    const retry = entry.querySelector(".swipe-controls .swipe-btn:not([disabled])");
    return getComputedStyle(edit).display !== "none" && !!retry;
  });
  expect(controlsRestored).toBe(true);
  expect(await editMarks(page)).toEqual([false, false]);

  await page.locator("#entry-2 .edit-btn").click();
  await expect(page.locator("#edit-textarea")).toBeVisible();
  await expect(page.locator("#entry-2[data-editing]")).toHaveCount(1);
});

// [docs/specs/browser_story_log.md] SCENARIO: 5
test("the edit textarea fits the entry and takes focus", needsLayout, async ({ page, launch }) => {
  const engine = await launch();
  await openDashboard(page, engine);

  await enterEdit(page, "#entry-1");
  const textarea = page.locator("#edit-textarea");
  await expect(textarea).toBeFocused();

  await textarea.fill("A short edit.");
  const shortMeasure = await page.evaluate(() => {
    const ta = document.getElementById("edit-textarea")!;
    return { client: ta.clientHeight, scroll: ta.scrollHeight };
  });
  expect(shortMeasure.scroll).toBeLessThanOrEqual(shortMeasure.client + 1);

  await textarea.fill("A line of text for the cap check.\n".repeat(120));
  const longMeasure = await page.evaluate(() => {
    const ta = document.getElementById("edit-textarea")!;
    return { client: ta.clientHeight, scroll: ta.scrollHeight, viewport: window.innerHeight };
  });
  expect(longMeasure.client).toBeLessThanOrEqual(longMeasure.viewport * 0.5 + 1);
  expect(longMeasure.scroll).toBeGreaterThan(longMeasure.client);
});

// [docs/specs/browser_story_log.md] SCENARIO: 6
test("escape cancels edit mode", async ({ page, launch }) => {
  const engine = await launch({ narration: [{ text: "Arrival while editing." }] });
  await slowTheTimer(page);
  await openDashboard(page, engine);
  const loads = recordScreenLoads(page);

  const original = await page.locator("#entry-1 .text").innerText();
  await enterEdit(page, "#entry-1");
  const textarea = page.locator("#edit-textarea");
  await textarea.fill("Modified text that Escape abandons");

  await postExternalAction(page, engine.url, "look around");
  await waitUntilEngineIdle(page, engine);
  const loadsBeforeEscape = loads.length;

  await textarea.press("Escape");

  await expect(page.locator("#edit-textarea")).toHaveCount(0);
  expect(await page.locator("#entry-1 .text").innerText()).toBe(original);
  await expect(page.locator("#entry-1 .edit-btn")).toBeVisible();
  await expect(page.locator("#entry-1 .edit-btn")).toBeFocused();

  await expect.poll(() => loads.slice(loadsBeforeEscape).some((l) => l.written.includes("story-log"))).toBe(true);
  await expect(page.locator("#story-log")).toContainText("Arrival while editing.");
  await expect(page.locator("#entry-1 .edit-btn")).toBeFocused();
});

// [docs/specs/browser_story_log.md] SCENARIO: 7
test("ctrl+enter saves the edit", async ({ page, launch }) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);

  const savedBodies: string[] = [];
  page.on("request", (req) => {
    if (req.method() === "POST" && new URL(req.url()).pathname.startsWith("/history/")) {
      savedBodies.push(new URLSearchParams(req.postData() ?? "").get("text") ?? "");
    }
  });

  for (const [shortcut, text] of [
    ["Control+Enter", "Ctrl+Enter text"],
    ["Meta+Enter", "Cmd+Enter text"],
  ] as const) {
    await enterEdit(page, "#entry-1");
    const textarea = page.locator("#edit-textarea");
    await textarea.fill(text);
    await textarea.press(shortcut);
    await expect(page.locator("#edit-textarea")).toHaveCount(0);
  }
  expect(savedBodies).toEqual(["Ctrl+Enter text", "Cmd+Enter text"]);

  const held = holdScreenLoads(page);
  await held.start();
  await enterEdit(page, "#entry-1");
  const textarea = page.locator("#edit-textarea");
  await textarea.fill("Saved text");
  await textarea.press("Control+Enter");

  await held.waitForHeld();
  await expect(page.locator("#entry-1[data-editing]")).toHaveCount(0);
  await expect(textarea).toBeVisible();

  await textarea.press("Control+Enter");
  await held.release();
  await expect(page.locator("#edit-textarea")).toHaveCount(0);
  expect(savedBodies).toEqual(["Ctrl+Enter text", "Cmd+Enter text", "Saved text"]);
});

// [docs/specs/browser_story_log.md] SCENARIO: 8
test("editing locks the entry's swipe controls", async ({ page, launch }) => {
  const engine = await launch({
    narration: [{ text: "First narration." }, { text: "Second narration." }],
  });
  await keepTheTimer(page);
  await openDashboard(page, engine);
  await sendAction(page, "look around");
  await expect(page.locator(ENTRIES)).toHaveCount(3);
  await expect(page.locator("#status-display")).toHaveText("Ready");

  let retryRequests = 0;
  page.on("request", (req) => {
    if (new URL(req.url()).pathname === "/swipe/new") retryRequests += 1;
  });

  await enterEdit(page, "#entry-3");

  const lockedState = await page.evaluate(() => {
    const entry = document.getElementById("entry-3")!;
    const buttons = Array.from(entry.querySelectorAll(".swipe-controls .action-btn"));
    const editBtn = entry.querySelector(".edit-btn")!;
    const retryBtn = entry.querySelector('.swipe-controls .swipe-btn[title="Retry"]') as HTMLElement;
    retryBtn.click();
    return {
      hasDataEditing: entry.hasAttribute("data-editing"),
      hasButtons: buttons.length > 0,
      allPointerNone: buttons.every((b) => getComputedStyle(b).pointerEvents === "none"),
      editHidden: getComputedStyle(editBtn).display === "none",
    };
  });
  expect(lockedState).toEqual({
    hasDataEditing: true,
    hasButtons: true,
    allPointerNone: true,
    editHidden: true,
  });
  expect(retryRequests).toBe(0);

  const restoredImmediately = await page.evaluate(() => {
    (document.querySelector("[data-editing] .cancel-btn") as HTMLElement).click();
    const entry = document.getElementById("entry-3")!;
    const editBtn = entry.querySelector(".edit-btn")!;
    const retryBtn = entry.querySelector('.swipe-controls .swipe-btn[title="Retry"]') as HTMLElement;
    const restored = getComputedStyle(editBtn).display !== "none" && getComputedStyle(retryBtn).pointerEvents !== "none";
    retryBtn.click();
    return restored;
  });
  expect(restoredImmediately).toBe(true);
  await expect(page.locator("#edit-textarea")).toHaveCount(0);
  await expect(page.locator("#story-log .swipe-counter")).toHaveText("2 / 2");
  await expect(page.locator("#status-display")).toHaveText("Ready");
  expect(retryRequests).toBe(1);
});

// [docs/specs/browser_story_log.md] SCENARIO: 9
test("a text selection in the log survives a load", async ({ page, launch }) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);
  const loads = recordScreenLoads(page);

  const selected = await page.evaluate(() => {
    const text = document.querySelector(".log-entry.narration .text")!;
    const range = document.createRange();
    range.selectNodeContents(text);
    const selection = window.getSelection()!;
    selection.removeAllRanges();
    selection.addRange(range);
    (window as unknown as { __selectedNode: Element }).__selectedNode = text;
    return selection.toString();
  });
  expect(selected.length).toBeGreaterThan(0);

  for (let i = 0; i < 2; i++) {
    const before = loads.length;
    await bumpStoryRevision(page, engine);
    await askNow(page);
    await expect.poll(() => loads.slice(before).some((l) => l.written.includes("story-log"))).toBe(true);
  }

  const check = await page.evaluate(() => {
    const selection = window.getSelection();
    const text = document.querySelector(".log-entry.narration .text");
    return {
      selected: selection ? selection.toString() : "",
      sameNode: text === (window as unknown as { __selectedNode: Element }).__selectedNode,
    };
  });
  expect(check.selected).toBe(selected);
  expect(check.sameNode).toBe(true);
});

// [docs/specs/browser_story_log.md] SCENARIO: 10
test("focus inside a log entry survives a load", async ({ page, launch }) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);
  await sendAction(page, "look around");
  await pollUntilCount(page, page.locator(ENTRIES), 3);
  await pollUntilReady(page);

  const loads = recordScreenLoads(page);
  const retry = page.locator('#entry-3 .swipe-btn[title="Retry"]');
  await retry.focus();
  await page.evaluate(() => {
    const btn = document.querySelector('#entry-3 .swipe-btn[title="Retry"]')!;
    (window as unknown as { __focusedBtn: Element; __focusedEntry: Element }).__focusedBtn = btn;
    (window as unknown as { __focusedEntry: Element }).__focusedEntry = btn.closest(".log-entry")!;
  });

  for (let i = 0; i < 2; i++) {
    const before = loads.length;
    await bumpStoryRevision(page, engine);
    await askNow(page);
    await expect.poll(() => loads.slice(before).some((l) => l.written.includes("story-log"))).toBe(true);
  }

  const check = await page.evaluate(() => {
    const btn = document.querySelector('#entry-3 .swipe-btn[title="Retry"]')!;
    const entry = btn.closest(".log-entry")!;
    const w = window as unknown as { __focusedBtn: Element; __focusedEntry: Element };
    return {
      stillFocused: document.activeElement === btn,
      sameControl: btn === w.__focusedBtn,
      sameEntry: entry === w.__focusedEntry,
    };
  });
  expect(check).toEqual({ stillFocused: true, sameControl: true, sameEntry: true });
});

// [docs/specs/browser_story_log.md] SCENARIO: 11
test("the story log is keyboard-scrollable", needsLayout, async ({ page, launch }) => {
  const engine = await launch();
  await page.route("**/data/images/**", () => {});
  await openDashboard(page, engine);

  const info = await page.evaluate(() => {
    const log = document.getElementById("story-log")!;
    return {
      tabindex: log.getAttribute("tabindex"),
      ariaLabel: log.getAttribute("aria-label") ?? "",
      overflows: log.scrollHeight > log.clientHeight,
    };
  });
  expect(info.tabindex).toBe("0");
  expect(info.ariaLabel.length).toBeGreaterThan(0);
  expect(info.overflows).toBe(true);

  await scrollStoryLogAndSettle(page, 0);
  await page.locator("#story-log").focus();
  await expect(page.locator("#story-log")).toBeFocused();

  const before = await page.evaluate(() => document.getElementById("story-log")!.scrollTop);
  await expect
    .poll(async () => {
      await page.keyboard.press("ArrowDown");
      return page.evaluate(() => document.getElementById("story-log")!.scrollTop);
    })
    .toBeGreaterThan(before);
});

// [docs/specs/browser_story_log.md] SCENARIO: 12
test("a load that drops the oldest entry keeps the rest", async ({ page, launch }) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);
  await sendAction(page, "look around");
  await pollUntilCount(page, page.locator(ENTRIES), 3);
  await pollUntilReady(page);

  await page.evaluate(() => {
    (window as unknown as { __survivors: Element[] }).__survivors = Array.from(
      document.querySelectorAll("#story-log .log-entry[data-id]"),
    ).slice(1);
  });

  await page.route(
    "**/screen?*",
    async (route) => {
      const response = await route.fetch();
      const body = await response.text();
      const patched = body.replace(
        /<div class="log-entry [^"]*" id="entry-1"[\s\S]*?(?=<div class="log-entry [^"]*" id="entry-2")/,
        "",
      );
      expect(patched).not.toBe(body);
      await route.fulfill({ response, body: patched });
    },
    { times: 1 },
  );

  await bumpStoryRevision(page, engine);
  await askNow(page);

  await expect(page.locator(ENTRIES)).toHaveCount(2);
  await expect(page.locator("#entry-1")).toHaveCount(0);

  const kept = await page.evaluate(() => {
    const now = Array.from(document.querySelectorAll("#story-log .log-entry[data-id]"));
    const before = (window as unknown as { __survivors: Element[] }).__survivors;
    return now.length === before.length && now.every((el, i) => el === before[i]);
  });
  expect(kept).toBe(true);
});

// [docs/specs/browser_story_log.md] SCENARIO: 13
test("editing locks the other entries' edit controls", async ({ page, launch }) => {
  const engine = await launch();
  await openDashboard(page, engine);
  await sendAction(page, "look around");
  await expect(page.locator(ENTRIES)).toHaveCount(3);
  await expect(page.locator("#status-display")).toHaveText("Ready");

  await enterEdit(page, "#entry-3");

  const locked = await page.evaluate(() => {
    const log = document.getElementById("story-log")!;
    const other = document.querySelector("#entry-2 .edit-btn") as HTMLElement;
    const style = getComputedStyle(other);
    other.click();
    return {
      logMarked: log.hasAttribute("data-editing-entry"),
      pointerNone: style.pointerEvents === "none",
      dimmed: Number(style.opacity) < 1,
      textareaCount: document.querySelectorAll("#edit-textarea").length,
      otherMarked: document.getElementById("entry-2")!.hasAttribute("data-editing"),
    };
  });
  expect(locked).toEqual({
    logMarked: true,
    pointerNone: true,
    dimmed: true,
    textareaCount: 1,
    otherMarked: false,
  });

  const unlockedImmediately = await page.evaluate(() => {
    (document.querySelector("[data-editing] .cancel-btn") as HTMLElement).click();
    const log = document.getElementById("story-log")!;
    const other = document.querySelector("#entry-2 .edit-btn")!;
    return !log.hasAttribute("data-editing-entry") && getComputedStyle(other).pointerEvents !== "none";
  });
  expect(unlockedImmediately).toBe(true);

  await page.locator("#entry-2 .edit-btn").click();
  await expect(page.locator("#edit-textarea")).toBeVisible();
  await expect(page.locator("#entry-2[data-editing]")).toHaveCount(1);
});

// [docs/specs/browser_story_log.md] SCENARIO: 14
test("a successful save holds the edit lock until the load re-renders", async ({ page, launch }) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);
  await sendAction(page, "look around");
  await pollUntilCount(page, page.locator(ENTRIES), 3);
  await pollUntilReady(page);

  await page.evaluate(() => {
    (window as unknown as { __earlyUnlock: boolean }).__earlyUnlock = false;
    const log = document.getElementById("story-log")!;
    const observer = new MutationObserver(() => {
      if (!document.getElementById("edit-textarea")) return;
      const swipe = document.querySelector("#entry-3 .swipe-controls .action-btn");
      if (!log.hasAttribute("data-editing-entry") || (swipe && getComputedStyle(swipe).pointerEvents !== "none")) {
        (window as unknown as { __earlyUnlock: boolean }).__earlyUnlock = true;
      }
    });
    observer.observe(log, { subtree: true, childList: true, attributes: true });
  });

  await enterEdit(page, "#entry-3");
  expect(await editMarks(page)).toEqual([true, true]);

  const held = holdScreenLoads(page);
  await held.start();

  await page.locator("#edit-textarea").fill("Updated narration text.");
  await page.locator("[data-editing] .save-btn").click();
  await held.waitForHeld();

  const whileHeld = await page.evaluate(() => {
    const log = document.getElementById("story-log")!;
    const swipe = document.querySelector("#entry-3 .swipe-controls .action-btn")!;
    return {
      hasEditor: !!document.getElementById("edit-textarea"),
      hasLogMark: log.hasAttribute("data-editing-entry"),
      swipePointerEvents: getComputedStyle(swipe).pointerEvents,
    };
  });
  expect(whileHeld).toEqual({
    hasEditor: true,
    hasLogMark: true,
    swipePointerEvents: "none",
  });

  await held.release();
  await expect(page.locator("#edit-textarea")).toHaveCount(0);
  await expect(page.locator("#story-log")).not.toHaveAttribute("data-editing-entry", "");
  await expect(page.locator("#entry-3 .text")).toContainText("Updated narration text.");
  expect(await page.evaluate(() => (window as unknown as { __earlyUnlock: boolean }).__earlyUnlock)).toBe(false);
});

// [docs/specs/browser_story_log.md] SCENARIO: 15
test("a load that appends an entry or event follows the log's bottom without scrolling the page", needsLayout, async ({ context, launch }) => {
  test.setTimeout(60_000);
  await test.step("appended entry follows bottom", async () => {
    const page = await context.newPage();
    try {
      const engine = await launch({ narration: [{ text: "A new dawn breaks over the courtyard." }] });
      await openDashboard(page, engine);
      await waitForLoadedImages(page);
      await scrollStoryLogAndSettle(page, "bottom");
      await expect.poll(async () => (await readScroll(page)).bottomGap, "the test starts at the bottom").toBeLessThanOrEqual(8);
      const before = await readScroll(page);
      expect(before.overflows, "the opening overflows its container").toBe(true);

      await postExternalAction(page, engine.url, "look at the courtyard");

      await expect(page.locator("#story-log")).toContainText("A new dawn breaks over the courtyard.");
      await expect.poll(async () => (await readScroll(page)).entries).toBeGreaterThan(before.entries);
      await expect.poll(async () => (await readScroll(page)).bottomGap, "the log follows its bottom").toBeLessThanOrEqual(8);
      expect((await readScroll(page)).newestInView, "the appended entry is in view").toBe(true);
    } finally {
      await page.close();
    }
  });

  // Event header labels use off-flow hidden text that grows the page if not contained inside the log.
  await test.step("appended event Narration follows bottom without page scroll", async () => {
    const page = await context.newPage();
    try {
      const road = Array.from({ length: 40 }, (_, i) => `Turn ${i + 1} of the road.`).join("\n\n");
      const engine = await launch(
        { narration: [{ text: road }, { text: "The gate swings open." }] },
        { prepareData: prepareEventTrigger },
      );
      await openDashboard(page, engine);
      await waitForLoadedImages(page);
      await scrollStoryLogAndSettle(page, "bottom");
      await expect.poll(async () => (await readScroll(page)).bottomGap, "the test starts at the bottom").toBeLessThanOrEqual(8);

      await postExternalAction(page, engine.url, "open the gate");

      await expect(page.locator("#story-log .event-header")).toContainText("The gate opens");
      await expect.poll(async () => (await readScroll(page)).bottomGap, "the log follows its bottom").toBeLessThanOrEqual(8);
      const scrolled = await page.evaluate(() => {
        window.scrollTo(0, 99999);
        return { height: document.documentElement.scrollHeight, viewport: window.innerHeight, y: window.scrollY };
      });
      expect(scrolled.height, "the page does not grow past the window").toBeLessThanOrEqual(scrolled.viewport);
      expect(scrolled.y, "the page stays at its top").toBe(0);
    } finally {
      await page.close();
    }
  });

  await test.step("full 50-Message log follows at bottom", async () => {
    const page = await context.newPage();
    try {
      const longNarration = Array.from({ length: 12 }, (_, i) => `Paragraph ${i + 1} of the new arrival.`).join("\n\n");
      const engine = await launch({
        narration: [
          ...Array.from({ length: 25 }, (_, i) => ({ text: `Short step ${i + 1}.` })),
          { text: longNarration },
        ],
      });
      await openFullStoryWindow(page, engine);

      await scrollStoryLogAndSettle(page, "bottom");
      await expect.poll(async () => (await readScroll(page)).bottomGap, "the test starts at the bottom").toBeLessThanOrEqual(8);
      const before = await readScroll(page);
      expect(before.overflows, "the 50-Message log overflows its container").toBe(true);
      expect(before.entries).toBe(50);

      await postExternalAction(page, engine.url, "arrive at the end");
      await expect(page.locator("#story-log")).toContainText("Paragraph 12 of the new arrival.");
      await expect.poll(async () => (await readScroll(page)).entries).toBe(52);
      await expect.poll(async () => (await readScroll(page)).bottomGap, "the log follows its bottom").toBeLessThanOrEqual(8);
      expect((await readScroll(page)).newestInView, "the appended entry is in view").toBe(true);
    } finally {
      await page.close();
    }
  });
});

// [docs/specs/browser_story_log.md] SCENARIO: 16
test("a load that appends an entry leaves a scrolled-up log alone", needsLayout, async ({ context, launch }) => {
  test.setTimeout(60_000);
  await test.step("normal log stays scrolled up", async () => {
    const page = await context.newPage();
    try {
      const engine = await launch({ narration: [{ text: "A new dawn breaks over the courtyard." }] });
      await openDashboard(page, engine);
      await waitForLoadedImages(page);
      await scrollStoryLogAndSettle(page, 0);

      const before = await readScroll(page);
      expect(before.overflows, "the opening overflows its container").toBe(true);
      expect(before.bottomGap, "the test starts scrolled away from the bottom").toBeGreaterThan(8);

      await postExternalAction(page, engine.url, "look at the courtyard");

      await expect(page.locator("#story-log")).toContainText("A new dawn breaks over the courtyard.");
      await expect.poll(async () => (await readScroll(page)).entries).toBeGreaterThan(before.entries);

      const after = await readScroll(page);
      expect(after.scrollTop).toBe(before.scrollTop);
      expect(after.newestTailBelowView, "the bottom of the appended entry stays below the fold").toBe(true);
    } finally {
      await page.close();
    }
  });

  await test.step("full 50-Message log stays scrolled up", async () => {
    const page = await context.newPage();
    try {
      const engine = await launch({
        narration: [
          ...Array.from({ length: 25 }, (_, i) => ({ text: `Short step ${i + 1}.` })),
          { text: "A quiet reply while reading earlier entries." },
        ],
      });
      await openFullStoryWindow(page, engine);

      await scrollStoryLogAndSettle(page, "bottom");
      const box = (await page.locator("#story-log").boundingBox())!;
      await page.mouse.move(box.x + box.width / 2, box.y + box.height / 2);
      await page.mouse.wheel(0, -1500);
      await waitTwoFrames(page);
      await expect
        .poll(async () => (await readScroll(page)).bottomGap, "the log is scrolled away from its bottom")
        .toBeGreaterThan(8);

      const linesBefore = await markVisibleText(page);
      expect(linesBefore.length, "the player reads text in the viewport").toBeGreaterThan(0);

      await postExternalAction(page, engine.url, "arrive while scrolled up");
      await expect(page.locator("#story-log")).toContainText("A quiet reply while reading earlier entries.");
      await waitTwoFrames(page);

      const after = await readScroll(page);
      expect(after.entries).toBe(52);
      expect(after.bottomGap).toBeGreaterThan(8);
      expect(after.newestTailBelowView, "the bottom of the appended entry stays below the fold").toBe(true);
      const linesAfter = await readMarkedText(page);
      expect(linesAfter.length).toBe(linesBefore.length);
      expect(
        Math.abs(linesAfter[0].top - linesBefore[0].top),
        `the text the player reads stays where it was: ${linesBefore[0].text}`,
      ).toBeLessThanOrEqual(2);
    } finally {
      await page.close();
    }
  });
});

async function waitUntilEngineIdleByAPI(page: Page, engine: Engine): Promise<void> {
  await expect
    .poll(async () => (await (await page.request.get(engine.url + "/debug/is_busy")).text()).trim(), POLL)
    .toBe("false");
}

async function seedActionsBeforeOpen(page: Page, engine: Engine, steps: number): Promise<void> {
  for (let i = 1; i <= steps; i++) {
    const sent = await page.request.post(engine.url + "/action", {
      form: { command: `step ${i}` },
    });
    expect(sent.ok()).toBe(true);
    await waitUntilEngineIdleByAPI(page, engine);
  }
}

async function seed120MessageGame(page: Page, engine: Engine): Promise<void> {
  await seedActionsBeforeOpen(page, engine, 60);
  // 1 opening + 60 * 2 = 121 Messages; deleting the 121st leaves exactly 120.
  const del = await page.request.post(engine.url + "/history/delete", {
    form: { message: "121" },
  });
  expect(del.ok()).toBe(true);
}

async function openFullStoryWindow(page: Page, engine: Engine): Promise<void> {
  await seedActionsBeforeOpen(page, engine, 25);
  await openDashboard(page, engine);
  await expect(page.locator(ENTRIES)).toHaveCount(50);
  await expect(page.locator("#story-log")).toContainText("Short step 25.");
  await expect(page.locator("#status-display")).toHaveText("Ready");
}

// [docs/specs/browser_story_log.md] SCENARIO: 17
test("a successful delete keeps keyboard focus in the log without leaving the bottom", needsLayout, async ({ page, launch }) => {
  const tallInput = Array.from({ length: 45 }, (_, i) => `Surviving paragraph ${i + 1} of the player input.`).join("\n\n");
  const engine = await launch({
    narration: [{ text: "Short entry to remove." }, { text: "Follow-up narration." }],
  });
  await openDashboard(page, engine);

  await postExternalAction(page, engine.url, tallInput);
  await expect(page.locator(ENTRIES)).toHaveCount(3);
  await expect(page.locator("#story-log")).toContainText("Short entry to remove.");
  await expect(page.locator("#status-display")).toHaveText("Ready");

  await waitForLoadedImages(page);
  await scrollStoryLogAndSettle(page, "bottom");
  await expect.poll(async () => (await readScroll(page)).bottomGap, "the test starts at the bottom").toBeLessThanOrEqual(8);
  await expect(page.locator("#story-log")).toHaveAttribute("data-pinned-to-bottom", "");

  await acceptDialogs(page);
  const deleteBtn = page.locator(`${ENTRIES} .delete-btn`).last();
  await deleteBtn.focus();
  await deleteBtn.click();

  await expect(page.locator(ENTRIES)).toHaveCount(2);
  await expect(page.locator(`${ENTRIES} .edit-btn`).last()).toBeFocused();
  await expect.poll(async () => (await readScroll(page)).bottomGap, "the log stays at its bottom").toBeLessThanOrEqual(8);
  await expect(page.locator("#story-log")).toHaveAttribute("data-pinned-to-bottom", "");

  await postExternalAction(page, engine.url, "next move");
  await expect(page.locator("#story-log")).toContainText("Follow-up narration.");
  await expect.poll(async () => (await readScroll(page)).bottomGap, "the log still follows new narration").toBeLessThanOrEqual(8);
});

// [docs/specs/browser_story_log.md] SCENARIO: 18
test("the first load swap leaves the log at its bottom", needsLayout, async ({ page, launch }) => {
  const engine = await launch();
  // Hold image requests at zero height to isolate the swap itself from post-swap image growth.
  await page.route("**/data/images/**", () => {});
  await openDashboard(page, engine);

  const loaded = await readScroll(page);
  expect(loaded.overflows, "the opening overflows its container").toBe(true);
  await expect.poll(async () => (await readScroll(page)).bottomGap).toBeLessThanOrEqual(8);
  expect((await readScroll(page)).newestInView, "the newest entry is in view").toBe(true);
});

// [docs/specs/browser_story_log.md] SCENARIO: 19
test("an invalid answer to a save reports in the slot of the entry and keeps the draft", async ({ page, launch }) => {
  const engine = await launch();
  await openDashboard(page, engine);

  await enterEdit(page, "#entry-1");
  await page.locator("#edit-textarea").fill("A draft that the engine does not accept");

  await page.route(
    "**/history/*",
    (route) => route.fulfill({ status: 400, body: "The edit was not saved: The value is not allowed." }),
    { times: 1 },
  );
  await page.locator("[data-editing] .save-btn").click();

  const editSlot = page.locator("#story-log [data-editing] .edit-actions > [data-error-slot]");
  await expect(editSlot).toBeVisible();
  await expect(editSlot.locator(".error-disclosure-text")).toHaveText(
    "The edit was not saved: The value is not allowed.",
  );
  await expect(page.locator("#notice")).toBeHidden();
  await expect(page.locator("#edit-textarea")).toHaveValue("A draft that the engine does not accept");
  expect(await editMarks(page)).toEqual([true, true]);

  await page.locator("[data-editing] .cancel-btn").click();
  await expect(page.locator("#edit-textarea")).toHaveCount(0);
  const slot = page.locator("#entry-1 .edit-actions > [data-error-slot]");
  await expect(slot).toBeHidden();
  await expect(slot.locator(".error-disclosure")).toHaveCount(0);
});

function prepareShortHistoryLimit(dataDir: string, maxHistoryTokens: number): void {
  const path = join(dataDir, "connections.json");
  const connections = JSON.parse(readFileSync(path, "utf8"));
  connections.connections[0].max_history_tokens = maxHistoryTokens;
  writeFileSync(path, JSON.stringify(connections));
}

function prepareEventTrigger(dataDir: string): void {
  writeFileSync(
    join(dataDir, "worlds/death_flag/triggers.json"),
    JSON.stringify([{ key: "gate", repeat: false, narration: { name: "The gate opens", narration_prompt: "The gate opens." } }]),
  );
}

async function readEndRow(page: Page, selector: string) {
  return page.evaluate((sel) => {
    const log = document.getElementById("story-log")!;
    const entriesRoot = log.querySelector('[data-part="story-log"]')!;
    const line = log.querySelector(sel);
    const entries = log.querySelectorAll(".log-entry[data-id]");
    const newest = entries[entries.length - 1];
    const view = log.getBoundingClientRect();
    const box = line ? line.getBoundingClientRect() : null;
    return {
      present: !!line,
      last: !!line && entriesRoot.lastElementChild === line,
      belowNewest: !!box && !!newest && box.top >= newest.getBoundingClientRect().bottom,
      inView: !!box && box.top >= view.top && box.bottom <= view.bottom,
      bottomGap: log.scrollHeight - log.scrollTop - log.clientHeight,
      entries: entries.length,
    };
  }, selector);
}

// [docs/specs/browser_story_log.md] SCENARIO: 20
test("a story memory write keeps the log at its bottom without a duplicate status line", needsLayout, async ({ page, launch }) => {
  const engine = await launch(
    {
      narration: [{ text: "The hall falls quiet as the clock strikes." }],
      quantifier: [{ hold: true }],
      memory: [
        {
          text: JSON.stringify({
            entries: [
              {
                from: 1,
                to: 1,
                time: "Day 1",
                place: "Estate",
                took_part: [],
                others: [],
                what_happened: "Earlier events occurred.",
              },
            ],
            card_changes: [],
          }),
          hold: true,
        },
      ],
    },
    { prepareData: (dir) => prepareShortHistoryLimit(dir, 1_500) },
  );
  await openDashboard(page, engine);
  await waitForLoadedImages(page);
  await scrollStoryLogAndSettle(page, "bottom");

  const before = await readScroll(page);
  expect(before.overflows, "the opening overflows its container").toBe(true);
  expect(before.bottomGap).toBeLessThanOrEqual(8);

  await sendAction(page, "look at the hall");
  await expect(page.locator(ENTRIES)).toHaveCount(3);
  await expect(page.locator("#story-log .story-memory-line")).toHaveCount(0);

  await engine.release("quantifier");
  await expect(page.locator("#status-display")).toContainText("Writing the story memory", { timeout: 10_000 });
  await expect(page.locator("#story-log .story-memory-line")).toHaveCount(0);
  await expect.poll(async () => (await readScroll(page)).bottomGap).toBeLessThanOrEqual(8);

  const during = await readScroll(page);
  expect(during.newestInView).toBe(true);
  expect(during.entries).toBe(3);

  await engine.release("memory");
  await expect(page.locator("#status-display")).toHaveText("Ready", { timeout: 10_000 });
  await expect(page.locator("#story-log .story-memory-line")).toHaveCount(0);
  await expect(page.locator(ENTRIES)).toHaveCount(3);
});

function prepareSingleOpeningPicture(dataDir: string): void {
  const path = join(dataDir, "worlds/death_flag/world.json");
  const world = JSON.parse(readFileSync(path, "utf8"));
  const text: string = world.scenarios[0].text;
  const plain = text.replace(/!\[[^\]]*\]\([^)]+\)\n*/g, "").trim();
  world.scenarios[0].text = `${plain}\n\n![Game](data/images/death_flag/game.png)`;
  writeFileSync(path, JSON.stringify(world));
}

async function readSlowImage(page: Page) {
  return page.evaluate((sel) => {
    const log = document.getElementById("story-log")!;
    const picture = log.querySelector(sel) as HTMLImageElement | null;
    const entry = picture ? picture.closest(".log-entry") : null;
    return {
      rendered: !!picture,
      loaded: !!picture && picture.complete && picture.naturalWidth > 0,
      height: picture ? picture.getBoundingClientRect().height : 0,
      entryId: entry ? Number((entry as HTMLElement).dataset.id) : 0,
      overflows: log.scrollHeight > log.clientHeight,
      scrollTop: log.scrollTop,
      bottomGap: log.scrollHeight - log.scrollTop - log.clientHeight,
    };
  }, SLOW_IMAGE_SELECTOR);
}

interface SlowImageLoadReading {
  scrollTop: number;
  bottomGap: number;
  pictureInView: boolean;
}

async function installSlowImageLoadRecorder(page: Page): Promise<void> {
  await page.evaluate((sel) => {
    const w = window as unknown as { __slowImageLoadReadings?: SlowImageLoadReading[] };
    w.__slowImageLoadReadings = [];
    document.addEventListener(
      "load",
      (evt) => {
        const log = document.getElementById("story-log");
        const target = evt.target;
        if (!(target instanceof HTMLImageElement)) return;
        if (!log || !log.contains(target) || !target.matches(sel)) return;
        const view = log.getBoundingClientRect();
        const box = target.getBoundingClientRect();
        w.__slowImageLoadReadings!.push({
          scrollTop: log.scrollTop,
          bottomGap: log.scrollHeight - log.scrollTop - log.clientHeight,
          pictureInView: box.top < view.bottom && box.bottom > view.top,
        });
      },
      true,
    );
  }, SLOW_IMAGE_SELECTOR);
}

async function waitForSlowImageLoadReading(page: Page): Promise<SlowImageLoadReading> {
  await expect
    .poll(async () =>
      page.evaluate(
        () => ((window as unknown as { __slowImageLoadReadings?: SlowImageLoadReading[] }).__slowImageLoadReadings ?? []).length,
      ),
    )
    .toBeGreaterThanOrEqual(1);
  return page.evaluate(() => {
    const w = window as unknown as { __slowImageLoadReadings: SlowImageLoadReading[] };
    return w.__slowImageLoadReadings.shift()!;
  });
}

async function loadFirstScreenOfGame(page: Page): Promise<void> {
  await page.locator('[data-tab="games"]').click();
  await expect(page.locator(".games-panel")).toBeVisible();
  await page.locator('[data-tab="game"]').click();
  await expect(page.locator(ENTRIES).first()).toBeVisible();
}

async function waitForPendingSlowImage(page: Page): Promise<void> {
  await expect.poll(async () => {
    const img = await readSlowImage(page);
    return img.rendered && !img.loaded;
  }).toBe(true);
  const img = await readSlowImage(page);
  expect(img.height).toBeLessThan(30);
}

async function waitForLogBottom(page: Page): Promise<void> {
  await expect.poll(async () => {
    const img = await readSlowImage(page);
    return img.overflows && img.bottomGap <= 8;
  }).toBe(true);
}

// [docs/specs/browser_story_log.md] SCENARIO: 21
test("a picture that arrives after the swap keeps a bottom-pinned log at its bottom", needsLayout, async ({ page, launch }) => {
  // The shipped pictures: the one test that shows that the browser can draw one of them.
  const engine = await launch({}, { prepareData: prepareSingleOpeningPicture, shippedImages: true });
  const heldImage = holdRoutes(page, SLOW_IMAGE_URL);
  await heldImage.start();
  heldImage.setHeaderOverride({ "Cache-Control": "no-store" });

  await openDashboard(page, engine);
  await waitForPendingSlowImage(page);
  expect((await readSlowImage(page)).entryId).toBe(1);
  await waitForLogBottom(page);

  await heldImage.release();
  await expect.poll(async () => {
    const img = await readSlowImage(page);
    return img.loaded && img.height > 100 && img.bottomGap <= 8;
  }).toBe(true);
  expect((await readScroll(page)).newestInView).toBe(true);

  await heldImage.start();
  heldImage.setHeaderOverride({ "Cache-Control": "no-store" });
  await page.reload();
  await waitForScreen(page);
  await waitForPendingSlowImage(page);
  await waitForLogBottom(page);

  await scrollStoryLogAndSettle(page, 0);
  expect((await readScroll(page)).bottomGap).toBeGreaterThan(8);
  await scrollStoryLogAndSettle(page, "bottom");
  expect((await readScroll(page)).bottomGap).toBeLessThanOrEqual(8);

  await installSlowImageLoadRecorder(page);
  await heldImage.release();
  await waitForSlowImageLoadReading(page);
  await waitTwoFrames(page);
  const after = await readSlowImage(page);
  expect(after.height).toBeGreaterThan(100);
  expect(after.bottomGap).toBeLessThanOrEqual(8);
  expect((await readScroll(page)).newestInView).toBe(true);
});

// [docs/specs/browser_story_log.md] SCENARIO: 22
test("a picture that arrives after the swap leaves an unpinned log alone", needsLayout, async ({ page, launch }) => {
  const engine = await launch({}, { prepareData: prepareSingleOpeningPicture });
  const heldImage = holdRoutes(page, SLOW_IMAGE_URL);

  const assertUnpinnedAfterImage = async (expectedScrollTop: number, checkBelowFold: boolean) => {
    await installSlowImageLoadRecorder(page);
    await heldImage.release();
    const reading = await waitForSlowImageLoadReading(page);
    await waitTwoFrames(page);
    const after = await readSlowImage(page);
    expect(after.height).toBeGreaterThan(100);
    expect(reading.scrollTop).toBe(expectedScrollTop);
    expect(reading.bottomGap).toBeGreaterThan(8);
    if (checkBelowFold) {
      expect(reading.pictureInView).toBe(false);
    }
    expect(after.scrollTop).toBe(expectedScrollTop);
    expect(after.bottomGap).toBeGreaterThan(8);
  };

  await heldImage.start();
  heldImage.setHeaderOverride({ "Cache-Control": "no-store" });
  await openDashboard(page, engine);
  await waitForPendingSlowImage(page);
  await waitForLogBottom(page);

  await scrollStoryLogAndSettle(page, 0);
  const scrolledUp = await readScroll(page);
  expect(scrolledUp.bottomGap).toBeGreaterThan(8);
  await assertUnpinnedAfterImage(scrolledUp.scrollTop, true);

  await heldImage.start();
  heldImage.setHeaderOverride({ "Cache-Control": "no-store" });
  await loadFirstScreenOfGame(page);
  await waitForPendingSlowImage(page);
  await waitForLogBottom(page);
  const followed = await readScroll(page);

  await scrollStoryLogAndSettle(page, 0);
  expect((await readScroll(page)).scrollTop).toBe(0);
  await postExternalAction(page, engine.url, "look around");
  await expect(page.locator(ENTRIES)).toHaveCount(3);
  await expect(page.locator("#status-display")).toHaveText("Ready");

  await scrollStoryLogAndSettle(page, followed.scrollTop);
  const returned = await readScroll(page);
  expect(returned.scrollTop).toBe(followed.scrollTop);
  expect(returned.bottomGap).toBeGreaterThan(8);
  await expect(page.locator("#story-log")).not.toHaveAttribute("data-pinned-to-bottom", "");
  await assertUnpinnedAfterImage(returned.scrollTop, false);

  await heldImage.start();
  heldImage.setHeaderOverride({ "Cache-Control": "no-store" });
  await loadFirstScreenOfGame(page);
  await waitForPendingSlowImage(page);
  await enterEdit(page, "#entry-2");
  await scrollStoryLogAndSettle(page, "bottom");
  const atBottomEditing = await readScroll(page);
  expect(atBottomEditing.bottomGap).toBeLessThanOrEqual(8);
  await assertUnpinnedAfterImage(atBottomEditing.scrollTop, false);
  await expect(page.locator("#edit-textarea")).toBeVisible();
  await page.locator("[data-editing] .cancel-btn").click();
  await expect(page.locator("#edit-textarea")).toHaveCount(0);
});

// [docs/specs/browser_story_log.md] SCENARIO: 23
test("a load that adds the pending input row follows the log's bottom", needsLayout, async ({ page, launch }) => {
  const engine = await launch({ narration: [{ text: "The door swings open.", hold: true }] });
  await openDashboard(page, engine);
  await waitForLoadedImages(page);
  await scrollStoryLogAndSettle(page, "bottom");

  const before = await readScroll(page);
  expect(before.overflows, "the opening overflows its container").toBe(true);
  expect(before.bottomGap).toBeLessThanOrEqual(8);

  await sendAction(page, "look at the door");

  const pendingSel = '.log-entry.input[data-pending="input"]';
  await expect(page.locator(`#story-log ${pendingSel}`)).toBeVisible();
  await expect.poll(async () => (await readEndRow(page, pendingSel)).bottomGap).toBeLessThanOrEqual(8);

  const shown = await readEndRow(page, pendingSel);
  expect(shown.present).toBe(true);
  expect(shown.last).toBe(true);
  expect(shown.belowNewest).toBe(true);
  expect(shown.inView).toBe(true);
  expect(shown.entries).toBe(before.entries);

  await engine.release("narration");
  await expect(page.locator("#status-display")).toHaveText("Ready", { timeout: 10_000 });
});

const LATE_IMAGE_LOAD_MS = 400;

async function delayStoryLogImageLoadEvents(page: Page): Promise<void> {
  await page.addInitScript((delay) => {
    const w = window as unknown as { __replayedImageLoads?: number };
    w.__replayedImageLoads = 0;
    document.addEventListener(
      "load",
      (evt) => {
        const image = evt.target;
        if (!(image instanceof HTMLImageElement) || !image.closest("#story-log")) return;
        if ((evt as Event & { __replayed?: boolean }).__replayed) return;
        evt.stopImmediatePropagation();
        setTimeout(() => {
          const replay = new Event("load") as Event & { __replayed?: boolean };
          replay.__replayed = true;
          image.dispatchEvent(replay);
          w.__replayedImageLoads = (w.__replayedImageLoads ?? 0) + 1;
        }, delay);
      },
      true,
    );
  }, LATE_IMAGE_LOAD_MS);
}

// [docs/specs/browser_story_log.md] SCENARIO: 24
test("pictures that load late or fail to load leave a bottom-pinned log at its bottom", needsLayout, async ({ context, launch }) => {
  await test.step("pictures load late", async () => {
    const page = await context.newPage();
    try {
      const engine = await launch();
      await delayStoryLogImageLoadEvents(page);
      await openDashboard(page, engine);

      await expect
        .poll(async () =>
          page.evaluate(() => {
            const images = Array.from(document.querySelectorAll<HTMLImageElement>("#story-log img"));
            const replayed = (window as unknown as { __replayedImageLoads?: number }).__replayedImageLoads ?? 0;
            return images.length > 0 && images.every((img) => img.complete) && replayed >= images.length;
          }),
        )
        .toBe(true);
      await waitTwoFrames(page);

      const loaded = await readScroll(page);
      expect(loaded.overflows, "the opening overflows its container").toBe(true);
      expect(loaded.bottomGap, "the log ends at its bottom").toBeLessThanOrEqual(8);
      expect(loaded.newestInView, "the newest entry is in view").toBe(true);
    } finally {
      await page.close();
    }
  });

  await test.step("pictures fail to load", async () => {
    const page = await context.newPage();
    try {
      const engine = await launch();
      let failImages = () => {};
      const failing = new Promise<void>((resolve) => (failImages = resolve));
      await page.route("**/data/images/**", async (route) => {
        await failing;
        await route.fulfill({ status: 404, body: "" });
      });
      await openDashboard(page, engine);
      await expect(page.locator("#story-log img").first()).toBeAttached();
      await waitTwoFrames(page);
      const held = await readScroll(page);

      failImages();
      await waitForLoadedImages(page);
      await waitTwoFrames(page);

      const failed = await readScroll(page);
      expect(failed.scrollTop + failed.bottomGap, "the broken pictures grow the log").toBeGreaterThan(
        held.scrollTop + held.bottomGap,
      );
      expect(failed.bottomGap, "the log ends at its bottom").toBeLessThanOrEqual(8);
    } finally {
      await page.close();
    }
  });
});

interface VisibleText {
  text: string;
  top: number;
}

async function markVisibleText(page: Page): Promise<VisibleText[]> {
  return page.evaluate(() => {
    const log = document.getElementById("story-log")!;
    const view = log.getBoundingClientRect();
    const lines: VisibleText[] = [];
    const marked: Element[] = [];
    for (const element of log.querySelectorAll(".log-entry .text *")) {
      if ([...element.children].some((child) => (child.textContent ?? "").trim().length > 0)) continue;
      const text = (element.textContent ?? "").trim().replace(/\s+/g, " ");
      if (!text) continue;
      const box = element.getBoundingClientRect();
      if (box.bottom <= view.top || box.top >= view.bottom) continue;
      marked.push(element);
      lines.push({ text, top: box.top - view.top });
    }
    (window as unknown as { __readTextLines?: Element[] }).__readTextLines = marked;
    return lines;
  });
}

async function readMarkedText(page: Page): Promise<VisibleText[]> {
  return page.evaluate(() => {
    const log = document.getElementById("story-log")!;
    const view = log.getBoundingClientRect();
    const marked = (window as unknown as { __readTextLines?: Element[] }).__readTextLines ?? [];
    return marked.map((element) => ({
      text: (element.textContent ?? "").trim().replace(/\s+/g, " "),
      top: element.getBoundingClientRect().top - view.top,
    }));
  });
}

// [docs/specs/browser_story_log.md] SCENARIO: 25
test("a scrolled-up log keeps the text the player reads still while pictures load above", needsLayout, async ({ page, launch }) => {
  const engine = await launch();
  const heldImages = holdRoutes(page, "**/data/images/**");
  await heldImages.start();
  await openDashboard(page, engine);

  await expect.poll(async () => {
    return page.evaluate(() => document.querySelectorAll("#story-log img").length > 0);
  }).toBe(true);
  expect(
    await page.evaluate(() => document.getElementById("story-log")!.hasAttribute("data-pinned-to-bottom")),
    "the opening pins the log to its bottom",
  ).toBe(true);

  const box = (await page.locator("#story-log").boundingBox())!;
  await page.mouse.move(box.x + box.width / 2, box.y + box.height / 2);
  await page.mouse.wheel(0, -1200);
  await waitTwoFrames(page);
  await expect
    .poll(async () => page.evaluate(() => document.getElementById("story-log")!.hasAttribute("data-pinned-to-bottom")))
    .toBe(false);

  const before = await readScroll(page);
  expect(before.bottomGap, "the log is scrolled away from its bottom").toBeGreaterThan(8);
  const above = await page.evaluate(() => {
    const log = document.getElementById("story-log")!;
    const view = log.getBoundingClientRect();
    return [...log.querySelectorAll("img")].filter((img) => img.getBoundingClientRect().bottom <= view.top).length;
  });
  expect(above, "pictures load above the viewport").toBeGreaterThan(0);
  const linesBefore = await markVisibleText(page);
  expect(linesBefore.length, "the player reads text in the viewport").toBeGreaterThan(0);

  await heldImages.release();
  await waitForLoadedImages(page);
  await waitTwoFrames(page);

  const linesAfter = await readMarkedText(page);
  expect(linesAfter.length).toBe(linesBefore.length);
  expect(
    Math.abs(linesAfter[0].top - linesBefore[0].top),
    `the text the player reads stays where it was: ${linesBefore[0].text}`,
  ).toBeLessThanOrEqual(2);
});

// [docs/specs/browser_story_log.md] SCENARIO: 26
test("a pinned log follows a longer Retry, Swipe switch, saved edit, and Retrigger, and stays pinned for the next Narration", needsLayout, async ({ context, launch }) => {
  test.setTimeout(60_000);
  await test.step("longer Retry, Swipe switch, and saved edit", async () => {
    const page = await context.newPage();
    try {
      const road = Array.from({ length: 30 }, (_, i) => `Step ${i + 1} of the road.`).join("\n\n");
      const longSwipe = Array.from({ length: 40 }, (_, i) => `Longer swipe paragraph ${i + 1}.`).join("\n\n");
      const engine = await launch({
        narration: [
          { text: road },
          { text: "Short first narration." },
          { text: longSwipe },
          { text: "Short third swipe." },
          { text: "Follow-up after in-place growth." },
        ],
      });
      await openDashboard(page, engine);
      await sendAction(page, "walk the road");
      await expect(page.locator("#story-log")).toContainText("Step 30 of the road.");
      await expect(page.locator("#status-display")).toHaveText("Ready");

      await sendAction(page, "listen");
      await expect(page.locator("#story-log")).toContainText("Short first narration.");
      await expect(page.locator("#status-display")).toHaveText("Ready");
      await waitForLoadedImages(page);
      await scrollStoryLogAndSettle(page, "bottom");
      await expect.poll(async () => (await readScroll(page)).bottomGap).toBeLessThanOrEqual(8);
      await expect(page.locator("#story-log")).toHaveAttribute("data-pinned-to-bottom", "");

      await page.locator('#story-log .swipe-btn[title="Retry"]').click();
      await expect(page.locator("#story-log .swipe-counter")).toHaveText("2 / 2");
      await expect(page.locator("#story-log")).toContainText("Longer swipe paragraph 40.");
      await expect(page.locator("#status-display")).toHaveText("Ready");
      await expect.poll(async () => (await readScroll(page)).bottomGap, "longer Retry follows bottom").toBeLessThanOrEqual(8);
      expect((await readScroll(page)).newestInView).toBe(true);
      await expect(page.locator("#story-log")).toHaveAttribute("data-pinned-to-bottom", "");

      await page.locator('#story-log .swipe-btn[title="Retry"]').click();
      await expect(page.locator("#story-log .swipe-counter")).toHaveText("3 / 3");
      await expect(page.locator("#story-log")).toContainText("Short third swipe.");
      await expect(page.locator("#status-display")).toHaveText("Ready");
      await expect.poll(async () => (await readScroll(page)).bottomGap).toBeLessThanOrEqual(8);

      await page.locator('#story-log .swipe-btn[title="Previous swipe"]').click();
      await expect(page.locator("#story-log .swipe-counter")).toHaveText("2 / 3");
      await expect(page.locator("#story-log")).toContainText("Longer swipe paragraph 40.");
      await expect.poll(async () => (await readScroll(page)).bottomGap, "longer Swipe switch follows bottom").toBeLessThanOrEqual(8);
      expect((await readScroll(page)).newestInView).toBe(true);
      await expect(page.locator("#story-log")).toHaveAttribute("data-pinned-to-bottom", "");

      await page.locator(`${ENTRIES} .edit-btn`).last().evaluate((btn: HTMLElement) => btn.click());
      await expect(page.locator("#edit-textarea")).toBeVisible();
      const longEdit = Array.from({ length: 50 }, (_, i) => `Edited paragraph ${i + 1} of the message.`).join("\n\n");
      await page.locator("#edit-textarea").fill(longEdit);
      await page.locator("#edit-textarea").press("Control+Enter");
      await expect(page.locator("#edit-textarea")).toHaveCount(0);
      await expect(page.locator("#story-log")).toContainText("Edited paragraph 50 of the message.");
      await expect.poll(async () => (await readScroll(page)).bottomGap, "saved longer edit follows bottom").toBeLessThanOrEqual(8);
      expect((await readScroll(page)).newestInView).toBe(true);
      await expect(page.locator("#story-log")).toHaveAttribute("data-pinned-to-bottom", "");

      await postExternalAction(page, engine.url, "continue onward");
      await expect(page.locator("#story-log")).toContainText("Follow-up after in-place growth.");
      await expect.poll(async () => (await readScroll(page)).bottomGap, "next Narration follows bottom").toBeLessThanOrEqual(8);
      expect((await readScroll(page)).newestInView).toBe(true);
    } finally {
      await page.close();
    }
  });

  await test.step("Retrigger event Narration", async () => {
    const page = await context.newPage();
    try {
      const road = Array.from({ length: 30 }, (_, i) => `Step ${i + 1} of the road.`).join("\n\n");
      const longEvent = Array.from({ length: 40 }, (_, i) => `Retriggered paragraph ${i + 1} of the event.`).join("\n\n");
      const engine = await launch(
        {
          narration: [
            { text: road },
            { text: "First gate event." },
            { text: "Short narration before failed event." },
            { status: 500, body: "event narration failed" },
            { text: longEvent },
            { text: "After Retrigger." },
          ],
        },
        { prepareData: prepareRepeatingEventTrigger },
      );
      await openDashboard(page, engine);
      await sendAction(page, "walk the road");
      await expect(page.locator("#story-log")).toContainText("First gate event.");
      await expect(page.locator("#status-display")).toHaveText("Ready");

      await sendAction(page, "open the gate");
      await expect(page.locator("#story-log")).toContainText("Short narration before failed event.");
      await expect(page.locator("#status-display")).toContainText("The language model could not be reached.");
      await expect(page.locator(`${ENTRIES} .retrigger-btn`).last()).toBeVisible();
      await waitForLoadedImages(page);
      await scrollStoryLogAndSettle(page, "bottom");
      await expect.poll(async () => (await readScroll(page)).bottomGap).toBeLessThanOrEqual(8);
      await expect(page.locator("#story-log")).toHaveAttribute("data-pinned-to-bottom", "");

      await page.locator(`${ENTRIES} .retrigger-btn`).last().click();
      await expect(page.locator("#story-log")).toContainText("Retriggered paragraph 40 of the event.");
      await expect(page.locator("#status-display")).toHaveText("Ready");
      await expect.poll(async () => (await readScroll(page)).bottomGap, "Retrigger event Narration follows bottom").toBeLessThanOrEqual(8);
      expect((await readScroll(page)).newestInView).toBe(true);
      await expect(page.locator("#story-log")).toHaveAttribute("data-pinned-to-bottom", "");

      await postExternalAction(page, engine.url, "step through");
      await expect(page.locator("#story-log")).toContainText("After Retrigger.");
      await expect.poll(async () => (await readScroll(page)).bottomGap, "next Narration follows bottom").toBeLessThanOrEqual(8);
      expect((await readScroll(page)).newestInView).toBe(true);
    } finally {
      await page.close();
    }
  });
});

function prepareRepeatingEventTrigger(dataDir: string): void {
  writeFileSync(
    join(dataDir, "worlds/death_flag/triggers.json"),
    JSON.stringify([{ key: "gate", repeat: true, narration: { name: "The gate opens", narration_prompt: "The gate opens." } }]),
  );
}

// [docs/specs/browser_story_log.md] SCENARIO: 27
test("a pinned log keeps its bottom when the viewport narrows, when an edit cancels, or when re-pinned during edit", needsLayout, async ({ context, launch }) => {
  test.setTimeout(60_000);
  await test.step("viewport narrows", async () => {
    const page = await context.newPage();
    try {
      const longLine = "Long line of story text that wraps across many more lines when the viewport narrows to mobile width.";
      const road = Array.from({ length: 24 }, (_, i) => `Step ${i + 1}: ${longLine}`).join("\n\n");
      const engine = await launch({
        narration: [{ text: road }, { text: "Narration after narrowing." }],
      });
      await page.setViewportSize({ width: 768, height: 720 });
      await openDashboard(page, engine);
      await sendAction(page, "walk");
      await expect(page.locator("#story-log")).toContainText("Step 24:");
      await expect(page.locator("#status-display")).toHaveText("Ready");
      await waitForLoadedImages(page);
      await scrollStoryLogAndSettle(page, "bottom");
      await expect.poll(async () => (await readScroll(page)).bottomGap).toBeLessThanOrEqual(8);
      await expect(page.locator("#story-log")).toHaveAttribute("data-pinned-to-bottom", "");

      const before = await page.evaluate(() => {
        const log = document.getElementById("story-log")!;
        return { clientWidth: log.clientWidth, scrollHeight: log.scrollHeight };
      });

      await page.setViewportSize({ width: 375, height: 720 });
      await waitTwoFrames(page);

      const after = await page.evaluate(() => {
        const log = document.getElementById("story-log")!;
        return { clientWidth: log.clientWidth, scrollHeight: log.scrollHeight };
      });
      expect(after.clientWidth).toBeLessThan(before.clientWidth);
      expect(after.scrollHeight).toBeGreaterThan(before.scrollHeight);
      await expect.poll(async () => (await readScroll(page)).bottomGap, "narrowed log stays at bottom").toBeLessThanOrEqual(8);
      expect((await readScroll(page)).newestInView).toBe(true);
      await expect(page.locator("#story-log")).toHaveAttribute("data-pinned-to-bottom", "");

      await postExternalAction(page, engine.url, "keep going");
      await expect(page.locator("#story-log")).toContainText("Narration after narrowing.");
      await expect.poll(async () => (await readScroll(page)).bottomGap, "next Narration follows bottom").toBeLessThanOrEqual(8);
      expect((await readScroll(page)).newestInView).toBe(true);
    } finally {
      await page.close();
    }
  });

  await test.step("cancelling an edit on a long last Message", async () => {
    const page = await context.newPage();
    try {
      const longLast = Array.from({ length: 50 }, (_, i) => `Long paragraph ${i + 1} of the last message.`).join("\n\n");
      const engine = await launch({
        narration: [{ text: longLast }, { text: "Narration after cancel." }],
      });
      await openDashboard(page, engine);
      await sendAction(page, "look");
      await expect(page.locator("#story-log")).toContainText("Long paragraph 50 of the last message.");
      await expect(page.locator("#status-display")).toHaveText("Ready");
      await waitForLoadedImages(page);
      await scrollStoryLogAndSettle(page, "bottom");
      await expect.poll(async () => (await readScroll(page)).bottomGap).toBeLessThanOrEqual(8);
      await expect(page.locator("#story-log")).toHaveAttribute("data-pinned-to-bottom", "");

      const original = await page.locator(`${ENTRIES} .text`).last().innerText();
      await page.locator(`${ENTRIES} .edit-btn`).last().evaluate((btn: HTMLElement) => btn.click());
      await expect(page.locator("#edit-textarea")).toBeVisible();
      await page.locator("#edit-textarea").fill("Abandoned draft.");
      await page.locator("#edit-textarea").press("Escape");

      await expect(page.locator("#edit-textarea")).toHaveCount(0);
      expect(await page.locator(`${ENTRIES} .text`).last().innerText()).toBe(original);
      await expect(page.locator(`${ENTRIES} .edit-btn`).last()).toBeFocused();
      await expect.poll(async () => (await readScroll(page)).bottomGap, "Escape stays at bottom").toBeLessThanOrEqual(8);
      await expect(page.locator("#story-log")).toHaveAttribute("data-pinned-to-bottom", "");

      await page.locator(`${ENTRIES} .edit-btn`).last().click();
      await expect(page.locator("#edit-textarea")).toBeVisible();
      await scrollStoryLogAndSettle(page, "bottom");
      await page.locator("[data-editing] .cancel-btn").click();
      await expect(page.locator("#edit-textarea")).toHaveCount(0);
      await expect(page.locator(`${ENTRIES} .edit-btn`).last()).toBeFocused();
      await expect.poll(async () => (await readScroll(page)).bottomGap, "Cancel stays at bottom").toBeLessThanOrEqual(8);
      await expect(page.locator("#story-log")).toHaveAttribute("data-pinned-to-bottom", "");

      await postExternalAction(page, engine.url, "step forward");
      await expect(page.locator("#story-log")).toContainText("Narration after cancel.");
      await expect.poll(async () => (await readScroll(page)).bottomGap, "next Narration follows bottom").toBeLessThanOrEqual(8);
    } finally {
      await page.close();
    }
  });

  await test.step("scrolling to bottom while editing re-pins across Cancel and Save", async () => {
    const page = await context.newPage();
    try {
      const road = Array.from({ length: 30 }, (_, i) => `Step ${i + 1} of the road.`).join("\n\n");
      const engine = await launch({
        narration: [{ text: road }, { text: "Short last narration." }],
      });
      await openDashboard(page, engine);
      await sendAction(page, "walk");
      await expect(page.locator("#story-log")).toContainText("Step 30 of the road.");
      await expect(page.locator("#status-display")).toHaveText("Ready");

      await sendAction(page, "listen");
      await expect(page.locator("#story-log")).toContainText("Short last narration.");
      await expect(page.locator("#status-display")).toHaveText("Ready");
      await waitForLoadedImages(page);

      const scrollToEntryTwo = async () => {
        await page.evaluate(() => {
          const log = document.getElementById("story-log")!;
          const entry = log.querySelectorAll(".log-entry[data-id]")[1] as HTMLElement;
          log.scrollTop = Math.max(0, entry.offsetTop - 20);
        });
        await waitTwoFrames(page);
        expect((await readScroll(page)).bottomGap).toBeGreaterThan(100);
        await expect(page.locator("#story-log")).not.toHaveAttribute("data-pinned-to-bottom", "");
      };

      await scrollToEntryTwo();
      await page.locator(`${ENTRIES} .edit-btn`).nth(1).click();
      await expect(page.locator("#edit-textarea")).toBeVisible();
      expect((await readScroll(page)).bottomGap).toBeGreaterThan(100);
      await expect(page.locator("#story-log")).not.toHaveAttribute("data-pinned-to-bottom", "");

      await scrollStoryLogAndSettle(page, "bottom");
      await expect.poll(async () => (await readScroll(page)).bottomGap).toBeLessThanOrEqual(8);
      await expect(page.locator("#story-log")).toHaveAttribute("data-pinned-to-bottom", "");

      await page.locator("#edit-textarea").press("Escape");
      await expect(page.locator("#edit-textarea")).toHaveCount(0);
      await expect.poll(async () => (await readScroll(page)).bottomGap, "Cancel keeps pinned bottom").toBeLessThanOrEqual(8);
      await expect(page.locator("#story-log")).toHaveAttribute("data-pinned-to-bottom", "");
      await waitTwoFrames(page);

      await scrollToEntryTwo();
      await page.locator(`${ENTRIES} .edit-btn`).nth(1).click();
      await expect(page.locator("#edit-textarea")).toBeVisible();
      const longEdit = Array.from({ length: 40 }, (_, i) => `Re-pinned edit ${i + 1}.`).join("\n\n");
      await page.locator("#edit-textarea").fill(longEdit);
      await scrollStoryLogAndSettle(page, "bottom");
      await expect.poll(async () => (await readScroll(page)).bottomGap).toBeLessThanOrEqual(8);
      await expect(page.locator("#story-log")).toHaveAttribute("data-pinned-to-bottom", "");

      await page.locator("#edit-textarea").press("Control+Enter");
      await expect(page.locator("#edit-textarea")).toHaveCount(0);
      await expect(page.locator("#story-log")).toContainText("Re-pinned edit 40.");
      await expect.poll(async () => (await readScroll(page)).bottomGap, "Save follows re-pinned bottom").toBeLessThanOrEqual(8);
      await expect(page.locator("#story-log")).toHaveAttribute("data-pinned-to-bottom", "");
    } finally {
      await page.close();
    }
  });
});

// [docs/specs/browser_story_log.md] SCENARIO: 28
test("a scrolled-up log keeps its reading position across resize, edits, swipes, retriggers, and deletes", needsLayout, async ({ context, launch }) => {
  test.setTimeout(90_000);
  await test.step("resize, edits, swipes, and deletes", async () => {
    const page = await context.newPage();
    try {
      const longLine = "Long line of story text that wraps across many lines when the viewport narrows.";
      const road = Array.from({ length: 24 }, (_, i) => `Step ${i + 1}: ${longLine}`).join("\n\n");
      const longRetry = Array.from({ length: 40 }, (_, i) => `Long retry paragraph ${i + 1}.`).join("\n\n");
      const engine = await launch({
        narration: [
          { text: road },
          { text: "Initial short reply." },
          { text: longRetry },
          { text: "Shorter second retry." },
          { text: "Entry to delete." },
        ],
      });
      await page.setViewportSize({ width: 768, height: 720 });
      await openDashboard(page, engine);
      await sendAction(page, "walk");
      await expect(page.locator("#story-log")).toContainText("Step 24:");
      await expect(page.locator("#status-display")).toHaveText("Ready");

      await sendAction(page, "listen");
      await expect(page.locator("#story-log")).toContainText("Initial short reply.");
      await expect(page.locator("#status-display")).toHaveText("Ready");
      await waitForLoadedImages(page);

      await scrollStoryLogAndSettle(page, "bottom");
      const box = (await page.locator("#story-log").boundingBox())!;
      await page.mouse.move(box.x + box.width / 2, box.y + box.height / 2);
      await page.mouse.wheel(0, -1400);
      await waitTwoFrames(page);
      await expect.poll(async () => (await readScroll(page)).bottomGap).toBeGreaterThan(100);
      await expect(page.locator("#story-log")).not.toHaveAttribute("data-pinned-to-bottom", "");

      const linesBefore = await markVisibleText(page);
      expect(linesBefore.length).toBeGreaterThan(0);

      await page.setViewportSize({ width: 375, height: 720 });
      await waitTwoFrames(page);
      const linesAfter = await readMarkedText(page);
      expect(Math.abs(linesAfter[0].top - linesBefore[0].top)).toBeLessThanOrEqual(2);
      await expect(page.locator("#story-log")).not.toHaveAttribute("data-pinned-to-bottom", "");

      await page.setViewportSize({ width: 768, height: 720 });
      await waitTwoFrames(page);
      const editVisibleTop = await page.evaluate(() => {
        const log = document.getElementById("story-log")!;
        const entry = log.querySelectorAll(".log-entry[data-id]")[1] as HTMLElement;
        log.scrollTop = Math.max(0, entry.offsetTop - 20);
        return log.scrollTop;
      });
      await waitTwoFrames(page);
      expect((await readScroll(page)).bottomGap).toBeGreaterThan(100);

      await page.locator(`${ENTRIES} .edit-btn`).nth(1).click();
      await expect(page.locator("#edit-textarea")).toBeVisible();
      await page.locator("#edit-textarea").fill("Abandoned with Escape while scrolled up.");
      await page.locator("#edit-textarea").press("Escape");
      await expect(page.locator("#edit-textarea")).toHaveCount(0);
      await waitTwoFrames(page);
      expect((await readScroll(page)).scrollTop).toBe(editVisibleTop);
      await expect(page.locator("#story-log")).not.toHaveAttribute("data-pinned-to-bottom", "");

      await page.locator(`${ENTRIES} .edit-btn`).nth(1).click();
      await expect(page.locator("#edit-textarea")).toBeVisible();
      await page.locator("#edit-textarea").fill("Abandoned with Cancel while scrolled up.");
      await page.locator("[data-editing] .cancel-btn").click();
      await expect(page.locator("#edit-textarea")).toHaveCount(0);
      await waitTwoFrames(page);
      expect((await readScroll(page)).scrollTop).toBe(editVisibleTop);
      await expect(page.locator("#story-log")).not.toHaveAttribute("data-pinned-to-bottom", "");

      await page.locator(`${ENTRIES} .edit-btn`).nth(1).click();
      await expect(page.locator("#edit-textarea")).toBeVisible();
      const longEdit = Array.from({ length: 40 }, (_, i) => `Saved long edit ${i + 1}.`).join("\n\n");
      await page.locator("#edit-textarea").fill(longEdit);
      await page.locator("#edit-textarea").press("Control+Enter");
      await expect(page.locator("#edit-textarea")).toHaveCount(0);
      await expect(page.locator("#story-log")).toContainText("Saved long edit 40.");
      await waitTwoFrames(page);
      expect((await readScroll(page)).scrollTop).toBe(editVisibleTop);
      await expect(page.locator("#story-log")).not.toHaveAttribute("data-pinned-to-bottom", "");

      await scrollStoryLogAndSettle(page, 120);
      expect((await readScroll(page)).scrollTop).toBe(120);

      await page.locator('#story-log .swipe-btn[title="Retry"]').evaluate((btn: HTMLElement) => btn.click());
      await expect(page.locator("#story-log .swipe-counter")).toHaveText("2 / 2");
      await expect(page.locator("#story-log")).toContainText("Long retry paragraph 40.");
      await expect(page.locator("#status-display")).toHaveText("Ready");
      await waitTwoFrames(page);
      expect((await readScroll(page)).scrollTop).toBe(120);
      await expect(page.locator("#story-log")).not.toHaveAttribute("data-pinned-to-bottom", "");

      await page.locator('#story-log .swipe-btn[title="Retry"]').evaluate((btn: HTMLElement) => btn.click());
      await expect(page.locator("#story-log .swipe-counter")).toHaveText("3 / 3");
      await expect(page.locator("#story-log")).toContainText("Shorter second retry.");
      await expect(page.locator("#status-display")).toHaveText("Ready");
      await page.locator('#story-log .swipe-btn[title="Previous swipe"]').evaluate((btn: HTMLElement) => btn.click());
      await expect(page.locator("#story-log .swipe-counter")).toHaveText("2 / 3");
      await expect(page.locator("#story-log")).toContainText("Long retry paragraph 40.");
      await waitTwoFrames(page);
      expect((await readScroll(page)).scrollTop).toBe(120);
      await expect(page.locator("#story-log")).not.toHaveAttribute("data-pinned-to-bottom", "");

      await page.evaluate(() => {
        const log = document.getElementById("story-log")!;
        const entries = log.querySelectorAll(".log-entry[data-id]");
        const last = entries[entries.length - 1] as HTMLElement;
        log.scrollTop = Math.max(0, last.offsetTop - 120);
      });
      await waitTwoFrames(page);
      expect((await readScroll(page)).bottomGap).toBeGreaterThan(100);
      await expect(page.locator("#story-log")).not.toHaveAttribute("data-pinned-to-bottom", "");

      await page.locator(`${ENTRIES} .edit-btn`).last().click();
      await expect(page.locator("#edit-textarea")).toBeVisible();
      const longerLastEdit = Array.from({ length: 50 }, (_, i) => `Saved last edit ${i + 1}.`).join("\n\n");
      await page.locator("#edit-textarea").fill(longerLastEdit);
      const beforeSaveTop = (await readScroll(page)).scrollTop;
      expect((await readScroll(page)).bottomGap).toBeGreaterThan(8);
      await page.locator("#edit-textarea").press("Control+Enter");
      await expect(page.locator("#edit-textarea")).toHaveCount(0);
      await expect(page.locator("#story-log")).toContainText("Saved last edit 50.");
      await waitTwoFrames(page);
      expect((await readScroll(page)).scrollTop).toBe(beforeSaveTop);
      expect((await readScroll(page)).bottomGap).toBeGreaterThan(100);
      await expect(page.locator("#story-log")).not.toHaveAttribute("data-pinned-to-bottom", "");

      await scrollStoryLogAndSettle(page, 120);
      expect((await readScroll(page)).scrollTop).toBe(120);

      await postExternalAction(page, engine.url, "extra step");
      await expect(page.locator("#story-log")).toContainText("Entry to delete.");
      await expect(page.locator("#status-display")).toHaveText("Ready");
      const countBeforeDelete = await page.locator(ENTRIES).count();

      await acceptDialogs(page);
      await page.locator(`${ENTRIES} .delete-btn`).last().evaluate((btn: HTMLElement) => btn.click());
      await expect(page.locator(ENTRIES)).toHaveCount(countBeforeDelete - 1);
      await waitTwoFrames(page);
      const afterDelete = await readScroll(page);
      expect(afterDelete.overflows).toBe(true);
      expect(afterDelete.scrollTop).toBe(120);
      expect(afterDelete.bottomGap).toBeGreaterThan(100);
      await expect(page.locator("#story-log")).not.toHaveAttribute("data-pinned-to-bottom", "");
    } finally {
      await page.close();
    }
  });

  await test.step("Retrigger event Narration", async () => {
    const page = await context.newPage();
    try {
      const road = Array.from({ length: 30 }, (_, i) => `Step ${i + 1} of the road.`).join("\n\n");
      const longEvent = Array.from({ length: 40 }, (_, i) => `Retriggered paragraph ${i + 1}.`).join("\n\n");
      const engine = await launch(
        {
          narration: [
            { text: road },
            { status: 500, body: "event narration failed" },
            { text: longEvent },
          ],
        },
        { prepareData: prepareEventTrigger },
      );
      await openDashboard(page, engine);
      await sendAction(page, "open the gate");
      await expect(page.locator("#story-log")).toContainText("Step 30 of the road.");
      await expect(page.locator("#status-display")).toContainText("The language model could not be reached.");
      await expect(page.locator(`${ENTRIES} .retrigger-btn`).last()).toBeVisible();
      await waitForLoadedImages(page);

      await scrollStoryLogAndSettle(page, 120);
      expect((await readScroll(page)).bottomGap).toBeGreaterThan(100);
      await expect(page.locator("#story-log")).not.toHaveAttribute("data-pinned-to-bottom", "");

      await page.locator(`${ENTRIES} .retrigger-btn`).last().evaluate((btn: HTMLElement) => btn.click());
      await expect(page.locator("#story-log")).toContainText("Retriggered paragraph 40.");
      await expect(page.locator("#status-display")).toHaveText("Ready");
      await waitTwoFrames(page);
      const after = await readScroll(page);
      expect(after.scrollTop).toBe(120);
      expect(after.bottomGap).toBeGreaterThan(100);
      await expect(page.locator("#story-log")).not.toHaveAttribute("data-pinned-to-bottom", "");
    } finally {
      await page.close();
    }
  });

  await test.step("scrolling up while editing unpins across Cancel and Save", async () => {
    const page = await context.newPage();
    try {
      const longLast = Array.from({ length: 30 }, (_, i) => `Step ${i + 1} of the last narration.`).join("\n\n");
      const engine = await launch({
        narration: [{ text: longLast }],
      });
      await openDashboard(page, engine);
      await sendAction(page, "walk");
      await expect(page.locator("#story-log")).toContainText("Step 30 of the last narration.");
      await expect(page.locator("#status-display")).toHaveText("Ready");
      await waitForLoadedImages(page);

      const wheelUp = async (deltaY: number) => {
        const box = (await page.locator("#story-log").boundingBox())!;
        await page.mouse.move(box.x + box.width / 2, box.y + box.height / 2);
        await page.mouse.wheel(0, deltaY);
        await waitTwoFrames(page);
      };

      await page.locator(`${ENTRIES} .edit-btn`).last().evaluate((btn: HTMLElement) => btn.click());
      await expect(page.locator("#edit-textarea")).toBeVisible();
      await scrollStoryLogAndSettle(page, "bottom");
      await expect.poll(async () => (await readScroll(page)).bottomGap).toBeLessThanOrEqual(8);
      await expect(page.locator("#story-log")).toHaveAttribute("data-pinned-to-bottom", "");

      await wheelUp(-180);
      const scrolledDuringCancel = await readScroll(page);
      expect(scrolledDuringCancel.bottomGap).toBeGreaterThan(100);
      await expect(page.locator("#story-log")).not.toHaveAttribute("data-pinned-to-bottom", "");

      await page.locator("[data-editing] .cancel-btn").click();
      await expect(page.locator("#edit-textarea")).toHaveCount(0);
      await waitTwoFrames(page);
      expect((await readScroll(page)).scrollTop).toBe(scrolledDuringCancel.scrollTop);
      expect((await readScroll(page)).bottomGap).toBeGreaterThan(100);
      await expect(page.locator("#story-log")).not.toHaveAttribute("data-pinned-to-bottom", "");

      await page.locator(`${ENTRIES} .edit-btn`).last().evaluate((btn: HTMLElement) => btn.click());
      await expect(page.locator("#edit-textarea")).toBeVisible();
      await scrollStoryLogAndSettle(page, "bottom");
      await expect.poll(async () => (await readScroll(page)).bottomGap).toBeLessThanOrEqual(8);
      await expect(page.locator("#story-log")).toHaveAttribute("data-pinned-to-bottom", "");

      await wheelUp(-180);
      const scrolledDuringSave = await readScroll(page);
      expect(scrolledDuringSave.bottomGap).toBeGreaterThan(100);
      await expect(page.locator("#story-log")).not.toHaveAttribute("data-pinned-to-bottom", "");

      const longEdit = Array.from({ length: 40 }, (_, i) => `Saved paragraph ${i + 1}.`).join("\n\n");
      await page.locator("#edit-textarea").evaluate((ta: HTMLTextAreaElement, value: string) => {
        ta.value = value;
      }, longEdit);
      await page.locator("[data-editing] .save-btn").click();
      await expect(page.locator("#edit-textarea")).toHaveCount(0);
      await expect(page.locator("#story-log")).toContainText("Saved paragraph 40.");
      await waitTwoFrames(page);
      expect((await readScroll(page)).scrollTop).toBe(scrolledDuringSave.scrollTop);
      expect((await readScroll(page)).bottomGap).toBeGreaterThan(100);
      await expect(page.locator("#story-log")).not.toHaveAttribute("data-pinned-to-bottom", "");
    } finally {
      await page.close();
    }
  });
});

// [docs/specs/browser_story_log.md] SCENARIO: 29
test("clicking load earlier messages prepends 50 earlier messages with zero reading-position jump", needsLayout, async ({
  page,
  launch,
}) => {
  const engine = await launch({
    narration: Array.from({ length: 60 }, (_, i) => ({ text: `Story step ${i + 1}.` })),
  });
  await seed120MessageGame(page, engine);
  await openDashboard(page, engine);
  await waitForLoadedImages(page);

  await expect(page.locator(ENTRIES)).toHaveCount(50);
  await expect(page.locator("#entry-71")).toBeVisible();
  await expect(page.locator("#entry-1")).toHaveCount(0);
  await expect(page.locator("#story-log .world-description")).toHaveCount(0);
  const loadBtn = page.locator("#story-log .load-earlier-btn");
  await expect(loadBtn).toBeVisible();
  await expect(loadBtn).toHaveAttribute("data-earlier-from", "21");

  await scrollStoryLogAndSettle(page, 0);
  const loads = recordScreenLoads(page);
  const anchorBefore = await page.evaluate(() => {
    const log = document.getElementById("story-log")!;
    const logRect = log.getBoundingClientRect();
    const entries = Array.from(log.querySelectorAll(".log-entry[data-id]")) as HTMLElement[];
    const visible = entries.find((el) => {
      const r = el.getBoundingClientRect();
      return r.bottom > logRect.top && r.top < logRect.bottom;
    })!;
    return {
      id: visible.dataset.id!,
      offset: visible.getBoundingClientRect().top - logRect.top,
    };
  });

  await loadBtn.click();
  await expect(page.locator(ENTRIES)).toHaveCount(100);
  await waitTwoFrames(page);

  const firstPrependLoad = loads.find((l) => l.storyFrom === "21");
  expect(firstPrependLoad).toBeDefined();
  expect(firstPrependLoad!.written).toContain("story-log");

  const anchorAfter1 = await page.evaluate((id) => {
    const log = document.getElementById("story-log")!;
    const el = log.querySelector(`.log-entry[data-id="${id}"]`)!;
    return {
      offset: el.getBoundingClientRect().top - log.getBoundingClientRect().top,
      scrollTop: log.scrollTop,
      bottomGap: log.scrollHeight - log.scrollTop - log.clientHeight,
      pinned: log.hasAttribute("data-pinned-to-bottom"),
    };
  }, anchorBefore.id);
  expect(Math.abs(anchorAfter1.offset - anchorBefore.offset)).toBeLessThanOrEqual(2);
  expect(anchorAfter1.scrollTop).toBeGreaterThan(0);
  expect(anchorAfter1.bottomGap).toBeGreaterThan(100);
  expect(anchorAfter1.pinned).toBe(false);

  await expect(loadBtn).toHaveAttribute("data-earlier-from", "1");
  await scrollStoryLogAndSettle(page, 0);
  const anchorBefore2 = await page.evaluate(() => {
    const log = document.getElementById("story-log")!;
    const logRect = log.getBoundingClientRect();
    const entry = log.querySelector("#entry-21")!;
    return entry.getBoundingClientRect().top - logRect.top;
  });

  await loadBtn.click();
  await expect(page.locator(ENTRIES)).toHaveCount(120);
  await waitTwoFrames(page);

  await expect(loadBtn).toHaveCount(0);
  await expect(page.locator("#story-log .world-description")).toBeVisible();
  const anchorAfter2 = await page.evaluate(() => {
    const log = document.getElementById("story-log")!;
    const entry = log.querySelector("#entry-21")!;
    return {
      offset: entry.getBoundingClientRect().top - log.getBoundingClientRect().top,
      pinned: log.hasAttribute("data-pinned-to-bottom"),
    };
  });
  expect(Math.abs(anchorAfter2.offset - anchorBefore2)).toBeLessThanOrEqual(2);
  expect(anchorAfter2.pinned).toBe(false);
});

// [docs/specs/browser_story_log.md] SCENARIO: 30
test("a live session keeps the loaded top message in view across new actions", needsLayout, async ({ page, launch }) => {
  const engine = await launch({
    narration: [
      ...Array.from({ length: 60 }, (_, i) => ({ text: `Story step ${i + 1}.` })),
      { text: "Fresh narration after loading back to opening." },
    ],
  });
  await seed120MessageGame(page, engine);
  await openDashboard(page, engine);
  await expect(page.locator(ENTRIES)).toHaveCount(50);

  await page.locator("#story-log .load-earlier-btn").click();
  await expect(page.locator(ENTRIES)).toHaveCount(100);
  await page.locator("#story-log .load-earlier-btn").click();
  await expect(page.locator(ENTRIES)).toHaveCount(120);

  await scrollStoryLogAndSettle(page, "bottom");
  await sendAction(page, "keep message 1 in view");
  await expect(page.locator("#story-log")).toContainText("Fresh narration after loading back to opening.");
  await expect(page.locator(ENTRIES)).toHaveCount(122);
  await expect(page.locator("#entry-1")).toBeVisible();
  await expect(page.locator("#story-log .load-earlier-btn")).toHaveCount(0);
});

// [docs/specs/browser_story_log.md] SCENARIO: 31
test("editing a loaded older message saves and renders in place", async ({ page, launch }) => {
  const engine = await launch({
    narration: Array.from({ length: 60 }, (_, i) => ({ text: `Story step ${i + 1}.` })),
  });
  await seed120MessageGame(page, engine);
  await openDashboard(page, engine);
  await expect(page.locator(ENTRIES)).toHaveCount(50);

  await page.locator("#story-log .load-earlier-btn").click();
  await expect(page.locator(ENTRIES)).toHaveCount(100);
  await page.locator("#story-log .load-earlier-btn").click();
  await expect(page.locator(ENTRIES)).toHaveCount(120);

  await enterEdit(page, "#entry-1");
  await page.locator("#edit-textarea").fill("Edited opening narration in full log.");
  await page.locator("[data-editing] .save-btn").click();

  await expect(page.locator("#edit-textarea")).toHaveCount(0);
  await expect(page.locator("#entry-1 .text")).toContainText("Edited opening narration in full log.");
  await expect(page.locator(ENTRIES)).toHaveCount(120);
});

// [docs/specs/browser_story_log.md] SCENARIO: 32
test("tab switches keep the loaded slice while reloading, switching games, or cross-game screen load resets to newest 50", async ({
  context,
  launch,
}) => {
  test.setTimeout(60_000);
  await test.step("tab switches keep slice while reload and switch reset", async () => {
    const page = await context.newPage();
    try {
      const engine = await launch({
        narration: Array.from({ length: 60 }, (_, i) => ({ text: `Story step ${i + 1}.` })),
      });
      await seed120MessageGame(page, engine);
      await openDashboard(page, engine);
      await expect(page.locator(ENTRIES)).toHaveCount(50);

      await page.locator("#story-log .load-earlier-btn").click();
      await expect(page.locator(ENTRIES)).toHaveCount(100);

      await page.locator('[data-tab="games"]').click();
      await expect(page.locator("#games-tab .games-section").first()).toBeVisible();
      await page.locator('[data-tab="game"]').click();
      await expect(page.locator(ENTRIES)).toHaveCount(100);
      await expect(page.locator("#entry-21")).toBeVisible();

      await page.reload();
      await waitForScreen(page);
      await expect(page.locator(ENTRIES)).toHaveCount(50);
      await expect(page.locator("#entry-71")).toBeVisible();
      await expect(page.locator("#entry-21")).toHaveCount(0);
      await expect(page.locator("#story-log .load-earlier-btn")).toHaveAttribute("data-earlier-from", "21");

      await page.locator("#story-log .load-earlier-btn").click();
      await expect(page.locator(ENTRIES)).toHaveCount(100);

      const created = await page.request.post(engine.url + "/games", {
        form: {
          world_key: "death_flag",
          persona_key: "leon_blackwood",
          display_name: "Fresh Short Game",
          narrator_mode: "novel",
          narrative_perspective: "second",
          narrative_tense: "past",
          system_preset_id: "system_default",
          quantifier_preset_id: "quantifier_default",
          impersonate_preset_id: "impersonate_default",
          options_preset_id: "options_default",
        },
      });
      expect(created.ok()).toBe(true);
      const secondGame = created.headers()["x-game"] ?? "";
      expect(secondGame).not.toBe("");

      await page.locator('[data-tab="games"]').click();
      const switchBtn = page.locator(`.games-list button[hx-post="/games/${secondGame}/switch"]`);
      await expect(switchBtn).toBeVisible();
      const loads = recordScreenLoads(page);
      await switchBtn.click();
      await expect.poll(() => gameOf(page)).toBe(secondGame);
      await expect(page.locator(ENTRIES)).toHaveCount(1);
      const switchLoad = loads.find((l) => l.asked.includes("story-log"))!;
      expect(switchLoad.storyFrom).toBe("");
    } finally {
      await page.close();
    }
  });

  await test.step("cross-game screen load with active story_from triggers clean newest-50 reload", async () => {
    const page = await context.newPage();
    try {
      const engine = await launch({
        narration: Array.from({ length: 90 }, (_, i) => ({ text: `Step ${i + 1}.` })),
      });
      await slowTheTimer(page);
      await seedActionsBeforeOpen(page, engine, 60);
      await openDashboard(page, engine);
      await expect(page.locator(ENTRIES)).toHaveCount(50);

      await page.locator("#story-log .load-earlier-btn").click();
      await expect(page.locator(ENTRIES)).toHaveCount(100);

      // Create a second Game with 61 Messages so Game 1's old story_from would return all 61 instead of newest 50.
      const created = await page.request.post(engine.url + "/games", {
        form: {
          world_key: "death_flag",
          persona_key: "leon_blackwood",
          display_name: "Second Long Game",
          narrator_mode: "novel",
          narrative_perspective: "second",
          narrative_tense: "past",
          system_preset_id: "system_default",
          quantifier_preset_id: "quantifier_default",
          impersonate_preset_id: "impersonate_default",
          options_preset_id: "options_default",
        },
      });
      expect(created.ok()).toBe(true);
      const secondGame = created.headers()["x-game"] ?? "";
      expect(secondGame).not.toBe("");
      await seedActionsBeforeOpen(page, engine, 30);

      const loads = recordScreenLoads(page);
      await page.route("**/screen?*", async (route) => {
        const url = new URL(route.request().url());
        url.searchParams.set("game", secondGame);
        const response = await page.request.get(url.toString(), {
          headers: { "X-Chronicler-Game": secondGame },
        });
        await route.fulfill({
          status: response.status(),
          headers: response.headers(),
          body: await response.body(),
        });
      });

      await bumpRevision(page, engine);
      await askNow(page);

      await expect.poll(() => loads.length).toBeGreaterThanOrEqual(2);
      expect(loads[0].storyFrom).not.toBe("");
      const followUp = loads[loads.length - 1];
      expect(followUp.storyFrom).toBe("");
      expect(followUp.storyToken).toBe("");
      await expect(page.locator(ENTRIES)).toHaveCount(50);
      await expect.poll(() => gameOf(page)).toBe(secondGame);
    } finally {
      await page.close();
    }
  });
});
