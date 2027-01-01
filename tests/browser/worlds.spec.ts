import { readFileSync, rmSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import type { Locator, Page } from "@playwright/test";
import { needsLayout, needsRealClicks } from "./support/chromium";
import { acceptDialogs } from "./support/dialogs";
import { expect, openDashboard, test, waitForScreen } from "./support/fixtures";
import { askNow, bumpRevision, holdScreenLoads, slowTheTimer } from "./support/screen";

async function openWorldsTab(page: Page): Promise<void> {
  await page.locator('[data-tab="worlds"]').click();
  await expect(page.locator("#world-new-open")).toBeVisible();
  await expect(page.locator("html")).not.toHaveAttribute("data-screen-busy", "");
}

function worldDetails(page: Page, key: string): Locator {
  return page.locator(`#world-${key} details[data-tree-node]`);
}

// [docs/specs/browser_worlds.md] SCENARIO: 1
test("updating a World saves Narrator Mode, Perspective and Tense together, and Cancel discards changes", async ({
  page,
  launch,
}) => {
  const engine = await launch();
  const seed = await page.request.post(`${engine.url}/worlds`, {
    form: {
      key: "test",
      name: "Test World",
      description: "Browser test world.",
      default_room_image: "",
      narrator_mode: "novel",
      narrative_perspective: "third",
      narrative_tense: "past",
      map_json: '{"overworld":{"id":"overworld","name":"Overworld","regions":[]}}',
      scenarios_json: "[]",
    },
  });
  expect(seed.ok()).toBe(true);

  await slowTheTimer(page);
  await openDashboard(page, engine);
  await openWorldsTab(page);

  await page.locator('[data-worlds-sel="world:test"]').click();
  const editButton = page.locator("#world-edit-open-test");
  await expect(editButton).toBeVisible();
  await editButton.click();

  const dialog = page.locator("#edit-dialog");
  const form = dialog.locator("#world-form-container form");
  await expect(form).toBeVisible();
  await expect(form.locator('select[name="narrator_mode"]')).toHaveValue("novel");
  await expect(form.locator('select[name="narrative_perspective"]')).toHaveValue("third");
  await expect(form.locator('select[name="narrative_tense"]')).toHaveValue("past");

  await form.locator('select[name="narrator_mode"]').selectOption("interactive_fiction");
  await form.locator('select[name="narrative_perspective"]').selectOption("second");
  await form.locator('select[name="narrative_tense"]').selectOption("present");

  let requestsDuringCancel = 0;
  const countRequest = () => {
    requestsDuringCancel += 1;
  };
  page.on("request", countRequest);
  await form.locator('button:has-text("Cancel")').click();
  await expect(dialog).toBeHidden();
  page.off("request", countRequest);
  expect(requestsDuringCancel).toBe(0);

  await editButton.click();
  await expect(form).toBeVisible();
  await expect(form.locator('select[name="narrator_mode"]')).toHaveValue("novel");
  await expect(form.locator('select[name="narrative_perspective"]')).toHaveValue("third");
  await expect(form.locator('select[name="narrative_tense"]')).toHaveValue("past");

  await form.locator('select[name="narrator_mode"]').selectOption("interactive_fiction");
  await form.locator('select[name="narrative_perspective"]').selectOption("second");
  await form.locator('select[name="narrative_tense"]').selectOption("present");

  const saveReqPromise = page.waitForRequest(
    (req) => req.method() === "POST" && new URL(req.url()).pathname === "/worlds/test",
  );
  await form.locator('button:has-text("Update World")').click();
  const saveReq = await saveReqPromise;
  const posted = new URLSearchParams(saveReq.postData() ?? "");
  expect(posted.get("narrator_mode")).toBe("interactive_fiction");
  expect(posted.get("narrative_perspective")).toBe("second");
  expect(posted.get("narrative_tense")).toBe("present");
  await expect(dialog).toBeHidden();

  await page.reload();
  await waitForScreen(page);
  await expect(editButton).toBeVisible();
  await editButton.click();
  await expect(form).toBeVisible();
  await expect(form.locator('select[name="narrator_mode"]')).toHaveValue("interactive_fiction");
  await expect(form.locator('select[name="narrative_perspective"]')).toHaveValue("second");
  await expect(form.locator('select[name="narrative_tense"]')).toHaveValue("present");
});

// [docs/specs/browser_worlds.md] SCENARIO: 2
test("the tree selection and open nodes survive a screen load, a tab change and a reload", needsLayout, async ({
  page,
  launch,
}) => {
  const engine = await launch(
    {},
    {
      prepareData(dataDir) {
        rmSync(join(dataDir, "worlds", "the_pk_girl"), { recursive: true, force: true });
        rmSync(join(dataDir, "characters", "the_pk_girl"), { recursive: true, force: true });
        rmSync(join(dataDir, "personas", "the_pk_girl"), { recursive: true, force: true });
        writeFileSync(
          join(dataDir, "personas", "wanderer.json"),
          JSON.stringify({
            name: "Wanderer",
            description: "Free persona for tree test.",
            personality: "Observant",
            scenario: "",
            secrets: "",
            example_dialogue: "",
            inventory: [],
          }),
        );
      },
    },
  );

  await slowTheTimer(page);
  await openDashboard(page, engine);
  await openWorldsTab(page);

  await expect(page.locator("#world-death_flag")).toBeVisible();
  await expect(page.locator("#world-redmist_estate")).toBeVisible();
  await expect(worldDetails(page, "death_flag")).toHaveAttribute("open", "");
  await expect(worldDetails(page, "redmist_estate")).not.toHaveAttribute("open", "");

  await page.locator("#world-death_flag summary.world-tree-chev").click();
  await expect(worldDetails(page, "death_flag")).not.toHaveAttribute("open", "");

  await page.locator("#world-redmist_estate summary.world-tree-chev").click();
  await expect(worldDetails(page, "redmist_estate")).toHaveAttribute("open", "");

  await page.locator('[data-worlds-sel="world:redmist_estate:character:gabriella"]').click();
  await expect(page.locator(".world-pane-head h2")).toHaveText("Gabriella");

  const triggerLink = page.locator(".world-links [data-worlds-sel]").first();
  await expect(triggerLink).toBeVisible();
  const triggerSel = (await triggerLink.getAttribute("data-worlds-sel")) ?? "";
  expect(triggerSel).toContain("world:redmist_estate:trigger:");
  const triggerName = ((await triggerLink.textContent()) ?? "").trim();
  await triggerLink.click();

  await expect(page.locator(`.world-tree [data-worlds-sel="${triggerSel}"]`)).toHaveAttribute("aria-current", "true");
  await expect(page.locator(".world-pane-head h2")).toHaveText(triggerName);

  await bumpRevision(page, engine);
  await askNow(page);
  await expect(page.locator(`.world-tree [data-worlds-sel="${triggerSel}"]`)).toHaveAttribute("aria-current", "true");
  await expect(page.locator(".world-pane-head h2")).toHaveText(triggerName);

  await page.locator('[data-tab="games"]').click();
  await expect(page.locator("#game-new-open")).toBeVisible();
  await openWorldsTab(page);

  await expect(page.locator(`.world-tree [data-worlds-sel="${triggerSel}"]`)).toHaveAttribute("aria-current", "true");
  await expect(page.locator(".world-pane-head h2")).toHaveText(triggerName);
  await expect(worldDetails(page, "death_flag")).not.toHaveAttribute("open", "");
  await expect(worldDetails(page, "redmist_estate")).toHaveAttribute("open", "");

  await page.reload();
  await waitForScreen(page);
  await expect(page.locator(`.world-tree [data-worlds-sel="${triggerSel}"]`)).toHaveAttribute("aria-current", "true");
  await expect(page.locator(".world-pane-head h2")).toHaveText(triggerName);
  await expect(worldDetails(page, "death_flag")).not.toHaveAttribute("open", "");
  await expect(worldDetails(page, "redmist_estate")).toHaveAttribute("open", "");
});

// [docs/specs/browser_worlds.md] SCENARIO: 3
test("a selection click during a screen load drops the stale answer", async ({ page, launch }) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);
  await openWorldsTab(page);
  await expect(page.locator(".world-pane-head h2")).toHaveText("Death Flag: Your Family's Full of Villains");

  const held = holdScreenLoads(page, { times: 1 });
  await held.start();
  await bumpRevision(page, engine);

  const initialAsk = page.evaluate(() => (window as unknown as { askNow(): Promise<void> }).askNow());
  await held.waitForHeld(1);

  await page.locator('[data-worlds-sel="free"]').click();
  await held.release();
  await initialAsk;

  await expect(page.locator(".world-pane-head h2")).toHaveText("Free Personas");
  await expect(page.locator(".world-pane-head h2")).not.toHaveText("Death Flag: Your Family's Full of Villains");
});

