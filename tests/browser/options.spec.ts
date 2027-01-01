import type { Page } from "@playwright/test";
import { expect, gameOf, openDashboard, sendAction, test } from "./support/fixtures";
import { waitForSendsDone, waitUntilEngineIdle } from "./support/screen";
import { needsLayout, needsRealClicks } from "./support/chromium";

const MRS_R_OPTIONS =
  "<Option>Ask the bartender about *Mrs. R.* of the Test Realm</Option>" +
  "<Option>Wait</Option><Option>Leave</Option>";

async function chooseOptionsFromMoreActions(page: Page): Promise<void> {
  await page.locator("#more-actions-btn").click();
  await expect(page.locator("#menu-action-options")).toBeVisible();
  await page.locator("#menu-action-options").click();
  await expect(page.locator("#more-actions-menu")).toBeHidden();
}

// [docs/specs/browser_options.md] SCENARIO: 1
test("clicking Edit fills the input without submitting", needsRealClicks, async ({ page, launch }) => {
  const engine = await launch({ options: [{ text: MRS_R_OPTIONS }] });
  await openDashboard(page, engine);

  await sendAction(page, "/options");
  await expect(page.locator("#status-display")).toHaveText("Ready");
  await expect(page.locator("#options-dock .option-item")).toHaveCount(3);
  // The dock shows before the send has its answer, and until then a click on an option does nothing.
  await waitForSendsDone(page);

  const firstBtn = page.locator("#options-dock .option-btn").first();
  const rawText = await firstBtn.getAttribute("data-raw-text");
  expect(rawText).toContain("*Mrs. R.*");

  const entriesBefore = await page.locator("#story-log .log-entry[data-id]").count();
  await page.locator("#options-dock .option-item .mini-btn").first().click();

  const input = page.locator('#command-form input[name="command"]');
  await expect(input).toHaveValue(rawText!);
  await expect(input).toBeFocused();
  await expect(page.locator("#story-log .log-entry[data-id]")).toHaveCount(entriesBefore);
});

// [docs/specs/browser_options.md] SCENARIO: 2
test("clicking Use saves the option as an Input, and a narration follows", async ({ page, launch }) => {
  const engine = await launch({ narration: [{ text: "The bartender leans over the counter." }] });
  await openDashboard(page, engine);
  const entriesBefore = await page.locator("#story-log .log-entry[data-id]").count();

  await sendAction(page, "/options");
  await expect(page.locator("#status-display")).toHaveText("Ready");
  await expect(page.locator("#options-dock .option-item")).toHaveCount(3);
  await waitForSendsDone(page);

  const firstBtn = page.locator("#options-dock .option-btn").first();
  const optionText = ((await firstBtn.textContent()) ?? "").trim();
  expect(optionText).not.toBe("");

  const checkPost = page.waitForRequest((req) => req.method() === "POST" && new URL(req.url()).pathname === "/action/check");
  await firstBtn.click();
  await checkPost;

  await expect(page.locator("#status-display")).toHaveText("Ready");
  await expect(page.locator("#story-log .log-entry.input[data-id]")).toHaveCount(1);
  const newestInput = ((await page.locator("#story-log .log-entry.input[data-id] .text").last().textContent()) ?? "").trim();
  expect(newestInput).toBe(optionText);
  await expect(page.locator("#story-log")).toContainText("The bartender leans over the counter.");
  expect(await page.locator("#story-log .log-entry[data-id]").count()).toBeGreaterThan(entriesBefore);
});

// [docs/specs/browser_options.md] SCENARIO: 3
test("a Job that holds Send takes the Options away", async ({ page, launch }) => {
  const engine = await launch({ narration: [{ text: "The door opens.", delay_ms: 60_000 }] });
  await openDashboard(page, engine);

  await sendAction(page, "/options");
  await expect(page.locator("#status-display")).toHaveText("Ready");
  await expect(page.locator("#options-dock .option-item")).toHaveCount(3);
  await waitForSendsDone(page);

  await sendAction(page, "look");
  await expect(page.locator("#status-display .status.thinking")).toBeVisible();
  await expect(page.locator("#options-dock .option-item")).toHaveCount(0);
  await expect(page.locator("#options-dock .option-btn")).toHaveCount(0);
});

