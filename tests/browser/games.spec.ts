import { mkdirSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import type { Locator, Page, Route } from "@playwright/test";
import { needsPseudoElementStyle, needsRealClicks } from "./support/chromium";
import { acceptDialogs } from "./support/dialogs";
import type { Engine } from "./support/engine";
import { expect, gameOf, openDashboard, sendAction, test, waitForScreen } from "./support/fixtures";
import { askNow, recordScreenLoads, slowTheTimer } from "./support/screen";

const PAGE_SIZE = 50;
const NOVEL_DESCRIPTION = "You write what your Persona does and says. The narrator plays the World and every Character.";
const IF_DESCRIPTION = "You type short Actions. The narrator turns them into what your Persona does and says.";
const RESET_CONFIRMATION =
  "Reset this Game? The story so far is deleted, and the story starts again from the opening. The Display name and the Game settings are kept.";

interface FormValues {
  display_name: string;
  narrator_mode: string;
  narrative_perspective: string;
  narrative_tense: string;
  options_always_on: boolean;
  authors_note: string;
  presets: [string, string, string, string, string];
}

const PRESET_FIELDS = [
  "system_preset_id",
  "quantifier_preset_id",
  "objective_check_preset_id",
  "impersonate_preset_id",
  "options_preset_id",
] as const;

async function openGamesTab(page: Page): Promise<void> {
  await page.locator('[data-tab="games"]').click();
  await expect(page.locator("#games-tab .games-section").first()).toBeVisible();
}

const DEFAULT_GAME_FIELDS: Record<string, string> = {
  world_key: "death_flag",
  persona_key: "leon_blackwood",
  narrator_mode: "novel",
  narrative_perspective: "second",
  narrative_tense: "past",
  system_preset_id: "system_default",
  quantifier_preset_id: "quantifier_default",
  objective_check_preset_id: "objective_check_default",
  impersonate_preset_id: "impersonate_default",
  options_preset_id: "options_default",
};

async function createGame(
  page: Page,
  engine: Engine,
  fields: Record<string, string>,
): Promise<string> {
  const res = await page.request.post(engine.url + "/games", {
    form: { ...DEFAULT_GAME_FIELDS, ...fields },
  });
  expect(res.ok(), `POST /games failed: ${res.status()} ${await res.text()}`).toBe(true);
  return res.headers()["x-game"] ?? "";
}

async function seedSavedGames(page: Page, engine: Engine, savedCount: number): Promise<void> {
  for (let i = 1; i <= savedCount; i += 1) {
    const label = `Saved ${String(i).padStart(2, "0")}`;
    await createGame(page, engine, {
      world_key: "death_flag",
      persona_key: "leon_blackwood",
      display_name: label,
    });
  }
}

async function savedFlagState(page: Page, gameId: string): Promise<{ exists: boolean; inRow: boolean; saved: boolean; content: string }> {
  return page.evaluate((id) => {
    const flag = document.getElementById(`game-row-saved-${id}`);
    if (!flag) return { exists: false, inRow: false, saved: false, content: "" };
    return {
      exists: true,
      inRow: flag.closest(`#game-row-${id}`) !== null,
      saved: flag.hasAttribute("data-saved"),
      content: getComputedStyle(flag, "::before").content,
    };
  }, gameId);
}

function writePreset(
  dataDir: string,
  folder: string,
  id: string,
  name: string,
  presetType: string,
  allowedModes: string[],
): void {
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
      allowed_modes: allowedModes,
      is_default: false,
    }),
  );
}

function writeCustomPresetSet(dataDir: string, prefix: string, slug: string, allowedModes: string[]): void {
  writePreset(dataDir, "system", `${slug}_system`, `${prefix} System`, "System", allowedModes);
  writePreset(dataDir, "quantifier", `${slug}_quantifier`, `${prefix} Quantifier`, "Quantifier", allowedModes);
  writePreset(
    dataDir,
    "objective_check",
    `${slug}_objective_check`,
    `${prefix} Objective check`,
    "ObjectiveCheck",
    allowedModes,
  );
  writePreset(dataDir, "impersonate", `${slug}_impersonate`, `${prefix} Impersonate`, "Impersonate", allowedModes);
  writePreset(dataDir, "options", `${slug}_options`, `${prefix} Options`, "Options", allowedModes);
}

function writeTestWorld(
  dataDir: string,
  key: string,
  opts: {
    name: string;
    description: string;
    narrator_mode: string;
    narrative_perspective: string;
    narrative_tense: string;
    options_always_on: boolean;
    system_preset?: string;
  },
): void {
  const dir = join(dataDir, "worlds", key);
  mkdirSync(dir, { recursive: true });
  writeFileSync(
    join(dir, "world.json"),
    JSON.stringify({
      id: key,
      name: opts.name,
      description: opts.description,
      narrator_mode: opts.narrator_mode,
      narrative_perspective: opts.narrative_perspective,
      narrative_tense: opts.narrative_tense,
      options_always_on: opts.options_always_on,
      ...(opts.system_preset ? { system_preset: opts.system_preset } : {}),
      scenarios: [
        {
          id: "start",
          name: "Start",
          description: "Opening scene.",
          starting_room_id: "start",
          text: "The story begins.",
          characters: [],
        },
      ],
    }),
  );
}

function writeTestPersona(dataDir: string, worldKey: string | null, key: string, name: string, description: string): void {
  const dir = worldKey ? join(dataDir, "personas", worldKey) : join(dataDir, "personas");
  mkdirSync(dir, { recursive: true });
  writeFileSync(
    join(dir, `${key}.json`),
    JSON.stringify({
      name,
      description,
      personality: "Curious.",
      scenario: "Waiting to begin.",
      secrets: "",
      example_dialogue: "",
      inventory: [],
    }),
  );
}

function prepareDistinctModePresets(dataDir: string): void {
  const settingsPath = join(dataDir, "settings.json");
  const settings = JSON.parse(readFileSync(settingsPath, "utf8"));
  for (const folder of ["quantifier", "objective_check"]) {
    const defaultPath = join(dataDir, "prompt_presets", folder, "default.json");
    const shipped = JSON.parse(readFileSync(defaultPath, "utf8"));
    shipped.allowed_modes = ["novel"];
    writeFileSync(defaultPath, JSON.stringify(shipped));
  }

  writePreset(dataDir, "quantifier", "quantifier_if_default", "Interactive Fiction Quantifier", "Quantifier", [
    "interactive_fiction",
  ]);
  writePreset(
    dataDir,
    "objective_check",
    "objective_check_if_default",
    "Interactive Fiction Objective check",
    "ObjectiveCheck",
    ["interactive_fiction"],
  );
  for (const entry of settings.mode_preset_registry) {
    if (entry.mode === "interactive_fiction") {
      entry.quantifier_prompt_preset_id = "quantifier_if_default";
      entry.objective_check_prompt_preset_id = "objective_check_if_default";
    }
  }
  writeFileSync(settingsPath, JSON.stringify(settings));
}

async function openGameDialog(page: Page, opener: Locator): Promise<void> {
  await opener.click();
  await expect(page.locator("#edit-dialog")).toBeVisible();
  await expect(page.locator("#edit-dialog .game-settings-form form")).toBeVisible();
}

