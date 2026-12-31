import type { Page } from "@playwright/test";
import type { Engine } from "./support/engine";
import { expect, createGame, gameOf, openDashboard, sendAction, test, waitForScreen } from "./support/fixtures";
import {
  askNow,
  bumpRevision,
  holdRoutes,
  holdScreenLoads,
  pollUntilReady,
  recordScreenLoads,
  slowTheTimer,
  stopClock,
} from "./support/screen";

async function addSecondConnection(page: Page, engine: Engine, name = "Second Connection"): Promise<void> {
  const res = await page.request.post(engine.url + "/connections/add", {
    form: {
      conn_name: name,
      conn_provider: "openrouter",
      conn_model: "openai/gpt-4o-mini",
    },
  });
  expect(res.ok()).toBe(true);
}

async function openGameSettingsDialog(page: Page, gameId: string): Promise<void> {
  await page.locator('[data-tab="games"]').click();
  await expect(page.locator("#games-tab .games-section").first()).toBeVisible();
  await page.locator(`#game-rename-open-${gameId}`).click();
  await expect(page.locator("#edit-dialog .game-settings-form form")).toBeVisible();
}

// [docs/specs/browser_screen.md] SCENARIO: 23
test("a load that skipped a control in flight records the stamp, and the end of the request loads again", async ({
  page,
  launch,
}) => {
  const engine = await launch();
  await slowTheTimer(page);
  await addSecondConnection(page, engine);
  await openDashboard(page, engine);

  await page.locator('[data-tab="settings"]').click();
  await expect(page.locator("#role-select-quantifier")).toBeVisible();

  const stored = await page.locator("#role-select-quantifier").inputValue();
  const other = await page.evaluate(() => {
    const sel = document.getElementById("role-select-quantifier") as HTMLSelectElement;
    return Array.from(sel.options).find((o) => o.value !== sel.value)!.value;
  });

  // Hold the save response while committing a revision bump on the server.
  const held = holdRoutes(page, "**/connections/set-quantifier", { times: 1 });
  await held.start();
  await page.locator("#role-select-quantifier").selectOption(other);
  await held.waitForHeld();

  await bumpRevision(page, engine);
  const stampAfterCommit = await (await page.request.get(engine.url + "/changes")).json();
  const expectedStamp = `${stampAfterCommit.server}:${stampAfterCommit.revision}`;

  const loads = recordScreenLoads(page);
  await askNow(page);

  await expect.poll(() => loads.filter((l) => l.written.includes("settings")).length).toBe(1);
  await expect(page.locator("#role-select-quantifier")).toHaveValue(other);
  expect(await page.evaluate(() => document.documentElement.dataset.revision)).toBe(expectedStamp);

  held.setFulfill(200, "", { "x-revision": expectedStamp });
  await held.release();

  await expect.poll(() => loads.filter((l) => l.written.includes("settings")).length).toBeGreaterThanOrEqual(2);
  await expect(page.locator("#role-select-quantifier")).toHaveValue(stored);
  expect(await page.evaluate(() => document.documentElement.dataset.revision)).toBe(expectedStamp);
});

// [docs/specs/browser_screen.md] SCENARIO: 24
test("a tab change during a load drops the old answer", async ({ page, launch }) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);

  const held = holdScreenLoads(page, { times: 1 });
  await held.start();
  await bumpRevision(page, engine);
  const firstAsk = askNow(page);
  await held.waitForHeld();

  const loads = recordScreenLoads(page);
  await page.locator('[data-tab="games"]').click();
  await held.release();
  await firstAsk;

  await expect(page.locator("#games-tab .games-section").first()).toBeVisible();
  expect(await page.locator('#story-log [data-part="story-log"]').evaluate((el) => el.childNodes.length)).toBe(0);
  expect(loads.at(-1)?.asked).toEqual(["header", "failure-banner", "games"]);
});