// [docs/specs/browser_options.md] SCENARIO: 4
test("clicking Use sends the raw option text and not the text of the button", needsRealClicks, async ({ page, launch }) => {
  const engine = await launch({ options: [{ text: MRS_R_OPTIONS }] });
  await openDashboard(page, engine);

  await sendAction(page, "/options");
  await expect(page.locator("#status-display")).toHaveText("Ready");
  await expect(page.locator("#options-dock .option-item")).toHaveCount(3);
  await waitForSendsDone(page);

  const firstBtn = page.locator("#options-dock .option-btn").first();
  await expect(firstBtn.locator("em")).toHaveText("Mrs. R.");
  expect(await firstBtn.textContent()).not.toContain("*");

  const checkPost = page.waitForRequest((req) => req.method() === "POST" && new URL(req.url()).pathname === "/action/check");
  await firstBtn.click();
  const req = await checkPost;
  const cmd = new URLSearchParams(req.postData() ?? "").get("command");
  expect(cmd).toBe("Ask the bartender about *Mrs. R.* of the Test Realm");
});

// [docs/specs/browser_options.md] SCENARIO: 5
test("clicking Options in More actions prefixes /options and submitting populates the dock", async ({ page, launch }) => {
  const engine = await launch();
  await openDashboard(page, engine);

  await sendAction(page, "look");
  await expect(page.locator("#story-log .log-entry[data-id]")).toHaveCount(3);
  await expect(page.locator("#status-display")).toHaveText("Ready");

  const input = page.locator("#command-input");
  await chooseOptionsFromMoreActions(page);
  await expect(input).toHaveValue("/options ");
  await expect(input).toBeFocused();
  await expect(page.locator("#options-dock .option-item")).toHaveCount(0);

  const plainPost = page.waitForRequest((req) => req.method() === "POST" && new URL(req.url()).pathname === "/action/check");
  await input.press("Enter");
  const plainReq = await plainPost;
  expect(new URLSearchParams(plainReq.postData() ?? "").get("command")).toBe("/options ");
  await expect(page.locator("#options-dock .option-item")).toHaveCount(3);
  await expect(page.locator("#status-display")).toHaveText("Ready");

  await sendAction(page, "wait");
  await expect(page.locator("#story-log .log-entry[data-id]")).toHaveCount(5);
  await expect(page.locator("#status-display")).toHaveText("Ready");
  await expect(page.locator("#options-dock .option-item")).toHaveCount(0);

  const entriesBefore = await page.locator("#story-log .log-entry[data-id]").count();
  await input.fill("open the chest");
  await chooseOptionsFromMoreActions(page);
  await expect(input).toHaveValue("/options open the chest");
  await expect(input).toBeFocused();
  await expect(page.locator("#options-dock .option-item")).toHaveCount(0);

  const guidedPost = page.waitForRequest((req) => req.method() === "POST" && new URL(req.url()).pathname === "/action/check");
  await input.press("Enter");
  const guidedReq = await guidedPost;
  expect(new URLSearchParams(guidedReq.postData() ?? "").get("command")).toBe("/options open the chest");
  await expect(page.locator("#status-display")).toHaveText("Ready");
  await expect(page.locator("#options-dock .option-item")).toHaveCount(3);
  await expect(page.locator("#story-log .log-entry[data-id]")).toHaveCount(entriesBefore);
});

async function storyLogBottomGap(page: Page): Promise<number> {
  return page.evaluate(
    () =>
      new Promise<number>((resolve) =>
        requestAnimationFrame(() =>
          requestAnimationFrame(() => {
            const log = document.getElementById("story-log")!;
            resolve(log.scrollHeight - log.scrollTop - log.clientHeight);
          }),
        ),
      ),
  );
}

async function expectOptionsAtEndOfStory(page: Page): Promise<void> {
  const place = await page.evaluate(() => {
    const log = document.getElementById("story-log")!;
    const options = document.getElementById("options-dock")!;
    const entries = log.querySelectorAll(".log-entry[data-id]");
    const last = entries[entries.length - 1]!.getBoundingClientRect();
    const box = options.getBoundingClientRect();
    const view = log.getBoundingClientRect();
    return {
      directChild: options.parentElement === log,
      belowLastEntry: box.top >= last.bottom - 1,
      inView: box.top >= view.top - 1 && box.bottom <= view.bottom + 1,
    };
  });
  expect(place.directChild, "the Options are a child of #story-log").toBe(true);
  expect(place.belowLastEntry, "the Options sit below the newest entry").toBe(true);
  expect(place.inView, "the Options are in view").toBe(true);
}