async function readFormValues(page: Page): Promise<FormValues> {
  return page.evaluate((presetFields) => {
    const form = document.querySelector("#edit-dialog .game-settings-form form") as HTMLFormElement;
    const labelOf = (name: string) =>
      (form.elements.namedItem(name) as HTMLSelectElement).selectedOptions[0].textContent?.trim() ?? "";
    return {
      display_name: (form.elements.namedItem("display_name") as HTMLInputElement).value,
      narrator_mode: (form.elements.namedItem("narrator_mode") as HTMLSelectElement).value,
      narrative_perspective: (form.elements.namedItem("narrative_perspective") as HTMLSelectElement).value,
      narrative_tense: (form.elements.namedItem("narrative_tense") as HTMLSelectElement).value,
      options_always_on: (form.elements.namedItem("options_always_on") as HTMLInputElement).checked,
      authors_note: (form.elements.namedItem("authors_note") as HTMLTextAreaElement).value,
      presets: presetFields.map(labelOf) as [string, string, string, string, string],
    };
  }, [...PRESET_FIELDS]);
}

async function fillFormValues(page: Page, values: FormValues): Promise<void> {
  const form = page.locator("#edit-dialog .game-settings-form form");
  await form.locator('input[name="display_name"]').fill(values.display_name);
  await form.locator('select[name="narrator_mode"]').selectOption(values.narrator_mode);
  await form.locator('select[name="narrative_perspective"]').selectOption(values.narrative_perspective);
  await form.locator('select[name="narrative_tense"]').selectOption(values.narrative_tense);
  const toggle = form.locator('input[name="options_always_on"]');
  if ((await toggle.isChecked()) !== values.options_always_on) {
    await toggle.click();
  }
  await form.locator('textarea[name="authors_note"]').fill(values.authors_note);
  const advanced = form.locator("details.game-settings-advanced");
  if (!(await advanced.evaluate((el: HTMLDetailsElement) => el.open))) {
    await advanced.locator("summary").click();
  }
  for (let i = 0; i < PRESET_FIELDS.length; i += 1) {
    await form.locator(`select[name="${PRESET_FIELDS[i]}"]`).selectOption({ label: values.presets[i] });
  }
}

async function visibleSelectOptions(page: Page, fieldName: string): Promise<string[]> {
  return page.evaluate((name) => {
    const form = document.querySelector("#edit-dialog .game-settings-form form") as HTMLFormElement;
    const select = form.elements.namedItem(name) as HTMLSelectElement;
    return Array.from(select.options)
      .filter((option) => !option.hidden)
      .map((option) => option.value);
  }, fieldName);
}

function holdFirstScreenLoad(page: Page) {
  let heldCount = 0;
  let releaseGate: () => void = () => {};
  const gate = new Promise<void>((resolve) => {
    releaseGate = resolve;
  });
  const handler = async (route: Route) => {
    heldCount += 1;
    await gate;
    await route.continue();
  };
  return {
    async start() {
      await page.route("**/screen?*", handler, { times: 1 });
    },
    async waitHeld() {
      await expect.poll(() => heldCount).toBe(1);
    },
    async release() {
      releaseGate();
      await page.unroute("**/screen?*", handler);
    },
  };
}

// [docs/specs/browser_games.md] SCENARIO: 1
test("Rename selects the Display name, and a Save shows the new name in the Games panel", async ({ page, launch }) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);
  const savedId = await gameOf(page);
  await createGame(page, engine, {
    world_key: "death_flag",
    persona_key: "leon_blackwood",
    display_name: "Active Game",
  });
  await askNow(page);
  await openGamesTab(page);

  const savedRow = page.locator(`#game-row-${savedId}`);
  await expect(savedRow).toBeVisible();
  await savedRow.locator(`#game-rename-open-${savedId}`).click();
  await expect(page.locator("#edit-dialog .game-settings-form")).toBeVisible();
  await expect(page.locator("#edit-dialog .game-settings-form form")).toHaveAttribute("data-game-id", savedId);
  await expect(page.locator("#edit-dialog-title")).toHaveText("Game settings");

  const nameInput = page.locator('#edit-dialog input[name="display_name"]');
  await expect(nameInput).toBeFocused();
  const selection = await nameInput.evaluate((el: HTMLInputElement) => ({
    len: el.value.length,
    start: el.selectionStart,
    end: el.selectionEnd,
  }));
  expect(selection.len).toBeGreaterThan(0);
  expect(selection.start).toBe(0);
  expect(selection.end).toBe(selection.len);

  const loads = recordScreenLoads(page);
  await nameInput.fill("Renamed Save");
  await page.locator('#edit-dialog .game-settings-form button[type="submit"]').click();
  await expect(page.locator("#edit-dialog")).toBeHidden();
  await expect(savedRow.locator(".game-name")).toHaveText("Renamed Save");
  expect(loads.filter((load) => load.asked.includes("games"))).toHaveLength(1);
});

// [docs/specs/browser_games.md] SCENARIO: 2
test("Cancelling the New Game dialog discards the choice", async ({ page, launch }) => {
  const engine = await launch();
  await openDashboard(page, engine);
  await openGamesTab(page);

  await openGameDialog(page, page.locator("#game-new-open"));
  const form = page.locator("#edit-dialog .game-settings-form form");
  await form.locator('input[name="display_name"]').fill("Draft Name");
  const secondWorldValue = await form.locator('select[name="world_key"] option').nth(1).getAttribute("value");
  await form.locator('select[name="world_key"]').selectOption(secondWorldValue!);

  const chosenPersonaIndex = await form
    .locator('select[name="persona_key"]')
    .evaluate((el: HTMLSelectElement) => el.selectedIndex);
  expect(chosenPersonaIndex).toBeGreaterThan(0);

  await page.locator("#edit-dialog [data-close-dialog]").click();
  await expect(page.locator("#edit-dialog")).toBeHidden();
  await expect(page.locator("#edit-dialog-body > *")).toHaveCount(0);

  await openGameDialog(page, page.locator("#game-new-open"));
  await expect(form.locator('input[name="display_name"]')).toHaveValue("");
  expect(await form.locator('select[name="world_key"]').evaluate((el: HTMLSelectElement) => el.selectedIndex)).toBe(0);
  expect(
    await form.locator('select[name="persona_key"]').evaluate((el: HTMLSelectElement) => el.selectedIndex),
  ).toBe(0);
});

// [docs/specs/browser_games.md] SCENARIO: 3
test("Next and Previous move between the pages of saved Games", needsRealClicks, async ({ page, launch }) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);
  await seedSavedGames(page, engine, PAGE_SIZE);
  await createGame(page, engine, {
    world_key: "death_flag",
    persona_key: "leon_blackwood",
    display_name: "Current Active",
  });
  await askNow(page);
  const activeId = await gameOf(page);
  await openGamesTab(page);

  const rows = page.locator(".games-list .game-item");
  const pagerPosition = page.locator(".games-page-position");
  const prev = page.locator(".games-page-previous");
  const next = page.locator(".games-page-next");

  await expect(rows).toHaveCount(PAGE_SIZE);
  await expect(pagerPosition).toHaveText("Page 1 of 2");
  await expect(prev).toHaveAttribute("aria-disabled", "true");
  await expect(next).not.toHaveAttribute("aria-disabled", "true");
  await expect(next).toBeEnabled();

  await next.click();
  await expect(rows).toHaveCount(1);
  await expect(pagerPosition).toHaveText("Page 2 of 2");
  await expect(next).toHaveAttribute("aria-disabled", "true");
  await expect(prev).not.toHaveAttribute("aria-disabled", "true");
  await expect(prev).toBeEnabled();

  const rename = await page.request.post(`${engine.url}/games/${activeId}/settings`, {
    form: {
      display_name: "Updated Active",
      narrator_mode: "novel",
      narrative_perspective: "second",
      narrative_tense: "past",
      system_preset_id: "system_default",
      quantifier_preset_id: "quantifier_default",
      objective_check_preset_id: "objective_check_default",
      impersonate_preset_id: "impersonate_default",
      options_preset_id: "options_default",
    },
  });
  expect(rename.ok()).toBe(true);
  await askNow(page);

  await expect(page.locator(`#game-row-${activeId} .game-name`)).toHaveText("Updated Active");
  await expect(rows).toHaveCount(1);
  await expect(pagerPosition).toHaveText("Page 2 of 2");

  await prev.click();
  await expect(rows).toHaveCount(PAGE_SIZE);
  await expect(pagerPosition).toHaveText("Page 1 of 2");
});

