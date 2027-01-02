import { writeFileSync } from "node:fs";
import { join } from "node:path";
import type { Locator, Page } from "@playwright/test";
import { needsLayout } from "./support/chromium";
import { acceptDialogs } from "./support/dialogs";
import { expect, openDashboard, test, waitForScreen } from "./support/fixtures";
import { slowTheTimer } from "./support/screen";

async function openWorldsTab(page: Page): Promise<void> {
  await page.locator('[data-tab="worlds"]').click();
  await expect(page.locator("#world-new-open")).toBeVisible();
  await expect(page.locator("html")).not.toHaveAttribute("data-screen-busy", "");
}

async function expandRedmistAndSelectJulian(page: Page): Promise<void> {
  await page.locator("#world-redmist_estate summary.world-tree-chev").click();
  await page.locator('.world-tree [data-worlds-sel="world:redmist_estate:persona:julian"]').click();
  await expect(page.locator(".world-pane-head h2")).toHaveText("Julian");
}

function headshotSlot(page: Page): Locator {
  return page.locator('#edit-dialog [data-slot="headshot_image"]');
}

// [docs/specs/browser_personas.md] SCENARIO: 1
test("tabbed Persona editor switches ARIA tabs cleanly across all three sections and submits hidden-tab invalid input", needsLayout, async ({
  page,
  launch,
}) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);
  await openWorldsTab(page);
  await expandRedmistAndSelectJulian(page);

  await page.locator("#world-persona-edit-open-redmist_estate-julian").click();
  const dialog = page.locator("#edit-dialog");
  const cardBtn = dialog.locator("#persona-tab-btn-card");
  const invBtn = dialog.locator("#persona-tab-btn-inventory");
  const portraitBtn = dialog.locator("#persona-tab-btn-portrait");

  await expect(cardBtn).toHaveAttribute("aria-selected", "true");
  await expect(dialog.locator("#persona-tab-card")).toBeVisible();
  await expect(dialog.locator("#persona-tab-inventory")).toBeHidden();
  await expect(dialog.locator("#persona-tab-portrait")).toBeHidden();

  await invBtn.click();
  await expect(invBtn).toHaveAttribute("aria-selected", "true");
  await expect(dialog.locator("#persona-tab-inventory")).toBeVisible();
  await expect(dialog.locator("#persona-tab-card")).toBeHidden();
  await expect(dialog.locator("#persona-tab-portrait")).toBeHidden();

  await portraitBtn.click();
  await expect(portraitBtn).toHaveAttribute("aria-selected", "true");
  await expect(dialog.locator("#persona-tab-portrait")).toBeVisible();
  await expect(dialog.locator("#persona-tab-inventory")).toBeHidden();

  await portraitBtn.press("ArrowRight");
  await expect(cardBtn).toHaveAttribute("aria-selected", "true");
  await expect(dialog.locator("#persona-tab-card")).toBeVisible();
  await cardBtn.press("ArrowLeft");
  await expect(portraitBtn).toHaveAttribute("aria-selected", "true");
  await expect(dialog.locator("#persona-tab-portrait")).toBeVisible();
  await portraitBtn.press("ArrowRight");
  await expect(cardBtn).toHaveAttribute("aria-selected", "true");

  let saveRequests = 0;
  const countSave = (req: { method(): string; url(): string }) => {
    if (req.method() === "POST" && new URL(req.url()).pathname.includes("/personas")) {
      saveRequests += 1;
    }
  };
  page.on("request", countSave);
  await dialog.locator("button[data-close-dialog]").click();
  await expect(dialog).toBeHidden();
  page.off("request", countSave);
  expect(saveRequests).toBe(0);

  await page.locator("#world-persona-edit-open-redmist_estate-julian").click();
  await expect(dialog.locator("#persona-name")).toBeVisible();
  await dialog.locator("#persona-name").fill("");
  await portraitBtn.click();
  await expect(dialog.locator("#persona-tab-card")).toBeHidden();
  await dialog.locator('button[type="submit"]').click();
  await expect(dialog.locator('[data-error-slot="persona-form"]')).toBeVisible();
  await expect(dialog.locator('[data-error-slot="persona-form"]')).toContainText("Name cannot be empty");
});