// [docs/specs/browser_options.md] SCENARIO: 6
test("a dock that opens or grows keeps a story log at its bottom and leaves scrolled-up or editing readers alone", needsLayout, async ({ context, launch }) => {
  test.setTimeout(60_000);
  const longOption = "Search every shelf of the library for the missing ledger, and then search every shelf again. ".repeat(3);

  await test.step("bottom-pinned story log follows Options that open or grow", async () => {
    const page = await context.newPage();
    try {
      const engine = await launch({
        narration: [{ text: Array.from({ length: 40 }, (_, i) => `Message ${i + 1} of the road.`).join("\n\n") }],
        options: [
          { text: "<Option>Wait</Option><Option>Leave</Option>" },
          { text: `<Option>${longOption}</Option>`.repeat(3) },
        ],
      });
      await openDashboard(page, engine);
      await sendAction(page, "look");
      await expect(page.locator("#story-log")).toContainText("Message 40 of the road.");
      await expect(page.locator("#status-display")).toHaveText("Ready");
      await waitForSendsDone(page);
      await expect(page.locator("#options-dock .option-item")).toHaveCount(0);
      await expect(page.locator("#story-log > #options-dock")).toHaveCount(1);

      // Chromium natively anchors a log at its exact end when the box shrinks; start within the client's bottom slack instead.
      const overflows = await page.evaluate(() => {
        const log = document.getElementById("story-log")!;
        log.scrollTop = log.scrollHeight - log.clientHeight - 4;
        return log.scrollHeight > log.clientHeight;
      });
      expect(overflows, "the story log overflows its container").toBe(true);
      const before = await storyLogBottomGap(page);
      expect(before, "the log starts a few pixels short of its bottom").toBeGreaterThanOrEqual(3);
      expect(before).toBeLessThanOrEqual(5);

      // The Options are asked for outside the page, so that no send of the page scrolls the log.
      const askForOptionsHere = async () => {
        const sent = await page.request.post(engine.url + "/action", {
          form: { command: "/options" },
          headers: { "X-Chronicler-Game": await gameOf(page) },
        });
        expect(sent.ok()).toBe(true);
      };
      await askForOptionsHere();
      await expect(page.locator("#options-dock .option-item")).toHaveCount(2);
      await expect.poll(() => storyLogBottomGap(page), "Options that open keep the log at its bottom").toBeLessThanOrEqual(1);
      await expectOptionsAtEndOfStory(page);
      const opened = await page.locator("#options-dock").boundingBox();

      await waitUntilEngineIdle(page, engine);
      await askForOptionsHere();
      await expect(page.locator("#options-dock .option-item")).toHaveCount(3);
      expect((await page.locator("#options-dock").boundingBox())!.height, "the dock grew").toBeGreaterThan(opened!.height);
      await expect.poll(() => storyLogBottomGap(page), "a longer set of Options keeps the log at its bottom").toBeLessThanOrEqual(1);
      await expectOptionsAtEndOfStory(page);
    } finally {
      await page.close();
    }
  });

  await test.step("scrolled-up and editing readers stay in place", async () => {
    const page = await context.newPage();
    try {
      const engine = await launch({
        narration: [{ text: "The road goes on." }],
        options: [
          { text: "<Option>Wait</Option><Option>Leave</Option>" },
          { text: `<Option>${longOption}</Option>`.repeat(3) },
        ],
      });
      await openDashboard(page, engine);
      await expect(page.locator("#story-log > #options-dock")).toHaveCount(1);
      await sendAction(page, "look");
      await expect(page.locator("#story-log")).toContainText("The road goes on.");
      await expect(page.locator("#status-display")).toHaveText("Ready");
      await waitForSendsDone(page);
      const scrollTop = () => page.evaluate(() => document.getElementById("story-log")!.scrollTop);
      const askForOptionsHere = async (count: number) => {
        await waitUntilEngineIdle(page, engine);
        const sent = await page.request.post(engine.url + "/action", {
          form: { command: "/options" },
          headers: { "X-Chronicler-Game": await gameOf(page) },
        });
        expect(sent.ok()).toBe(true);
        await expect(page.locator("#options-dock .option-item")).toHaveCount(count);
      };

      await page.evaluate(() => (document.getElementById("story-log")!.scrollTop = 0));
      expect(await storyLogBottomGap(page), "the start of the story is far from the bottom").toBeGreaterThan(100);
      await askForOptionsHere(2);
      await storyLogBottomGap(page);
      expect(await scrollTop(), "a dock that opens leaves a scrolled-up reader in place").toBe(0);

      await page.evaluate(() => {
        const log = document.getElementById("story-log")!;
        log.scrollTop = log.scrollHeight;
      });
      await storyLogBottomGap(page);
      await page.locator("#story-log .log-entry.narration .edit-btn").last().evaluate((edit: HTMLElement) => edit.click());
      await expect(page.locator("#edit-textarea")).toBeVisible();
      await storyLogBottomGap(page);
      const editing = await scrollTop();
      await askForOptionsHere(3);
      const hidden = await storyLogBottomGap(page);
      expect(await scrollTop(), "a taller dock leaves a reader who edits in place").toBe(editing);
      expect(hidden, "the taller dock hides the end of the log, or the check means nothing").toBeGreaterThan(1);
    } finally {
      await page.close();
    }
  });
});