// [docs/specs/browser_games.md] SCENARIO: 4
test("The page of saved Games survives a tab change and a reload", async ({ page, launch }) => {
  const engine = await launch();
  await openDashboard(page, engine);
  await seedSavedGames(page, engine, PAGE_SIZE);
  await createGame(page, engine, {
    world_key: "death_flag",
    persona_key: "leon_blackwood",
    display_name: "Current Active",
  });
  await openGamesTab(page);

  const rows = page.locator(".games-list .game-item");
  const pagerPosition = page.locator(".games-page-position");
  await expect(rows).toHaveCount(PAGE_SIZE);
  await page.locator(".games-page-next").click();
  await expect(rows).toHaveCount(1);
  await expect(pagerPosition).toHaveText("Page 2 of 2");

  await page.locator('[data-tab="worlds"]').click();
  await expect(page.locator("#worlds-tab")).toHaveClass(/active/);
  await openGamesTab(page);
  await expect(rows).toHaveCount(1);
  await expect(pagerPosition).toHaveText("Page 2 of 2");

  await page.reload();
  await waitForScreen(page);
  await expect(page.locator("#games-tab")).toHaveClass(/active/);
  await expect(rows).toHaveCount(1);
  await expect(pagerPosition).toHaveText("Page 2 of 2");
});

// [docs/specs/browser_games.md] SCENARIO: 5
test("A click on Next during a load drops the old answer", async ({ page, launch }) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);
  await seedSavedGames(page, engine, PAGE_SIZE);
  await createGame(page, engine, {
    world_key: "death_flag",
    persona_key: "leon_blackwood",
    display_name: "Current Active",
  });
  await askNow(page);
  const activeId = await gameOf(page);
  await openGamesTab(page);

  const rows = page.locator(".games-list .game-item");
  const pagerPosition = page.locator(".games-page-position");
  await expect(rows).toHaveCount(PAGE_SIZE);

  await page.evaluate(() => {
    const w = window as unknown as { __gamesLoadedCount: number };
    w.__gamesLoadedCount = 0;
    document.addEventListener("screen:loaded", () => {
      w.__gamesLoadedCount += 1;
    });
  });

  const held = holdFirstScreenLoad(page);
  await held.start();
  const bump = await page.request.post(`${engine.url}/games/${activeId}/settings`, {
    form: {
      display_name: "Bumped Active",
      narrator_mode: "novel",
      narrative_perspective: "second",
      narrative_tense: "past",
      system_preset_id: "system_default",
      quantifier_preset_id: "quantifier_default",
      objective_check_preset_id: "objective_check_default",
      impersonate_preset_id: "impersonate_default",
      options_preset_id: "options_default",
    },
  });
  expect(bump.ok()).toBe(true);
  const firstAsk = askNow(page);
  await held.waitHeld();

  await page.locator(".games-page-next").click();
  await held.release();
  await firstAsk;

  await expect(rows).toHaveCount(1);
  await expect(pagerPosition).toHaveText("Page 2 of 2");
  await expect(page.locator(`#game-row-${activeId} .game-name`)).toHaveText("Bumped Active");
  expect(await page.evaluate(() => (window as unknown as { __gamesLoadedCount: number }).__gamesLoadedCount)).toBe(1);
});

// [docs/specs/browser_games.md] SCENARIO: 6
test("Next on the last page keeps keyboard focus and does nothing", async ({ page, launch }) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);
  await seedSavedGames(page, engine, PAGE_SIZE);
  await createGame(page, engine, {
    world_key: "death_flag",
    persona_key: "leon_blackwood",
    display_name: "Current Active",
  });
  await askNow(page);
  await openGamesTab(page);

  const rows = page.locator(".games-list .game-item");
  const next = page.locator(".games-page-next");
  const pagerPosition = page.locator(".games-page-position");
  await expect(rows).toHaveCount(PAGE_SIZE);

  await next.focus();
  await page.keyboard.press("Enter");
  await expect(rows).toHaveCount(1);
  await expect(pagerPosition).toHaveText("Page 2 of 2");
  await expect(next).toBeFocused();
  await expect(next).toHaveAttribute("aria-disabled", "true");

  const loads = recordScreenLoads(page);
  let changesRequests = 0;
  page.on("request", (req) => {
    if (new URL(req.url()).pathname === "/changes") changesRequests += 1;
  });

  await page.keyboard.press("Enter");
  await page.waitForFunction(() => !document.documentElement.hasAttribute("data-screen-busy"));
  await page.evaluate(() => new Promise<void>((done) => requestAnimationFrame(() => requestAnimationFrame(() => done()))));

  expect(changesRequests).toBe(0);
  expect(loads).toHaveLength(0);
  await expect(pagerPosition).toHaveText("Page 2 of 2");
  await expect(next).toBeFocused();
});

// [docs/specs/browser_games.md] SCENARIO: 7
test("The Game settings dialog of the active Game shows its Game settings, and a Save writes each changed value", async ({
  page,
  launch,
}) => {
  const engine = await launch(undefined, {
    prepareData(dataDir) {
      writeCustomPresetSet(dataDir, "First", "first", ["novel", "interactive_fiction"]);
      writeCustomPresetSet(dataDir, "Second", "second", ["novel", "interactive_fiction"]);
    },
  });
  await openDashboard(page, engine);

  const initial: FormValues = {
    display_name: "The First Road",
    narrator_mode: "interactive_fiction",
    narrative_perspective: "third",
    narrative_tense: "present",
    options_always_on: true,
    authors_note: "Cyberpunk Lord of the Rings.",
    presets: ["First System", "First Quantifier", "First Objective check", "First Impersonate", "First Options"],
  };
  const createdId = await createGame(page, engine, {
    world_key: "death_flag",
    persona_key: "leon_blackwood",
    display_name: initial.display_name,
    narrator_mode: initial.narrator_mode,
    narrative_perspective: initial.narrative_perspective,
    narrative_tense: initial.narrative_tense,
    options_always_on: "true",
    authors_note: initial.authors_note,
    system_preset_id: "first_system",
    quantifier_preset_id: "first_quantifier",
    objective_check_preset_id: "first_objective_check",
    impersonate_preset_id: "first_impersonate",
    options_preset_id: "first_options",
  });
  await askNow(page);
  await openGamesTab(page);
  await page.locator(`.games-list button[hx-post="/games/${createdId}/switch"]`).click();
  await expect.poll(() => gameOf(page)).toBe(createdId);
  await openGamesTab(page);

  const activeSettingsBtn = page.locator('.game-item.active [id^="game-settings-open-"]');
  await openGameDialog(page, activeSettingsBtn);
  await expect(page.locator("#edit-dialog-title")).toHaveText("Game settings");
  await expect(page.locator("#edit-dialog .game-settings-fixed")).toHaveText([
    "Death Flag: Your Family's Full of Villains",
    "Leon",
  ]);
  await expect(page.locator('#edit-dialog select[name="world_key"], #edit-dialog select[name="persona_key"]')).toHaveCount(0);
  expect(
    await page.locator("#edit-dialog details.game-settings-advanced").evaluate((el: HTMLDetailsElement) => el.open),
  ).toBe(false);
  expect(await readFormValues(page)).toEqual(initial);

  const updated: FormValues = {
    display_name: "The Second Road",
    narrator_mode: "novel",
    narrative_perspective: "second",
    narrative_tense: "past",
    options_always_on: false,
    authors_note: "Harry Potter with guns.\nNobody in this world can lie.",
    presets: ["Second System", "Second Quantifier", "Second Objective check", "Second Impersonate", "Second Options"],
  };
  await fillFormValues(page, updated);
  await page.locator('#edit-dialog .game-settings-form button[type="submit"]').click();
  await expect(page.locator("#edit-dialog")).toBeHidden();
  await expect(page.locator("#header .game-name")).toHaveText("The Second Road");

  await openGameDialog(page, activeSettingsBtn);
  expect(await readFormValues(page)).toEqual(updated);
});

