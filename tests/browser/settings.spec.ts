import type { Page } from "@playwright/test";
import { needsPseudoElementStyle, needsRealClicks } from "./support/chromium";
import type { Engine } from "./support/engine";
import { expect, openDashboard, sendAction, test } from "./support/fixtures";
import { slowTheTimer, keepTheTimer } from "./support/screen";

async function openSettings(page: Page): Promise<void> {
  await page.locator('[data-tab="settings"]').click();
  await expect(page.locator("#subtab-connections")).toBeVisible();
}

async function savedFlagContent(page: Page, flagId: string): Promise<string> {
  return page.evaluate((id) => {
    const el = document.getElementById(id);
    return el ? getComputedStyle(el, "::before").content : "";
  }, flagId);
}

async function addConnection(page: Page, engine: Engine, name: string): Promise<void> {
  const res = await page.request.post(engine.url + "/connections/add", {
    form: {
      conn_name: name,
      conn_provider: "openrouter",
      conn_model: "openai/gpt-4o-mini",
    },
  });
  expect(res.ok()).toBe(true);
}

// [docs/specs/browser_settings.md] SCENARIO: 1
test("the Settings sub-tabs switch and keep their place across a top-level tab change", async ({ page, launch }) => {
  const engine = await launch();
  await openDashboard(page, engine);
  await openSettings(page);

  await page.locator("#subtab-text-check").click();

  await expect(page.locator("#subtab-text-check")).toHaveAttribute("aria-selected", "true");
  await expect(page.locator("#settings-text-check")).toBeVisible();
  await expect(page.locator("#settings-connections")).toBeHidden();

  await page.locator('[data-tab="game"]').click();
  await expect(page.locator("#story-log")).toBeVisible();
  await openSettings(page);

  await expect(page.locator("#subtab-text-check")).toHaveAttribute("aria-selected", "true");
  await expect(page.locator("#settings-text-check")).toBeVisible();
  await expect(page.locator("#settings-connections")).toBeHidden();
});

// Real clicks: Edit of a Connection.
// [docs/specs/browser_settings.md] SCENARIO: 2
test("Add and Edit open the connection form in the dialog", needsRealClicks, async ({ page, launch }) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);
  await openSettings(page);

  const requests: string[] = [];
  page.on("request", (req) => requests.push(new URL(req.url()).pathname));

  await page.locator(".connection-add button").click();
  await expect(page.locator("#edit-dialog .connection-form")).toBeVisible();
  await expect(page.locator("#edit-dialog h2")).toHaveText("Add Connection");

  requests.length = 0;
  await page.locator("#edit-dialog [data-close-dialog]").click();
  await expect(page.locator("#edit-dialog")).toBeHidden();
  await expect(page.locator("#edit-dialog-body > *")).toHaveCount(0);
  expect(requests, "Cancel sent no request").toEqual([]);

  await page.locator('.connection-row:has(.connection-name:text-is("Mock")) button:has-text("Edit")').click();
  await expect(page.locator("#edit-dialog .connection-form")).toBeVisible();
  await expect(page.locator("#edit-dialog h2")).toContainText("Mock");

  await page.locator("#edit-dialog [data-close-dialog]").click();
  await expect(page.locator("#edit-dialog")).toBeHidden();
});

// [docs/specs/browser_settings.md] SCENARIO: 3
test("a text check change shows Saved when it is saved, and the line clears when the next save starts", needsPseudoElementStyle, async ({
  page,
  launch,
}) => {
  const engine = await launch();
  await keepTheTimer(page);
  await openDashboard(page, engine);
  await openSettings(page);
  await page.locator("#subtab-text-check").click();
  await expect(page.locator("#check_mode")).toBeVisible();

  await expect(page.locator("#text-check-status")).toHaveText("");
  expect(await savedFlagContent(page, "text-check-status")).toBe("none");

  let textCheckPosts = 0;
  page.on("request", (req) => {
    if (req.method() === "POST" && new URL(req.url()).pathname === "/settings/text-check") {
      textCheckPosts += 1;
    }
  });

  await page.locator("#check_mode").selectOption("spell");
  await expect.poll(() => textCheckPosts).toBe(1);
  await expect.poll(() => savedFlagContent(page, "text-check-status")).toBe('"Saved"');

  let release!: () => void;
  const gate = new Promise<void>((resolve) => {
    release = resolve;
  });
  let held = false;
  await page.route(
    "**/settings/text-check",
    async (route) => {
      held = true;
      await gate;
      await route.continue();
    },
    { times: 1 },
  );

  await page.locator("#check_mode").selectOption("grammar");
  await expect.poll(() => held).toBe(true);
  expect(await savedFlagContent(page, "text-check-status"), "Saved clears as soon as the next save starts").toBe(
    "none",
  );

  release();
  await expect.poll(() => savedFlagContent(page, "text-check-status")).toBe('"Saved"');
});

// [docs/specs/browser_settings.md] SCENARIO: 4
test("a degraded Settings role row shows the failed call time, backend, and model without story wording or a Clear control", async ({
  page,
  launch,
}) => {
  const failed = { status: 500, body: "timed out connecting" };
  const engine = await launch({ quantifier: [failed, failed] });
  await openDashboard(page, engine);

  await sendAction(page, "look around");
  await expect(page.locator("#failure-banner")).toBeVisible();
  await expect(page.locator("#status-display")).toHaveText("Ready");

  await openSettings(page);

  const cell = page.locator("#role-health-quantifier");
  const summary = (await cell.textContent()) ?? "";
  expect(summary).toContain("Degraded");
  expect(summary).toMatch(/Last call failed at \d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2} UTC — Mock mock-1/);
  expect(summary).not.toContain("no narration was written");
  expect(summary).not.toContain("keeping the Room");
  expect(summary).not.toContain("pausing");
  const buttons = await cell.locator("button").allTextContents();
  expect(buttons.some((label) => label.includes("Clear"))).toBe(false);

  await cell.locator(".error-details-toggle").click();
  const popover = page.locator("#role-health-quantifier-popover");
  await expect(popover).toBeVisible();
  await expect(popover).toContainText("timed out connecting");
});