// [docs/specs/browser_worlds.md] SCENARIO: 4
test("creating, editing and deleting a World from the tree updates the tree and preview", needsRealClicks, async ({ page, launch }) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);
  await openWorldsTab(page);

  await page.locator("#world-new-open").click();
  const dialog = page.locator("#edit-dialog");
  const form = dialog.locator("#world-form-container form");
  await expect(form).toBeVisible();

  await form.locator('input[name="key"]').fill("browser_world");
  await form.locator('input[name="name"]').fill("Browser Created World");
  await form.locator('textarea[name="description"]').fill("Initial browser description.");
  await form
    .locator('textarea[name="map_json"]')
    .fill('{"overworld":{"id":"overworld","name":"Overworld","regions":[]}}');
  await form.locator('textarea[name="scenarios_json"]').fill("[]");
  await form.locator('button[type="submit"]').click();
  await expect(dialog).toBeHidden();

  const createdNode = page.locator("#world-browser_world");
  await expect(createdNode).toBeVisible();
  await createdNode.locator('[data-worlds-sel="world:browser_world"]').click();
  await expect(page.locator(".world-pane-head h2")).toHaveText("Browser Created World");

  await page.locator("#world-edit-open-browser_world").click();
  await expect(form).toBeVisible();
  await form.locator('textarea[name="description"]').fill("Updated browser description.");
  await form.locator('button[type="submit"]').click();
  await expect(dialog).toBeHidden();
  await expect(page.locator(".world-pane")).toContainText("Updated browser description.");

  await acceptDialogs(page, { once: true });
  await page.locator("#world-delete-browser_world").click();
  await expect(createdNode).toHaveCount(0);
  await expect(page.locator(".world-pane-head h2")).toHaveText("Death Flag: Your Family's Full of Villains");
});