// [docs/specs/browser_games.md] SCENARIO: 8
test("Start New Game makes the active Game with the typed name and the chosen Game settings", async ({
  page,
  launch,
}) => {
  const engine = await launch(undefined, {
    prepareData(dataDir) {
      writeCustomPresetSet(dataDir, "Chosen", "chosen", ["novel", "interactive_fiction"]);
    },
  });
  await openDashboard(page, engine);
  await openGamesTab(page);

  await openGameDialog(page, page.locator("#game-new-open"));
  await expect(page.locator("#edit-dialog-title")).toHaveText("New Game");
  const form = page.locator("#edit-dialog .game-settings-form form");
  await expect(form.locator('input[name="display_name"]')).toHaveValue("");
  await expect(form.locator('select[name="world_key"]')).toBeVisible();
  await expect(form.locator('select[name="persona_key"]')).toBeVisible();

  await form.locator('select[name="world_key"]').selectOption("redmist_estate");
  const chosenWorld = await form
    .locator('select[name="world_key"]')
    .evaluate((el: HTMLSelectElement) => el.selectedOptions[0].textContent?.trim() ?? "");
  const chosenPersona = await form
    .locator('select[name="persona_key"]')
    .evaluate((el: HTMLSelectElement) => el.selectedOptions[0].textContent?.trim() ?? "");
  const worldDefaults = await form.locator('select[name="world_key"]').evaluate((el: HTMLSelectElement) =>
    JSON.parse(el.selectedOptions[0].dataset.settings || "{}"),
  );

  const mode = worldDefaults.narrator_mode === "novel" ? "interactive_fiction" : "novel";
  const perspective = mode === "novel" ? "second" : "third";
  const tense = worldDefaults.narrative_tense === "present" ? "past" : "present";
  const optionsAlwaysOn = worldDefaults.options_always_on !== "true";

  const chosen: FormValues = {
    display_name: "A Chosen Start",
    narrator_mode: mode,
    narrative_perspective: perspective,
    narrative_tense: tense,
    options_always_on: optionsAlwaysOn,
    authors_note: "",
    presets: ["Chosen System", "Chosen Quantifier", "Chosen Objective check", "Chosen Impersonate", "Chosen Options"],
  };
  await fillFormValues(page, chosen);
  await form.locator('button[type="submit"]').click();
  await expect(page.locator("#edit-dialog")).toBeHidden();
  await expect(page.locator("#header .game-name")).toHaveText("A Chosen Start");

  await openGamesTab(page);
  await openGameDialog(page, page.locator('.game-item.active [id^="game-settings-open-"]'));
  await expect(page.locator("#edit-dialog .game-settings-fixed")).toHaveText([chosenWorld, chosenPersona]);
  expect(await readFormValues(page)).toEqual(chosen);
});

// [docs/specs/browser_games.md] SCENARIO: 9
test("A World change in the New Game dialog sets the defaults of the new World and keeps the typed Author's Note", async ({
  page,
  launch,
}) => {
  const engine = await launch(undefined, {
    prepareData(dataDir) {
      prepareDistinctModePresets(dataDir);
      writeCustomPresetSet(dataDir, "Both", "both", ["novel", "interactive_fiction"]);
      writeTestWorld(dataDir, "second_world", {
        name: "Second World",
        description: "An interactive fiction world.",
        narrator_mode: "interactive_fiction",
        narrative_perspective: "third",
        narrative_tense: "present",
        options_always_on: true,
      });
      writeTestPersona(dataDir, null, "free_player", "Free Player", "Free across worlds.");
    },
  });
  await openDashboard(page, engine);
  await openGamesTab(page);
  await openGameDialog(page, page.locator("#game-new-open"));

  const form = page.locator("#edit-dialog .game-settings-form form");
  await form.locator('input[name="display_name"]').fill("A typed name");
  await form.locator('textarea[name="authors_note"]').fill("A typed note");
  await form.locator('select[name="persona_key"]').selectOption("free_player");
  await form.locator("details.game-settings-advanced summary").click();
  await form.locator('select[name="quantifier_preset_id"]').selectOption("both_quantifier");
  await form.locator('select[name="options_preset_id"]').selectOption("both_options");

  await form.locator('select[name="world_key"]').selectOption("second_world");
  await expect(form.locator('select[name="narrator_mode"]')).toHaveValue("interactive_fiction");
  await expect(form.locator('select[name="narrative_perspective"]')).toHaveValue("third");
  await expect(form.locator('select[name="narrative_tense"]')).toHaveValue("present");
  await expect(form.locator('input[name="options_always_on"]')).toBeChecked();
  await expect(form.locator('select[name="system_preset_id"]')).toHaveValue("system_if_default");
  await expect(form.locator('select[name="quantifier_preset_id"]')).toHaveValue("quantifier_if_default");
  await expect(form.locator('select[name="objective_check_preset_id"]')).toHaveValue("objective_check_if_default");
  await expect(form.locator('select[name="impersonate_preset_id"]')).toHaveValue("impersonate_if_default");
  await expect(form.locator('select[name="options_preset_id"]')).toHaveValue("options_if_default");

  expect(await visibleSelectOptions(page, "system_preset_id")).toEqual(["both_system", "system_if_default", "system_if_plain"]);
  expect(await visibleSelectOptions(page, "quantifier_preset_id")).toEqual([
    "both_quantifier",
    "quantifier_if_default",
  ]);
  expect(await visibleSelectOptions(page, "objective_check_preset_id")).toEqual([
    "both_objective_check",
    "objective_check_if_default",
  ]);
  expect(await visibleSelectOptions(page, "impersonate_preset_id")).toEqual([
    "both_impersonate",
    "impersonate_if_default",
  ]);
  expect(await visibleSelectOptions(page, "options_preset_id")).toEqual([
    "both_options",
    "options_if_default",
    "options_roadway_domains",
  ]);
  await expect(form.locator('input[name="display_name"]')).toHaveValue("A typed name");
  await expect(form.locator('textarea[name="authors_note"]')).toHaveValue("A typed note");
  await expect(form.locator('select[name="persona_key"]')).toHaveValue("free_player");

  await form.locator('select[name="quantifier_preset_id"]').selectOption("both_quantifier");
  await form.locator('select[name="options_preset_id"]').selectOption("both_options");
  await form.locator('select[name="world_key"]').selectOption("death_flag");

  await expect(form.locator('select[name="narrator_mode"]')).toHaveValue("novel");
  await expect(form.locator('select[name="narrative_perspective"]')).toHaveValue("second");
  await expect(form.locator('select[name="narrative_tense"]')).toHaveValue("past");
  await expect(form.locator('input[name="options_always_on"]')).not.toBeChecked();
  await expect(form.locator('select[name="system_preset_id"]')).toHaveValue("system_default");
  await expect(form.locator('select[name="quantifier_preset_id"]')).toHaveValue("quantifier_default");
  await expect(form.locator('select[name="objective_check_preset_id"]')).toHaveValue("objective_check_default");
  await expect(form.locator('select[name="impersonate_preset_id"]')).toHaveValue("impersonate_default");
  await expect(form.locator('select[name="options_preset_id"]')).toHaveValue("options_default");
  await expect(form.locator('textarea[name="authors_note"]')).toHaveValue("A typed note");
});

