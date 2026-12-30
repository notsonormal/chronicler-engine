import { readFileSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import type { Page } from "@playwright/test";
import { needsLayout, needsPseudoElementStyle } from "./support/chromium";
import { expect, gameOf, openDashboard, sendAction, test } from "./support/fixtures";
import { dataDir, repoRoot } from "./support/paths";
import { keepTheTimer } from "./support/screen";

const LONG_SENTENCE =
  'The World "Typed Name" was not created: Invalid scenarios JSON: invalid type: map, expected a sequence at ' +
  "line 1 column 0, so the Scenarios field holds text that no World can read and the player must see all of " +
  "this sentence to fix it.";

test("the story log scrolls, and no part of the page overflows it sideways", needsLayout, async ({ page, launch }) => {
  await openDashboard(page, await launch());

  const look = await page.evaluate(() => {
    const top = (selector: string) => document.querySelector(selector)!.getBoundingClientRect().top;
    const root = document.documentElement;
    return {
      overflowY: getComputedStyle(document.getElementById("story-log")!).overflowY,
      sideways: document.body.scrollWidth > root.clientWidth || document.body.clientWidth > root.clientWidth,
      tops: [top(".header"), top("#story-log"), top(".action-area")],
    };
  });

  expect(["auto", "scroll"]).toContain(look.overflowY);
  expect(look.sideways, "the page has no horizontal overflow").toBe(false);
  expect(look.tops, "the header, the story log and the action area stand in that order").toEqual(
    [...look.tops].sort((a, b) => a - b),
  );
});

test("a long unbroken line of code wraps inside its story log entry", needsLayout, async ({ page, launch }) => {
  await openDashboard(page, await launch());

  const overflows = await page.evaluate(() => {
    const entry = document.createElement("div");
    entry.className = "log-entry narration";
    entry.innerHTML =
      '<span class="text"><pre><code>The air at the gates was thick with scent. ' +
      "AVeryLongUnbrokenWordThatWouldNormallyOverflowTheContainerBoundsIfWrappingIsBroken " +
      "He ignored the distance in her eyes and the shadows that clung to the threshold.</code></pre></span>";
    document.getElementById("story-log")!.appendChild(entry);
    return entry.scrollWidth > entry.clientWidth;
  });

  expect(overflows).toBe(false);
});

test("the Action input keeps its width when Stop replaces Send", needsLayout, async ({ page, launch }) => {
  const engine = await launch({ narration: [{ text: "Done.", hold: true }] });
  await openDashboard(page, engine);
  const widths = () =>
    page.evaluate(() => ({
      input: document.getElementById("command-input")!.getBoundingClientRect().width,
      send: document.getElementById("send-control")!.getBoundingClientRect().width,
    }));
  const idle = await widths();

  await sendAction(page, "look");
  await expect(page.locator("#send-control #stop-btn")).toBeVisible();

  expect(await widths()).toEqual(idle);
  await engine.release("narration");
  await expect(page.locator("#send-control #submit-btn")).toBeVisible();
});

test("the Character portraits are at most 150 px, two in a row, and at most 96 px on a phone", needsLayout, async ({ page, launch }) => {
  await openDashboard(page, await launch());
  await expect(page.locator(".image-container.character-portrait img").first()).toBeAttached();

  const desk = await page.evaluate(() => {
    const style = getComputedStyle(document.querySelector(".character-portraits")!);
    const portrait = document.querySelector(".image-container.character-portrait")!.getBoundingClientRect();
    return { wrap: style.flexWrap, overflow: style.overflowY, width: portrait.width, height: portrait.height };
  });
  expect(desk.wrap).toBe("wrap");
  expect(["auto", "scroll"]).toContain(desk.overflow);
  expect(desk.width).toBeLessThanOrEqual(150.5);
  expect(desk.width).toBeGreaterThan(100);
  expect(Math.abs(desk.width - desk.height)).toBeLessThan(0.5);

  await page.setViewportSize({ width: 390, height: 844 });
  await expect.poll(() => page.evaluate(() => window.innerWidth)).toBe(390);
  const phone = await page.evaluate(() => {
    const portrait = document.querySelector(".image-container.character-portrait")!.getBoundingClientRect();
    return { width: portrait.width, height: portrait.height };
  });
  expect(phone.width).toBeLessThanOrEqual(96.5);
  expect(phone.width).toBeGreaterThan(50);
  expect(Math.abs(phone.width - phone.height)).toBeLessThan(0.5);
});

/** Four present Characters make the portrait grid two rows. */
function prepareFourCharacters(dir: string): void {
  const path = join(dir, "worlds/death_flag/world.json");
  const world = JSON.parse(readFileSync(path, "utf8"));
  world.scenarios[0].characters = ["alec", "fiona", "elizabeth", "lucian"];
  writeFileSync(path, JSON.stringify(world));
}

test("the portraits stand two in a row and shrink only when height runs out", needsLayout, async ({ page, launch }) => {
  await openDashboard(page, await launch({}, { prepareData: prepareFourCharacters }));
  await expect(page.locator(".image-container.character-portrait")).toHaveCount(4);

  const look = await page.evaluate(() => {
    const portraits = Array.from(document.querySelectorAll(".image-container.character-portrait")).map((element) => {
      const box = element.getBoundingClientRect();
      return { left: box.left, top: box.top, width: box.width, height: box.height };
    });
    return portraits;
  });
  expect(look[0].width).toBeLessThanOrEqual(150.5);
  expect(look[0].width).toBeLessThan(150);
  expect(Math.abs(look[0].top - look[1].top)).toBeLessThan(0.5);
  expect(look[1].left).toBeGreaterThan(look[0].left + look[0].width);
  expect(look[2].top).toBeGreaterThan(look[0].top + look[0].height);
  for (const portrait of look) expect(Math.abs(portrait.width - portrait.height)).toBeLessThan(0.5);
});

test("the editor of a Message starts as tall as its text, up to its own limit", needsLayout, async ({ page, launch }) => {
  await openDashboard(page, await launch());
  const entry = page.locator("#story-log .log-entry").first();
  const text = await entry.locator(".text").evaluate((element) => element.getBoundingClientRect().height);
  expect(text).toBeGreaterThan(0);

  await entry.locator(".edit-btn").click();

  const editor = await page.locator("#edit-textarea").evaluate((element) => ({
    height: element.getBoundingClientRect().height,
    limit: parseFloat(getComputedStyle(element).maxHeight),
  }));
  const expected = Math.min(text, editor.limit);
  expect(editor.height).toBeGreaterThanOrEqual(expected);
  expect(editor.height).toBeLessThanOrEqual(expected * 2 + 20);
});

test("a narrow window stacks the story log above the box and the portraits", needsLayout, async ({ page, launch }) => {
  await openDashboard(page, await launch());

  await page.setViewportSize({ width: 500, height: 800 });
  await expect.poll(() => page.evaluate(() => window.innerWidth)).toBe(500);

  const look = await page.evaluate(() => {
    const log = document.getElementById("story-log")!.getBoundingClientRect();
    const sidebar = document.querySelector(".visual-sidebar")!.getBoundingClientRect();
    return { stacked: log.bottom <= sidebar.top + 0.5, sidebarWidth: sidebar.width, window: window.innerWidth };
  });
  expect(look.stacked).toBe(true);
  expect(look.sidebarWidth).toBeLessThanOrEqual(look.window + 0.5);
});

test("the root of the stylesheet defines the design tokens", needsLayout, async ({ page, launch }) => {
  await openDashboard(page, await launch());

  const missing = await page.evaluate(() => {
    const names = Array.from(document.styleSheets)
      .flatMap((sheet) => Array.from(sheet.cssRules))
      .filter((rule): rule is CSSStyleRule => rule instanceof CSSStyleRule && rule.selectorText === ":root")
      .flatMap((rule) => Array.from(rule.style));
    const prefixes = ["--color-bg-", "--color-text-", "--color-accent-", "--color-button-", "--color-log-", "--font-"];
    return prefixes.filter((prefix) => !names.some((name) => name.startsWith(prefix)));
  });

  expect(missing.length, `the areas without a token: ${missing}`).toBeLessThanOrEqual(1);
});

test("every Edit button ends at the right edge of its entry", needsLayout, async ({ page, launch }) => {
  const engine = await launch({ narration: [{ text: "You look around." }] });
  await openDashboard(page, engine);
  await sendAction(page, "look");
  await expect(page.locator("#story-log .delete-btn")).toBeAttached();

  const gaps = await page.evaluate(() =>
    Array.from(document.querySelectorAll("#story-log .log-entry .edit-btn")).map(
      (edit) =>
        edit.closest(".log-entry")!.querySelector(".message-header")!.getBoundingClientRect().right -
        edit.getBoundingClientRect().right,
    ),
  );

  expect(gaps.length).toBeGreaterThan(1);
  for (const gap of gaps) expect(Math.abs(gap)).toBeLessThan(0.5);
});

test("the action row keeps its layout while its button parts are empty", needsLayout, async ({ page, launch }) => {
  await openDashboard(page, await launch());

  const look = await page.evaluate(() => {
    const ids = ["more-actions-control", "command-input", "send-control", "autoplay-controls"];
    const measure = () =>
      ids.flatMap((id) => {
        const box = document.getElementById(id)!.getBoundingClientRect();
        return [Math.round(box.x), Math.round(box.width)];
      });
    const filled = measure();
    const parts = ["more-actions-control", "send-control", "autoplay-controls"].map((id) =>
      document.getElementById(id)!,
    );
    const children = parts.map((part) => Array.from(part.childNodes));
    parts.forEach((part) => part.replaceChildren());
    const empty = measure();
    parts.forEach((part, i) => part.replaceChildren(...children[i]));
    return { filled, empty };
  });

  expect(look.empty).toEqual(look.filled);
});

test("the Room image box holds its size before the image arrives and on both tabs", needsLayout, async ({ page, launch }) => {
  await openDashboard(page, await launch());

  const mapSize = await page.evaluate(() => {
    const box = document.querySelector(".room-box")!.getBoundingClientRect();
    return { width: box.width, height: box.height };
  });
  await page.locator('[data-room-tab="picture"]').click();
  const heights = await page.evaluate(() => {
    const box = document.querySelector(".room-box")!.getBoundingClientRect();
    const image = document.querySelector("#room-box-picture .location-image")!;
    const empty = image.cloneNode(false) as Element;
    image.after(empty);
    const found = [image.getBoundingClientRect().height, empty.getBoundingClientRect().height];
    empty.remove();
    return { box: { width: box.width, height: box.height }, heights: found };
  });

  expect(heights.heights[0]).toBeGreaterThan(0);
  expect(Math.abs(heights.heights[0] - heights.heights[1])).toBeLessThan(0.5);
  expect(Math.abs(heights.box.height - mapSize.height)).toBeLessThan(0.5);
  expect(Math.abs(heights.box.width - mapSize.width)).toBeLessThan(0.5);
});

test("the header keeps one line on a phone, whatever the Game is called", needsLayout, async ({ page, launch }) => {
  await openDashboard(page, await launch());
  await page.setViewportSize({ width: 390, height: 844 });
  await expect.poll(() => page.evaluate(() => window.innerWidth)).toBe(390);

  const look = await page.evaluate(() => {
    const name = document.querySelector(".game-name")!;
    const shown = name.textContent;
    name.textContent = "A Game name far longer than the width of a phone screen";
    const bar = document.querySelector(".header-bar")!.getBoundingClientRect();
    const header = document.querySelector(".header")!.getBoundingClientRect();
    name.textContent = shown;
    return { bar: bar.height, header: header.height, width: header.width };
  });

  expect(look.header).toBeLessThanOrEqual(look.bar + 0.5);
  expect(look.width).toBeLessThanOrEqual(390.5);
});

test("a changing number does not change the width of its text", needsLayout, async ({ page, launch }) => {
  await openDashboard(page, await launch());

  const look = await page.evaluate(() => {
    const numerals = getComputedStyle(document.querySelector(".status")!).fontVariantNumeric;
    const pager = document.createElement("nav");
    pager.className = "games-pager";
    const position = document.createElement("span");
    position.className = "games-page-position";
    pager.append(position);
    document.body.append(pager);
    const widths = ["Page 1 of 2", "Page 8 of 12", "Page 10 of 12"].map((text) => {
      position.textContent = text;
      return position.getBoundingClientRect().width;
    });
    pager.remove();
    return { numerals, widths };
  });

  expect(look.numerals).toBe("tabular-nums");
  for (const width of look.widths) expect(Math.abs(width - look.widths[0])).toBeLessThan(0.5);
});

test("every action control fits a tablet window", needsLayout, async ({ page, launch }) => {
  await openDashboard(page, await launch());
  await page.setViewportSize({ width: 600, height: 900 });
  await expect.poll(() => page.evaluate(() => window.innerWidth)).toBe(600);

  const cut = await page.evaluate(() => {
    const area = document.querySelector(".action-area")!.getBoundingClientRect();
    const cutControls = (state: string) =>
      Array.from(document.querySelectorAll(".action-area :is(input, button, .status)"))
        .filter((control) => control.getClientRects().length > 0)
        .filter((control) => {
          const box = control.getBoundingClientRect();
          return box.left < area.left - 0.5 || box.right > area.right + 0.5;
        })
        .map((control) => `${state}: ${control.id || control.className}`);
    const idle = cutControls("idle");
    const controls = document.getElementById("autoplay-controls")!;
    const shown = Array.from(controls.childNodes);
    const stop = document.createElement("button");
    stop.id = "stop-btn";
    stop.dataset.autoplay = "";
    stop.textContent = "Stop";
    controls.replaceChildren(stop);
    const running = cutControls("Autoplay running");
    controls.replaceChildren(...shown);
    return idle.concat(running);
  });

  expect(cut).toEqual([]);
});

test("forced colors give the focused Action input a visible ring", needsLayout, async ({ page, launch }) => {
  await openDashboard(page, await launch());
  await page.emulateMedia({ forcedColors: "active" });

  // `:focus-visible` matches a focus from the keyboard only.
  await expect(async () => {
    await page.keyboard.press("Tab");
    expect(await page.evaluate(() => document.activeElement?.id)).toBe("command-input");
  }).toPass({ intervals: [0] });

  const ring = await page.evaluate(() => {
    const style = getComputedStyle(document.getElementById("command-input")!);
    return style.outlineStyle !== "none" && parseFloat(style.outlineWidth) > 0;
  });
  expect(ring).toBe(true);
});

test("the action area makes room for the error of the Action form", needsLayout, async ({ page, launch }) => {
  await openDashboard(page, await launch());

  const look = await page.evaluate(() => {
    const area = document.getElementById("action-area")!;
    const slot = document.querySelector("#command-form [data-error-slot]")!;
    const resting = area.getBoundingClientRect().height;
    (window as unknown as { renderInlineError: (slot: Element, line: string, detail: string) => void }).renderInlineError(
      slot,
      "The engine is unreachable.",
      "No response from the server.",
    );
    return {
      resting,
      grown: area.getBoundingClientRect().height,
      overlap:
        document.getElementById("story-log")!.getBoundingClientRect().bottom -
        document.getElementById("command-input")!.getBoundingClientRect().top,
      below: slot.getBoundingClientRect().bottom - window.innerHeight,
    };
  });

  expect(look.grown).toBeGreaterThan(look.resting);
  expect(look.overlap).toBeLessThanOrEqual(0);
  expect(look.below).toBeLessThanOrEqual(0);
});

test("a long status sentence clamps to two lines beside its Details control", needsLayout, async ({ page, launch }) => {
  await keepTheTimer(page);
  await openDashboard(page, await launch());

  const look = await page.evaluate((sentence) => {
    const display = document.getElementById("status-display")!;
    display.innerHTML =
      '<div class="error-disclosure"><span class="error-disclosure-message"><span class="error-disclosure-text">' +
      sentence.repeat(3) +
      '</span></span><button type="button" class="error-details-toggle">Details</button></div>';
    const text = display.querySelector<HTMLElement>(".error-disclosure-text")!;
    const toggle = display.querySelector<HTMLElement>(".error-details-toggle")!;
    const style = getComputedStyle(text);
    // The clamp hides the full height of the text that it cuts, so measure a copy.
    const copy = document.createElement("div");
    copy.style.cssText =
      `position:absolute;left:-9999px;top:0;white-space:normal;font-size:${style.fontSize};` +
      `font-family:${style.fontFamily};line-height:${style.lineHeight};width:${text.clientWidth}px`;
    copy.textContent = text.textContent;
    document.body.appendChild(copy);
    const needed = copy.getBoundingClientRect().height;
    copy.remove();
    toggle.focus();
    return {
      clamp: style.getPropertyValue("-webkit-line-clamp"),
      align: style.textAlign,
      height: text.getBoundingClientRect().height,
      needed,
      line: parseFloat(style.lineHeight),
      toggleWidth: toggle.getBoundingClientRect().width,
      toggleOff: toggle.getBoundingClientRect().right - display.getBoundingClientRect().right,
      focused: document.activeElement === toggle,
    };
  }, LONG_SENTENCE);

  expect(look.clamp).toBe("2");
  expect(look.align).toBe("left");
  expect(look.height).toBeLessThanOrEqual(2 * look.line + 1);
  expect(look.needed, "the sentence needs more lines than the clamp draws").toBeGreaterThan(look.height + 1);
  expect(look.toggleWidth).toBeGreaterThan(0);
  expect(look.toggleOff).toBeLessThanOrEqual(2);
  expect(look.focused).toBe(true);
});

test("a generation error is drawn in the error colour and reads without Details", needsLayout, async ({ page, launch }) => {
  const engine = await launch({ narration: [{ status: 500, body: "narration failed" }] });
  await openDashboard(page, engine);
  const look = () =>
    page.evaluate(() => {
      const display = document.getElementById("status-display")!;
      const shown = display.querySelector(".error-disclosure-message, .status")!;
      const text = display.querySelector<HTMLElement>(".error-disclosure-text");
      const probe = document.createElement("span");
      probe.style.color = "var(--color-accent-red)";
      document.body.appendChild(probe);
      const red = getComputedStyle(probe).color;
      probe.remove();
      return {
        colour: getComputedStyle(shown).color,
        red,
        cut: text ? text.scrollWidth > text.clientWidth + 1 || text.scrollHeight > text.clientHeight + 1 : false,
      };
    });
  const ready = await look();
  expect(ready.colour).not.toBe(ready.red);

  await sendAction(page, "wait");
  await expect(page.locator("#status-display .error-disclosure")).toBeVisible();

  const failed = await look();
  expect(failed.colour).toBe(failed.red);
  expect(failed.cut, "the sentence reads in full").toBe(false);
});

test("a long sentence without Details reads in full in a form and in the notice", needsLayout, async ({ page, launch }) => {
  await openDashboard(page, await launch());
  await openConnectionForm(page);
  const places = ['#edit-dialog .connection-form [data-error-slot="connection-form"]', "#notice"];
  await page.evaluate(
    ([slot, sentence]) => {
      const show = window as unknown as {
        renderInlineError: (slot: Element, line: string, detail: string) => void;
        showNotice: (line: string, detail: string, kind: string) => void;
      };
      show.renderInlineError(document.querySelector(slot)!, sentence, "");
      show.showNotice(sentence, "", "request");
    },
    [places[0], LONG_SENTENCE],
  );

  for (const width of [1280, 1024]) {
    await page.setViewportSize({ width, height: 800 });
    for (const place of places) {
      const outcome = () =>
        page.evaluate((at) => {
          const message = document.querySelector<HTMLElement>(`${at} .error-disclosure-message`)!;
          const text = document.querySelector<HTMLElement>(`${at} .error-disclosure-text`)!;
          if (message.scrollWidth > message.clientWidth || text.scrollWidth > text.clientWidth) return "cut sideways";
          if (message.scrollHeight > message.clientHeight + 1) return "cut below";
          if (getComputedStyle(message).textOverflow === "ellipsis") return "ellipsis";
          const line = parseFloat(getComputedStyle(text).lineHeight) || 16;
          return text.getBoundingClientRect().height < line * 1.5 ? "one line" : "in full";
        }, place);
      await expect.poll(outcome, `${place} at ${width} px`).toBe("in full");
    }
  }
});

test("the story and the World description keep a reading measure", needsLayout, async ({ page, launch }) => {
  await openDashboard(page, await launch());

  const measures = await page.evaluate(() =>
    [".log-entry.narration", ".world-description"].map((selector) => {
      const element = document.querySelector(selector)!;
      const style = getComputedStyle(element);
      // The width of "0" is `ch`, which `max-width` counts in.
      const probe = document.createElement("span");
      probe.style.cssText =
        `position:absolute;visibility:hidden;font-family:${style.fontFamily};` +
        `font-size:${style.fontSize};font-weight:${style.fontWeight}`;
      probe.textContent = "0".repeat(100);
      document.body.appendChild(probe);
      const character = probe.getBoundingClientRect().width / 100;
      probe.remove();
      const padding = parseFloat(style.paddingLeft) + parseFloat(style.paddingRight);
      return (element.getBoundingClientRect().width - padding) / character;
    }),
  );

  for (const characters of measures) expect(characters).toBeLessThanOrEqual(75);
});

test("the Display name placeholder takes the placeholder colour", needsLayout, async ({ page, launch }) => {
  await openDashboard(page, await launch());
  await openNewGame(page);

  const colours = await page.evaluate(() => {
    const probe = document.createElement("span");
    probe.style.color = "var(--color-text-placeholder)";
    document.body.appendChild(probe);
    const token = getComputedStyle(probe).color;
    probe.remove();
    return { shown: getComputedStyle(document.getElementById("game-settings-name")!, "::placeholder").color, token };
  });

  expect(colours.shown).toBe(colours.token);
});

test("the Autoplay budget field carries its visible label", needsLayout, async ({ page, launch }) => {
  await openDashboard(page, await launch());
  await page.locator("#more-actions-btn").click();
  await page.locator("#menu-action-autoplay").click();
  await expect(page.locator("#autoplay-btn")).toBeVisible();

  const label = page.locator('label[for="autoplay-cycles"]');
  await expect(label).toHaveText("Cycles");
  await expect(label).toBeVisible();
  const look = await page.evaluate(() => {
    const label = document.querySelector('label[for="autoplay-cycles"]')!;
    const box = label.getBoundingClientRect();
    const area = document.getElementById("action-area")!;
    const menu = document.getElementById("more-actions-menu")!;
    return {
      clip: getComputedStyle(label).clip,
      drawn: box.width > 1 && box.height > 1,
      before: box.right <= document.getElementById("autoplay-cycles")!.getBoundingClientRect().left,
      overflow: [area.scrollWidth - area.clientWidth, menu.scrollWidth - menu.clientWidth],
    };
  });
  expect(look).toEqual({ clip: "auto", drawn: true, before: true, overflow: [0, 0] });
});

test("the story log and the Rewrite panel split the width in half", needsLayout, async ({ page, launch }) => {
  await openDashboard(page, await launch());

  const look = await page.evaluate(() => {
    const container = document.querySelector<HTMLElement>(".main-container")!;
    const panel = document.getElementById("rewrite-panel")!;
    const part = panel.querySelector<HTMLElement>('[data-part="rewrite-panel"]')!;
    panel.hidden = false;
    part.hidden = false;
    part.innerHTML =
      '<div class="rewrite-body"><div class="rewrite-current">A long narration sentence that exceeds one line. ' +
      "AWideUnbrokenIdentifierOrCodeTokenLongEnoughToPushAnUnconstrainedFlexColumnPastHalfOfTheContainerWidth" +
      "</div></div>";
    const style = getComputedStyle(container);
    const box = container.getBoundingClientRect();
    const log = document.getElementById("story-log")!.getBoundingClientRect();
    const beside = panel.getBoundingClientRect();
    part.replaceChildren();
    part.hidden = true;
    panel.hidden = true;
    const left = box.left + container.clientLeft;
    return {
      halves: log.width - beside.width,
      leftGap: log.left - (left + parseFloat(style.paddingLeft)),
      rightGap: beside.right - (left + container.clientWidth - parseFloat(style.paddingRight)),
    };
  });

  expect(Math.abs(look.halves)).toBeLessThanOrEqual(2);
  expect(Math.abs(look.leftGap)).toBeLessThanOrEqual(1);
  expect(Math.abs(look.rightGap)).toBeLessThanOrEqual(1);
});

test("the Details control of the notice stays a small inline button", needsLayout, async ({ page, launch }) => {
  await openDashboard(page, await launch());
  await page.route("**/action/check", (route) =>
    route.fulfill({ status: 500, body: "The Action was not sent.\nInternal server error" }),
  );

  await sendAction(page, "look");
  await expect(page.locator("#notice .error-details-toggle")).toBeVisible();

  const look = await page.evaluate(() => {
    const send = document.getElementById("submit-btn")!;
    const toggle = document.querySelector("#notice .error-details-toggle")!;
    const size = (element: Element) => parseFloat(getComputedStyle(element).fontSize);
    return {
      send: { height: send.getBoundingClientRect().height, font: size(send) },
      toggle: { height: toggle.getBoundingClientRect().height, font: size(toggle) },
      message: size(document.querySelector("#notice .error-disclosure-message")!),
    };
  });
  expect(look.toggle.height).toBeLessThan(look.send.height);
  expect(look.message).toBeLessThan(look.send.font);
  expect(look.message).toBeCloseTo(look.toggle.font, 1);
});

test("the Save of an edit looks disabled while the Game is busy", needsPseudoElementStyle, async ({ page, launch }) => {
  const engine = await launch({ narration: [{ text: "Done.", hold: true }] });
  await openDashboard(page, engine);
  await page.locator("#story-log .log-entry.narration .edit-btn").click();
  const save = page.locator("[data-editing] .save-btn");
  await expect(save).toBeVisible();
  const look = async () => {
    await save.hover();
    return save.evaluate((button) => {
      const style = getComputedStyle(button);
      const hover = getComputedStyle(button, "::after").content;
      return {
        disabled: Number(style.opacity) < 1 && style.cursor === "not-allowed",
        hover: hover === "none" || hover === "normal" ? "" : hover.replace(/^"|"$/g, ""),
      };
    });
  };
  expect(await look()).toEqual({ disabled: false, hover: "" });

  await page.request.post(`${engine.url}/action`, {
    headers: { "X-Chronicler-Game": await gameOf(page) },
    form: { command: "wait" },
  });

  await expect.poll(look).toEqual({ disabled: true, hover: "Wait for the narration to finish" });
  await engine.release("narration");
  await expect.poll(look).toEqual({ disabled: false, hover: "" });
});

test("a Save of Game settings that a run holds looks disabled", needsLayout, async ({ page, launch }) => {
  const engine = await launch({ narration: [{ text: "Done.", hold: true }] });
  await openDashboard(page, engine);
  await sendAction(page, "look");
  await page.locator('[data-tab="games"]').click();
  await page.locator("#games-tab .game-item.active [id^=game-settings-open-]").click();

  const save = page.locator("#edit-dialog .game-settings-form button[type=submit]");
  await expect(save).toBeDisabled();
  const look = await save.evaluate((button) => {
    const style = getComputedStyle(button);
    return { dimmed: Number(style.opacity) < 1, cursor: style.cursor };
  });

  expect(look).toEqual({ dimmed: true, cursor: "not-allowed" });
  await engine.release("narration");
  await expect(save).toBeEnabled();
});

// Each form opens in the dialog at the width it fails at: the New Game form with its Advanced
// section open, and the Connection form at a desktop and a phone width.
for (const { form, open, width, height } of [
  { form: "New Game", open: openNewGame, width: 1280, height: 800 },
  { form: "Connection", open: openConnectionForm, width: 1280, height: 800 },
  { form: "Connection", open: openConnectionForm, width: 375, height: 812 },
]) {
  const name = `the action row of the ${form} form stays inside the dialog and covers no field at ${width} px`;
  test(name, needsLayout, async ({ page, launch }) => {
    await page.setViewportSize({ width, height });
    await openDashboard(page, await launch());
    await open(page);

    const report = await page.evaluate(() => {
      const dialog = document.getElementById("edit-dialog")!;
      const row = dialog.querySelector(".form-actions")!;
      const save = row.querySelector("button[type=submit]")!;
      const fields = dialog.querySelectorAll(".form-group");
      const lastField = fields[fields.length - 1];
      const overflowsBy = dialog.scrollHeight - dialog.clientHeight;
      // The probe starts inside the row, so it still runs when the row sits flush with the
      // dialog and nothing lies below it.
      const sticking = (scrollTop: number) => {
        dialog.scrollTop = scrollTop;
        const box = dialog.getBoundingClientRect();
        const stuck = row.getBoundingClientRect();
        const button = save.getBoundingClientRect();
        const shows: string[] = [];
        let probes = 0;
        for (let y = stuck.top + 2; y < box.bottom - 1; y += 3) {
          for (const x of [stuck.left + 4, (stuck.left + stuck.right) / 2, stuck.right - 4]) {
            probes += 1;
            const at = document.elementFromPoint(x, y);
            if (!at || !row.contains(at)) shows.push(`${Math.round(x)},${Math.round(y)} ${at?.className}`);
          }
        }
        return {
          scrollTop: dialog.scrollTop,
          inside: button.top >= box.top - 0.5 && button.bottom <= box.bottom + 0.5,
          gapBelowRow: box.bottom - stuck.bottom,
          probes,
          shows,
        };
      };
      const atTop = sticking(0);
      const inTheMiddle = sticking(Math.round(overflowsBy / 2));
      dialog.scrollTop = dialog.scrollHeight;
      return {
        overflowsBy,
        rowHeight: row.getBoundingClientRect().height,
        background: getComputedStyle(row).backgroundColor,
        atTop,
        inTheMiddle,
        spaceAtEnd: dialog.getBoundingClientRect().bottom - row.getBoundingClientRect().bottom,
        lastFieldClear: lastField.getBoundingClientRect().bottom <= row.getBoundingClientRect().top + 0.5,
      };
    });

    expect(report.overflowsBy, "the form scrolls past the action row").toBeGreaterThan(report.rowHeight);
    expect(report.background, "the action row has an opaque background").toMatch(/^rgb\(/);
    expect(report.inTheMiddle.scrollTop).toBeGreaterThan(0);
    for (const [position, at] of Object.entries({ top: report.atTop, middle: report.inTheMiddle })) {
      expect(at.inside, `the Save is inside the dialog, ${position}`).toBe(true);
      expect(at.gapBelowRow, `the row sits flush with the bottom, ${position}`).toBeLessThanOrEqual(1.5);
      expect(at.probes).toBeGreaterThan(0);
      expect(at.shows, `only the row shows at its place, ${position}`).toEqual([]);
    }
    if (form === "Connection") expect(report.lastFieldClear, "the last field scrolls clear of the row").toBe(true);
    expect(report.spaceAtEnd, "at the end of the scroll the dialog keeps space below the row").toBeGreaterThan(8);
  });
}

test("the open dialog is centred in the window", needsLayout, async ({ page, launch }) => {
  await openDashboard(page, await launch());
  await openConnectionForm(page);

  const gaps = await page.evaluate(() => {
    const box = document.getElementById("edit-dialog")!.getBoundingClientRect();
    return {
      sides: box.left - (window.innerWidth - box.right),
      ends: box.top - (window.innerHeight - box.bottom),
      top: box.top,
    };
  });

  expect(Math.abs(gaps.sides)).toBeLessThanOrEqual(1);
  expect(Math.abs(gaps.ends)).toBeLessThanOrEqual(1);
  expect(gaps.top).toBeGreaterThan(0);
});

test("checkboxes keep their checked fill in dialogs and World forms", needsLayout, async ({ page, launch }) => {
  await openDashboard(page, await launch());
  const look = (selector: string) =>
    page.locator(selector).evaluate((box: HTMLInputElement) => {
      const probe = document.createElement("span");
      probe.style.backgroundColor = `var(${box.checked ? "--color-accent-ok" : "--color-bg-primary"})`;
      document.body.appendChild(probe);
      const expected = getComputedStyle(probe).backgroundColor;
      probe.remove();
      const style = getComputedStyle(box);
      return {
        checked: box.checked,
        filled: style.backgroundColor === expected && style.paddingTop === "0px" && style.paddingLeft === "0px",
      };
    });
  const gameBox = "#edit-dialog #game-settings-options-always-on";
  await openNewGame(page);
  expect(await look(gameBox)).toEqual({ checked: false, filled: true });
  await page.locator(gameBox).check();
  await expect.poll(() => look(gameBox)).toEqual({ checked: true, filled: true });
  await page.keyboard.press("Escape");
  await expect(page.locator("#edit-dialog")).not.toHaveAttribute("open", "");

  await page.locator('[data-tab="worlds"]').click();
  await page.locator('[data-worlds-sel="world:redmist_estate"]').click();
  await page.locator("#world-edit-open-redmist_estate").click();
  const worldBox = '.world-form-container input[name="options_always_on"]';
  await expect(page.locator(worldBox)).toBeVisible();
  expect(await look(worldBox)).toEqual({ checked: false, filled: true });
  await page.locator(worldBox).click();
  await expect.poll(() => look(worldBox)).toEqual({ checked: true, filled: true });
});

function longestFailureSentences(): string[] {
  const source = readFileSync(join(repoRoot, "internal/domain/failure/failure.go"), "utf8");
  const fixed = Array.from(source.matchAll(/^\tLine\w+\s*=\s*"(.*[.])"$/gm), (found) => found[1]);
  expect(fixed.length, "the sentences of failure.go").toBeGreaterThan(10);
  const records = Array.from(source.matchAll(/^\tRecord\w+\s+Record = "(.*)"$/gm), (found) => found[1]);
  const settings = JSON.parse(readFileSync(join(dataDir, "settings.json"), "utf8"));
  const variables: Record<string, string> = { OpenRouter: "OPENROUTER_API_KEY", OpenCodeGo: "OPENCODE_GO_API_KEY" };
  const longest = (all: string[]) => all.reduce((a, b) => (b.length > a.length ? b : a));
  return [
    ...fixed,
    `The data for this request is missing: the ${longest(records)}.`,
    `No key: ${longest(
      settings.connections.map((c: { name: string; provider: string }) => `${c.name} (export ${variables[c.provider]})`),
    )}.`,
    "The room The Flooded Cellar Under The Eastern Gatehouse is not on the map.",
  ];
}

test("the longest sentence of each failure kind reads in full in the status", needsLayout, async ({ page, launch }) => {
  await keepTheTimer(page);
  const engine = await launch({ narration: [{ status: 500, body: "narration failed" }] });
  await openDashboard(page, engine);
  const sizes = [
    { width: 1280, height: 800 },
    { width: 1024, height: 700 },
  ];
  const actionArea = () =>
    page.evaluate(() => [
      document.getElementById("command-input")!.getBoundingClientRect().width,
      document.getElementById("action-area")!.getBoundingClientRect().height,
    ]);
  const resting: number[][] = [];
  for (const size of sizes) {
    await page.setViewportSize(size);
    resting.push(await actionArea());
  }
  await sendAction(page, "wait");
  await expect(page.locator("#status-display .error-disclosure")).toBeVisible();

  for (const [at, size] of sizes.entries()) {
    await page.setViewportSize(size);
    for (const sentence of longestFailureSentences()) {
      const clipped = await page.evaluate((sentence) => {
        const display = document.getElementById("status-display")!;
        const text = display.querySelector<HTMLElement>(".error-disclosure-text")!;
        text.textContent = sentence;
        const box = text.getBoundingClientRect();
        const found = {
          sideways: text.scrollWidth - text.clientWidth,
          pastColumn: box.right - display.getBoundingClientRect().right,
          lines: box.height / parseFloat(getComputedStyle(text).lineHeight),
          below: 0,
        };
        text.style.cssText = "display:block;overflow:visible;max-height:none;-webkit-line-clamp:none";
        found.below = text.getBoundingClientRect().height - box.height;
        text.removeAttribute("style");
        return found;
      }, sentence);
      const place = `${sentence} at ${size.width} px`;
      expect(clipped.below, place).toBeLessThanOrEqual(1);
      expect(clipped.sideways, place).toBeLessThanOrEqual(1);
      expect(clipped.pastColumn, place).toBeLessThanOrEqual(1);
      expect(clipped.lines, place).toBeLessThanOrEqual(2.1);
      expect(await actionArea(), place).toEqual(resting[at]);
    }
  }
});

/** A portrait picture in the World description and in the opening, to reach the height limit. */
function preparePortraitPictures(dir: string): void {
  const path = join(dir, "worlds/death_flag/world.json");
  const world = JSON.parse(readFileSync(path, "utf8"));
  const picture = "\n\n![Father](data/images/death_flag/lucian.png)";
  world.description += picture;
  world.scenarios[0].text = "The estate is quiet." + picture;
  writeFileSync(path, JSON.stringify(world));
}

test("author images fill their column under the height limit", needsLayout, async ({ page, launch }) => {
  await openDashboard(page, await launch({}, { prepareData: preparePortraitPictures }));
  const pictures = page.locator("#story-log :is(.world-description-text, .log-entry .text) img");
  await expect(pictures).toHaveCount(2);

  await expect
    .poll(() => pictures.evaluateAll((all) => all.every((img) => (img as HTMLImageElement).naturalWidth > 0)))
    .toBe(true);
  const looks = await pictures.evaluateAll((all) =>
    all.map((picture) => {
      const box = picture.getBoundingClientRect();
      return {
        open: picture.closest("details")?.open ?? true,
        widthGap: Math.abs(picture.closest(".world-description-text, .text")!.getBoundingClientRect().width - box.width),
        overLimit: box.height - 28 * parseFloat(getComputedStyle(document.documentElement).fontSize),
        fit: getComputedStyle(picture).objectFit,
      };
    }),
  );

  for (const look of looks) {
    expect(look.open).toBe(true);
    expect(look.widthGap).toBeLessThanOrEqual(1);
    expect(look.overLimit).toBeLessThanOrEqual(0.5);
    expect(["contain", "scale-down"]).toContain(look.fit);
  }
});

function readActionBar(page: Page) {
  return page.evaluate(() => {
    const byId = (id: string) => document.getElementById(id)!;
    const area = byId("action-area");
    const style = getComputedStyle(area);
    const bounds = area.getBoundingClientRect();
    const innerRight = bounds.left + area.clientLeft + area.clientWidth - parseFloat(style.paddingRight);
    const innerWidth = area.clientWidth - parseFloat(style.paddingLeft) - parseFloat(style.paddingRight);
    const status = byId("status-display").getBoundingClientRect();
    const label = document.querySelector("#status-display .status")!.getBoundingClientRect();
    const rowOf = ["#more-actions-btn", "#command-input", "#submit-btn", "#send-control #stop-btn"]
      .map((selector) => document.querySelector(selector)?.getBoundingClientRect())
      .filter((box) => box !== undefined);
    const last = rowOf[rowOf.length - 1];
    return {
      controls: rowOf.length,
      height: bounds.height,
      overflow: Math.max(
        document.documentElement.scrollWidth - document.documentElement.clientWidth,
        area.scrollWidth - area.clientWidth,
      ),
      rowSpread: Math.max(...rowOf.map((box) => box.top)) - Math.min(...rowOf.map((box) => box.top)),
      inOrder: rowOf.every((box, i) => i === 0 || rowOf[i - 1].right <= box.left),
      inside: rowOf[0].left >= bounds.left - 0.5 && last.right <= bounds.right + 0.5,
      rightGap: Math.abs(innerRight - last.right),
      statusBelow: status.top >= byId("command-form").getBoundingClientRect().bottom - 0.5,
      statusWidthGap: Math.abs(status.width - innerWidth),
      labelOff: Math.abs(label.left - status.left),
    };
  });
}

test("the compact action bar fits a desktop, a tablet and a phone", needsLayout, async ({ page, launch }) => {
  const held = { text: "Done.", hold: true };
  const engine = await launch({ narration: [held, held] });
  await openDashboard(page, engine);
  const sizes = [
    { width: 1280, height: 800 },
    { width: 768, height: 900 },
    { width: 375, height: 812 },
  ];
  const heights: number[] = [];
  const checkBar = async (state: string) => {
    for (const [at, size] of sizes.entries()) {
      await page.setViewportSize(size);
      const bar = await readActionBar(page);
      const place = `${state} at ${size.width} px: ${JSON.stringify(bar)}`;
      expect(bar.controls, place).toBe(3);
      expect(bar.overflow, place).toBe(0);
      expect(bar.rowSpread, place).toBeLessThanOrEqual(2);
      expect(bar.inOrder, place).toBe(true);
      expect(bar.inside, place).toBe(true);
      expect(bar.rightGap, place).toBeLessThanOrEqual(2);
      expect(bar.statusBelow, place).toBe(true);
      expect(bar.statusWidthGap, place).toBeLessThanOrEqual(2);
      expect(bar.labelOff, place).toBeLessThanOrEqual(2);
      heights[at] ??= bar.height;
      expect(Math.abs(bar.height - heights[at]), `the height of the area, ${place}`).toBeLessThanOrEqual(0.5);
    }
  };
  await checkBar("idle");

  await sendAction(page, "look");
  await expect(page.locator("#send-control #stop-btn")).toBeVisible();
  await checkBar("generating");
  await engine.release("narration");
  await expect(page.locator("#status-display")).toHaveText("Ready");

  await page.locator("#more-actions-btn").click();
  await page.locator("#menu-action-autoplay").click();
  await page.locator("#autoplay-cycles").fill("1");
  await page.locator("#autoplay-btn").click();
  await expect(page.locator("#status-display .status.autoplay")).toBeVisible();
  for (const size of sizes) {
    await page.setViewportSize(size);
    const run = await page.evaluate(() => {
      const area = document.getElementById("action-area")!;
      const bounds = area.getBoundingClientRect();
      const stop = document.querySelector("#autoplay-controls #stop-btn.icon-btn.stop.autoplay-stop")!;
      const icon = stop.querySelector("svg.icon");
      const button = stop.getBoundingClientRect();
      const status = document.getElementById("status-display")!.getBoundingClientRect();
      return {
        icon: !!icon,
        overflow: Math.max(
          document.documentElement.scrollWidth - document.documentElement.clientWidth,
          area.scrollWidth - area.clientWidth,
        ),
        sameRow:
          button.right <= status.left + 0.5 &&
          Math.abs((button.top + button.bottom) / 2 - (status.top + status.bottom) / 2) <= 2,
        inside: button.left >= bounds.left - 0.5 && status.right <= bounds.right + 0.5,
        labelOff: Math.abs(
          document.querySelector("#status-display .status")!.getBoundingClientRect().left - status.left,
        ),
      };
    });
    const place = `Autoplay at ${size.width} px: ${JSON.stringify(run)}`;
    expect(run, place).toMatchObject({ icon: true, overflow: 0, sameRow: true, inside: true });
    expect(run.labelOff, place).toBeLessThanOrEqual(2);
  }
  await engine.release("narration");
  await expect(page.locator("#status-display")).toHaveText("Ready");

  // The window is still as narrow as a phone: the menu fits it, closed and with Autoplay open.
  const menuFits = async (state: string) => {
    const menu = await page.locator("#more-actions-menu").evaluate((menu) => {
      const box = menu.getBoundingClientRect();
      return { left: box.left, right: box.right, overflow: menu.scrollWidth - menu.clientWidth };
    });
    expect(menu.left, state).toBeGreaterThanOrEqual(-0.5);
    expect(menu.right, state).toBeLessThanOrEqual(375.5);
    expect(menu.overflow, state).toBe(0);
  };
  await page.locator("#more-actions-btn").click();
  await expect(page.locator("#more-actions-menu")).toBeVisible();
  await menuFits("closed");
  await page.locator("#menu-action-autoplay").click();
  await expect(page.locator("#autoplay-btn")).toBeVisible();
  await menuFits("with Autoplay open");
});

test("Games tab cards stack cleanly without overflow or overlapping badges at 375 px", needsLayout, async ({
  page,
  launch,
}) => {
  await page.setViewportSize({ width: 375, height: 812 });
  const engine = await launch();
  // Create a second Game so Saved Games is populated.
  const createRes = await page.request.post(engine.url + "/games", {
    form: {
      world_key: "death_flag",
      persona_key: "leon_blackwood",
      display_name: "Second Adventure",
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
  expect(createRes.ok()).toBe(true);

  await openDashboard(page, engine);
  await page.locator('[data-tab="games"]').click();
  await expect(page.locator("#games-tab .game-item").nth(1)).toBeVisible();

  const report = await page.evaluate(() => {
    const tab = document.getElementById("games-tab")!;
    const cards = Array.from(tab.querySelectorAll<HTMLElement>(".game-item"));
    const items = cards.map((card) => {
      const cardBox = card.getBoundingClientRect();
      const name = card.querySelector<HTMLElement>(".game-name")!.getBoundingClientRect();
      const actions = card.querySelector<HTMLElement>(".game-actions")!.getBoundingClientRect();
      const badges = Array.from(card.querySelectorAll<HTMLElement>(".world-badge, .persona-badge")).map((el) =>
        el.getBoundingClientRect(),
      );
      const buttons = Array.from(actions ? card.querySelectorAll<HTMLElement>(".game-actions > *") : []).map((el) =>
        el.getBoundingClientRect(),
      );
      const badgesOverlapActions = badges.some(
        (b) => !(b.right <= actions.left + 0.5 || actions.right <= b.left + 0.5 || b.bottom <= actions.top + 0.5 || actions.bottom <= b.top + 0.5),
      );
      const buttonsOutsideCard = buttons.some(
        (btn) => btn.left < cardBox.left - 0.5 || btn.right > cardBox.right + 0.5 || btn.bottom > cardBox.bottom + 0.5,
      );
      return {
        id: card.id,
        nameWidth: name.width,
        nameBelowZero: name.height > 0 && name.width > 40,
        actionsBelowName: actions.top >= name.bottom - 0.5,
        badgesOverlapActions,
        buttonsOutsideCard,
        cardOverflow: card.scrollWidth - card.clientWidth,
      };
    });
    return {
      docOverflow: document.documentElement.scrollWidth - document.documentElement.clientWidth,
      tabOverflow: tab.scrollWidth - tab.clientWidth,
      items,
    };
  });

  expect(report.docOverflow).toBe(0);
  expect(report.tabOverflow).toBe(0);
  expect(report.items.length).toBe(2);
  for (const item of report.items) {
    expect(item.nameBelowZero, `${item.id} name visible`).toBe(true);
    expect(item.actionsBelowName, `${item.id} actions below name`).toBe(true);
    expect(item.badgesOverlapActions, `${item.id} badges must not overlap actions`).toBe(false);
    expect(item.buttonsOutsideCard, `${item.id} buttons stay inside card`).toBe(false);
    expect(item.cardOverflow, `${item.id} no card overflow`).toBe(0);
  }
});

async function openNewGame(page: Page): Promise<void> {
  await page.locator('[data-tab="games"]').click();
  await page.locator("#game-new-open").click();
  await page.locator("#edit-dialog details.game-settings-advanced summary").click();
}

async function openConnectionForm(page: Page): Promise<void> {
  await page.locator('[data-tab="settings"]').click();
  await page.locator(".connection-add button").click();
  await expect(page.locator("#edit-dialog .connection-form")).toBeVisible();
}