// [docs/specs/browser_screen.md] SCENARIO: 25
test("leaving the Game tab discards the story-log edit and its lock", async ({ page, launch }) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);

  await page.locator(".log-entry.narration .edit-btn").first().click();
  await expect(page.locator("#edit-textarea")).toBeVisible();
  await expect(page.locator("#story-log")).toHaveAttribute("data-editing-entry", "");

  await page.locator('[data-tab="games"]').click();
  await expect(page.locator("#games-tab .games-section").first()).toBeVisible();
  await page.locator('[data-tab="game"]').click();
  await expect(page.locator("#story-log .log-entry[data-id]").first()).toBeVisible();

  await expect(page.locator("#edit-textarea")).toHaveCount(0);
  await expect(page.locator("#story-log")).not.toHaveAttribute("data-editing-entry", "");

  await page.locator(".log-entry.narration .edit-btn").first().click();
  await expect(page.locator("#edit-textarea")).toBeVisible();
});

// [docs/specs/browser_screen.md] SCENARIO: 26
test("after a load each control sends only the request that it names now", async ({ page, launch }) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);

  let injectedHeader =
    '<button id="kept" type="button" hx-post="/probe/old" hx-swap="none">Kept</button>' +
    '<button id="dropped" type="button" hx-post="/probe/dropped" hx-swap="none">Dropped</button>';
  await page.route("**/screen?*", async (route) => {
    const response = await route.fetch();
    const body = (await response.text()).replace(
      '<template data-part="header">',
      `<template data-part="header">${injectedHeader}`,
    );
    await route.fulfill({ response, body });
  });

  await bumpRevision(page, engine);
  await askNow(page);
  await expect(page.locator("#kept")).toBeVisible();

  injectedHeader =
    '<button id="kept" type="button" hx-post="/probe/changed" hx-swap="none">Kept</button>' +
    '<button id="dropped" type="button">Dropped</button>' +
    '<button id="added" type="button" hx-post="/probe/added" hx-swap="none">Added</button>';
  await bumpRevision(page, engine);
  await askNow(page);

  await expect(page.locator("#added")).toBeVisible();
  const probePosts: string[] = [];
  await page.route("**/probe/*", (route) => {
    probePosts.push(`${route.request().method()} ${new URL(route.request().url()).pathname}`);
    return route.fulfill({ status: 200, body: "" });
  });

  await page.locator("#dropped").click();
  await page.locator("#added").click();
  await page.locator("#kept").click();
  await expect.poll(() => probePosts).toEqual(["POST /probe/added", "POST /probe/changed"]);
});

// [docs/specs/browser_screen.md] SCENARIO: 27
test("writing new markup keeps a kept view state and the entry in edit", async ({ page, launch }) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);

  const result = await page.evaluate(() => {
    const host = document.createElement("div");
    host.id = "probe-host";
    document.body.appendChild(host);
    host.innerHTML =
      '<div id="view" data-keep="data-view" data-view="open">View</div>' +
      '<div id="entry" data-editing>Draft</div>';
    (
      window as unknown as { Idiomorph: { morph(target: Element, html: string, opts: unknown): void } }
    ).Idiomorph.morph(
      host,
      '<div id="view" data-keep="data-view" data-view="closed">View</div>' +
        '<div id="entry">Server text</div>',
      { morphStyle: "innerHTML" },
    );
    const entry = document.getElementById("entry")!;
    return {
      view: document.getElementById("view")!.dataset.view,
      entryEditing: entry.hasAttribute("data-editing"),
      entryText: entry.textContent?.trim(),
    };
  });

  expect(result.view).toBe("open");
  expect(result.entryEditing).toBe(true);
  expect(result.entryText).toBe("Draft");
});

// [docs/specs/browser_screen.md] SCENARIO: 28
test("writing new markup skips a button whose request is in flight", async ({ page, launch }) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);

  const held = holdRoutes(page, "**/probe/inflight", { times: 1 });
  await held.start();
  await page.evaluate(() => {
    const host = document.createElement("div");
    host.id = "probe-host";
    document.body.appendChild(host);
    host.innerHTML = '<button id="busy" type="button" hx-post="/probe/inflight" hx-swap="none">Sending</button>';
    (window as unknown as { htmx: { process(el: Element): void } }).htmx.process(host);
    document.getElementById("busy")!.click();
  });
  await held.waitForHeld();

  const morphBusy = () =>
    page.evaluate(() => {
      (
        window as unknown as { Idiomorph: { morph(target: Element, html: string, opts: unknown): void } }
      ).Idiomorph.morph(
        document.getElementById("probe-host")!,
        '<button id="busy" type="button" hx-post="/probe/inflight" hx-swap="none">Server value</button>',
        { morphStyle: "innerHTML" },
      );
      return document.getElementById("busy")!.textContent?.trim();
    });

  expect(await morphBusy()).toBe("Sending");

  held.setFulfill(200, "");
  await held.release();
  await expect.poll(morphBusy).toBe("Server value");
});