// [docs/specs/browser_settings.md] SCENARIO: 5
test("a Role change that is saved shows the visible Saved sign on its row", needsPseudoElementStyle, async ({ page, launch }) => {
  const engine = await launch();
  await addConnection(page, engine, "Second Connection");
  await openDashboard(page, engine);
  await openSettings(page);

  expect(await savedFlagContent(page, "role-saved-narrator")).toBe("none");
  expect(await savedFlagContent(page, "role-saved-quantifier")).toBe("none");

  await page.locator("#role-select-quantifier").selectOption({ label: "Second Connection" });
  await expect.poll(() => savedFlagContent(page, "role-saved-quantifier")).toBe('"Saved"');
  expect(await savedFlagContent(page, "role-saved-narrator")).toBe("none");

  await page.locator("#role-select-narrator").selectOption({ label: "Second Connection" });
  await expect.poll(() => savedFlagContent(page, "role-saved-narrator")).toBe('"Saved"');
});

// [docs/specs/browser_settings.md] SCENARIO: 6
test("turning Stop storing prompts on confirms deleting stored prompts, supports Cancel, and can turn back off", needsPseudoElementStyle, async ({
  page,
  launch,
}) => {
  const engine = await launch();
  await openDashboard(page, engine);

  await sendAction(page, "browser-prompt-sentinel");
  await expect(page.locator("#story-log")).toContainText("browser-prompt-sentinel");
  await expect(page.locator("#status-display")).toHaveText("Ready");

  await openSettings(page);
  await page.locator("#subtab-prompt-storage").click();
  const toggle = page.locator("#stop-storing-prompts-switch");
  await expect(toggle).toHaveAttribute("aria-checked", "false");

  await toggle.click();
  await expect(page.locator("#edit-dialog .prompt-storage-dialog")).toBeVisible();
  await expect(page.locator("#edit-dialog-title")).toHaveText("Stop storing prompts?");
  await page.locator("#edit-dialog [data-close-dialog]").click();
  await expect(page.locator("#edit-dialog")).toBeHidden();
  await expect(toggle).toHaveAttribute("aria-checked", "false");

  await toggle.click();
  await expect(page.locator("#prompt-storage-confirm-purge")).toBeVisible();
  await page.locator("#prompt-storage-confirm-purge").click();
  await expect(page.locator("#edit-dialog")).toBeHidden();
  await expect(toggle).toHaveAttribute("aria-checked", "true");

  await page.locator('[data-tab="llm-messages"]').click();
  await expect(page.locator(".llm-message-open").first()).toBeVisible();
  await page.locator(".llm-message-open").first().click();
  await expect(page.locator("#edit-dialog .llm-message-record")).toBeVisible();
  await expect(page.locator("#edit-dialog")).toContainText("No prompt or reply is stored for this call.");
  await expect(page.locator("#edit-dialog")).not.toContainText("browser-prompt-sentinel");
  await page.locator("#edit-dialog [data-close-dialog]").click();
  await expect(page.locator("#edit-dialog")).toBeHidden();

  await openSettings(page);
  await page.locator("#subtab-prompt-storage").click();
  await expect(toggle).toHaveAttribute("aria-checked", "true");
  await toggle.click();
  await expect(toggle).toHaveAttribute("aria-checked", "false");
  await expect.poll(() => savedFlagContent(page, "prompt-storage-status")).toBe('"Saved"');
});

// [docs/specs/browser_settings.md] SCENARIO: 7
test("Edit Connection never echoes a stored API key, keeps it on empty save, and clears it with the clear control", async ({
  page,
  launch,
}) => {
  const sentinelKey = "example-browser-key-do-not-echo";
  const engine = await launch();
  const addRes = await page.request.post(engine.url + "/connections/add", {
    form: {
      conn_name: "Keyed Conn",
      conn_provider: "openrouter",
      conn_model: "openai/gpt-4o-mini",
      conn_api_key: sentinelKey,
    },
  });
  expect(addRes.ok()).toBe(true);

  await openDashboard(page, engine);
  await openSettings(page);

  const editButton = page.locator('.connection-row:has(.connection-name:text-is("Keyed Conn")) button:has-text("Edit")');
  await editButton.click();
  await expect(page.locator("#edit-dialog .connection-form")).toBeVisible();
  await expect(page.locator("#conn_api_key_status")).toHaveText("API key stored");
  await expect(page.locator("#conn_api_key")).toHaveValue("");
  await expect(page.locator("#clear_api_key")).not.toBeChecked();
  expect(await page.locator("#edit-dialog").innerHTML()).not.toContain(sentinelKey);

  await page.locator('#edit-dialog button[type="submit"]').click();
  await expect(page.locator("#edit-dialog")).toBeHidden();

  await editButton.click();
  await expect(page.locator("#conn_api_key_status")).toHaveText("API key stored");
  await expect(page.locator("#conn_api_key")).toHaveValue("");

  await page.locator("#clear_api_key").check();
  await page.locator('#edit-dialog button[type="submit"]').click();
  await expect(page.locator("#edit-dialog")).toBeHidden();

  await editButton.click();
  await expect(page.locator("#conn_api_key_status")).toHaveCount(0);
  await expect(page.locator("#clear_api_key")).toHaveCount(0);
});