// [docs/specs/browser_options.md] SCENARIO: 7
test("Stop before the Narration saves brings the Options back and gives the Action back", needsLayout, async ({ page, launch }) => {
  const engine = await launch({
    narration: [{ text: "Slow narration.", delay_ms: 60_000 }],
    options: [{ text: "<Option>Ask about the gate</Option><Option>Wait</Option>" }],
  });
  await openDashboard(page, engine);

  await sendAction(page, "/options");
  await expect(page.locator("#status-display")).toHaveText("Ready");
  await expect(page.locator("#options-dock .option-item")).toHaveCount(2);
  await waitForSendsDone(page);
  await expect(page.locator("#story-log > #options-dock")).toHaveCount(1);

  const first = page.locator("#options-dock .option-btn").first();
  await first.focus();
  await page.keyboard.press("Enter");
  await expect(page.locator("#send-control #stop-btn")).toBeVisible();
  await expect(page.locator("#options-dock .option-item")).toHaveCount(0);
  await expect
    .poll(() => page.evaluate(() => document.activeElement?.id ?? document.activeElement?.tagName ?? ""))
    .toBe("options-dock");
  await expect.poll(() => storyLogBottomGap(page), "the story follows the pending row").toBeLessThanOrEqual(1);

  await page.locator("#stop-btn").click();
  await expect(page.locator("#status-display")).toHaveText("Ready");
  await expect(page.locator("#options-dock .option-item")).toHaveCount(2);
  await expect(page.locator("#command-input")).toHaveValue("Ask about the gate");
  await expect(page.locator("#story-log .log-entry[data-pending]")).toHaveCount(0);
  await expect.poll(() => storyLogBottomGap(page), "the story follows the returned Options").toBeLessThanOrEqual(1);
  await expectOptionsAtEndOfStory(page);
});

// [docs/specs/browser_options.md] SCENARIO: 8
test("a Job that fails before its Narration brings the Options back", async ({ page, launch }) => {
  const engine = await launch({
    narration: [{ status: 500, body: "narration failed", hold: true }],
    options: [{ text: "<Option>Ask about the gate</Option><Option>Wait</Option>" }],
  });
  await openDashboard(page, engine);

  await sendAction(page, "/options");
  await expect(page.locator("#status-display")).toHaveText("Ready");
  await expect(page.locator("#options-dock .option-item")).toHaveCount(2);
  await waitForSendsDone(page);

  await page.locator("#options-dock .option-btn").first().click();
  await expect(page.locator("#send-control #stop-btn")).toBeVisible();
  await expect(page.locator("#options-dock .option-item")).toHaveCount(0);

  await engine.release("narration");
  await expect(page.locator("#status-display [data-status=failed]")).toBeVisible();
  await expect(page.locator("#options-dock .option-item")).toHaveCount(2);
  await expect(page.locator("#command-input")).toHaveValue("Ask about the gate");
});