// [docs/specs/browser_screen.md] SCENARIO: 29
test("the dialog says Saving until the screen shows the save", async ({ page, launch }) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);
  const id = await gameOf(page);

  await openGameSettingsDialog(page, id);
  await page.locator('#edit-dialog input[name="display_name"]').fill("A typed name");

  const held = holdScreenLoads(page);
  await held.start();
  await page.locator('#edit-dialog .game-settings-form button[type="submit"]').click();
  await held.waitForHeld();

  await expect(page.locator("#edit-dialog-status")).toHaveText("Saving…");
  await expect(page.locator("#edit-dialog")).toBeVisible();

  await held.release();
  await expect(page.locator("#edit-dialog")).toBeHidden();
  await expect(page.locator("#edit-dialog-status")).toHaveText("");
  await expect(page.locator(`#game-row-${id} .game-name`)).toHaveText("A typed name");
});

// [docs/specs/browser_screen.md] SCENARIO: 30
test("the action input clears when the screen shows the send, and only if it still holds the sent text", async ({
  page,
  launch,
}) => {
  const engine = await launch({ narration: [{ text: "You look around.", hold: true }] });
  await slowTheTimer(page);
  await openDashboard(page, engine);
  const input = page.locator("#command-input");

  const held = holdScreenLoads(page);
  await held.start();
  await sendAction(page, "look around");
  await held.waitForHeld();
  await expect(input, "the engine took the send, and the screen does not show it yet").toHaveValue("look around");

  await input.fill("look around and wait");
  await held.release();
  await expect(page.locator("#story-log .log-entry[data-pending]").first()).toBeVisible();
  await expect(input, "the player typed on, so the new text stays").toHaveValue("look around and wait");

  await engine.release("narration");
  await pollUntilReady(page);
  await input.fill("");
  await held.start();
  await sendAction(page, "wait");
  await held.waitForHeld();
  await held.release();
  await expect(input, "an input that still holds the sent text clears").toHaveValue("");
});

// [docs/specs/browser_screen.md] SCENARIO: 31
test("a reload restores the active tab and the Settings sub-tab", async ({ page, launch }) => {
  const engine = await launch();
  await openDashboard(page, engine);

  await page.locator('[data-tab="settings"]').click();
  await expect(page.locator("#subtab-text-check")).toBeVisible();
  await page.locator("#subtab-text-check").click();
  await expect(page.locator("#subtab-text-check")).toHaveAttribute("aria-selected", "true");

  await page.reload();
  await waitForScreen(page);
  await expect(page.locator("#tab-settings")).toHaveClass(/active/);
  await expect(page.locator("#subtab-text-check")).toBeVisible();
  await expect(page.locator("#subtab-text-check")).toHaveAttribute("aria-selected", "true");

  await page.locator('[data-tab="game"]').click();
  await expect(page.locator("#story-log")).toBeVisible();
  await page.locator('[data-tab="settings"]').click();
  await expect(page.locator("#subtab-text-check")).toBeVisible();
  await expect(page.locator("#subtab-text-check")).toHaveAttribute("aria-selected", "true");
});

// [docs/specs/browser_screen.md] SCENARIO: 32
test("a save that the screen shows late does not close another dialog", async ({ page, launch }) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);
  const id = await gameOf(page);

  await openGameSettingsDialog(page, id);
  await page.locator('#edit-dialog input[name="display_name"]').fill("A typed name");

  const held = holdScreenLoads(page);
  await held.start();
  await page.locator('#edit-dialog .game-settings-form button[type="submit"]').click();
  await held.waitForHeld();
  await expect(page.locator("#edit-dialog-status")).toHaveText("Saving…");

  await page.keyboard.press("Escape");
  await expect(page.locator("#edit-dialog")).toBeHidden();

  await page.locator("#game-new-open").click();
  const newForm = page.locator("#edit-dialog .game-settings-form form");
  await expect(newForm).toBeVisible();
  await newForm.locator('select[name="world_key"]').selectOption("redmist_estate");
  const chosenWorld = await newForm.locator('select[name="world_key"]').inputValue();
  const chosenPersona = await newForm.locator('select[name="persona_key"]').inputValue();
  expect(chosenPersona).not.toBe("");

  await held.release();
  await expect(page.locator(`#game-row-${id} .game-name`)).toHaveText("A typed name");
  await expect(page.locator("#edit-dialog")).toBeVisible();
  await expect(page.locator("#edit-dialog-title")).toHaveText("New Game");
  await expect(newForm.locator('select[name="world_key"]')).toHaveValue(chosenWorld);
  await expect(newForm.locator('select[name="persona_key"]')).toHaveValue(chosenPersona);
});