// [docs/specs/browser_worlds.md] SCENARIO: 5
test("exporting a World downloads a World file and importing adds it and imports a copy on collision", needsRealClicks, async ({
  page,
  launch,
}) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);
  await openWorldsTab(page);

  await page.locator('[data-worlds-sel="world:the_pk_girl"]').click();
  await expect(page.locator(".world-pane-head h2")).toHaveText("The PK Girl");

  const downloadPromise = page.waitForEvent("download");
  await page.locator("#world-export-the_pk_girl").click();
  const download = await downloadPromise;
  expect(download.suggestedFilename()).toBe("the_pk_girl.zip");
  const downloadedPath = await download.path();
  expect(downloadedPath).toBeTruthy();
  const zipBuffer = readFileSync(downloadedPath!);
  expect(zipBuffer.subarray(0, 2).toString()).toBe("PK");

  await page.locator("#world-import-open").click();
  const dialog = page.locator("#edit-dialog");
  const form = dialog.locator("#world-import-form-container form");
  await expect(form).toBeVisible();

  await form.locator('input[name="world_file"]').setInputFiles({
    name: "the_pk_girl.zip",
    mimeType: "application/zip",
    buffer: zipBuffer,
  });
  await form.locator('button[type="submit"]').click();
  await expect(dialog).toBeHidden();

  const copiedNode = page.locator("#world-the_pk_girl_2");
  await expect(copiedNode).toBeVisible();
  await expect(page.locator(".world-pane-head h2")).toHaveText("The PK Girl (Copy)");
});

