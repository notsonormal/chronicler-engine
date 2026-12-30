import { expect, type BrowserContext, type Locator, type Page, type Request, type Route } from "@playwright/test";
import type { Engine } from "./engine";

export const GAME_TAB_PARTS = [
  "header",
  "failure-banner",
  "story-log",
  "options-dock",
  "visual-sidebar",
  "more-actions-control",
  "autoplay-start-control",
  "send-control",
  "autoplay-controls",
  "status-display",
];

/** The parts of the other sections: empty while their tab is closed. */
export const OTHER_SECTION_PARTS = ["context", "story-history", "settings", "prompt-presets", "worlds", "games", "llm-messages"];

/**
 * How soon a helper looks again. Most of what a test waits for is there within some tens of
 * milliseconds, and Playwright's own steps start at 100 ms. The last step repeats.
 */
export const POLL = { intervals: [15, 30, 60, 120] };

export interface ScreenLoad {
  /** The parts that the request names, in order. */
  asked: string[];
  /** The parts that the answer writes: one `<template data-part>` without `data-unchanged`. Empty until it arrived. */
  written: string[];
  /** The parts whose `<template data-part>` carried `data-unchanged`. */
  unchanged: string[];
  /** The `story_from` query parameter sent on this request, if any. */
  storyFrom: string;
  /** The `story_token` query parameter sent on this request, if any. */
  storyToken: string;
}

/**
 * How often the page of a test asks for changes, in place of the second that the page is
 * served with. A test then does not wait up to a second for what the engine has done.
 */
const SHORT_POLL_MS = 50;

/**
 * An init script of every page: it shortens the timer that the page is served with. An
 * interval that a test chose with `slowTheTimer` or `keepTheTimer` stays.
 */
export async function shortenTheTimer(context: BrowserContext): Promise<void> {
  await context.addInitScript((short) => {
    const shorten = () => {
      const root = document.documentElement;
      if (!root?.dataset.pollMs) return false;
      const kept = (window as unknown as { keepsTheTimer?: boolean }).keepsTheTimer;
      if (!kept && root.dataset.pollMs === "1000") root.dataset.pollMs = short;
      return true;
    };
    // The script runs before the page is parsed, and the timer starts while it is parsed.
    if (shorten()) return;
    const observer = new MutationObserver(() => shorten() && observer.disconnect());
    observer.observe(document, { childList: true, subtree: true });
  }, String(SHORT_POLL_MS));
}

/**
 * Keeps the page's own timer at the interval that the page is served with, for a test that
 * checks how long the page takes or counts its requests. Call it before the page opens.
 */
export async function keepTheTimer(page: Page): Promise<void> {
  await page.addInitScript(() => {
    (window as unknown as { keepsTheTimer?: boolean }).keepsTheTimer = true;
  });
}

/**
 * Makes the page's own timer wait ten minutes, so a screen load in the test is one that
 * the page started at its start or that the test asked for. The shell is otherwise
 * served as it is.
 */
export async function slowTheTimer(page: Page): Promise<void> {
  await page.route((url) => url.pathname === "/", async (route) => {
    const response = await route.fetch();
    const html = (await response.text()).replace('data-poll-ms="1000"', 'data-poll-ms="600000"');
    await route.fulfill({ response, body: html });
  });
}

/**
 * Records every GET /screen of the page. A load is listed with its asked parts as soon as
 * the page sends it, so the count and `asked` are complete once the screen shows the
 * answer. `written` fills when the body has reached the test, so a test polls it.
 */
export function recordScreenLoads(page: Page): ScreenLoad[] {
  const loads: ScreenLoad[] = [];
  const sent = new WeakMap<Request, ScreenLoad>();
  page.on("request", (request: Request) => {
    const url = new URL(request.url());
    if (url.pathname !== "/screen") return;
    const load: ScreenLoad = {
      asked: (url.searchParams.get("parts") ?? "").split(","),
      written: [],
      unchanged: [],
      storyFrom: url.searchParams.get("story_from") ?? "",
      storyToken: url.searchParams.get("story_token") ?? "",
    };
    loads.push(load);
    sent.set(request, load);
  });
  page.on("requestfinished", async (request: Request) => {
    const load = sent.get(request);
    if (!load) return;
    // A test can end while the body is still on its way to it, and then no check needs it.
    const body = await request
      .response()
      .then((response) => response?.text() ?? "")
      .catch(() => "");
    for (const m of body.matchAll(/<template data-part="([^"]+)"([^>]*)>/g)) {
      if (/\bdata-unchanged\b/.test(m[2])) {
        load.unchanged.push(m[1]);
      } else {
        load.written.push(m[1]);
      }
    }
  });
  return loads;
}

export async function askNow(page: Page): Promise<void> {
  await page.evaluate(() => (window as unknown as { askNow(): Promise<void> }).askNow());
}

export async function waitUntilEngineIdle(page: Page, engine: Engine): Promise<void> {
  await expect
    .poll(async () => (await (await page.request.get(engine.url + "/screen?parts=status-display")).text()).includes('data-status="idle"'), POLL)
    .toBe(true);
}