// [docs/specs/browser_screen.md] SCENARIO: 33
test("a second Save while the dialog says Saving sends no request", async ({ page, launch }) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);
  const id = await gameOf(page);

  await openGameSettingsDialog(page, id);
  await page.locator('#edit-dialog input[name="display_name"]').fill("A typed name");

  let saveRequests = 0;
  page.on("request", (req) => {
    if (req.method() === "POST" && new URL(req.url()).pathname === `/games/${id}/settings`) {
      saveRequests += 1;
    }
  });

  const held = holdScreenLoads(page);
  await held.start();
  await page.locator('#edit-dialog .game-settings-form button[type="submit"]').click();
  await held.waitForHeld();
  await expect(page.locator("#edit-dialog-status")).toHaveText("Saving…");

  await page.evaluate(() => {
    const form = document.querySelector("#edit-dialog .game-settings-form form") as HTMLFormElement;
    (form.querySelector('button[type="submit"]') as HTMLButtonElement).click();
    form.requestSubmit();
  });

  await held.release();
  await expect(page.locator("#edit-dialog")).toBeHidden();
  expect(saveRequests, "the engine received the save once").toBe(1);
});

// [docs/specs/browser_screen.md] SCENARIO: 34
test("each move of the revision loads the screen once while a request of a part runs", async ({ page, launch }) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);

  await page.locator('[data-tab="settings"]').click();
  await expect(page.locator("#connection-test-open-mock")).toBeVisible();

  const held = holdRoutes(page, "**/connections/mock/test", { times: 1 });
  await held.start();
  await page.evaluate(() => {
    (window as unknown as { __testButton: Element }).__testButton =
      document.getElementById("connection-test-open-mock")!;
  });
  await page.locator("#connection-test-open-mock").click();
  await held.waitForHeld();

  const loads = recordScreenLoads(page);
  for (let move = 1; move <= 3; move += 1) {
    await bumpRevision(page, engine);
    await askNow(page);
    await expect.poll(() => loads.length).toBe(move);
    const sameBtn = await page.evaluate(
      () =>
        document.getElementById("connection-test-open-mock") ===
        (window as unknown as { __testButton: Element }).__testButton,
    );
    expect(sameBtn, `Test button keeps identity after move ${move}`).toBe(true);
  }

  await held.release();
  await expect(page.locator("#edit-dialog")).toBeVisible();
  await expect.poll(() => loads.length).toBe(4);
  const stamp = await (await page.request.get(engine.url + "/changes")).json();
  expect(await page.evaluate(() => document.documentElement.dataset.revision)).toBe(`${stamp.server}:${stamp.revision}`);
});

// [docs/specs/browser_screen.md] SCENARIO: 35
test("a wait for a stamp of another server ends only at a load that started after it", async ({
  page,
  launch,
}) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);

  const held = holdScreenLoads(page, { times: 1 });
  await held.start();
  await bumpRevision(page, engine);
  const firstAsk = askNow(page);
  await held.waitForHeld();

  await page.evaluate(() => {
    const w = window as unknown as {
      __waitState: string;
      afterScreenShows(stamp: string): Promise<void>;
    };
    w.__waitState = "waiting";
    w.afterScreenShows("server-b:1").then(() => {
      w.__waitState = "over";
    });
  });

  await held.release();
  await firstAsk;

  expect(await page.evaluate(() => (window as unknown as { __waitState: string }).__waitState)).toBe("waiting");

  await page.route("**/changes*", (route) =>
    route.fulfill({
      status: 200,
      contentType: "application/json",
      body: JSON.stringify({ server: "server-b", revision: 1 }),
    }),
  );
  await page.route("**/screen?*", async (route) => {
    const response = await route.fetch();
    await route.fulfill({
      response,
      headers: { ...response.headers(), "x-revision": "server-b:1" },
    });
  });

  await askNow(page);
  await expect.poll(() => page.evaluate(() => (window as unknown as { __waitState: string }).__waitState)).toBe("over");
});