// [docs/specs/browser_games.md] SCENARIO: 10
test("A Narrator Mode change in the Game settings dialog switches the Mode presets, limits their lists and sets the default Perspective", async ({
  page,
  launch,
}) => {
  const engine = await launch(undefined, {
    prepareData(dataDir) {
      prepareDistinctModePresets(dataDir);
      writeCustomPresetSet(dataDir, "Both", "both", ["novel", "interactive_fiction"]);
    },
  });
  await openDashboard(page, engine);
  const createdId = await createGame(page, engine, {
    world_key: "death_flag",
    persona_key: "leon_blackwood",
    display_name: "Mode Switch Game",
    narrator_mode: "novel",
    narrative_perspective: "third",
    narrative_tense: "present",
    system_preset_id: "both_system",
    quantifier_preset_id: "both_quantifier",
    objective_check_preset_id: "both_objective_check",
    impersonate_preset_id: "both_impersonate",
    options_preset_id: "both_options",
  });
  await askNow(page);
  await openGamesTab(page);
  await page.locator(`.games-list button[hx-post="/games/${createdId}/switch"]`).click();
  await expect.poll(() => gameOf(page)).toBe(createdId);
  await openGamesTab(page);
  await openGameDialog(page, page.locator('.game-item.active [id^="game-settings-open-"]'));

  const form = page.locator("#edit-dialog .game-settings-form form");
  await form.locator('select[name="narrator_mode"]').selectOption("interactive_fiction");

  await expect(form.locator('select[name="system_preset_id"]')).toHaveValue("system_if_default");
  await expect(form.locator('select[name="quantifier_preset_id"]')).toHaveValue("quantifier_if_default");
  await expect(form.locator('select[name="objective_check_preset_id"]')).toHaveValue("objective_check_if_default");
  await expect(form.locator('select[name="impersonate_preset_id"]')).toHaveValue("impersonate_if_default");
  await expect(form.locator('select[name="options_preset_id"]')).toHaveValue("options_if_default");
  expect(await visibleSelectOptions(page, "system_preset_id")).toEqual(["both_system", "system_if_default", "system_if_plain"]);
  expect(await visibleSelectOptions(page, "quantifier_preset_id")).toEqual([
    "both_quantifier",
    "quantifier_if_default",
  ]);
  expect(await visibleSelectOptions(page, "objective_check_preset_id")).toEqual([
    "both_objective_check",
    "objective_check_if_default",
  ]);
  expect(await visibleSelectOptions(page, "impersonate_preset_id")).toEqual([
    "both_impersonate",
    "impersonate_if_default",
  ]);
  expect(await visibleSelectOptions(page, "options_preset_id")).toEqual([
    "both_options",
    "options_if_default",
    "options_roadway_domains",
  ]);
  await expect(form.locator('select[name="narrative_perspective"]')).toHaveValue("second");
  await expect(page.locator("#game-settings-mode-description")).toHaveText(IF_DESCRIPTION);
  await expect(form.locator('select[name="narrative_tense"]')).toHaveValue("present");

  await form.locator('select[name="narrator_mode"]').selectOption("novel");

  await expect(form.locator('select[name="system_preset_id"]')).toHaveValue("system_default");
  await expect(form.locator('select[name="quantifier_preset_id"]')).toHaveValue("quantifier_default");
  await expect(form.locator('select[name="objective_check_preset_id"]')).toHaveValue("objective_check_default");
  await expect(form.locator('select[name="impersonate_preset_id"]')).toHaveValue("impersonate_default");
  await expect(form.locator('select[name="options_preset_id"]')).toHaveValue("options_default");
  expect(await visibleSelectOptions(page, "system_preset_id")).toEqual(["both_system", "system_default"]);
  expect(await visibleSelectOptions(page, "quantifier_preset_id")).toEqual(["both_quantifier", "quantifier_default"]);
  expect(await visibleSelectOptions(page, "objective_check_preset_id")).toEqual([
    "both_objective_check",
    "objective_check_default",
  ]);
  expect(await visibleSelectOptions(page, "impersonate_preset_id")).toEqual([
    "both_impersonate",
    "impersonate_default",
  ]);
  expect(await visibleSelectOptions(page, "options_preset_id")).toEqual([
    "both_options",
    "options_default",
    "options_roadway_domains",
  ]);
  await expect(form.locator('select[name="narrative_perspective"]')).toHaveValue("third");
  await expect(page.locator("#game-settings-mode-description")).toHaveText(NOVEL_DESCRIPTION);
});

// [docs/specs/browser_games.md] SCENARIO: 11
test("The Game settings dialog sends no Save with an empty Display name", async ({ page, launch }) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);
  const savedId = await gameOf(page);
  await createGame(page, engine, {
    world_key: "death_flag",
    persona_key: "leon_blackwood",
    display_name: "Active Game",
  });
  await askNow(page);
  await openGamesTab(page);

  await openGameDialog(page, page.locator(`#game-settings-open-${savedId}`));
  const form = page.locator("#edit-dialog .game-settings-form form");
  await form.locator('input[name="display_name"]').fill("");

  const requests: string[] = [];
  page.on("request", (req) => requests.push(new URL(req.url()).pathname));

  const validation = await form.evaluate((el: HTMLFormElement) => {
    let submitted = false;
    el.addEventListener("submit", () => (submitted = true), { once: true });
    (el.querySelector('button[type="submit"]') as HTMLButtonElement).click();
    return { valid: el.checkValidity(), submitted };
  });

  expect(validation.valid).toBe(false);
  expect(validation.submitted).toBe(false);
  await page.evaluate(() => new Promise<void>((done) => requestAnimationFrame(() => requestAnimationFrame(() => done()))));
  expect(requests).toEqual([]);
  await expect(page.locator("#edit-dialog")).toBeVisible();
  await expect(form).toBeVisible();
});