// [docs/specs/browser_personas.md] SCENARIO: 2
test("Persona key auto-fills from Name on create until manually edited and stays read-only on edit", needsLayout, async ({
  page,
  launch,
}) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);
  await openWorldsTab(page);

  await page.locator("#world-redmist_estate summary.world-tree-chev").click();
  await page.locator('[data-worlds-sel="world:redmist_estate:personas"]').click();
  await page.locator("#world-persona-new-open-redmist_estate").click();

  const dialog = page.locator("#edit-dialog");
  const nameInput = dialog.locator("#persona-name");
  const keyInput = dialog.locator("#persona-key");
  await nameInput.fill("Lady Evelyn!");
  await expect(keyInput).toHaveValue("lady_evelyn");

  await keyInput.fill("custom_evelyn");
  await expect(keyInput).toHaveAttribute("data-touched", "1");
  await nameInput.fill("Changed Name");
  await expect(keyInput).toHaveValue("custom_evelyn");

  await dialog.locator("button[data-close-dialog]").click();
  await expect(dialog).toBeHidden();

  await page.locator('[data-worlds-sel="free"]').click();
  await page.locator("#free-persona-new-open").click();
  await nameInput.fill("Free Nomad!");
  await expect(keyInput).toHaveValue("free_nomad");
  await keyInput.fill("custom_nomad");
  await expect(keyInput).toHaveAttribute("data-touched", "1");
  await nameInput.fill("Another Name");
  await expect(keyInput).toHaveValue("custom_nomad");

  await dialog.locator("button[data-close-dialog]").click();
  await expect(dialog).toBeHidden();

  await page.locator('.world-tree [data-worlds-sel="world:redmist_estate:persona:julian"]').click();
  await page.locator("#world-persona-edit-open-redmist_estate-julian").click();
  await expect(keyInput).toHaveJSProperty("readOnly", true);
  await nameInput.fill("Julian Renamed");
  await expect(keyInput).toHaveValue("julian");
});