// [docs/specs/browser_screen.md] SCENARIO: 36
test("an answer that the page cannot read or show gives the screen error", async ({ page, launch }) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);

  await page.route(
    "**/changes*",
    (route) => route.fulfill({ status: 200, contentType: "application/json", body: "not json" }),
    { times: 1 },
  );
  await askNow(page);
  await expect(page.locator("#notice")).toBeVisible();
  await expect(page.locator("#notice")).toContainText("GET /changes");

  await askNow(page);
  await expect(page.locator("#notice")).toBeHidden();

  await page.evaluate(() => {
    const idiomorph = (window as unknown as { Idiomorph: { morph: unknown } }).Idiomorph;
    (window as unknown as { __realMorph: unknown }).__realMorph = idiomorph.morph;
    idiomorph.morph = () => {
      throw new Error("the morph failed");
    };
  });
  await bumpRevision(page, engine);
  await askNow(page);
  await expect(page.locator("#notice")).toBeVisible();
  await expect(page.locator("#notice")).toContainText("GET /screen");

  await page.evaluate(() => {
    const idiomorph = (window as unknown as { Idiomorph: { morph: unknown } }).Idiomorph;
    idiomorph.morph = (window as unknown as { __realMorph: unknown }).__realMorph;
  });
  await askNow(page);
  await expect(page.locator("#notice")).toBeHidden();
});

// [docs/specs/browser_screen.md] SCENARIO: 37
test("a restart of the engine before the load of a save closes the dialog", async ({ page, launch }) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);
  const id = await gameOf(page);

  await openGameSettingsDialog(page, id);
  await page.locator('#edit-dialog input[name="display_name"]').fill("A typed name");

  const held = holdScreenLoads(page, { times: 1 });
  await held.start();
  await page.locator('#edit-dialog .game-settings-form button[type="submit"]').click();
  await held.waitForHeld();
  await expect(page.locator("#edit-dialog-status")).toHaveText("Saving…");

  await page.route("**/changes*", (route) =>
    route.fulfill({
      status: 200,
      contentType: "application/json",
      body: JSON.stringify({ server: "server-restarted", revision: 1 }),
    }),
  );
  held.setHeaderOverride({ "x-revision": "server-restarted:1" });
  await held.release();

  await expect(page.locator("#edit-dialog")).toBeHidden();
  expect(await page.evaluate(() => document.documentElement.dataset.revision?.split(":")[0])).toBe(
    "server-restarted",
  );
});

// [docs/specs/browser_screen.md] SCENARIO: 38
test("a save followed by a failed screen load keeps the dialog at Saving until the next good load", async ({
  page,
  launch,
}) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);
  const id = await gameOf(page);

  await openGameSettingsDialog(page, id);
  await page.locator('#edit-dialog input[name="display_name"]').fill("A typed name");

  const held = holdScreenLoads(page, { times: 1 });
  await held.start();
  await page.locator('#edit-dialog .game-settings-form button[type="submit"]').click();
  await held.waitForHeld();
  await expect(page.locator("#edit-dialog-status")).toHaveText("Saving…");

  held.setFulfill(500, "screen failed");
  await held.release();

  await expect(page.locator("#notice")).toBeVisible();
  await expect(page.locator("#notice")).toContainText("GET /screen answered 500");
  await expect(page.locator("#edit-dialog-status")).toContainText("Saving…");
  await expect(page.locator("#edit-dialog-status")).toContainText("answered 500");
  await expect(page.locator("#edit-dialog")).toBeVisible();

  await askNow(page);
  await expect(page.locator("#edit-dialog")).toBeHidden();
  await expect(page.locator("#notice")).toBeHidden();
  await expect(page.locator("#edit-dialog-status")).toHaveText("");
});

