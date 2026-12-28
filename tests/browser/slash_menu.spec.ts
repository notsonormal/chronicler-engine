import type { Page } from "@playwright/test";
import { expect, openDashboard, test } from "./support/fixtures";
import type { Engine } from "./support/engine";
import { keepTheTimer } from "./support/screen";
import { needsRealClicks } from "./support/chromium";

async function openReadyDashboard(page: Page, engine: Engine): Promise<void> {
  await openDashboard(page, engine);
  // The menu closes at any scroll, so wait until the log has stopped moving: its pictures
  // and the fonts are in, and two frames have passed for the follow's scroll events.
  await page.waitForFunction(
    () =>
      document.fonts?.status !== "loading" &&
      [...document.querySelectorAll("#story-log img")].every((img) => (img as HTMLImageElement).complete),
  );
  await page.evaluate(() => new Promise((done) => requestAnimationFrame(() => requestAnimationFrame(done))));
}

async function typeIntoCommand(page: Page, text: string): Promise<void> {
  const input = page.locator('#command-form input[name="command"]');
  await input.focus();
  await input.pressSequentially(text);
}

// [docs/specs/browser_slash_menu.md] SCENARIO: 1
test("typing slash opens the command suggestion menu", async ({ page, launch }) => {
  const engine = await launch();
  await openReadyDashboard(page, engine);

  await typeIntoCommand(page, "/");
  const menu = page.locator("#slash-menu");
  await expect(menu).toBeVisible();

  const suggestions = menu.locator(".slash-suggestion");
  await expect(suggestions).toHaveCount(3);
  await expect(suggestions.locator(".slash-cmd")).toHaveText(["/impersonate", "/guide", "/options"]);
  await expect(suggestions.nth(2).locator(".slash-desc")).toHaveText(
    "Offer Options to pick from — add text to steer them",
  );

  await expect(menu).toHaveAttribute("role", "listbox");
  for (let i = 0; i < 3; i += 1) {
    await expect(suggestions.nth(i)).toHaveAttribute("role", "option");
  }
  const input = page.locator('#command-form input[name="command"]');
  await expect(input).toHaveAttribute("aria-expanded", "true");
  await expect(input).toHaveAttribute("aria-controls", "slash-menu");
  const firstID = await suggestions.first().getAttribute("id");
  await expect(input).toHaveAttribute("aria-activedescendant", firstID!);
  await expect(suggestions.first()).toHaveAttribute("aria-selected", "true");
});

// [docs/specs/browser_slash_menu.md] SCENARIO: 2
test("typing a prefix filters the suggestions", async ({ page, launch }) => {
  const engine = await launch();
  await openReadyDashboard(page, engine);

  await typeIntoCommand(page, "/g");
  const suggestions = page.locator("#slash-menu .slash-suggestion");
  await expect(suggestions).toHaveCount(1);
  await expect(suggestions.first().locator(".slash-cmd")).toHaveText("/guide");
});

// [docs/specs/browser_slash_menu.md] SCENARIO: 3
test("arrow keys move the active suggestion", async ({ page, launch }) => {
  const engine = await launch();
  await openReadyDashboard(page, engine);

  await typeIntoCommand(page, "/");
  const menu = page.locator("#slash-menu");
  await expect(menu).toBeVisible();

  const input = page.locator('#command-form input[name="command"]');
  const first = menu.locator(".slash-suggestion").nth(0);
  const second = menu.locator(".slash-suggestion").nth(1);
  await expect(first).toHaveClass(/active/);

  await input.press("ArrowDown");
  await expect(second).toHaveClass(/active/);
  await expect(first).not.toHaveClass(/active/);
  const secondID = await second.getAttribute("id");
  await expect(input).toHaveAttribute("aria-activedescendant", secondID!);
  await expect(second).toHaveAttribute("aria-selected", "true");
  await expect(first).toHaveAttribute("aria-selected", "false");

  await input.press("ArrowUp");
  await expect(first).toHaveClass(/active/);
  const firstID = await first.getAttribute("id");
  await expect(input).toHaveAttribute("aria-activedescendant", firstID!);
});

// [docs/specs/browser_slash_menu.md] SCENARIO: 4
test("Enter populates the input with the highlighted command", async ({ page, launch }) => {
  const engine = await launch();
  // This test counts requests.
  await keepTheTimer(page);
  await openReadyDashboard(page, engine);

  let submitted = 0;
  page.on("request", (req) => {
    if (req.method() === "POST" && new URL(req.url()).pathname === "/action/check") {
      submitted += 1;
    }
  });

  await typeIntoCommand(page, "/");
  await expect(page.locator("#slash-menu")).toBeVisible();

  const input = page.locator('#command-form input[name="command"]');
  await input.press("Enter");

  await expect(page.locator("#slash-menu")).toHaveCount(0);
  await expect(input).toHaveValue("/impersonate ");
  expect(submitted).toBe(0);
  await expect(page.locator("#status-display")).toHaveText("Ready");
});

// [docs/specs/browser_slash_menu.md] SCENARIO: 5
test("Escape closes the suggestion menu", async ({ page, launch }) => {
  const engine = await launch();
  await openReadyDashboard(page, engine);

  await typeIntoCommand(page, "/g");
  await expect(page.locator("#slash-menu")).toBeVisible();

  const input = page.locator('#command-form input[name="command"]');
  await input.press("Escape");

  await expect(page.locator("#slash-menu")).toHaveCount(0);
  await expect(input).toHaveValue("/g");
});

// Real clicks: a suggestion of the slash menu.
// [docs/specs/browser_slash_menu.md] SCENARIO: 6
test("clicking a suggestion populates the input", needsRealClicks, async ({ page, launch }) => {
  const engine = await launch();
  await openReadyDashboard(page, engine);

  await typeIntoCommand(page, "/");
  await expect(page.locator("#slash-menu")).toBeVisible();

  await page.locator("#slash-menu .slash-suggestion", { hasText: "/guide" }).click();
  await expect(page.locator("#slash-menu")).toHaveCount(0);
  await expect(page.locator('#command-form input[name="command"]')).toHaveValue("/guide ");
});

// [docs/specs/browser_slash_menu.md] SCENARIO: 7
test("the slash menu and More actions menu never stay open together", async ({ page, launch }) => {
  const engine = await launch();
  await openReadyDashboard(page, engine);

  await page.locator("#more-actions-btn").click();
  await expect(page.locator("#more-actions-menu")).toBeVisible();

  await typeIntoCommand(page, "/");
  await expect(page.locator("#slash-menu")).toBeVisible();
  await expect(page.locator("#more-actions-menu")).toBeHidden();

  await page.locator("#more-actions-btn").click();
  await expect(page.locator("#more-actions-menu")).toBeVisible();
  await expect(page.locator("#slash-menu")).toHaveCount(0);
});
