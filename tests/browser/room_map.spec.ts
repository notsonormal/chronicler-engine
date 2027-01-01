import { readFileSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import type { Page } from "@playwright/test";
import { needsLayout } from "./support/chromium";
import type { Engine } from "./support/engine";
import { expect, gameOf, openDashboard, sendAction, test, waitForScreen } from "./support/fixtures";
import { askNow, bumpRevision, slowTheTimer } from "./support/screen";
import { openWorldEditor } from "./support/worlds";

async function createGame(page: Page, engine: Engine, worldKey: string, personaKey: string): Promise<string> {
  const fiction = worldKey === "the_pk_girl";
  const res = await page.request.post(engine.url + "/games", {
    form: {
      world_key: worldKey,
      persona_key: personaKey,
      narrator_mode: fiction ? "interactive_fiction" : "novel",
      narrative_perspective: "second",
      narrative_tense: "past",
      system_preset_id: fiction ? "system_if_default" : "system_default",
      quantifier_preset_id: "quantifier_default",
      objective_check_preset_id: "objective_check_default",
      impersonate_preset_id: fiction ? "impersonate_if_default" : "impersonate_default",
      options_preset_id: fiction ? "options_if_default" : "options_default",
    },
  });
  expect(res.ok(), `POST /games failed: ${res.status()} ${await res.text()}`).toBe(true);
  return res.headers()["x-game"] ?? "";
}

/** The map overflows its box so the middle Rooms can centre. */
function prepareWideChain(dir: string): void {
  const mapPath = join(dir, "worlds/redmist_estate/map.json");
  const map = JSON.parse(readFileSync(mapPath, "utf8"));
  const names = ["Room Zero", "Room One", "Room Two", "Room Three", "Room Four", "Room Five", "Room Six"];
  map.overworld.regions = [
    {
      id: "reg_wide",
      name: "Wide Hall",
      rooms: names.map((name, index) => ({
        id: `r${index}`,
        name,
        description: name,
        exits: {
          ...(index > 0 ? { west: `r${index - 1}` } : {}),
          ...(index < names.length - 1 ? { east: `r${index + 1}` } : {}),
        },
        navigation_description: "",
        items: [],
        image_path: "data/images/Redmist Estate.png",
      })),
    },
  ];
  writeFileSync(mapPath, JSON.stringify(map));
  const worldPath = join(dir, "worlds/redmist_estate/world.json");
  const world = JSON.parse(readFileSync(worldPath, "utf8"));
  // The map is replaced, and a Game needs the Room of every starting scenario.
  for (const scenario of world.scenarios) scenario.starting_room_id = "r3";
  writeFileSync(worldPath, JSON.stringify(world));
}

function preparePkGirlAllOpen(dir: string): void {
  const mapPath = join(dir, "worlds/the_pk_girl/map.json");
  const map = JSON.parse(readFileSync(mapPath, "utf8"));
  for (const region of map.overworld.regions) {
    delete region.hidden;
    for (const room of region.rooms) delete room.hidden;
  }
  writeFileSync(mapPath, JSON.stringify(map));
  const worldPath = join(dir, "worlds/the_pk_girl/world.json");
  const world = JSON.parse(readFileSync(worldPath, "utf8"));
  world.scenarios[0].starting_room_id = "mall_center";
  world.scenarios[0].objectives = ["an_evening_at_the_mall", "the_helicopter", "the_chase"];
  writeFileSync(worldPath, JSON.stringify(world));
}

function preparePkGirlLongPlaceLine(dir: string): void {
  preparePkGirlAllOpen(dir);
  const mapPath = join(dir, "worlds/the_pk_girl/map.json");
  const map = JSON.parse(readFileSync(mapPath, "utf8"));
  map.overworld.regions.push({
    id: "old_harbor",
    name: "The Old Harbor District",
    travel_room: "harbor_quay",
    rooms: [{ id: "harbor_quay", name: "Harbor Quay", description: "A quay.", exits: {}, items: [] }],
  });
  writeFileSync(mapPath, JSON.stringify(map));
}

function prepareFourCharacters(dir: string): void {
  const path = join(dir, "worlds/death_flag/world.json");
  const world = JSON.parse(readFileSync(path, "utf8"));
  world.scenarios[0].characters = ["alec", "fiona", "elizabeth", "lucian"];
  writeFileSync(path, JSON.stringify(world));
}

function prepareNoPictureAfterMove(dir: string): void {
  const mapPath = join(dir, "worlds/redmist_estate/map.json");
  const map = JSON.parse(readFileSync(mapPath, "utf8"));
  for (const region of map.overworld.regions) {
    for (const room of region.rooms) {
      if (room.id !== "front_gates") room.image_path = "";
    }
  }
  writeFileSync(mapPath, JSON.stringify(map));
  const worldPath = join(dir, "worlds/redmist_estate/world.json");
  const world = JSON.parse(readFileSync(worldPath, "utf8"));
  world.default_room_image = null;
  writeFileSync(worldPath, JSON.stringify(world));
}

function preparePkGirlSecurityCheck(dir: string): void {
  preparePkGirlAllOpen(dir);
  const path = join(dir, "worlds/the_pk_girl/world.json");
  const world = JSON.parse(readFileSync(path, "utf8"));
  world.scenarios[0].starting_room_id = "security_check";
  writeFileSync(path, JSON.stringify(world));
}

const LONG_ROOM_NAME = "The Abandoned Servants' Washroom Behind the Kitchen Stairs";

function prepareLongRoomName(dir: string): void {
  const path = join(dir, "worlds/redmist_estate/map.json");
  const map = JSON.parse(readFileSync(path, "utf8"));
  for (const region of map.overworld.regions) {
    for (const room of region.rooms) {
      if (room.id === "gardens") room.name = LONG_ROOM_NAME;
    }
  }
  writeFileSync(path, JSON.stringify(map));
}

function prepareGridMap(dir: string): void {
  const mapPath = join(dir, "worlds/redmist_estate/map.json");
  const map = JSON.parse(readFileSync(mapPath, "utf8"));
  const rows = 8;
  const cols = 3;
  const rooms = [];
  for (let row = 0; row < rows; row += 1) {
    for (let col = 0; col < cols; col += 1) {
      const id = `g_${col}_${row}`;
      const name = ["Left Wing", "Center Hall", "Right Wing"][col] + " " + (row + 1);
      const exits: Record<string, string> = {};
      if (col > 0) exits.west = `g_${col - 1}_${row}`;
      if (col < cols - 1) exits.east = `g_${col + 1}_${row}`;
      if (row > 0) exits.north = `g_${col}_${row - 1}`;
      if (row < rows - 1) exits.south = `g_${col}_${row + 1}`;
      rooms.push({ id, name, description: name, exits, navigation_description: "", items: [], image_path: "" });
    }
  }
  map.overworld.regions = [{ id: "reg_grid", name: "Grid Hall", rooms }];
  writeFileSync(mapPath, JSON.stringify(map));
  const worldPath = join(dir, "worlds/redmist_estate/world.json");
  const world = JSON.parse(readFileSync(worldPath, "utf8"));
  // The map is replaced, and a Game needs the Room of every starting scenario.
  for (const scenario of world.scenarios) scenario.starting_room_id = "g_1_4";
  writeFileSync(worldPath, JSON.stringify(world));
}

/** Conflicting exits and a hidden Room make the layout keep one empty column. */
function prepareEmptyColumnMap(dir: string): void {
  const mapPath = join(dir, "worlds/redmist_estate/map.json");
  const map = JSON.parse(readFileSync(mapPath, "utf8"));
  const room = (id: string, name: string, exits: Record<string, string>, hidden = false) => ({
    id,
    name,
    description: name,
    exits,
    navigation_description: "",
    items: [],
    image_path: "",
    ...(hidden ? { hidden: true } : {}),
  });
  const rooms = [
    room("gap_0", "The Glass Atrium", {}),
    room("gap_1", "The Marble Hall", { west: "gap_0" }),
    room("gap_2", "The Hidden Stair", { east: "gap_4", west: "gap_1" }, true),
    room("gap_3", "The Old Library", { up: "gap_1" }),
    room("gap_4", "The Quiet Study", { east: "gap_1" }),
  ];
  map.overworld.regions = [{ id: "reg_gap", name: "Gap Hall", rooms }];
  writeFileSync(mapPath, JSON.stringify(map));
  const worldPath = join(dir, "worlds/redmist_estate/world.json");
  const world = JSON.parse(readFileSync(worldPath, "utf8"));
  // The map is replaced, and a Game needs the Room of every starting scenario.
  for (const scenario of world.scenarios) scenario.starting_room_id = "gap_0";
  writeFileSync(worldPath, JSON.stringify(world));
}

/** Removing travel_room keeps a highlighted place in the line below the map. */
function removeTravelRooms(dir: string): void {
  const path = join(dir, "worlds/the_pk_girl/map.json");
  const map = JSON.parse(readFileSync(path, "utf8"));
  for (const region of map.overworld.regions) delete region.travel_room;
  writeFileSync(path, JSON.stringify(map));
}

function prepareLongPlace(dir: string): void {
  const path = join(dir, "worlds/the_pk_girl/map.json");
  const map = JSON.parse(readFileSync(path, "utf8"));
  for (const region of map.overworld.regions) {
    if (region.id === "monikas_house") region.name = "A Very Long Place Name That Cannot Fit On One Line";
  }
  writeFileSync(path, JSON.stringify(map));
}

async function openWithGame(page: Page, engine: Engine, worldKey: string, personaKey: string): Promise<void> {
  await createGame(page, engine, worldKey, personaKey);
  await openDashboard(page, engine);
  await expect(page.locator(".room-map-svg").first()).toBeVisible();
}

async function mapShift(page: Page): Promise<{ x: number; y: number }> {
  return page.evaluate(() => {
    const transform = document.querySelector(".room-map-view svg > g")!.getAttribute("transform") ?? "";
    const found = /translate\((-?[\d.]+) (-?[\d.]+)\)/.exec(transform);
    if (!found) throw new Error(`no translate in ${transform}`);
    return { x: Number(found[1]), y: Number(found[2]) };
  });
}

async function mapCentreOffset(page: Page): Promise<{ dx: number; dy: number }> {
  return page.evaluate(() => {
    const view = document.querySelector(".room-map-view")!.getBoundingClientRect();
    const here = document.querySelector(".room-map-svg .room-box-mark.here")!.getBoundingClientRect();
    return {
      dx: Math.abs(here.left + here.width / 2 - (view.left + view.width / 2)),
      dy: Math.abs(here.top + here.height / 2 - (view.top + view.height / 2)),
    };
  });
}

async function mapFitsItsView(page: Page): Promise<void> {
  await expect
    .poll(() =>
      page.evaluate(() => {
        const width = document.querySelector(".room-map-svg")?.getAttribute("width");
        return width === String(document.querySelector(".room-map")!.clientWidth);
      }),
    )
    .toBe(true);
}

// [docs/specs/browser_visual_sidebar.md] SCENARIO: 1
test("the box opens on the Map tab and switches to the Picture tab", needsLayout, async ({ page, launch }) => {
  await openDashboard(page, await launch());

  const mapTab = page.locator('[data-room-tab="map"]');
  const pictureTab = page.locator('[data-room-tab="picture"]');
  await expect(mapTab).toHaveAttribute("aria-selected", "true");
  await expect(pictureTab).toHaveAttribute("aria-selected", "false");
  await expect(page.locator("#room-box-map")).toBeVisible();
  await expect(page.locator("#room-box-picture")).toBeHidden();
  const mapBox = await page.locator(".room-box").boundingBox();

  await pictureTab.click();
  await expect(pictureTab).toHaveAttribute("aria-selected", "true");
  await expect(mapTab).toHaveAttribute("aria-selected", "false");
  await expect(page.locator("#room-box-picture")).toBeVisible();
  await expect(page.locator("#room-box-picture img")).toBeVisible();
  await expect(page.locator("#room-box-map")).toBeHidden();
  const pictureBox = await page.locator(".room-box").boundingBox();
  expect(mapBox).not.toBeNull();
  expect(pictureBox).not.toBeNull();
  expect(Math.abs(mapBox!.width - pictureBox!.width)).toBeLessThan(0.5);
  expect(Math.abs(mapBox!.height - pictureBox!.height)).toBeLessThan(0.5);
});

// [docs/specs/browser_visual_sidebar.md] SCENARIO: 2
test("the box has no tab row when only one tab has content", async ({ page, launch }) => {
  const engine = await launch();
  await openWithGame(page, engine, "the_pk_girl", "jake_calloway");

  await expect(page.locator(".room-box [role=tablist]")).toHaveCount(0);
  await expect(page.locator('[data-room-tab="picture"]')).toHaveCount(0);
  await expect(page.locator("#room-box-map")).toBeVisible();
  await expect(page.locator("#room-box-map .room-map-svg")).toBeVisible();
});

// [docs/specs/browser_visual_sidebar.md] SCENARIO: 3
test("the browser remembers the chosen tab across a reload", async ({ page, launch }) => {
  await openDashboard(page, await launch());

  await page.locator('[data-room-tab="picture"]').click();
  await expect(page.locator('[data-room-tab="picture"]')).toHaveAttribute("aria-selected", "true");
  await page.reload();
  await waitForScreen(page);
  await expect(page.locator('[data-room-tab="picture"]')).toHaveAttribute("aria-selected", "true");
  await expect(page.locator("#room-box-picture")).toBeVisible();
  await expect(page.locator("#room-box-picture img")).toBeVisible();

  await page.locator('[data-room-tab="map"]').click();
  await expect(page.locator('[data-room-tab="map"]')).toHaveAttribute("aria-selected", "true");
  await page.reload();
  await waitForScreen(page);
  await expect(page.locator('[data-room-tab="map"]')).toHaveAttribute("aria-selected", "true");
  await expect(page.locator("#room-box-map")).toBeVisible();
});

// [docs/specs/browser_visual_sidebar.md] SCENARIO: 4
test("the tabs follow the ARIA tab pattern", needsLayout, async ({ page, launch }) => {
  await openDashboard(page, await launch());
  const mapTab = page.locator('[data-room-tab="map"]');
  const pictureTab = page.locator('[data-room-tab="picture"]');
  await expect(page.locator(".room-box [role=tablist]")).toHaveAttribute("aria-orientation", "horizontal");

  await mapTab.focus();
  await page.keyboard.press("ArrowRight");
  await expect(pictureTab).toBeFocused();
  await expect(pictureTab).toHaveAttribute("aria-selected", "true");
  await expect(pictureTab).toHaveAttribute("tabindex", "0");
  await expect(mapTab).toHaveAttribute("tabindex", "-1");
  await expect(page.locator("#room-box-picture")).toBeVisible();

  await page.keyboard.press("ArrowLeft");
  await expect(mapTab).toBeFocused();
  await expect(mapTab).toHaveAttribute("aria-selected", "true");
  await expect(page.locator("#room-box-map")).toBeVisible();

  await page.setViewportSize({ width: 390, height: 844 });
  await expect.poll(() => page.evaluate(() => window.innerWidth)).toBe(390);
  await expect(page.locator(".room-box [role=tablist]")).toHaveAttribute("aria-orientation", "vertical");
  await mapTab.focus();
  await page.keyboard.press("ArrowDown");
  await expect(pictureTab).toBeFocused();
  await expect(pictureTab).toHaveAttribute("aria-selected", "true");
});

// [docs/specs/browser_visual_sidebar.md] SCENARIO: 5
test("a map larger than the box can be dragged with mouse, touch and arrow keys, and a click does nothing", needsLayout, async ({ page, launch }) => {
  const engine = await launch({}, { prepareData: prepareWideChain });
  await openWithGame(page, engine, "redmist_estate", "julian");

  const view = page.locator(".room-map-view[data-drag]");
  await expect(view).toHaveAttribute("data-drag", "x");
  expect(await view.evaluate((element) => getComputedStyle(element).touchAction)).toBe("none");
  const box = (await view.boundingBox())!;
  const start = await mapShift(page);
  expect(start.x).toBeGreaterThan(-1000);

  await page.mouse.click(box.x + box.width / 2, box.y + box.height / 2);
  expect(await mapShift(page)).toEqual(start);

  await page.mouse.move(box.x + box.width / 2, box.y + box.height / 2);
  await page.mouse.down();
  await page.mouse.move(box.x + box.width / 2 + 1000, box.y + box.height / 2);
  await page.mouse.up();
  const rightEdge = await mapShift(page);
  expect(rightEdge.x).toBeGreaterThan(start.x);
  expect(rightEdge.x).toBeLessThanOrEqual(4.5);

  await page.mouse.move(box.x + box.width / 2, box.y + box.height / 2);
  await page.mouse.down();
  await page.mouse.move(box.x + box.width / 2 - 2000, box.y + box.height / 2);
  await page.mouse.up();
  const leftEdge = await mapShift(page);
  expect(leftEdge.x).toBeLessThan(rightEdge.x);

  await view.focus();
  await page.keyboard.press("ArrowLeft");
  const afterLeft = await mapShift(page);
  expect(afterLeft.x).toBeGreaterThan(leftEdge.x);
  await page.keyboard.press("ArrowRight");
  const afterRight = await mapShift(page);
  expect(afterRight.x).toBeLessThan(afterLeft.x);

  await page.keyboard.press("ArrowLeft");
  const beforeTouch = await mapShift(page);
  await view.evaluate(
    (element, points) => {
      const fire = (type: string, x: number, y: number) =>
        element.dispatchEvent(
          new PointerEvent(type, {
            pointerId: 77,
            pointerType: "touch",
            isPrimary: true,
            button: 0,
            buttons: type === "pointerup" ? 0 : 1,
            clientX: x,
            clientY: y,
            bubbles: true,
            cancelable: true,
          }),
        );
      fire("pointerdown", points.x, points.y);
      fire("pointermove", points.x - 30, points.y);
      fire("pointerup", points.x - 30, points.y);
    },
    { x: box.x + box.width / 2, y: box.y + box.height / 2 },
  );
  const afterTouch = await mapShift(page);
  expect(afterTouch.x).toBeLessThan(beforeTouch.x);

  await page.keyboard.press("ArrowLeft");
  const beforeRealTouch = await mapShift(page);
  const cdp = await page.context().newCDPSession(page);
  await cdp.send("Emulation.setTouchEmulationEnabled", { enabled: true });
  const at = { x: box.x + box.width / 2, y: box.y + box.height / 2 };
  await cdp.send("Input.dispatchTouchEvent", { type: "touchStart", touchPoints: [at] });
  for (const offset of [10, 20, 30]) {
    await cdp.send("Input.dispatchTouchEvent", { type: "touchMove", touchPoints: [{ x: at.x - offset, y: at.y }] });
  }
  await cdp.send("Input.dispatchTouchEvent", { type: "touchEnd", touchPoints: [] });
  await expect.poll(async () => (await mapShift(page)).x).toBeLessThan(beforeRealTouch.x);
});

// [docs/specs/browser_visual_sidebar.md] SCENARIO: 6
test("the map opens centred on the current Room and centres again after a move", needsLayout, async ({ page, launch }) => {
  const engine = await launch({ narration: [{ text: "You walk east." }], quantifier: [{ text: `{"characters_present":[],"movement":{"destination":"Room Four"}}` }] }, { prepareData: prepareWideChain });
  await openWithGame(page, engine, "redmist_estate", "julian");

  const before = await mapCentreOffset(page);
  expect(before.dx).toBeLessThan(1.5);
  expect(before.dy).toBeLessThan(1.5);

  await sendAction(page, "go east");
  await expect(page.locator(".room-map-room[data-here]")).toHaveAttribute("data-room-id", "r4");
  await expect.poll(async () => (await mapCentreOffset(page)).dx).toBeLessThan(1.5);
  const after = await mapCentreOffset(page);
  expect(after.dy).toBeLessThan(1.5);
});

// [docs/specs/browser_visual_sidebar.md] SCENARIO: 7
test("the map position survives a screen load and a tab switch", needsLayout, async ({ page, launch }) => {
  const engine = await launch({}, { prepareData: prepareWideChain });
  await slowTheTimer(page);
  await openWithGame(page, engine, "redmist_estate", "julian");

  const view = page.locator(".room-map-view[data-drag]");
  const box = (await view.boundingBox())!;
  await page.mouse.move(box.x + box.width / 2, box.y + box.height / 2);
  await page.mouse.down();
  await page.mouse.move(box.x + box.width / 2 + 50, box.y + box.height / 2);
  await page.mouse.up();
  const dragged = await mapShift(page);

  await bumpRevision(page, engine);
  await askNow(page);
  await expect.poll(() => mapShift(page)).toEqual(dragged);

  await page.locator('[data-room-tab="picture"]').click();
  await expect(page.locator("#room-box-picture")).toBeVisible();
  await page.locator('[data-room-tab="map"]').click();
  await expect(page.locator(".room-map-view")).toBeVisible();
  await expect.poll(() => mapShift(page)).toEqual(dragged);
});

// [docs/specs/browser_visual_sidebar.md] SCENARIO: 8
test("a move and a swipe switch show the active Swipe's Room map", async ({ page, launch }) => {
  const engine = await launch({
    narration: [{ text: "You step into the store." }, { text: "You stay outside." }],
    quantifier: [
      { text: `{"characters_present":[],"movement":{"destination":"womens_clothing"}}` },
      { text: `{"characters_present":[],"movement":{"destination":null}}` },
    ],
  });
  await openWithGame(page, engine, "the_pk_girl", "jake_calloway");

  await expect(page.locator(".room-map-room[data-here]")).toHaveAttribute("data-room-id", "mall_front");
  await sendAction(page, "go into the store");
  await expect(page.locator(".room-map-room[data-here]")).toHaveAttribute("data-room-id", "womens_clothing");
  await expect(page.locator(".room-map-room[data-room-id='mall_front']")).toHaveCount(1);

  await page.locator("#story-log .swipe-btn[title='Retry']").click();
  await expect(page.locator("#story-log .swipe-counter")).toHaveText("2 / 2");
  await expect(page.locator(".room-map-room[data-here]")).toHaveAttribute("data-room-id", "mall_front");
  await expect(page.locator(".room-map-room[data-room-id='womens_clothing']")).toHaveCount(0);

  await page.locator("#story-log .swipe-btn[title='Previous swipe']").click();
  await expect(page.locator("#story-log .swipe-counter")).toHaveText("1 / 2");
  await expect(page.locator(".room-map-room[data-here]")).toHaveAttribute("data-room-id", "womens_clothing");
  await expect(page.locator(".room-map-room[data-room-id='mall_front']")).toHaveCount(1);
});

// [docs/specs/browser_visual_sidebar.md] SCENARIO: 9
test("a current Objective highlights its place, and a long line of places wraps without covering a Room", needsLayout, async ({ page, launch }) => {
  const engine = await launch({}, { prepareData: preparePkGirlLongPlaceLine });
  await openWithGame(page, engine, "the_pk_girl", "jake_calloway");

  await expect(page.locator(".room-map-room[data-room-id='mall_front']")).toHaveAttribute("data-highlight", "");
  await expect(page.locator(".room-map-room[data-room-id='mall_center']")).not.toHaveAttribute("data-highlight", "");
  await expect(page.locator(".room-map-say")).toContainText("The story points to Parking Lot and Langston Bridge.");
  await expect(page.locator(".room-map-room[data-room-id='mall_front']")).toContainText("the story points here");
  await expect(page.locator(".room-map-svg .room-box-mark.highlight")).toHaveCount(2);

  const also = page.locator(".room-map-also");
  await expect(page.locator(".room-map-title")).toHaveText("Majesty Mall");
  await expect(also).toContainText("Other places: ");
  await expect(also).not.toContainText("Next:");
  await expect(also).not.toContainText("Langston Bridge");
  await expect(also.locator(".room-map-place")).toHaveCount(6);

  const geometry = await page.evaluate(() => {
    const also = document.querySelector(".room-map-also")!.getBoundingClientRect();
    const view = document.querySelector(".room-map-view")!.getBoundingClientRect();
    const root = document.querySelector(".room-map")!.getBoundingClientRect();
    return { height: also.height, above: also.top >= view.bottom - 0.5, inside: also.bottom <= root.bottom + 0.5 };
  });
  expect(geometry.height).toBeGreaterThan(28);
  expect(geometry.above).toBe(true);
  expect(geometry.inside).toBe(true);
});

// [docs/specs/browser_visual_sidebar.md] SCENARIO: 10
test("the portraits are at most 150 px in two columns, smaller only when height runs out", needsLayout, async ({ page, launch }) => {
  await openDashboard(page, await launch());
  const one = await page.locator(".character-portrait").first().boundingBox();
  expect(one).not.toBeNull();
  expect(one!.width).toBeLessThanOrEqual(150.5);

  const engine = await launch({}, { prepareData: prepareFourCharacters });
  const second = await page.context().newPage();
  await openDashboard(second, engine);
  await expect(second.locator(".character-portrait")).toHaveCount(4);
  const four = await second.locator(".character-portrait").evaluateAll((all) =>
    all.map((element) => {
      const box = element.getBoundingClientRect();
      return { left: box.left, top: box.top, width: box.width };
    }),
  );
  expect(four[0].width).toBeLessThanOrEqual(150.5);
  expect(four[0].width).toBeLessThan(one!.width);
  expect(Math.abs(four[0].top - four[1].top)).toBeLessThan(0.5);
  expect(four[1].left).toBeGreaterThan(four[0].left + four[0].width);
  expect(four[2].top).toBeGreaterThan(four[0].top);

  await second.setViewportSize({ width: 390, height: 844 });
  await expect.poll(() => second.evaluate(() => window.innerWidth)).toBe(390);
  const phone = await second.locator(".character-portrait").first().boundingBox();
  expect(phone!.width).toBeLessThanOrEqual(96.5);
  expect(phone!.width).toBeLessThan(60.5);
  const smallLabel = await second.locator(".character-portrait .image-label").first().evaluate((label) => {
    const style = getComputedStyle(label);
    const box = label.getBoundingClientRect();
    return {
      fontSize: parseFloat(style.fontSize),
      paddingTop: parseFloat(style.paddingTop),
      paddingBottom: parseFloat(style.paddingBottom),
      height: box.height,
    };
  });
  expect(smallLabel.fontSize).toBeLessThan(12);
  expect(smallLabel.paddingTop).toBeLessThan(8);
  expect(smallLabel.paddingBottom).toBeLessThan(3);
  expect(smallLabel.height).toBeLessThan(phone!.height * 0.5);

  await second.setViewportSize({ width: 1280, height: 501 });
  await expect.poll(() => second.evaluate(() => window.innerHeight)).toBe(501);
  expect((await second.locator(".character-portrait").first().boundingBox())!.width).toBeGreaterThanOrEqual(47.5);
  await second.close();
});

// [docs/specs/browser_visual_sidebar.md] SCENARIO: 11
test("on a phone the box sits beside the portraits with the tabs at the left edge", needsLayout, async ({ page, launch }) => {
  await openDashboard(page, await launch());
  await page.setViewportSize({ width: 390, height: 844 });
  await expect.poll(() => page.evaluate(() => window.innerWidth)).toBe(390);
  await mapFitsItsView(page);

  const look = await page.evaluate(() => {
    const log = document.getElementById("story-log")!.getBoundingClientRect();
    const sidebar = document.querySelector(".visual-sidebar")!.getBoundingClientRect();
    const box = document.querySelector(".room-box")!.getBoundingClientRect();
    const tabs = document.querySelector(".room-box-tabs")!.getBoundingClientRect();
    const portraits = document.querySelector(".character-portraits")!.getBoundingClientRect();
    const tabStyle = getComputedStyle(document.querySelector(".room-box-tabs")!);
    const labels = Array.from(document.querySelectorAll(".room-map-svg text")).map((text) =>
      Number(text.getAttribute("font-size")),
    );
    return {
      storyAbove: log.bottom <= sidebar.top + 0.5,
      sidebarHeight: sidebar.height,
      beside: box.right <= portraits.left + 0.5,
      bandWidth: sidebar.width,
      tabsLeft: tabs.left - box.left,
      tabsTall: Math.abs(tabs.height - box.height),
      panelLeft: document.querySelector("#room-box-map")!.getBoundingClientRect().left,
      tabsRight: tabs.right,
      tabDirection: tabStyle.flexDirection,
      labels,
      overflow: document.documentElement.scrollWidth - window.innerWidth,
      portrait: document.querySelector(".character-portrait")!.getBoundingClientRect().width,
    };
  });
  expect(look.storyAbove).toBe(true);
  expect(Math.abs(look.sidebarHeight - 162)).toBeLessThan(1.5);
  expect(look.beside).toBe(true);
  expect(look.bandWidth).toBeLessThanOrEqual(390.5);
  expect(look.tabsLeft).toBeLessThanOrEqual(2);
  expect(look.tabsTall).toBeLessThanOrEqual(1.5);
  expect(look.panelLeft).toBeGreaterThanOrEqual(look.tabsRight - 0.5);
  expect(look.tabDirection).toBe("column");
  expect(await page.locator(".room-box [role=tablist]").getAttribute("aria-orientation")).toBe("vertical");
  expect(look.labels.length).toBeGreaterThan(0);
  for (const size of look.labels) expect(size).toBeGreaterThanOrEqual(13);
  expect(look.overflow).toBeLessThanOrEqual(0);
  expect(look.portrait).toBeLessThanOrEqual(96.5);
});

// [docs/specs/browser_visual_sidebar.md] SCENARIO: 12
test("the Room map labels are 14 px on a desktop and at least 13 px on a phone, inside their boxes", needsLayout, async ({ page, launch }) => {
  const engine = await launch();
  await openWithGame(page, engine, "redmist_estate", "julian");
  const labelLook = () =>
    page.evaluate(() => {
      const svg = document.querySelector(".room-map-svg")!;
      const rooms = Array.from(svg.querySelectorAll(".room-box-mark"));
      const labels = Array.from(svg.querySelectorAll("text"));
      return labels.map((text, index) => {
        const box = rooms[index] as SVGGraphicsElement;
        const b = box.getBBox();
        const t = text.getBBox();
        return {
          size: Number(getComputedStyle(text).fontSize.replace("px", "")),
          attr: Number(text.getAttribute("font-size")),
          inside: t.x >= b.x - 0.5 && t.x + t.width <= b.x + b.width + 0.5,
        };
      });
    });
  const desktop = await labelLook();
  expect(desktop.length).toBeGreaterThan(5);
  for (const label of desktop) {
    expect(label.attr).toBe(14);
    expect(label.size).toBeCloseTo(14, 1);
    expect(label.inside).toBe(true);
  }
  await page.setViewportSize({ width: 390, height: 844 });
  await expect.poll(() => page.evaluate(() => window.innerWidth)).toBe(390);
  await mapFitsItsView(page);
  const phone = await labelLook();
  for (const label of phone) {
    expect(label.attr).toBeGreaterThanOrEqual(13);
    expect(label.inside).toBe(true);
  }
});

// [docs/specs/browser_visual_sidebar.md] SCENARIO: 13
test("without the map script the box shows the Room list and the places line", needsLayout, async ({ page, launch }) => {
  await page.route("**/assets/dashboard-room-map.js", (route) => route.abort());
  const engine = await launch({}, { prepareData: preparePkGirlAllOpen });
  await createGame(page, engine, "the_pk_girl", "jake_calloway");
  await openDashboard(page, engine);

  await expect(page.locator(".room-map-svg")).toHaveCount(0);
  await expect(page.locator(".room-map-view")).toBeHidden();
  await expect(page.locator(".room-map-rooms")).toBeVisible();
  await expect(page.locator(".room-map-room[data-here]")).toContainText("Center");
  await expect(page.locator(".room-map-also")).toBeVisible();
  await expect(page.locator(".room-map-rooms")).toContainText("Langston Bridge");
  await expect(page.locator(".room-map-say")).toBeAttached();
});

// [docs/specs/browser_visual_sidebar.md] SCENARIO: 14
test("a refresh that brings a Room without a picture shows the map with no tab row", needsLayout, async ({ page, launch }) => {
  const engine = await launch(
    {
      narration: [{ text: "You go inside." }],
      quantifier: [{ text: `{"characters_present":[],"movement":{"destination":"courtyard"}}` }],
    },
    { prepareData: prepareNoPictureAfterMove },
  );
  await openWithGame(page, engine, "redmist_estate", "julian");

  await page.locator('[data-room-tab="picture"]').click();
  await expect(page.locator('[data-room-tab="picture"]')).toHaveAttribute("aria-selected", "true");
  await sendAction(page, "go inside");
  await expect(page.locator(".room-map-room[data-here]")).toHaveAttribute("data-room-id", "courtyard");

  await expect(page.locator(".room-box [role=tablist]")).toHaveCount(0);
  await expect(page.locator("#room-box-map")).toBeVisible();
  await expect(page.locator("#room-box-map .room-map-svg")).toBeVisible();
});

// [docs/specs/browser_visual_sidebar.md] SCENARIO: 15
test("the chosen tab survives a screen load when localStorage is blocked", needsLayout, async ({ page, launch }) => {
  await page.addInitScript(() => {
    Storage.prototype.getItem = () => {
      throw new DOMException("blocked", "SecurityError");
    };
    Storage.prototype.setItem = () => {
      throw new DOMException("blocked", "SecurityError");
    };
  });
  const engine = await launch();
  await slowTheTimer(page);
  await openDashboard(page, engine);

  await page.locator('[data-room-tab="picture"]').click();
  await expect(page.locator('[data-room-tab="picture"]')).toHaveAttribute("aria-selected", "true");
  const before = await page.evaluate(() => document.documentElement.dataset.revision);
  await bumpRevision(page, engine);
  await askNow(page);
  await expect.poll(() => page.evaluate(() => document.documentElement.dataset.revision)).not.toBe(before);
  await expect(page.locator('[data-room-tab="picture"]')).toHaveAttribute("aria-selected", "true");
  await expect(page.locator("#room-box-picture")).toBeVisible();
});

// [docs/specs/browser_visual_sidebar.md] SCENARIO: 16
test("the map position belongs to the Game and the Room, and a Reset centres again", needsLayout, async ({ page, launch }) => {
  const engine = await launch({}, { prepareData: prepareWideChain });
  await slowTheTimer(page);
  await openWithGame(page, engine, "redmist_estate", "julian");

  const dragAway = async () => {
    const view = page.locator(".room-map-view[data-drag]");
    const box = (await view.boundingBox())!;
    await page.mouse.move(box.x + box.width / 2, box.y + box.height / 2);
    await page.mouse.down();
    await page.mouse.move(box.x + box.width / 2 + 50, box.y + box.height / 2);
    await page.mouse.up();
    return mapShift(page);
  };

  const firstGame = await gameOf(page);
  await dragAway();
  expect((await mapCentreOffset(page)).dx).toBeGreaterThan(1);

  const secondGame = await createGame(page, engine, "redmist_estate", "julian");
  expect(secondGame).not.toBe("");
  expect(secondGame).not.toBe(firstGame);
  await askNow(page);
  await page.locator('[data-tab="games"]').click();
  await page.locator(`.games-list button[hx-post="/games/${secondGame}/switch"]`).click();
  await expect.poll(() => gameOf(page)).toBe(secondGame);
  await page.locator('[data-tab="game"]').click();
  await expect.poll(async () => (await mapCentreOffset(page)).dx).toBeLessThan(1.5);

  await dragAway();
  expect((await mapCentreOffset(page)).dx).toBeGreaterThan(1);
  await page.locator('[data-tab="games"]').click();
  page.once("dialog", (dialog) => dialog.accept());
  await page.locator(".game-item.active .btn-reset-small").click();
  await expect.poll(() => gameOf(page)).not.toBe(secondGame);
  await page.locator('[data-tab="game"]').click();
  await expect.poll(async () => (await mapCentreOffset(page)).dx).toBeLessThan(1.5);
});

// [docs/specs/browser_visual_sidebar.md] SCENARIO: 17
test("a screen load during a mouse or touch drag keeps the drag", needsLayout, async ({ page, launch }) => {
  const engine = await launch({}, { prepareData: prepareWideChain });
  await slowTheTimer(page);
  await openWithGame(page, engine, "redmist_estate", "julian");

  const view = page.locator(".room-map-view[data-drag]");
  const box = (await view.boundingBox())!;
  await page.evaluate(() => {
    (window as unknown as { __mapView?: Element }).__mapView = document.querySelector(".room-map-view")!;
  });

  await page.mouse.move(box.x + box.width / 2, box.y + box.height / 2);
  await page.mouse.down();
  await page.mouse.move(box.x + box.width / 2 + 25, box.y + box.height / 2);
  const mouseBefore = await mapShift(page);
  const mouseRev = await page.evaluate(() => document.documentElement.dataset.revision);
  await bumpRevision(page, engine);
  await askNow(page);
  await expect.poll(() => page.evaluate(() => document.documentElement.dataset.revision)).not.toBe(mouseRev);
  expect(await page.evaluate(() => (window as unknown as { __mapView?: Element }).__mapView === document.querySelector(".room-map-view"))).toBe(true);
  await page.mouse.move(box.x + box.width / 2 + 85, box.y + box.height / 2);
  expect((await mapShift(page)).x).toBeGreaterThan(mouseBefore.x + 5);
  await page.mouse.up();

  const cdp = await page.context().newCDPSession(page);
  await cdp.send("Emulation.setTouchEmulationEnabled", { enabled: true });
  const at = { x: box.x + box.width / 2, y: box.y + box.height / 2 };
  await cdp.send("Input.dispatchTouchEvent", { type: "touchStart", touchPoints: [at] });
  await cdp.send("Input.dispatchTouchEvent", { type: "touchMove", touchPoints: [{ x: at.x - 20, y: at.y }] });
  const touchBefore = await mapShift(page);
  const touchRev = await page.evaluate(() => document.documentElement.dataset.revision);
  await bumpRevision(page, engine);
  await askNow(page);
  await expect.poll(() => page.evaluate(() => document.documentElement.dataset.revision)).not.toBe(touchRev);
  expect(await page.evaluate(() => (window as unknown as { __mapView?: Element }).__mapView === document.querySelector(".room-map-view"))).toBe(true);
  await cdp.send("Input.dispatchTouchEvent", { type: "touchMove", touchPoints: [{ x: at.x - 70, y: at.y }] });
  await expect.poll(async () => (await mapShift(page)).x).toBeLessThan(touchBefore.x - 5);
  await cdp.send("Input.dispatchTouchEvent", { type: "touchEnd", touchPoints: [] });
});

// [docs/specs/browser_visual_sidebar.md] SCENARIO: 18
test("long Room names wrap inside the view, rows grow, and The PK Girl names stay on one line", needsLayout, async ({ page, launch }) => {
  const longLabels = () =>
    page.evaluate(() => {
      const svg = document.querySelector(".room-map-svg")!;
      const view = document.querySelector(".room-map-view")!.getBoundingClientRect();
      const rects = Array.from(svg.querySelectorAll(".room-box-mark")) as SVGGraphicsElement[];
      const texts = Array.from(svg.querySelectorAll("text")) as SVGTextElement[];
      const rows = new Map<number, number[]>();
      const labels = texts.map((text, index) => {
        const box = rects[index].getBBox();
        const b = text.getBBox();
        const lines = Array.from(text.querySelectorAll("tspan")).map((span) => {
          const spanBox = (span as SVGGraphicsElement).getBBox();
          return { text: span.textContent ?? "", width: spanBox.width };
        });
        const row = Math.round(box.y);
        if (!rows.has(row)) rows.set(row, []);
        rows.get(row)!.push(box.height);
        return {
          joined: lines.map((line) => line.text).join(" "),
          lines,
          size: Number(text.getAttribute("font-size")),
          boxWidth: box.width,
          inside: b.x >= box.x - 0.5 && b.x + b.width <= box.x + box.width + 0.5 && b.y >= box.y - 0.5 && b.y + b.height <= box.y + box.height + 0.5,
          row,
          rowHeight: box.height,
        };
      });
      return {
        viewWidth: view.width,
        labels,
        rowHeights: Array.from(rows.entries()).map(([row, heights]) => ({ row, height: Math.max(...heights) })),
      };
    });

  const longEngine = await launch({}, { prepareData: prepareLongRoomName });
  await openWithGame(page, longEngine, "redmist_estate", "julian");
  for (const viewport of [{ width: 1280, height: 800 }, { width: 390, height: 844 }]) {
    await page.setViewportSize(viewport);
    await expect.poll(() => page.evaluate(() => window.innerWidth)).toBe(viewport.width);
    await mapFitsItsView(page);
    const look = await longLabels();
    const long = look.labels.find((label) => label.joined === LONG_ROOM_NAME);
    expect(long, `long Room label at ${viewport.width}`).toBeTruthy();
    expect(long!.lines.length).toBeGreaterThan(1);
    const limit = (130 * long!.size) / 14 + 1;
    for (const line of long!.lines) expect(line.width).toBeLessThanOrEqual(limit);
    for (const label of look.labels) {
      expect(label.inside, `${label.joined} at ${viewport.width}`).toBe(true);
      expect(label.boxWidth).toBeLessThanOrEqual(look.viewWidth + 0.5);
    }
    const oneLine = look.labels.filter((label) => label.lines.length === 1).map((label) => label.rowHeight);
    expect(Math.max(...oneLine) - Math.min(...oneLine)).toBeLessThan(0.5);
    const tallest = look.rowHeights.find((row) => row.row === long!.row)!.height;
    const others = look.rowHeights.filter((row) => row.row !== long!.row).map((row) => row.height);
    expect(others.length).toBeGreaterThan(0);
    expect(tallest).toBeGreaterThan(Math.max(...others) + 5);
  }

  const pkEngine = await launch({}, { prepareData: preparePkGirlAllOpen });
  await openWithGame(page, pkEngine, "the_pk_girl", "jake_calloway");
  await page.setViewportSize({ width: 1280, height: 800 });
  await expect.poll(() => page.evaluate(() => window.innerWidth)).toBe(1280);
  const pk = await page.evaluate(() => {
    const names = Array.from(document.querySelectorAll(".room-map-room .room-map-label")).map((el) => el.textContent ?? "");
    const texts = Array.from(document.querySelectorAll(".room-map-svg text"));
    const ice = names.indexOf("Ice Cream Parlor");
    return { ice, lines: ice < 0 ? -1 : texts[ice].querySelectorAll("tspan").length, text: ice < 0 ? "" : texts[ice].textContent };
  });
  expect(pk.ice).toBeGreaterThanOrEqual(0);
  expect(pk.lines).toBe(1);
  expect(pk.text).toBe("Ice Cream Parlor");

  const securityEngine = await launch({}, { prepareData: preparePkGirlSecurityCheck });
  const securityPage = await page.context().newPage();
  await openWithGame(securityPage, securityEngine, "the_pk_girl", "jake_calloway");
  const security = await securityPage.evaluate(() => {
    const names = Array.from(document.querySelectorAll(".room-map-room .room-map-label")).map((el) => el.textContent ?? "");
    const texts = Array.from(document.querySelectorAll(".room-map-svg text"));
    const index = names.indexOf("Side Room");
    return { index, lines: index < 0 ? -1 : texts[index].querySelectorAll("tspan").length, text: index < 0 ? "" : texts[index].textContent };
  });
  expect(security.index).toBeGreaterThanOrEqual(0);
  expect(security.lines).toBe(1);
  expect(security.text).toBe("Side Room");
  await securityPage.close();
});

// [docs/specs/browser_visual_sidebar.md] SCENARIO: 19
test("the places line wraps a long place name and scrolls within two rows on a phone", needsLayout, async ({ page, launch }) => {
  const engine = await launch(
    {},
    {
      prepareData: (dir) => {
        preparePkGirlAllOpen(dir);
        prepareLongPlace(dir);
        removeTravelRooms(dir);
      },
    },
  );
  await openWithGame(page, engine, "the_pk_girl", "jake_calloway");
  await page.setViewportSize({ width: 1280, height: 800 });
  await expect.poll(() => page.evaluate(() => window.innerWidth)).toBe(1280);
  const longName = "A Very Long Place Name That Cannot Fit On One Line";
  const desktop = await page.evaluate((name) => {
    const also = document.querySelector(".room-map-also")!;
    const place = Array.from(also.querySelectorAll(".room-map-place")).find((el) => el.textContent === name)!;
    const box = also.getBoundingClientRect();
    return {
      overflow: also.scrollWidth - also.clientWidth,
      lines: place.getClientRects().length,
      right: place.getBoundingClientRect().right - box.right,
      height: place.getBoundingClientRect().height,
    };
  }, longName);
  expect(desktop.overflow).toBeLessThanOrEqual(1);
  expect(desktop.right).toBeLessThanOrEqual(1);
  expect(desktop.lines > 1 || desktop.height > 20).toBe(true);

  await page.setViewportSize({ width: 390, height: 844 });
  await expect.poll(() => page.evaluate(() => window.innerWidth)).toBe(390);
  await mapFitsItsView(page);
  const phone = await page.evaluate(() => {
    const also = document.querySelector(".room-map-also")!;
    const view = document.querySelector(".room-map-view")!.getBoundingClientRect();
    const root = document.querySelector(".room-map")!.getBoundingClientRect();
    const style = getComputedStyle(also);
    const box = also.getBoundingClientRect();
    const first = also.querySelector(".room-map-place")!;
    return {
      clientHeight: also.clientHeight,
      scrollHeight: also.scrollHeight,
      overflowY: style.overflowY,
      lineHeight: parseFloat(style.lineHeight) || 14,
      scrollWidth: also.scrollWidth,
      clientWidth: also.clientWidth,
      above: box.top >= view.bottom - 0.5,
      inside: box.bottom <= root.bottom + 0.5,
      firstHighlighted: first.classList.contains("room-map-place-highlight"),
    };
  });
  expect(phone.scrollHeight).toBeGreaterThan(phone.clientHeight);
  expect(phone.clientHeight).toBeLessThanOrEqual(phone.lineHeight * 2 + 6);
  expect(["auto", "scroll"]).toContain(phone.overflowY);
  expect(phone.scrollWidth).toBeLessThanOrEqual(phone.clientWidth + 1);
  expect(phone.above).toBe(true);
  expect(phone.inside).toBe(true);
  expect(phone.firstHighlighted).toBe(true);
});

// [docs/specs/browser_visual_sidebar.md] SCENARIO: 20
test("a phone on its side keeps room for the story, the map and the portraits", needsLayout, async ({ page, launch }) => {
  await openDashboard(page, await launch());
  for (const width of [812, 667]) {
    await page.setViewportSize({ width, height: 375 });
    await expect.poll(() => page.evaluate(() => window.innerWidth)).toBe(width);
    await mapFitsItsView(page);
    const look = await page.evaluate(() => {
      const height = (selector: string) => document.querySelector(selector)!.getBoundingClientRect().height;
      const here = document.querySelector(".room-map-svg .room-box-mark.here")!.getBoundingClientRect();
      const view = document.querySelector(".room-map-view")!.getBoundingClientRect();
      return {
        story: height("#story-log"),
        portrait: height(".character-portrait"),
        hereInView: here.top >= view.top - 1 && here.bottom <= view.bottom + 1,
        overflow: document.documentElement.scrollWidth - window.innerWidth,
      };
    });
    expect(look.story, `story at ${width}`).toBeGreaterThan(100);
    expect(look.portrait, `portrait at ${width}`).toBeGreaterThan(48);
    expect(look.hereInView, `current Room at ${width}`).toBe(true);
    expect(look.overflow).toBeLessThanOrEqual(0);
  }
});

// [docs/specs/browser_visual_sidebar.md] SCENARIO: 21
test("a touch drags a map that is taller than its box up and down on a phone", needsLayout, async ({ page, launch }) => {
  const engine = await launch({}, { prepareData: prepareGridMap });
  await openWithGame(page, engine, "redmist_estate", "julian");
  await page.setViewportSize({ width: 390, height: 844 });
  await expect.poll(() => page.evaluate(() => window.innerWidth)).toBe(390);
  await mapFitsItsView(page);
  const view = page.locator(".room-map-view[data-drag]");
  await expect(view).toHaveAttribute("data-drag", /both|y/);

  const box = (await view.boundingBox())!;
  const at = { x: box.x + box.width / 2, y: box.y + box.height / 2 };
  const cdp = await page.context().newCDPSession(page);
  await cdp.send("Emulation.setTouchEmulationEnabled", { enabled: true });
  const drag = async (distance: number) => {
    await cdp.send("Input.dispatchTouchEvent", { type: "touchStart", touchPoints: [at] });
    for (const part of [0.25, 0.5, 1]) {
      await cdp.send("Input.dispatchTouchEvent", { type: "touchMove", touchPoints: [{ x: at.x, y: at.y + distance * part }] });
    }
    await cdp.send("Input.dispatchTouchEvent", { type: "touchEnd", touchPoints: [] });
    return (await mapShift(page)).y;
  };
  const down = await drag(200);
  const up = await drag(-60);
  expect(up).toBeLessThan(down - 20);
  expect(await drag(200)).toBe(down);
});

// [docs/specs/browser_visual_sidebar.md] SCENARIO: 22
test("a move during a drag ends the drag and centres the map on the new Room", needsLayout, async ({ page, launch }) => {
  const engine = await launch(
    { narration: [{ text: "You walk east." }], quantifier: [{ text: `{"characters_present":[],"movement":{"destination":"Room Four"}}` }] },
    { prepareData: prepareWideChain },
  );
  await openWithGame(page, engine, "redmist_estate", "julian");
  const box = (await page.locator(".room-map-view[data-drag]").boundingBox())!;
  const at = { x: box.x + box.width / 2, y: box.y + box.height / 2 };
  await page.mouse.move(at.x, at.y);
  await page.mouse.down();
  await page.mouse.move(at.x + 30, at.y);
  await sendAction(page, "go east");
  await expect(page.locator(".room-map-room[data-here]")).toHaveAttribute("data-room-id", "r4");
  await expect.poll(async () => (await mapCentreOffset(page)).dx).toBeLessThan(1.5);
  await page.mouse.move(at.x + 60, at.y);
  expect((await mapCentreOffset(page)).dx).toBeLessThan(1.5);
  await page.mouse.up();
});

// [docs/specs/browser_visual_sidebar.md] SCENARIO: 23
test("the map keeps the keyboard focus across a screen load", needsLayout, async ({ page, launch }) => {
  const engine = await launch({}, { prepareData: prepareWideChain });
  await slowTheTimer(page);
  await openWithGame(page, engine, "redmist_estate", "julian");
  const view = page.locator(".room-map-view[data-drag]");
  await view.focus();
  const revision = await page.evaluate(() => document.documentElement.dataset.revision);
  await bumpRevision(page, engine);
  await askNow(page);
  await expect.poll(() => page.evaluate(() => document.documentElement.dataset.revision)).not.toBe(revision);
  await expect(view).toBeFocused();
});

// [docs/specs/browser_visual_sidebar.md] SCENARIO: 24
test("arrows lead from the current Room to the next area, which is an exit of the map", needsLayout, async ({ page, launch }) => {
  const engine = await launch({}, { prepareData: preparePkGirlAllOpen });
  await openWithGame(page, engine, "the_pk_girl", "jake_calloway");
  await mapFitsItsView(page);

  const drawn = await page.evaluate(() => {
    const boxes: Record<string, DOMRect> = {};
    const marks = Array.from(document.querySelectorAll(".room-map-svg .room-box-mark"));
    document.querySelectorAll<HTMLElement>(".room-map-room").forEach((room, i) => {
      boxes[room.dataset.roomId!] = marks[i].getBoundingClientRect();
    });
    const heads = Array.from(document.querySelectorAll(".room-map-route-head")).map((el) => el.getBoundingClientRect());
    return {
      heads,
      center: boxes["mall_center"],
      lot: boxes["mall_front"],
      bridge: boxes["roadside"],
      dashed: Array.from(document.querySelectorAll(".room-map-route-line")).map((el) => getComputedStyle(el).strokeDasharray !== "none"),
    };
  });
  expect(drawn.bridge.right).toBeLessThan(drawn.lot.left);
  expect(Math.abs(drawn.bridge.top - drawn.lot.top)).toBeLessThan(2);
  expect(drawn.heads).toHaveLength(2);
  expect(drawn.dashed).toEqual([false, true]);
  const [down, west] = drawn.heads;
  expect(Math.abs(down.bottom - drawn.lot.top)).toBeLessThan(2);
  expect(down.top).toBeGreaterThanOrEqual(drawn.center.bottom - 1);
  expect(Math.abs(west.left - drawn.bridge.right)).toBeLessThan(2);
  expect(west.right).toBeLessThanOrEqual(drawn.lot.left + 1);
});

// [docs/specs/browser_visual_sidebar.md] SCENARIO: 25
test("an empty column between Room columns is narrower than a Room", needsLayout, async ({ page, launch }) => {
  const engine = await launch({}, { prepareData: prepareEmptyColumnMap });
  await openWithGame(page, engine, "redmist_estate", "julian");

  const geometry = await page.evaluate(() => {
    const rooms = Array.from(document.querySelectorAll<HTMLElement>(".room-map-room"));
    const marks = Array.from(document.querySelectorAll<SVGGraphicsElement>(".room-map-svg .room-box-mark"));
    const columns = new Map<number, { x: number; width: number }>();
    rooms.forEach((room, index) => {
      const mark = marks[index];
      columns.set(Number(room.dataset.column), {
        x: Number(mark.getAttribute("x")),
        width: Number(mark.getAttribute("width")),
      });
    });
    const minCol = Math.min(...columns.keys());
    const maxCol = Math.max(...columns.keys());
    const empty: number[] = [];
    for (let col = minCol; col <= maxCol; col += 1) {
      if (!columns.has(col)) empty.push(col);
    }
    const emptyCount = empty.length;
    if (emptyCount !== 1) throw new Error(`expected one empty column, got ${emptyCount}`);
    const emptyCol = empty[0];
    const left = columns.get(emptyCol - 1);
    const right = columns.get(emptyCol + 1);
    if (!left || !right) throw new Error(`empty column ${emptyCol} has no occupied neighbours`);
    let adjacent: [number, number] | null = null;
    for (let col = minCol; col < maxCol; col += 1) {
      if (columns.has(col) && columns.has(col + 1)) {
        adjacent = [col, col + 1];
        break;
      }
    }
    if (!adjacent) throw new Error("no adjacent occupied columns to measure the gap");
    const a = columns.get(adjacent[0])!;
    const b = columns.get(adjacent[1])!;
    const gap = b.x - (a.x + a.width);
    return {
      emptyCount,
      gap,
      emptyWidth: right.x - (left.x + left.width) - 2 * gap,
      roomWidths: Array.from(columns.values()).map((column) => column.width),
    };
  });

  expect(geometry.emptyCount).toBe(1);
  expect(geometry.gap).toBeGreaterThan(0);
  expect(geometry.emptyWidth).toBeGreaterThan(geometry.gap);
  expect(geometry.emptyWidth).toBeLessThan(Math.min(...geometry.roomWidths) - 1);
});

// [docs/specs/browser_visual_sidebar.md] SCENARIO: 26
test("a resize of the window without a sidebar map raises no script error", needsLayout, async ({ page, launch }) => {
  const errors: string[] = [];
  page.on("pageerror", (error) => errors.push(error.message));
  const engine = await launch();
  await openDashboard(page, engine);
  await openWorldEditor(page, "redmist_estate");
  await page.setViewportSize({ width: 900, height: 700 });
  // The sidebar draws in the next frame after the resize.
  await page.evaluate(() => new Promise((done) => requestAnimationFrame(() => requestAnimationFrame(done))));
  expect(errors).toEqual([]);
});