// [docs/specs/browser_games.md] SCENARIO: 12
test("Switch, Reset, and Start New Game show the Game tab after the engine answers 200", needsRealClicks, async ({ page, launch }) => {
  const engine = await launch();
  await openDashboard(page, engine);
  const secondId = await createGame(page, engine, {
    world_key: "death_flag",
    persona_key: "leon_blackwood",
    display_name: "Second Game",
  });
  await openGamesTab(page);

  await page.locator(`#game-row-${secondId} button:has-text("Switch")`).click();
  await expect(page.locator("#game-tab")).toHaveClass(/active/);

  await openGamesTab(page);
  const confirms = await acceptDialogs(page, { once: true });
  await page.locator(".game-item.active .btn-reset-small").click();
  await expect(page.locator("#game-tab")).toHaveClass(/active/);
  expect(confirms[0]).toBe(RESET_CONFIRMATION);

  await openGamesTab(page);
  await openGameDialog(page, page.locator("#game-new-open"));
  await page.locator('#edit-dialog .game-settings-form button[type="submit"]').click();
  await expect(page.locator("#edit-dialog")).toBeHidden();
  await expect(page.locator("#game-tab")).toHaveClass(/active/);
});

// [docs/specs/browser_games.md] SCENARIO: 13
test("A refused switch or an invalid New Game from the Games tab keeps the open tab", async ({ page, launch }) => {
  const engine = await launch();
  await openDashboard(page, engine);
  const savedId = await gameOf(page);
  const activeId = await createGame(page, engine, {
    world_key: "death_flag",
    persona_key: "leon_blackwood",
    display_name: "Active Game",
  });
  await openGamesTab(page);
  await page.locator(`.games-list button[hx-post="/games/${activeId}/switch"]`).click();
  await expect.poll(() => gameOf(page)).toBe(activeId);
  await openGamesTab(page);

  await page.route(
    `**/games/${savedId}/switch`,
    (route) =>
      route.fulfill({
        status: 409,
        contentType: "text/plain; charset=utf-8",
        body: "The Game was not switched.\nStill thinking...",
      }),
    { times: 1 },
  );
  await page.locator(`#game-row-${savedId} button:has-text("Switch")`).click();
  await expect(page.locator("#notice")).toBeVisible();
  await expect(page.locator("#notice")).toContainText("The Game was not switched.");
  await expect(page.locator("#games-tab")).toHaveClass(/active/);

  await openGameDialog(page, page.locator("#game-new-open"));
  await page.route(
    "**/games",
    (route) =>
      route.fulfill({
        status: 400,
        contentType: "text/plain; charset=utf-8",
        body: "The Game was not started.\nInvalid Game settings.",
      }),
    { times: 1 },
  );
  await page.locator('#edit-dialog .game-settings-form button[type="submit"]').click();
  await expect(page.locator('#edit-dialog [data-error-slot="game-settings"]')).toBeVisible();
  await expect(page.locator('#edit-dialog [data-error-slot="game-settings"]')).toContainText(
    "The Game was not started.",
  );
  await expect(page.locator("#edit-dialog")).toBeVisible();
  await expect(page.locator("#games-tab")).toHaveClass(/active/);
});

// [docs/specs/browser_games.md] SCENARIO: 14
test("A Save of the Game settings says \"Saved\" on the row of that Game, and a refused Save does not", needsPseudoElementStyle, async ({
  page,
  launch,
}) => {
  const engine = await launch();
  await openDashboard(page, engine);
  const savedId = await gameOf(page);
  const activeId = await createGame(page, engine, {
    world_key: "death_flag",
    persona_key: "leon_blackwood",
    display_name: "Active Game",
  });
  await openGamesTab(page);
  await page.locator(`.games-list button[hx-post="/games/${activeId}/switch"]`).click();
  await expect.poll(() => gameOf(page)).toBe(activeId);
  await openGamesTab(page);

  await expect.poll(() => savedFlagState(page, savedId)).toEqual({
    exists: true,
    inRow: true,
    saved: false,
    content: "none",
  });

  await openGameDialog(page, page.locator(`#game-rename-open-${savedId}`));
  await page.locator('#edit-dialog input[name="display_name"]').fill("Saved Name");
  await page.locator('#edit-dialog .game-settings-form button[type="submit"]').click();
  await expect(page.locator("#edit-dialog")).toBeHidden();
  await expect.poll(() => savedFlagState(page, savedId)).toEqual({
    exists: true,
    inRow: true,
    saved: true,
    content: '"Saved"',
  });

  await openGameDialog(page, page.locator(`#game-rename-open-${savedId}`));
  await page.route(
    `**/games/${savedId}/settings`,
    (route) =>
      route.fulfill({
        status: 409,
        contentType: "text/plain; charset=utf-8",
        body: "The Game settings were not saved.\nStill thinking...",
      }),
    { times: 1 },
  );
  await page.locator('#edit-dialog .game-settings-form button[type="submit"]').click();
  await expect(page.locator("#edit-dialog .game-settings-form")).toBeVisible();
  await expect.poll(() => savedFlagState(page, savedId)).toEqual({
    exists: true,
    inRow: true,
    saved: false,
    content: "none",
  });
});

// [docs/specs/browser_games.md] SCENARIO: 15
test("The Narrator Mode select says what the narrator does in the chosen Mode", async ({ page, launch }) => {
  const engine = await launch(undefined, {
    prepareData(dataDir) {
      writeTestWorld(dataDir, "if_world", {
        name: "Interactive World",
        description: "An interactive fiction world.",
        narrator_mode: "interactive_fiction",
        narrative_perspective: "second",
        narrative_tense: "present",
        options_always_on: false,
      });
      writeTestPersona(dataDir, "if_world", "if_hero", "IF Hero", "Hero of IF world.");
    },
  });
  await openDashboard(page, engine);
  await openGamesTab(page);
  await openGameDialog(page, page.locator("#game-new-open"));

  const form = page.locator("#edit-dialog .game-settings-form form");
  const modeSelect = form.locator('select[name="narrator_mode"]');
  const modeDesc = page.locator("#game-settings-mode-description");

  await expect(modeSelect).toHaveValue("novel");
  await expect(modeDesc).toHaveText(NOVEL_DESCRIPTION);

  await modeSelect.selectOption("interactive_fiction");
  await expect(modeDesc).toHaveText(IF_DESCRIPTION);

  await modeSelect.selectOption("novel");
  await form.locator('select[name="world_key"]').selectOption("if_world");
  await expect(modeSelect).toHaveValue("interactive_fiction");
  await expect(modeDesc).toHaveText(IF_DESCRIPTION);
});

// [docs/specs/browser_games.md] SCENARIO: 16
test("The description under the World and the Persona selects follows each select", async ({ page, launch }) => {
  const engine = await launch(undefined, {
    prepareData(dataDir) {
      writeTestWorld(dataDir, "second_world", {
        name: "Second World",
        description: "Description of the second World.",
        narrator_mode: "novel",
        narrative_perspective: "second",
        narrative_tense: "past",
        options_always_on: false,
      });
      writeTestPersona(dataDir, "second_world", "alpha_hero", "Alpha Hero", "Description of Alpha Hero.");
      writeTestPersona(dataDir, "second_world", "beta_hero", "Beta Hero", "Description of Beta Hero.");
    },
  });
  await openDashboard(page, engine);
  await openGamesTab(page);
  await openGameDialog(page, page.locator("#game-new-open"));

  const form = page.locator("#edit-dialog .game-settings-form form");
  const worldSelect = form.locator('select[name="world_key"]');
  const personaSelect = form.locator('select[name="persona_key"]');
  const worldDesc = page.locator("#game-settings-world-description");
  const personaDesc = page.locator("#game-settings-persona-description");

  const firstWorldDesc = await worldSelect.evaluate(
    (el: HTMLSelectElement) => el.selectedOptions[0].dataset.description ?? "",
  );
  const firstPersonaDesc = await personaSelect.evaluate(
    (el: HTMLSelectElement) => el.selectedOptions[0].dataset.description ?? "",
  );
  await expect(worldDesc).toHaveText(firstWorldDesc);
  await expect(personaDesc).toHaveText(firstPersonaDesc);

  await worldSelect.selectOption("second_world");
  await expect(worldDesc).toHaveText("Description of the second World.");

  await personaSelect.selectOption("beta_hero");
  await expect(personaDesc).toHaveText("Description of Beta Hero.");
});