// [docs/specs/browser_personas.md] SCENARIO: 3
test("creating, editing, and deleting a World Persona and a Free Persona from the Worlds tab updates the tree and preview", needsLayout, async ({
  page,
  launch,
}) => {
  const engine = await launch(
    {},
    {
      prepareData(dataDir) {
        writeFileSync(
          join(dataDir, "personas", "test_player.json"),
          JSON.stringify({
            name: "Test Player",
            description: "Free persona used by an active Game.",
            personality: "Calm",
            scenario: "",
            secrets: "",
            example_dialogue: "",
            inventory: [],
          }),
        );
      },
    },
  );
  const startGame = await page.request.post(`${engine.url}/games`, {
    form: {
      world_key: "redmist_estate",
      persona_key: "test_player",
      display_name: "Active Free Game",
      narrator_mode: "novel",
      narrative_perspective: "second",
      narrative_tense: "past",
      system_preset_id: "system_default",
      quantifier_preset_id: "quantifier_default",
      impersonate_preset_id: "impersonate_default",
      options_preset_id: "options_default",
    },
  });
  expect(startGame.ok(), `POST /games failed: ${startGame.status()} ${await startGame.text()}`).toBe(true);

  await slowTheTimer(page);
  await openDashboard(page, engine);
  await openWorldsTab(page);

  await page.locator("#world-free-personas summary.world-tree-chev").click();
  await page.locator('[data-worlds-sel="free:persona:test_player"]').click();
  await expect(page.locator(".world-pane-head h2")).toHaveText("Test Player");
  await acceptDialogs(page, { once: true });
  await page.locator("#free-persona-delete-test_player").click();
  await expect(page.locator("#notice")).toBeVisible();
  await expect(page.locator("#notice")).toContainText("Active Free Game");

  await page.locator('[data-worlds-sel="free"]').click();
  await page.locator("#free-persona-new-open").click();
  const dialog = page.locator("#edit-dialog");
  await dialog.locator("#persona-name").fill("Lady Evelyn");
  await dialog.locator("#persona-description").fill("Quiet traveler.");
  await dialog.locator("#persona-tab-btn-inventory").click();
  await dialog.locator("#persona-inventory").fill("compass\nsatchel");
  await dialog.locator("#persona-tab-btn-portrait").click();
  const slot = headshotSlot(page);
  await slot.locator("[data-slot-pick]").click();
  await slot.locator('[data-slot-choose][data-path="data/images/gabriella_headshot.png"]').click();
  await dialog.locator('button[type="submit"]').click();
  await expect(dialog).toBeHidden();

  const freeLeaf = page.locator('.world-tree [data-worlds-sel="free:persona:lady_evelyn"]');
  await expect(freeLeaf).toBeVisible();
  await freeLeaf.click();
  await expect(page.locator(".world-pane-head h2")).toHaveText("Lady Evelyn");
  await expect(page.locator('.world-fig-head img[src="/data/images/gabriella_headshot.png"]')).toBeVisible();

  await page.locator("#free-persona-edit-open-lady_evelyn").click();
  await dialog.locator("#persona-description").fill("Updated free traveler.");
  await dialog.locator('button[type="submit"]').click();
  await expect(dialog).toBeHidden();
  await expect(page.locator(".world-pane")).toContainText("Updated free traveler.");

  await acceptDialogs(page, { once: true });
  await page.locator("#free-persona-delete-lady_evelyn").click();
  await waitForScreen(page);
  await expect(freeLeaf).toHaveCount(0);
  await expect(page.locator(".world-pane-head h2")).toHaveText("Free Personas");

  await page.locator("#world-redmist_estate summary.world-tree-chev").click();
  await page.locator('[data-worlds-sel="world:redmist_estate:personas"]').click();
  await page.locator("#world-persona-new-open-redmist_estate").click();
  await dialog.locator("#persona-name").fill("Clara Redmist");
  await dialog.locator("#persona-description").fill("Initial Clara description.");
  await dialog.locator('button[type="submit"]').click();
  await expect(dialog).toBeHidden();

  const worldLeaf = page.locator('.world-tree [data-worlds-sel="world:redmist_estate:persona:clara_redmist"]');
  await expect(worldLeaf).toBeVisible();
  await worldLeaf.click();
  await expect(page.locator(".world-pane-head h2")).toHaveText("Clara Redmist");

  await page.locator("#world-persona-edit-open-redmist_estate-clara_redmist").click();
  await dialog.locator("#persona-description").fill("Updated Clara description.");
  await dialog.locator('button[type="submit"]').click();
  await expect(dialog).toBeHidden();
  await expect(page.locator(".world-pane")).toContainText("Updated Clara description.");

  await acceptDialogs(page, { once: true });
  await page.locator("#world-persona-delete-redmist_estate-clara_redmist").click();
  await waitForScreen(page);
  await expect(worldLeaf).toHaveCount(0);
  await expect(page.locator(".world-pane-head h2")).toHaveText("Redmist Estate");
});

// [docs/specs/browser_personas.md] SCENARIO: 4
test("copying a Persona selects the copy and opens its editor", needsLayout, async ({ page, launch }) => {
  const longDesc = Array.from({ length: 40 }, (_, i) => `Paragraph ${i + 1}: resident details.`).join("\n\n");
  const engine = await launch(
    {},
    {
      prepareData(dataDir) {
        writeFileSync(
          join(dataDir, "personas", "redmist_estate", "test_resident.json"),
          JSON.stringify({
            name: "Test Resident",
            description: longDesc,
            personality: "Observant",
            scenario: "Waiting in the parlor.",
            secrets: "Knows the cellar code.",
            example_dialogue: "Come inside.",
            inventory: ["key"],
          }),
        );
      },
    },
  );
  await page.setViewportSize({ width: 1280, height: 500 });
  await slowTheTimer(page);
  await openDashboard(page, engine);
  await openWorldsTab(page);

  await page.locator("#world-redmist_estate summary.world-tree-chev").click();
  await page.locator('.world-tree [data-worlds-sel="world:redmist_estate:persona:test_resident"]').click();
  await expect(page.locator(".world-pane-head h2")).toHaveText("Test Resident");

  const freeDetails = page.locator('#world-free-personas details[data-tree-node="free"]');
  if ((await freeDetails.getAttribute("open")) !== null) {
    await page.locator("#world-free-personas summary.world-tree-chev").click();
  }
  await expect(freeDetails).not.toHaveAttribute("open", "");

  const paneScrollBefore = await page.locator(".world-pane").evaluate((el) => {
    el.scrollTop = 120;
    return el.scrollTop;
  });
  expect(paneScrollBefore).toBeGreaterThan(0);

  await page.locator("#world-persona-copy-open-redmist_estate-test_resident").click();
  const dialog = page.locator("#edit-dialog");
  const copySelect = dialog.locator("#copy-target");
  await expect(copySelect).toBeVisible();
  const optionValues = await copySelect.locator("option").evaluateAll((opts) =>
    opts.map((opt) => (opt as HTMLOptionElement).value),
  );
  expect(optionValues).toContain("free");
  expect(optionValues).not.toContain("world:redmist_estate");

  await copySelect.selectOption("free");
  await dialog.locator('button[type="submit"]').click();

  const copyLeaf = page.locator('.world-tree [data-worlds-sel="free:persona:test_resident_2"]');
  await expect(copyLeaf).toBeVisible();
  await expect(copyLeaf).toHaveAttribute("aria-current", "true");
  await expect(freeDetails).toHaveAttribute("open", "");
  expect(await page.locator(".world-pane").evaluate((el) => el.scrollTop)).toBe(0);

  await expect(dialog).toBeVisible();
  await expect(dialog.locator("#persona-key")).toHaveValue("test_resident_2");
  await expect(dialog.locator("#persona-key")).toHaveJSProperty("readOnly", true);
  await expect(dialog.locator("#persona-name")).toHaveValue("Test Resident");
  await expect(dialog.locator("#persona-description")).toHaveValue(longDesc);
});