// [docs/specs/browser_screen.md] SCENARIO: 39
test("a screen failure that lasts keeps its open Details and its node", async ({ page, launch }) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);

  // The Map draws itself again when the notice changes the height of its box, so its drawing is left out.
  const contentOfEveryPart = () =>
    page.evaluate(() =>
      Array.from(document.querySelectorAll("[data-part]"), (part) => {
        const content = part.cloneNode(true) as Element;
        content.querySelectorAll(".room-map-view").forEach((drawing) => drawing.remove());
        return [part.getAttribute("data-part"), content.innerHTML];
      }),
    );
  const before = await contentOfEveryPart();

  const failScreen = (route: import("@playwright/test").Route) =>
    route.fulfill({ status: 500, body: "screen keeps failing" });
  await page.route("**/screen?*", failScreen);

  await bumpRevision(page, engine);
  await askNow(page);
  await expect(page.locator("#notice")).toContainText("GET /screen answered 500");

  await page.locator("#notice .error-details-toggle").click();
  await expect(page.locator("#notice .error-detail-popover")).toBeVisible();
  await page.evaluate(() => {
    document.querySelector("#notice .error-disclosure")!.setAttribute("data-shown-before", "yes");
  });

  for (let i = 0; i < 3; i += 1) {
    await askNow(page);
  }

  const kept = await page.evaluate(() => {
    const disc = document.querySelector("#notice .error-disclosure");
    const pop = document.querySelector("#notice .error-detail-popover") as HTMLElement | null;
    return `${disc?.getAttribute("data-shown-before") ?? "gone"}/${pop && !pop.hidden ? "open" : "closed"}`;
  });
  expect(kept).toBe("yes/open");
  expect(await contentOfEveryPart()).toEqual(before);

  await page.unroute("**/screen?*", failScreen);
  await askNow(page);
  await expect(page.locator("#notice")).toBeHidden();
});

// [docs/specs/browser_screen.md] SCENARIO: 40
test("an ask that gets no answer shows the Unreachable banner, and the next answer clears it", async ({
  page,
  launch,
}) => {
  const engine = await launch();
  await page.clock.install();
  await slowTheTimer(page);
  await page.goto(engine.url);
  await expect.poll(() => page.evaluate(() => document.documentElement.dataset.revision ?? "")).not.toBe("");
  await stopClock(page);

  const held = holdRoutes(page, "**/changes*");
  await held.start();
  const askPromise = askNow(page);
  await held.waitForHeld();

  const banner = page.locator("#failure-banner");
  await page.clock.runFor(9_000);
  await expect(banner).toBeHidden();
  await page.clock.runFor(1_100);
  await askPromise;
  await expect(banner).toBeVisible();
  await expect(banner).toHaveAttribute("role", "alert");
  await expect(page.locator("#failure-banner-unreachable")).toContainText("The engine is unreachable");

  await held.release();
  await askNow(page);
  await expect(banner).toBeHidden();
});

// [docs/specs/browser_screen.md] SCENARIO: 41
test("a load that gets no answer shows the Unreachable banner, and the next answer loads the screen", async ({
  page,
  launch,
}) => {
  const engine = await launch();
  await page.clock.install();
  await slowTheTimer(page);
  await page.goto(engine.url);
  await expect.poll(() => page.evaluate(() => document.documentElement.dataset.revision ?? "")).not.toBe("");
  await stopClock(page);
  await page.evaluate(() => {
    document.documentElement.dataset.askTimeoutMs = "300";
  });

  const held = holdScreenLoads(page, { times: 1 });
  await held.start();
  await bumpRevision(page, engine);
  const askPromise = askNow(page);
  await held.waitForHeld();

  await page.clock.runFor(350);
  await askPromise;
  await expect(page.locator("#failure-banner")).toBeVisible();

  await held.release();
  await askNow(page);
  await expect(page.locator("#failure-banner")).toBeHidden();
  const stamp = await (await page.request.get(engine.url + "/changes")).json();
  expect(await page.evaluate(() => document.documentElement.dataset.revision)).toBe(`${stamp.server}:${stamp.revision}`);
});

