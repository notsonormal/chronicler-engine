import { test as base, expect, type Page } from "@playwright/test";
import { startEngine, type Engine, type EngineOptions, type Script } from "./engine";
import { startLightpanda } from "./lightpanda";
import { shortenTheTimer } from "./screen";

export { expect };
export type { EngineOptions, Script };

interface Fixtures {
  /** Starts an engine with the script; every engine stops when the test ends. */
  launch: (script?: Script, opts?: EngineOptions) => Promise<Engine>;
}

export type BrowserEngine = "chromium" | "lightpanda";

interface WorkerFixtures {
  browserEngine: BrowserEngine;
}

/**
 * htmx shows a swapped part 20 ms before it binds its controls, and Lightpanda clicks within
 * that time: the click on a form of a new dialog then submits the form as a plain page load.
 * Chromium's own checks before a click take longer, so no test can reach that time there.
 */
function settleAtOnce(): void {
  document.addEventListener("DOMContentLoaded", () => {
    (window as unknown as { htmx: { config: { defaultSettleDelay: number } } }).htmx.config.defaultSettleDelay = 0;
  });
}

export const test = base.extend<Fixtures, WorkerFixtures>({
  browserEngine: ["chromium", { option: true, scope: "worker" }],
  browser: [
    async ({ playwright, browserEngine }, use) => {
      if (browserEngine === "lightpanda") {
        const lightpanda = await startLightpanda();
        await use(lightpanda.browser);
        await lightpanda.stop();
        return;
      }
      const browser = await playwright.chromium.launch();
      await use(browser);
      await browser.close();
    },
    { scope: "worker" },
  ],
  context: async ({ context, browserEngine }, use) => {
    if (browserEngine === "lightpanda") await context.addInitScript(settleAtOnce);
    await shortenTheTimer(context);
    await use(context);
  },
  launch: async ({ context }, use) => {
    const engines: Engine[] = [];
    await use(async (script, opts) => {
      const engine = await startEngine(script, opts);
      engines.push(engine);
      return engine;
    });
    // Close pages and unroute handlers before killing engines so an in-flight
    // route.fetch() triggered at the end of a test cannot fail with ECONNRESET.
    await context.unrouteAll({ behavior: "ignoreErrors" });
    await Promise.all(
      context.pages().map(async (page) => {
        await page.unrouteAll({ behavior: "ignoreErrors" });
        await page.close();
      }),
    );
    await Promise.all(engines.map((engine) => engine.stop()));
  },
});

export async function openDashboard(page: Page, engine: Engine): Promise<void> {
  await page.goto(engine.url);
  await expect(page.locator("#status-display")).toHaveText("Ready");
}

export async function waitForScreen(page: Page): Promise<void> {
  await page.waitForFunction(() => !!document.documentElement.dataset.revision);
}

export async function sendAction(page: Page, text: string): Promise<void> {
  await page.locator("#command-input").fill(text);
  await submitCommand(page);
}

/** Submits the form even while its Send button is disabled. */
export async function submitCommand(page: Page): Promise<void> {
  await page.locator("#command-form").evaluate((form: HTMLFormElement) => form.requestSubmit());
}

export async function gameOf(page: Page): Promise<string> {
  return page.evaluate(() => document.documentElement.dataset.game ?? "");
}

/** Creates a Game from the Death Flag world and returns its id. */
export async function createGame(page: Page, engine: Engine, displayName: string): Promise<string> {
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