// [docs/specs/browser_games.md] SCENARIO: 17
test("A World change in the New Game dialog filters the Personas for that World and keeps a free Persona", async ({
  page,
  launch,
}) => {
  const engine = await launch(undefined, {
    prepareData(dataDir) {
      rmSync(join(dataDir, "worlds", "redmist_estate"), { recursive: true, force: true });
      rmSync(join(dataDir, "worlds", "the_pk_girl"), { recursive: true, force: true });
      rmSync(join(dataDir, "personas", "redmist_estate"), { recursive: true, force: true });
      rmSync(join(dataDir, "personas", "the_pk_girl"), { recursive: true, force: true });
      rmSync(join(dataDir, "personas", "death_flag", "lenore_blackwood.json"), { force: true });

      writeTestWorld(dataDir, "world_b", {
        name: "World B",
        description: "World B description.",
        narrator_mode: "novel",
        narrative_perspective: "second",
        narrative_tense: "past",
        options_always_on: false,
      });
      writeTestPersona(dataDir, "world_b", "world_b_persona", "World B Persona", "Resident of World B.");
      writeTestPersona(dataDir, null, "free_persona", "Free Persona", "A free traveler.");
    },
  });
  await openDashboard(page, engine);
  await openGamesTab(page);
  await openGameDialog(page, page.locator("#game-new-open"));

  const form = page.locator("#edit-dialog .game-settings-form form");
  await form.evaluate(() => {
    (window as unknown as { __personaSelect: HTMLSelectElement }).__personaSelect = document.getElementById(
      "game-settings-persona",
    ) as HTMLSelectElement;
  });

  expect(await visibleSelectOptions(page, "persona_key")).toEqual(["leon_blackwood", "free_persona"]);

  await form.locator('select[name="world_key"]').selectOption("world_b");
  const sameElement = await page.evaluate(
    () => (window as unknown as { __personaSelect: HTMLSelectElement }).__personaSelect === document.getElementById("game-settings-persona"),
  );
  expect(sameElement).toBe(true);
  expect(await visibleSelectOptions(page, "persona_key")).toEqual(["world_b_persona", "free_persona"]);
  await expect(form.locator('select[name="persona_key"]')).toHaveValue("world_b_persona");
  await expect(page.locator("#game-settings-persona-description")).toHaveText("Resident of World B.");

  await form.locator('select[name="persona_key"]').selectOption("free_persona");
  await form.locator('select[name="world_key"]').selectOption("death_flag");
  await expect(form.locator('select[name="persona_key"]')).toHaveValue("free_persona");
});

// [docs/specs/browser_games.md] SCENARIO: 18
test("Switching to a World with no Persona shows the empty state and disables Start New Game", async ({
  page,
  launch,
}) => {
  const engine = await launch(undefined, {
    prepareData(dataDir) {
      rmSync(join(dataDir, "worlds", "redmist_estate"), { recursive: true, force: true });
      rmSync(join(dataDir, "worlds", "the_pk_girl"), { recursive: true, force: true });
      rmSync(join(dataDir, "personas", "redmist_estate"), { recursive: true, force: true });
      rmSync(join(dataDir, "personas", "the_pk_girl"), { recursive: true, force: true });
      rmSync(join(dataDir, "personas", "death_flag", "lenore_blackwood.json"), { force: true });

      writeTestWorld(dataDir, "world_b", {
        name: "World B",
        description: "World with no personas.",
        narrator_mode: "novel",
        narrative_perspective: "second",
        narrative_tense: "past",
        options_always_on: false,
      });
    },
  });
  await openDashboard(page, engine);
  await openGamesTab(page);
  await openGameDialog(page, page.locator("#game-new-open"));

  const form = page.locator("#edit-dialog .game-settings-form form");
  const picker = form.locator(".game-settings-persona-picker");
  const empty = form.locator(".game-settings-persona-empty");
  const submit = form.locator('button[type="submit"]');

  await expect(picker).toBeVisible();
  await expect(empty).toBeHidden();
  await expect(submit).toBeEnabled();

  await form.locator('select[name="world_key"]').selectOption("world_b");
  await expect(picker).toBeHidden();
  await expect(empty).toBeVisible();
  await expect(empty).toHaveText("No personas available. Create a persona first.");
  await expect(submit).toBeDisabled();

  await form.locator('select[name="world_key"]').selectOption("death_flag");
  await expect(picker).toBeVisible();
  await expect(form.locator('select[name="persona_key"]')).toHaveValue("leon_blackwood");
  await expect(empty).toBeHidden();
  await expect(submit).toBeEnabled();
});

// [docs/specs/browser_games.md] SCENARIO: 19
test("reloading a tab keeps that tab's chosen Game independent of other tabs", async ({ page, context, launch }) => {
  const engine = await launch();
  await openDashboard(page, engine);
  const g1 = await gameOf(page);

  const createRes = await page.request.post(engine.url + "/games", {
    form: { ...DEFAULT_GAME_FIELDS, display_name: "Second Tab Game" },
  });
  expect(createRes.ok()).toBe(true);
  const g2 = createRes.headers()["x-game"] ?? "";
  expect(g2).not.toBe(g1);

  const tab2 = await context.newPage();
  await tab2.goto(engine.url + `/?game=${g1}`);
  await waitForScreen(tab2);
  await openGamesTab(tab2);
  await tab2.locator(`.games-list button[hx-post="/games/${g2}/switch"]`).click();
  await expect.poll(() => gameOf(tab2)).toBe(g2);

  await tab2.reload();
  await waitForScreen(tab2);
  expect(await gameOf(tab2)).toBe(g2);
  expect(await gameOf(page)).toBe(g1);
  await expect(tab2.locator("#header .game-name")).toHaveText("Second Tab Game");
});

// [docs/specs/browser_games.md] SCENARIO: 20
test("exporting a Game downloads a Game file and importing it creates a new Game and opens the Game tab", needsRealClicks, async ({
  page,
  launch,
}) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);
  const originalId = await gameOf(page);

  await sendAction(page, "inspect the grand hall");
  await expect(page.locator("#story-log")).toContainText("inspect the grand hall");

  await openGamesTab(page);
  const downloadPromise = page.waitForEvent("download");
  await page.locator(`#game-export-${originalId}`).click();
  const download = await downloadPromise;
  expect(download.suggestedFilename()).toMatch(/\.zip$/);
  const downloadedPath = await download.path();
  expect(downloadedPath).toBeTruthy();
  const zipBuffer = readFileSync(downloadedPath!);
  expect(zipBuffer.subarray(0, 2).toString()).toBe("PK");

  await page.locator("#game-import-open").click();
  const dialog = page.locator("#edit-dialog");
  const form = dialog.locator("#game-import-form-container form");
  await expect(form).toBeVisible();

  await form.locator('input[name="game_file"]').setInputFiles({
    name: download.suggestedFilename(),
    mimeType: "application/zip",
    buffer: zipBuffer,
  });
  await form.locator('button[type="submit"]').click();

  await expect(dialog).toBeHidden();
  await expect(page.locator("#game-tab")).toHaveClass(/active/);
  const importedId = await gameOf(page);
  expect(importedId).not.toBe("");
  expect(importedId).not.toBe(originalId);
  await expect(page.locator("#story-log")).toContainText("inspect the grand hall");
});