// [docs/specs/browser_screen.md] SCENARIO: 42
test("a load that keeps arriving loads the screen with no banner", async ({ page, launch }) => {
  const engine = await launch();
  await page.clock.install();
  await slowTheTimer(page);
  await page.goto(engine.url);
  await expect.poll(() => page.evaluate(() => document.documentElement.dataset.revision ?? "")).not.toBe("");
  await stopClock(page);
  await page.evaluate(() => {
    document.documentElement.dataset.askTimeoutMs = "300";
  });

  await bumpRevision(page, engine);
  const stamp = await (await page.request.get(engine.url + "/changes")).json();
  const expectedStamp = `${stamp.server}:${stamp.revision}`;

  await page.evaluate(() => {
    const realFetch = window.fetch;
    const w = window as unknown as {
      __pushScreenChunk(text: string): void;
      __finishScreenStream(): void;
      __screenStreamStarted: boolean;
    };
    w.__screenStreamStarted = false;
    window.fetch = async function (input: RequestInfo | URL, init?: RequestInit) {
      const url = String(input);
      if (!url.startsWith("/screen")) return realFetch.call(this, input, init);
      const real = await realFetch.call(this, input, init);
      const text = await real.text();
      const encoder = new TextEncoder();
      const mid1 = Math.floor(text.length / 3);
      const mid2 = Math.floor((2 * text.length) / 3);
      const chunks = [text.slice(0, mid1), text.slice(mid1, mid2), text.slice(mid2)];
      let controller!: ReadableStreamDefaultController<Uint8Array>;
      const stream = new ReadableStream<Uint8Array>({
        start(c) {
          controller = c;
          controller.enqueue(encoder.encode(chunks[0]));
        },
      });
      let idx = 1;
      w.__pushScreenChunk = () => {
        if (idx < chunks.length) {
          controller.enqueue(encoder.encode(chunks[idx]));
          idx += 1;
        }
      };
      w.__finishScreenStream = () => {
        while (idx < chunks.length) {
          controller.enqueue(encoder.encode(chunks[idx]));
          idx += 1;
        }
        controller.close();
      };
      w.__screenStreamStarted = true;
      return new Response(stream, { status: real.status, headers: real.headers });
    };
  });

  const askPromise = askNow(page);
  await expect.poll(() => page.evaluate(() => (window as unknown as { __screenStreamStarted: boolean }).__screenStreamStarted)).toBe(true);

  await page.clock.runFor(200);
  await page.evaluate(() => (window as unknown as { __pushScreenChunk(): void }).__pushScreenChunk());
  await page.clock.runFor(200);
  // Total elapsed time (400 ms) exceeds 300 ms limit, but each gap was 200 ms < 300 ms.
  await page.evaluate(() => (window as unknown as { __finishScreenStream(): void }).__finishScreenStream());
  await askPromise;

  expect(await page.evaluate(() => document.documentElement.dataset.revision)).toBe(expectedStamp);
  await expect(page.locator("#failure-banner")).toBeHidden();
});

// [docs/specs/browser_screen.md] SCENARIO: 43
test("a load that stops part way shows the Unreachable banner", async ({ page, launch }) => {
  const engine = await launch();
  await page.clock.install();
  await slowTheTimer(page);
  await page.goto(engine.url);
  await expect.poll(() => page.evaluate(() => document.documentElement.dataset.revision ?? "")).not.toBe("");
  await stopClock(page);
  await page.evaluate(() => {
    document.documentElement.dataset.askTimeoutMs = "300";
  });

  const partsBefore = await page.evaluate(() =>
    Array.from(
      document.querySelectorAll('[data-part]:not([data-part="failure-banner"])'),
      (part) => part.innerHTML,
    ).join("\n"),
  );

  await bumpRevision(page, engine);
  await page.evaluate(() => {
    const realFetch = window.fetch;
    const w = window as unknown as { __realFetch: typeof fetch; __stalledStarted: boolean };
    w.__realFetch = realFetch;
    w.__stalledStarted = false;
    window.fetch = function (input: RequestInfo | URL, init?: RequestInit) {
      if (!String(input).startsWith("/screen")) return realFetch.call(this, input, init);
      const encoder = new TextEncoder();
      const stream = new ReadableStream<Uint8Array>({
        start(controller) {
          controller.enqueue(encoder.encode('<template data-part="header">'));
          if (init?.signal) {
            init.signal.addEventListener("abort", () => controller.error(init.signal!.reason));
          }
        },
      });
      w.__stalledStarted = true;
      return Promise.resolve(new Response(stream, { status: 200, headers: { "Content-Type": "text/html" } }));
    };
  });

  const askPromise = askNow(page);
  await expect.poll(() => page.evaluate(() => (window as unknown as { __stalledStarted: boolean }).__stalledStarted)).toBe(true);
  await page.clock.runFor(350);
  await askPromise;

  await expect(page.locator("#failure-banner")).toBeVisible();
  const partsAfter = await page.evaluate(() =>
    Array.from(
      document.querySelectorAll('[data-part]:not([data-part="failure-banner"])'),
      (part) => part.innerHTML,
    ).join("\n"),
  );
  expect(partsAfter).toBe(partsBefore);

  await page.evaluate(() => {
    window.fetch = (window as unknown as { __realFetch: typeof fetch }).__realFetch;
  });
  await askNow(page);
  await expect(page.locator("#failure-banner")).toBeHidden();
});

