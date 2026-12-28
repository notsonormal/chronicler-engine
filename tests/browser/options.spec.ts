import type { Page } from "@playwright/test";
import { expect, gameOf, openDashboard, sendAction, test } from "./support/fixtures";
import { waitForSendsDone, keepTheTimer, waitUntilEngineIdle } from "./support/screen";
import { needsLayout, needsRealClicks } from "./support/chromium";

const MRS_R_OPTIONS =
  "<Suggestion>Ask the bartender about *Mrs. R.* of the Test Realm</Suggestion>" +
  "<Suggestion>Wait</Suggestion><Suggestion>Leave</Suggestion>";

async function chooseOptionsFromMoreActions(page: Page): Promise<void> {
  await page.locator("#more-actions-btn").click();
  await expect(page.locator("#menu-action-options")).toBeVisible();
  await page.locator("#menu-action-options").click();
  await expect(page.locator("#more-actions-menu")).toBeHidden();
}

// Real clicks: Edit before send on an Option.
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
test("an option click during a generation does not submit", async ({ page, launch }) => {
  const engine = await launch({ narration: [{ text: "The door opens.", delay_ms: 60_000 }] });
  // This test counts requests.
  await keepTheTimer(page);
  await openDashboard(page, engine);

  await sendAction(page, "/options");
  await expect(page.locator("#status-display")).toHaveText("Ready");
  await expect(page.locator("#options-dock .option-item")).toHaveCount(3);
  await waitForSendsDone(page);

  await sendAction(page, "look");
  await expect(page.locator("#status-display .status.thinking")).toBeVisible();

  let submitted = 0;
  page.on("request", (req) => {
    if (req.method() === "POST" && new URL(req.url()).pathname === "/action/check") {
      submitted += 1;
    }
  });

  const firstBtn = page.locator("#options-dock .option-btn").first();
  await expect(firstBtn).toBeDisabled();
  await firstBtn.evaluate((btn: HTMLButtonElement) => btn.click());
  await page.waitForTimeout(300);
  expect(submitted).toBe(0);
});

// Real clicks: an Option.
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

/** How far the end of the story log lies below its view, after a box change has had two frames. */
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

// [docs/specs/browser_options.md] SCENARIO: 6
test("a dock that opens or grows keeps a story log at its bottom", needsLayout, async ({ page, launch }) => {
  const longOption = "Search every shelf of the library for the missing ledger, and then search every shelf again. ".repeat(3);
  const engine = await launch({
    narration: [{ text: Array.from({ length: 40 }, (_, i) => `Turn ${i + 1} of the road.`).join("\n\n") }],
    options: [
      { text: "<Suggestion>Wait</Suggestion><Suggestion>Leave</Suggestion>" },
      { text: `<Suggestion>${longOption}</Suggestion>`.repeat(3) },
    ],
  });
  await openDashboard(page, engine);
  await sendAction(page, "look");
  await expect(page.locator("#story-log")).toContainText("Turn 40 of the road.");
  await expect(page.locator("#status-display")).toHaveText("Ready");
  await waitForSendsDone(page);
  await expect(page.locator("#options-dock .option-item")).toHaveCount(0);

  // Chromium keeps a log that sits exactly at its end there when the box shrinks, so the log
  // rests a few pixels short, within the slack that the client counts as the bottom.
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
  const askForOptions = async () => {
    const sent = await page.request.post(engine.url + "/action", {
      form: { command: "/options" },
      headers: { "X-Chronicler-Game": await gameOf(page) },
    });
    expect(sent.ok()).toBe(true);
  };
  await askForOptions();
  await expect(page.locator("#options-dock .option-item")).toHaveCount(2);
  await expect.poll(() => storyLogBottomGap(page), "a dock that opens keeps the log at its bottom").toBeLessThanOrEqual(1);
  const opened = await page.locator("#options-dock").boundingBox();

  await waitUntilEngineIdle(page, engine);
  await askForOptions();
  await expect(page.locator("#options-dock .option-item")).toHaveCount(3);
  expect((await page.locator("#options-dock").boundingBox())!.height, "the dock grew").toBeGreaterThan(opened!.height);
  await expect.poll(() => storyLogBottomGap(page), "a taller dock keeps the log at its bottom").toBeLessThanOrEqual(1);
});

// [docs/specs/browser_options.md] SCENARIO: 6
test("a dock that opens or grows moves neither a reader who scrolled up nor one who edits", needsLayout, async ({ page, launch }) => {
  const longOption = "Search every shelf of the library for the missing ledger, and then search every shelf again. ".repeat(3);
  const engine = await launch({
    narration: [{ text: "The road goes on." }],
    options: [
      { text: "<Suggestion>Wait</Suggestion><Suggestion>Leave</Suggestion>" },
      { text: `<Suggestion>${longOption}</Suggestion>`.repeat(3) },
    ],
  });
  await openDashboard(page, engine);
  await sendAction(page, "look");
  await expect(page.locator("#story-log")).toContainText("The road goes on.");
  await expect(page.locator("#status-display")).toHaveText("Ready");
  await waitForSendsDone(page);
  const scrollTop = () => page.evaluate(() => document.getElementById("story-log")!.scrollTop);
  const askForOptions = async (count: number) => {
    await waitUntilEngineIdle(page, engine);
    const sent = await page.request.post(engine.url + "/action", {
      form: { command: "/options" },
      headers: { "X-Chronicler-Game": await gameOf(page) },
    });
    expect(sent.ok()).toBe(true);
    await expect(page.locator("#options-dock .option-item")).toHaveCount(count);
  };

  // A reader who has scrolled up to the start of the story.
  await page.evaluate(() => (document.getElementById("story-log")!.scrollTop = 0));
  expect(await storyLogBottomGap(page), "the start of the story is far from the bottom").toBeGreaterThan(100);
  await askForOptions(2);
  await storyLogBottomGap(page);
  expect(await scrollTop(), "a dock that opens leaves a scrolled-up reader in place").toBe(0);

  // A reader who edits the last Message, at the bottom of the log.
  await page.evaluate(() => {
    const log = document.getElementById("story-log")!;
    log.scrollTop = log.scrollHeight;
  });
  await storyLogBottomGap(page);
  await page.locator("#story-log .log-entry.narration .edit-btn").last().evaluate((edit: HTMLElement) => edit.click());
  await expect(page.locator("#edit-textarea")).toBeVisible();
  await storyLogBottomGap(page);
  const editing = await scrollTop();
  await askForOptions(3);
  const hidden = await storyLogBottomGap(page);
  expect(await scrollTop(), "a taller dock leaves a reader who edits in place").toBe(editing);
  expect(hidden, "the taller dock hides the end of the log, or the check means nothing").toBeGreaterThan(1);
});