// [docs/specs/browser_personas.md] SCENARIO: 5
test("Persona speech colour can be set via picker, cleared via None, and fits 1280 and 375 px viewports", needsLayout, async ({
  page,
  launch,
}) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);
  await openWorldsTab(page);
  await expandRedmistAndSelectJulian(page);

  await page.locator("#world-persona-edit-open-redmist_estate-julian").click();
  const dialog = page.locator("#edit-dialog");
  const picker = dialog.locator("#persona-colour-picker");
  const hexInput = dialog.locator("#persona-colour");
  const noneBtn = dialog.locator("[data-colour-none]");

  await expect(hexInput).toHaveValue("");
  await expect(picker).toHaveValue("#888888");
  await expect(noneBtn).toHaveAttribute("aria-disabled", "true");
  await expect(picker).toHaveClass(/is-unset/);

  for (const vp of [
    { width: 1280, height: 800 },
    { width: 375, height: 812 },
  ]) {
    await page.setViewportSize(vp);
    await expect.poll(() => page.evaluate(() => window.innerWidth)).toBe(vp.width);
    const overflow = await dialog.evaluate((el) => ({
      doc: document.documentElement.scrollWidth > document.documentElement.clientWidth,
      dlg: el.scrollWidth > el.clientWidth,
    }));
    expect(overflow.doc, `document overflow at ${vp.width}`).toBe(false);
    expect(overflow.dlg, `dialog overflow at ${vp.width}`).toBe(false);
  }
  await page.setViewportSize({ width: 1280, height: 800 });

  await picker.fill("#8ee6a8");
  await expect(hexInput).toHaveValue("#8ee6a8");
  await expect(noneBtn).toHaveAttribute("aria-disabled", "false");
  await expect(picker).not.toHaveClass(/is-unset/);

  await dialog.locator('button[type="submit"]').click();
  await expect(dialog).toBeHidden();
  await expect(page.locator(".world-pane")).toContainText("#8ee6a8");

  await page.locator("#world-persona-edit-open-redmist_estate-julian").click();
  await expect(hexInput).toHaveValue("#8ee6a8");
  await expect(noneBtn).toHaveAttribute("aria-disabled", "false");

  await noneBtn.click();
  await expect(hexInput).toHaveValue("");
  await expect(picker).toHaveValue("#888888");
  await expect(noneBtn).toHaveAttribute("aria-disabled", "true");
  await expect(picker).toHaveClass(/is-unset/);

  await dialog.locator('button[type="submit"]').click();
  await expect(dialog).toBeHidden();
  await expect(page.locator(".world-pane")).toContainText("Palette (default).");

  await page.locator("#world-persona-edit-open-redmist_estate-julian").click();
  await expect(hexInput).toHaveValue("");
});