/**
 * Stops the installed page clock, so the silence limit of an ask runs out only when the
 * test moves the clock. A running clock counts a slow answer of the engine against it.
 */
export async function stopClock(page: Page): Promise<void> {
  // The target must still be ahead when the call reaches the page.
  await page.clock.pauseAt((await page.evaluate(() => Date.now())) + 60_000);
}

export async function pollUntilCount(page: Page, locator: Locator, count: number): Promise<void> {
  await expect
    .poll(async () => {
      await askNow(page);
      return locator.count();
    }, POLL)
    .toBe(count);
}

export async function pollUntilVisible(page: Page, locator: Locator): Promise<void> {
  await expect
    .poll(async () => {
      await askNow(page);
      return locator.isVisible();
    }, POLL)
    .toBe(true);
}

/**
 * The status reads Ready before a send has its answer too, and the load that follows the
 * answer can show the Job still running, so only a later ask ends the wait.
 */
export async function pollUntilReady(page: Page): Promise<void> {
  await expect
    .poll(async () => {
      await askNow(page);
      const status = (await page.locator("#status-display").textContent())?.trim() ?? "";
      const action = await page.locator("#action-area").getAttribute("data-state");
      return `${status}, ${action}`;
    }, POLL)
    .toBe("Ready, idle");
}

export async function waitForSendsDone(page: Page): Promise<void> {
  await expect(page.locator("#action-area")).toHaveAttribute("data-state", "idle");
}

// `textContent` alone waits for a missing element, starving `askNow`; `allTextContents` reads atomically.
async function textIfPresent(locator: Locator): Promise<string | null> {
  const texts = await locator.allTextContents();
  if (texts.length === 0) return null;
  if (texts.length > 1) {
    throw new Error(`strict mode violation: locator resolved to ${texts.length} elements`);
  }
  return texts[0];
}

export async function pollUntilContainText(page: Page, locator: Locator, text: string): Promise<void> {
  await expect
    .poll(async () => {
      await askNow(page);
      return textIfPresent(locator);
    }, POLL)
    .toContain(text);
}

export async function pollUntilNonEmptyText(page: Page, locator: Locator): Promise<void> {
  await expect
    .poll(async () => {
      await askNow(page);
      return (await textIfPresent(locator))?.trim() ?? "";
    }, POLL)
    .not.toBe("");
}

/** Triggers a server-side revision bump without modifying Game state. */
export async function bumpRevision(page: Page, engine: Engine): Promise<void> {
  const res = await page.request.post(engine.url + "/settings/text-check", {
    form: { check_mode: "disabled" },
  });
  expect(res.ok()).toBe(true);
}

/** Triggers a server-side story revision bump without modifying story entries. */
export async function bumpStoryRevision(page: Page, engine: Engine): Promise<void> {
  const game = await page.evaluate(
    () => document.documentElement.dataset.game || new URLSearchParams(window.location.search).get("game") || "",
  );
  const dlgRes = await page.request.get(engine.url + `/fragment/games/${game}/settings`);
  expect(dlgRes.ok()).toBe(true);
  const html = await dlgRes.text();
  const form = await page.evaluate((markup) => {
    const tmp = document.createElement("div");
    tmp.innerHTML = markup;
    const f = tmp.querySelector("form")!;
    return Object.fromEntries(new FormData(f).entries()) as Record<string, string>;
  }, html);
  const res = await page.request.post(engine.url + `/games/${game}/settings`, { form });
  expect(res.ok()).toBe(true);
}

export function holdRoutes(
  page: Page,
  urlPattern: string | RegExp,
  options?: { times?: number },
) {
  let heldCount = 0;
  let gate: () => void = () => {};
  let open = Promise.resolve();
  let customFulfill: { status: number; body: string; headers?: Record<string, string> } | null = null;
  let headerOverride: Record<string, string> | null = null;

  const handler = async (route: Route) => {
    heldCount += 1;
    await open;
    try {
      if (customFulfill) {
        await route.fulfill(customFulfill);
        return;
      }
      if (headerOverride) {
        const response = await route.fetch();
        await route.fulfill({
          response,
          headers: { ...response.headers(), ...headerOverride },
        });
        return;
      }
      await route.continue();
    } catch {
      // The browser may have aborted the request on timeout before release.
    }
  };

  return {
    async start() {
      heldCount = 0;
      customFulfill = null;
      headerOverride = null;
      open = new Promise<void>((resolve) => (gate = resolve));
      await page.route(urlPattern, handler, options);
    },
    async waitForHeld(expected = 1) {
      await expect.poll(() => heldCount, POLL).toBeGreaterThanOrEqual(expected);
    },
    setFulfill(status: number, body: string, headers?: Record<string, string>) {
      customFulfill = { status, body, headers };
    },
    setHeaderOverride(headers: Record<string, string>) {
      headerOverride = headers;
    },
    async release() {
      gate();
      await page.unroute(urlPattern, handler);
    },
  };
}

export function holdScreenLoads(page: Page, options?: { times?: number }) {
  return holdRoutes(page, "**/screen?*", options);
}