// [docs/specs/browser_options.md] SCENARIO: 9
test("an Options failure shows at the end of the story and scrolls to it", needsLayout, async ({ page, launch }) => {
  const engine = await launch({
    narration: [{ text: Array.from({ length: 40 }, (_, i) => `Message ${i + 1} of the road.`).join("\n\n") }],
    options: [{ text: "not parseable" }, { text: "still not parseable" }],
  });
  await openDashboard(page, engine);
  await sendAction(page, "look");
  await expect(page.locator("#story-log")).toContainText("Message 40 of the road.");
  await expect(page.locator("#status-display")).toHaveText("Ready");
  await waitForSendsDone(page);
  await page.evaluate(() => {
    const log = document.getElementById("story-log")!;
    log.scrollTop = log.scrollHeight - log.clientHeight - 4;
  });
  await expect.poll(() => storyLogBottomGap(page)).toBeLessThanOrEqual(5);

  // Asked for outside the page, so that no send of the page scrolls the log.
  const sent = await page.request.post(engine.url + "/action", {
    form: { command: "/options" },
    headers: { "X-Chronicler-Game": await gameOf(page) },
  });
  expect(sent.ok()).toBe(true);
  await expect(page.locator("#options-dock .options-notice")).toBeVisible();
  await expect.poll(() => storyLogBottomGap(page), "the story follows the Options failure").toBeLessThanOrEqual(1);
  await expectOptionsAtEndOfStory(page);
});

// [docs/specs/browser_options.md] SCENARIO: 10
test("an Option at the end of the story keeps the reading width and does not widen the page", needsLayout, async ({ page, launch }) => {
  const longWord = "UnbrokenOptionWord".repeat(20);
  const engine = await launch({
    narration: [{ text: Array.from({ length: 30 }, (_, i) => `Message ${i + 1} of the road.`).join("\n\n") }],
    options: [{ text: `<Option>${longWord}</Option><Option>Wait</Option>` }],
  });
  await openDashboard(page, engine);
  await sendAction(page, "look");
  await expect(page.locator("#story-log")).toContainText("Message 30 of the road.");
  await expect(page.locator("#status-display")).toHaveText("Ready");
  await waitForSendsDone(page);
  const sent = await page.request.post(engine.url + "/action", {
    form: { command: "/options" },
    headers: { "X-Chronicler-Game": await gameOf(page) },
  });
  expect(sent.ok()).toBe(true);
  await expect(page.locator("#options-dock .option-btn")).toHaveCount(2);
  await expect(page.locator("#story-log > #options-dock")).toHaveCount(1);

  const look = await page.evaluate(() => {
    const log = document.getElementById("story-log")!;
    const options = document.getElementById("options-dock")!;
    const block = options.querySelector(".options-strip")!;
    const narration = document.querySelector(".log-entry.narration")!;
    const blockStyle = getComputedStyle(block);
    const root = document.documentElement;
    return {
      sideways: document.body.scrollWidth > root.clientWidth || document.body.clientWidth > root.clientWidth,
      logOverflow: log.scrollWidth - log.clientWidth,
      optionsOverflow: options.scrollWidth - options.clientWidth,
      widthGap: Math.abs(block.getBoundingClientRect().width - narration.getBoundingClientRect().width),
      background: blockStyle.backgroundColor,
      border: blockStyle.borderTopWidth,
    };
  });
  expect(look.sideways, "the page has no horizontal overflow").toBe(false);
  expect(look.logOverflow).toBeLessThanOrEqual(0);
  expect(look.optionsOverflow).toBeLessThanOrEqual(0);
  expect(look.widthGap, "the Options block has the width of a Narration").toBeLessThanOrEqual(1);
  expect(look.background, "the block has no background of its own").toBe("rgba(0, 0, 0, 0)");
  expect(look.border, "the block has no border of its own").toBe("0px");
});

async function storyLogScroll(page: Page): Promise<{ scrollTop: number; bottomGap: number; overflows: boolean }> {
  return page.evaluate(
    () =>
      new Promise((resolve) =>
        requestAnimationFrame(() =>
          requestAnimationFrame(() => {
            const log = document.getElementById("story-log")!;
            resolve({
              scrollTop: log.scrollTop,
              bottomGap: log.scrollHeight - log.scrollTop - log.clientHeight,
              overflows: log.scrollHeight > log.clientHeight,
            });
          }),
        ),
      ),
  );
}

async function askForOptions(page: Page, engineUrl: string, count: number): Promise<void> {
  const sent = await page.request.post(engineUrl + "/action", {
    form: { command: "/options" },
    headers: { "X-Chronicler-Game": await gameOf(page) },
  });
  expect(sent.ok()).toBe(true);
  await expect(page.locator("#options-dock .option-item")).toHaveCount(count);
  await waitForSendsDone(page);
}