// [docs/specs/browser_worlds.md] SCENARIO: 6
test("importing an invalid World file shows an inline error and leaves the tree unchanged", needsRealClicks, async ({
  page,
  launch,
}) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);
  await openWorldsTab(page);

  const initialWorldCount = await page.locator(".world-tree-world").count();
  await page.locator("#world-import-open").click();
  const dialog = page.locator("#edit-dialog");
  const form = dialog.locator("#world-import-form-container form");
  await expect(form).toBeVisible();

  await form.locator('input[name="world_file"]').setInputFiles({
    name: "broken.zip",
    mimeType: "application/zip",
    buffer: Buffer.from("not a valid zip file"),
  });
  await form.locator('button[type="submit"]').click();

  await expect(dialog).toBeVisible();
  await expect(form.locator('[data-error-slot="world-import-form"]')).toBeVisible();
  await expect(form.locator('[data-error-slot="world-import-form"]')).toContainText("not a valid zip");
  await expect(page.locator(".world-tree-world")).toHaveCount(initialWorldCount);
});

// [docs/specs/browser_worlds.md] SCENARIO: 7
test("the World form System preset select saves a choice and hides presets the chosen Mode does not allow", async ({
  page,
  launch,
}) => {
  const engine = await launch();
  const seed = await page.request.post(`${engine.url}/worlds`, {
    form: {
      key: "test",
      name: "Test World",
      description: "Browser test world.",
      system_preset: "system_if_plain",
      default_room_image: "",
      narrator_mode: "interactive_fiction",
      narrative_perspective: "second",
      narrative_tense: "present",
      map_json: '{"overworld":{"id":"overworld","name":"Overworld","regions":[]}}',
      scenarios_json: "[]",
    },
  });
  expect(seed.ok()).toBe(true);

  await slowTheTimer(page);
  await openDashboard(page, engine);
  await openWorldsTab(page);
  await page.locator('[data-worlds-sel="world:test"]').click();
  const editButton = page.locator("#world-edit-open-test");
  await editButton.click();

  const dialog = page.locator("#edit-dialog");
  const form = dialog.locator("#world-form-container form");
  const systemPreset = form.locator('select[name="system_preset"]');
  const visibleSystemPresets = () =>
    page.evaluate(() => {
      const select = document.querySelector(
        '#edit-dialog #world-form-container form select[name="system_preset"]',
      ) as HTMLSelectElement;
      return Array.from(select.options)
        .filter((option) => !option.hidden)
        .map((option) => option.value);
    });

  await expect(systemPreset).toHaveValue("system_if_plain");
  await expect(systemPreset.locator('option[value=""]')).toHaveText("Mode default");
  expect(await visibleSystemPresets()).toEqual(["", "system_if_default", "system_if_plain"]);
  await expect(
    form.locator('label', { hasText: "System preset:" }).locator('select[name="system_preset"]'),
  ).toHaveCount(1);
  await expect(form.locator("#world-mode-perspective-tense-hint")).toHaveText(
    "New Games in this World start with these settings. Mode default uses the Narrator Mode's own System preset.",
  );

  await form.locator('select[name="narrator_mode"]').selectOption("novel");
  await expect(systemPreset).toHaveValue("");
  await expect(systemPreset.locator('option[value="system_if_default"]')).toHaveAttribute("hidden", "");
  await expect(systemPreset.locator('option[value="system_default"]')).not.toHaveAttribute("hidden", "");
  await expect(systemPreset.locator('option[value=""]')).not.toHaveAttribute("hidden", "");
  expect(await visibleSystemPresets()).toEqual(["", "system_default"]);

  await systemPreset.selectOption("system_default");
  await form.locator('button[type="submit"]').click();
  await expect(dialog).toBeHidden();

  await page.reload();
  await waitForScreen(page);
  await editButton.click();
  await expect(form).toBeVisible();
  await expect(form.locator('select[name="narrator_mode"]')).toHaveValue("novel");
  await expect(systemPreset).toHaveValue("system_default");
});