// [docs/specs/browser_games.md] SCENARIO: 21
test("importing an invalid Game file shows an inline error and leaves the Games list unchanged", needsRealClicks, async ({
  page,
  launch,
}) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);
  await openGamesTab(page);

  const initialRowCount = await page.locator("#games-tab .game-item").count();
  await page.locator("#game-import-open").click();
  const dialog = page.locator("#edit-dialog");
  const form = dialog.locator("#game-import-form-container form");
  await expect(form).toBeVisible();

  await form.locator('input[name="game_file"]').setInputFiles({
    name: "broken.zip",
    mimeType: "application/zip",
    buffer: Buffer.from("not a valid zip file"),
  });
  await form.locator('button[type="submit"]').click();

  await expect(dialog).toBeVisible();
  await expect(form.locator('[data-error-slot="game-import-form"]')).toBeVisible();
  await expect(form.locator('[data-error-slot="game-import-form"]')).toContainText("not a valid zip");
  await expect(page.locator("#games-tab .game-item")).toHaveCount(initialRowCount);
});

// [docs/specs/browser_games.md] SCENARIO: 22
test("Nudges and Events settings in the Game settings dialog persist across reload", async ({ page, launch }) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);
  const activeId = await gameOf(page);
  await openGamesTab(page);

  const settingsButton = () => page.locator(`#game-settings-open-${activeId}`);
  await openGameDialog(page, settingsButton());
  const form = page.locator("#edit-dialog .game-settings-form form");
  await expect(form.locator('select[name="nudges"]')).toHaveValue("normal");
  await expect(form.locator('select[name="events"]')).toHaveValue("normal");

  await form.locator('select[name="nudges"]').selectOption("off");
  await form.locator('select[name="events"]').selectOption("manual");
  await form.locator('button[type="submit"]').click();
  await expect(page.locator("#edit-dialog")).toBeHidden();

  await page.reload();
  await waitForScreen(page);
  await expect(page.locator("#games-tab")).toHaveClass(/active/);
  await openGameDialog(page, settingsButton());
  await expect(form.locator('select[name="nudges"]')).toHaveValue("off");
  await expect(form.locator('select[name="events"]')).toHaveValue("manual");

  await form.locator('select[name="nudges"]').selectOption("instant");
  await form.locator('select[name="events"]').selectOption("instant");
  await form.locator('button[type="submit"]').click();
  await expect(page.locator("#edit-dialog")).toBeHidden();

  await page.reload();
  await waitForScreen(page);
  await openGameDialog(page, settingsButton());
  await expect(form.locator('select[name="nudges"]')).toHaveValue("instant");
  await expect(form.locator('select[name="events"]')).toHaveValue("instant");
});

// [docs/specs/browser_games.md] SCENARIO: 23
test("A World's System preset fills a new Game and returns after a Narrator Mode switch away and back", async ({
  page,
  launch,
}) => {
  const engine = await launch(undefined, {
    prepareData(dataDir) {
      prepareDistinctModePresets(dataDir);
      writePreset(dataDir, "system", "world_system", "World System", "System", ["interactive_fiction"]);
      writeTestWorld(dataDir, "pk_like", {
        name: "PK Like",
        description: "An Interactive Fiction World with its own System preset.",
        narrator_mode: "interactive_fiction",
        narrative_perspective: "second",
        narrative_tense: "present",
        options_always_on: false,
        system_preset: "world_system",
      });
      writeTestPersona(dataDir, null, "free_player", "Free Player", "Free across worlds.");
    },
  });
  await openDashboard(page, engine);
  await openGamesTab(page);
  await openGameDialog(page, page.locator("#game-new-open"));

  const form = page.locator("#edit-dialog .game-settings-form form");
  await form.locator('select[name="persona_key"]').selectOption("free_player");
  await form.locator('select[name="world_key"]').selectOption("pk_like");
  await expect(form.locator('select[name="narrator_mode"]')).toHaveValue("interactive_fiction");
  await expect(form.locator('select[name="system_preset_id"]')).toHaveValue("world_system");
  await expect(form.locator('select[name="quantifier_preset_id"]')).toHaveValue("quantifier_if_default");
  expect(await visibleSelectOptions(page, "system_preset_id")).toEqual([
    "system_if_default",
    "system_if_plain",
    "world_system",
  ]);

  await form.locator('select[name="narrator_mode"]').selectOption("novel");
  await expect(form.locator('select[name="system_preset_id"]')).toHaveValue("system_default");
  expect(await visibleSelectOptions(page, "system_preset_id")).toEqual(["system_default"]);

  await form.locator('select[name="narrator_mode"]').selectOption("interactive_fiction");
  await expect(form.locator('select[name="system_preset_id"]')).toHaveValue("world_system");
  expect(await visibleSelectOptions(page, "system_preset_id")).toEqual([
    "system_if_default",
    "system_if_plain",
    "world_system",
  ]);
});

// [docs/specs/browser_games.md] SCENARIO: 24
test("Game settings of a World with its own System preset restores that preset after a Mode switch away and back", async ({
  page,
  launch,
}) => {
  const engine = await launch(undefined, {
    prepareData(dataDir) {
      prepareDistinctModePresets(dataDir);
      writePreset(dataDir, "system", "world_system", "World System", "System", ["novel"]);
      const worldPath = join(dataDir, "worlds", "death_flag", "world.json");
      const world = JSON.parse(readFileSync(worldPath, "utf8"));
      world.system_preset = "world_system";
      writeFileSync(worldPath, JSON.stringify(world));
    },
  });
  await openDashboard(page, engine);
  await openGamesTab(page);
  const createdId = await createGame(page, engine, {
    world_key: "death_flag",
    persona_key: "leon_blackwood",
    narrator_mode: "novel",
    narrative_perspective: "second",
    narrative_tense: "past",
    system_preset_id: "world_system",
    quantifier_preset_id: "quantifier_default",
    objective_check_preset_id: "objective_check_default",
    impersonate_preset_id: "impersonate_default",
    options_preset_id: "options_default",
  });
  await askNow(page);
  await openGamesTab(page);
  await page.locator(`.games-list button[hx-post="/games/${createdId}/switch"]`).click();
  await expect.poll(() => gameOf(page)).toBe(createdId);
  await openGamesTab(page);
  const activeSettingsBtn = page.locator('.game-item.active [id^="game-settings-open-"]');
  await openGameDialog(page, activeSettingsBtn);

  const form = page.locator("#edit-dialog .game-settings-form form");
  await expect(form.locator('select[name="narrator_mode"]')).toHaveValue("novel");
  await expect(form.locator('select[name="system_preset_id"]')).toHaveValue("world_system");

  await form.locator('select[name="narrator_mode"]').selectOption("interactive_fiction");
  await expect(form.locator('select[name="system_preset_id"]')).toHaveValue("system_if_default");

  await form.locator('select[name="narrator_mode"]').selectOption("novel");
  await expect(form.locator('select[name="system_preset_id"]')).toHaveValue("world_system");
});