// [docs/specs/browser_options.md] SCENARIO: 11
test("a longer Swipe or a saved longer edit keeps a story at its end at its bottom", needsLayout, async ({ context, launch }) => {
  test.setTimeout(60_000);
  await test.step("Previous swipe to a longer Swipe", async () => {
    const page = await context.newPage();
    try {
      const earlier = Array.from({ length: 30 }, (_, i) => `Message ${i + 1} of the road.`).join("\n\n");
      const longer = `The longer swipe begins. ${Array.from({ length: 60 }, (_, i) => `Longer paragraph ${i + 1}.`).join(" ")}`;
      const shorter = "The shorter swipe ends.";
      const engine = await launch({
        narration: [{ text: earlier }, { text: longer }, { text: shorter }],
        options: [{ text: "<Option>Wait</Option><Option>Leave</Option>" }],
      });
      await openDashboard(page, engine);
      await sendAction(page, "look");
      await expect(page.locator("#story-log")).toContainText("Message 30 of the road.");
      await expect(page.locator("#status-display")).toHaveText("Ready");

      await sendAction(page, "wait");
      await expect(page.locator("#story-log")).toContainText("The longer swipe begins.");
      await expect(page.locator("#status-display")).toHaveText("Ready");
      await page.locator("#story-log .swipe-btn[title='Retry']").click();
      await expect(page.locator("#story-log .swipe-counter")).toHaveText("2 / 2");
      await expect(page.locator("#story-log")).toContainText(shorter);
      await expect(page.locator("#status-display")).toHaveText("Ready");

      await waitUntilEngineIdle(page, engine);
      await askForOptions(page, engine.url, 2);
      await page.evaluate(() => {
        const log = document.getElementById("story-log")!;
        log.scrollTop = log.scrollHeight;
      });
      await expect.poll(() => storyLogBottomGap(page)).toBeLessThanOrEqual(1);
      const before = await storyLogScroll(page);
      expect(before.overflows, "the story overflows its container").toBe(true);

      await page.locator("#story-log .swipe-btn[title='Previous swipe']").click();
      await expect(page.locator("#story-log .swipe-counter")).toHaveText("1 / 2");
      await expect(page.locator("#story-log")).toContainText(longer);
      await expect.poll(() => storyLogBottomGap(page), "the story follows to its end").toBeLessThanOrEqual(8);
      await expect(page.locator("#story-log")).toHaveAttribute("data-pinned-to-bottom", "");
    } finally {
      await page.close();
    }
  });

  await test.step("saved edit that makes the last Narration longer", async () => {
    const page = await context.newPage();
    try {
      const road = Array.from({ length: 30 }, (_, i) => `Message ${i + 1} of the road.`).join("\n\n");
      const engine = await launch({
        narration: [{ text: road }, { text: "A short last narration." }],
        options: [{ text: "<Option>Wait</Option><Option>Leave</Option>" }],
      });
      await openDashboard(page, engine);
      await sendAction(page, "look");
      await expect(page.locator("#story-log")).toContainText("Message 30 of the road.");
      await expect(page.locator("#status-display")).toHaveText("Ready");

      await sendAction(page, "wait");
      await expect(page.locator("#story-log")).toContainText("A short last narration.");
      await expect(page.locator("#status-display")).toHaveText("Ready");
      await waitUntilEngineIdle(page, engine);
      await askForOptions(page, engine.url, 2);

      await page.locator("#story-log .log-entry.narration .edit-btn").last().click();
      await expect(page.locator("#edit-textarea")).toBeVisible();
      const longEdit = Array.from({ length: 80 }, (_, i) => `Edited paragraph ${i + 1} of the last narration.`).join("\n\n");
      await page.locator("#edit-textarea").fill(longEdit);
      await page.evaluate(() => {
        const log = document.getElementById("story-log")!;
        log.scrollTop = log.scrollHeight;
      });
      await expect.poll(() => storyLogBottomGap(page)).toBeLessThanOrEqual(1);
      const before = await storyLogScroll(page);
      expect(before.overflows, "the story overflows its container").toBe(true);

      await page.locator("#edit-textarea").press("Control+Enter");
      await expect(page.locator("#edit-textarea")).toHaveCount(0);
      await expect(page.locator("#options-dock .option-item")).toHaveCount(0);
      await expect(page.locator("#story-log")).toContainText("Edited paragraph 80 of the last narration.");
      await expect.poll(() => storyLogBottomGap(page), "the story follows to its end").toBeLessThanOrEqual(8);
      await expect(page.locator("#story-log")).toHaveAttribute("data-pinned-to-bottom", "");
    } finally {
      await page.close();
    }
  });
});