// [docs/specs/browser_screen.md] SCENARIO: 44
test("a dialog Save that fails after Escape releases its hold and reports in the notice", async ({
  page,
  launch,
}) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);
  const id = await gameOf(page);

  await openGameSettingsDialog(page, id);
  await page.locator('#edit-dialog input[name="display_name"]').fill("A typed name");

  const held = holdRoutes(page, `**/games/${id}/settings`, { times: 1 });
  await held.start();
  await page.locator('#edit-dialog .game-settings-form button[type="submit"]').click();
  await held.waitForHeld();
  expect(await page.evaluate("requestsInFlight.size")).toBe(1);

  await page.keyboard.press("Escape");
  await expect(page.locator("#edit-dialog")).toBeHidden();
  await expect(page.locator("#edit-dialog-body > *")).toHaveCount(0);

  const loads = recordScreenLoads(page);
  held.setFulfill(500, "The Game settings were not saved.\nDisk error.");
  await held.release();

  await expect(page.locator("#notice")).toBeVisible();
  await expect(page.locator("#notice .error-disclosure-text")).toHaveText("The Game settings were not saved.");
  await expect.poll(() => page.evaluate("requestsInFlight.size")).toBe(0);
  await expect.poll(() => loads.length).toBeGreaterThanOrEqual(1);
});

// [docs/specs/browser_screen.md] SCENARIO: 52
test("an old answer does not bring back the Game that this tab left", async ({ page, launch }) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);
  const secondGame = await createGame(page, engine, "Second Game");
  await page.locator('[data-tab="games"]').click();
  // A Games tab that was never on the Game tab holds no first story entry, which would also differ after a switch.
  await page.reload();
  await waitForScreen(page);
  const switchButton = page.locator(`.games-list button[hx-post="/games/${secondGame}/switch"]`);
  await expect(switchButton).toBeVisible();

  const held = holdScreenLoads(page, { times: 1 });
  await held.start();
  await bumpRevision(page, engine);
  const oldAsk = askNow(page);
  await held.waitForHeld();

  await switchButton.click();
  await expect(page.locator("#game-tab")).toHaveClass(/active/);
  await page.locator('[data-tab="games"]').click();
  await held.release();
  await oldAsk;

  await expect(page.locator("html")).not.toHaveAttribute("data-screen-busy");
  await expect(page.locator(".game-item.active")).toHaveAttribute("id", `game-row-${secondGame}`);
});

// [docs/specs/browser_screen.md] SCENARIO: 53
test("an old answer does not undo a choice in the Game filter", async ({ page, launch }) => {
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);
  await sendAction(page, "look around");
  await pollUntilReady(page);
  const secondGame = await createGame(page, engine, "Second Game");
  await page.locator('[data-tab="llm-messages"]').click();
  await expect(page.locator(".llm-message-card").first()).toBeVisible();

  const held = holdScreenLoads(page, { times: 1 });
  await held.start();
  await bumpRevision(page, engine);
  const oldAsk = askNow(page);
  await held.waitForHeld();

  await page.locator("#llm-messages-game-filter").selectOption(secondGame);
  await held.release();
  await oldAsk;

  await expect(page.locator("html")).not.toHaveAttribute("data-screen-busy");
  await expect(page.locator(".llm-message-card")).toHaveCount(0);
});
