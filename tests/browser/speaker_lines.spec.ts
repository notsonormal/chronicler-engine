import { readFileSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import type { Locator, Page } from "@playwright/test";
import { needsLayout } from "./support/chromium";
import { expect, openDashboard, sendAction, test } from "./support/fixtures";

const OPENING_RAW =
  "You step into the quiet hall.\n\n" +
  'Alec: *He bows slightly.* "Welcome back."\n' +
  "Alec: `Why are they here so early?`\n" +
  'Elizabeth: "Good morning."\n\n' +
  'Someone nearby whispered "Look!" before falling silent.';

function prepareSpeakerWorld(dir: string): void {
  const sysPath = join(dir, "prompt_presets/system/default.json");
  const sys = JSON.parse(readFileSync(sysPath, "utf8"));
  sys.speaker_markup = true;
  writeFileSync(sysPath, JSON.stringify(sys));

  const worldPath = join(dir, "worlds/death_flag/world.json");
  const world = JSON.parse(readFileSync(worldPath, "utf8"));
  world.system_preset = "system_default";
  world.scenarios[0].text = OPENING_RAW;
  writeFileSync(worldPath, JSON.stringify(world));

  const elizabethPath = join(dir, "characters/death_flag/elizabeth.json");
  const elizabeth = JSON.parse(readFileSync(elizabethPath, "utf8"));
  delete elizabeth.headshot_image;
  delete elizabeth.profile_image;
  writeFileSync(elizabethPath, JSON.stringify(elizabeth));
}

async function assertSpeakerRunsInContainer(page: Page, container: Locator): Promise<void> {
  const firstRun = container.locator(".speaker-line").nth(0);
  const continuation = container.locator(".speaker-line.is-continuation").first();
  const portraitless = container.locator(".speaker-line.no-avatar").first();

  await expect(firstRun.locator("img.avatar.round")).toBeVisible();
  await expect(continuation.locator("img")).toHaveCount(0);
  await expect(continuation.locator(".avatar-slot.is-empty")).toBeAttached();
  await expect(portraitless.locator(".avatar-slot")).toHaveCount(0);
  await expect(portraitless.locator("img")).toHaveCount(0);

  const thoughtBox = continuation.locator(".thought-box");
  await expect(thoughtBox).toBeVisible();
  await expect(thoughtBox.locator(".thought-header")).toHaveCount(0);
  await expect(thoughtBox).not.toContainText("THOUGHTS");

  const metrics = await container.evaluate((root) => {
    const firstImg = root.querySelector(".speaker-line img.avatar.round") as HTMLImageElement;
    const firstBody = root.querySelector(".speaker-line:not(.is-continuation) .line-body")!;
    const contBody = root.querySelector(".speaker-line.is-continuation .line-body")!;
    const speech = root.querySelector(".speaker-line .speech")!;
    const quote = root.querySelector(".speaker-narration q")!;
    const thoughtText = root.querySelector(".thought-box .thought-text")!;
    return {
      imgComplete: firstImg.complete,
      imgWidth: firstImg.getBoundingClientRect().width,
      imgHeight: firstImg.getBoundingClientRect().height,
      firstBodyLeft: firstBody.getBoundingClientRect().left,
      contBodyLeft: contBody.getBoundingClientRect().left,
      speechColor: getComputedStyle(speech).color,
      quoteColor: getComputedStyle(quote).color,
      thoughtFontStyle: getComputedStyle(thoughtText).fontStyle,
    };
  });

  expect(metrics.imgComplete).toBe(true);
  expect(metrics.imgWidth).toBeGreaterThanOrEqual(31.5);
  expect(metrics.imgWidth).toBeLessThanOrEqual(36.5);
  expect(Math.abs(metrics.imgWidth - metrics.imgHeight)).toBeLessThan(0.5);
  expect(Math.abs(metrics.firstBodyLeft - metrics.contBodyLeft)).toBeLessThan(0.5);
  expect(metrics.speechColor).not.toBe(metrics.quoteColor);
  expect(metrics.thoughtFontStyle).toBe("italic");
}

// [docs/specs/browser_speaker_lines.md] SCENARIO: 1
test(
  "Story log and Story history render consecutive speaker runs with first-line portraits, headerless thoughts, raw edit text, and no overflow",
  needsLayout,
  async ({ page, launch }) => {

  const engine = await launch(
    {
      narration: [
        {
          text:
            "A cool breeze drifts through the tall doorway.\n\n" +
            'Alec: "Everything looks VeryLongUnbrokenIdentifierTokenThatShouldWrapCleanlyAcrossNarrowViewports without overflowing."',
        },
      ],
    },
    { prepareData: prepareSpeakerWorld },
  );
  await openDashboard(page, engine);

  const storyLog = page.locator("#story-log");
  await expect(storyLog.locator(".log-entry.narration").first()).toBeVisible();
  await assertSpeakerRunsInContainer(page, storyLog.locator(".log-entry.narration").first());

  // Edit mode still opens with the exact raw text.
  await storyLog.locator(".log-entry.narration").first().locator(".edit-btn").click();
  await expect(page.locator("#edit-textarea")).toHaveValue(OPENING_RAW);
  await storyLog.locator("[data-editing] .cancel-btn").click();
  await expect(page.locator("#edit-textarea")).toHaveCount(0);

  await sendAction(page, "look around");
  await expect(storyLog.locator(".log-entry.narration")).toHaveCount(2);

  // Check overflow across 1280, 768, and 375 px in Story log and Story history.
  for (const vp of [
    { width: 1280, height: 800 },
    { width: 768, height: 1024 },
    { width: 375, height: 812 },
  ]) {
    await page.setViewportSize(vp);
    await expect.poll(() => page.evaluate(() => window.innerWidth)).toBe(vp.width);

    const logOverflow = await page.evaluate(() => {
      const root = document.documentElement;
      const log = document.getElementById("story-log")!;
      return {
        doc: root.scrollWidth > root.clientWidth,
        log: log.scrollWidth > log.clientWidth,
        avatarWidth: document.querySelector("#story-log .speaker-line img.avatar.round")!.getBoundingClientRect().width,
      };
    });
    expect(logOverflow.doc, `document overflow at ${vp.width}`).toBe(false);
    expect(logOverflow.log, `story-log overflow at ${vp.width}`).toBe(false);
    if (vp.width <= 480) {
      expect(logOverflow.avatarWidth).toBeLessThanOrEqual(32.5);
    } else {
      expect(logOverflow.avatarWidth).toBeGreaterThan(35);
    }
  }

  await page.setViewportSize({ width: 1280, height: 800 });
  await page.locator('[data-tab="story-history"]').click();
  await expect(page.locator("#story-history-tab")).toHaveClass(/active/);
  const historyPanel = page.locator('[data-part="story-history"]');
  await expect(historyPanel.locator(".story-history-msg.is-narration").first()).toBeVisible();
  await assertSpeakerRunsInContainer(page, historyPanel.locator(".story-history-msg.is-narration").first());

  for (const vp of [
    { width: 1280, height: 800 },
    { width: 768, height: 1024 },
    { width: 375, height: 812 },
  ]) {
    await page.setViewportSize(vp);
    await expect.poll(() => page.evaluate(() => window.innerWidth)).toBe(vp.width);

    const histOverflow = await page.evaluate(() => {
      const root = document.documentElement;
      const stream = document.getElementById("story-history-stream")!;
      return {
        doc: root.scrollWidth > root.clientWidth,
        stream: stream.scrollWidth > stream.clientWidth,
      };
    });
    expect(histOverflow.doc, `history document overflow at ${vp.width}`).toBe(false);
    expect(histOverflow.stream, `history stream overflow at ${vp.width}`).toBe(false);
  }
});

// [docs/specs/browser_speaker_lines.md] SCENARIO: 2
test(
  "Story log and Story history apply readable card colours and fall back to the palette for low-contrast colours",
  async ({ page, launch }) => {
    const engine = await launch(
      {},
      {
        prepareData(dir) {
          prepareSpeakerWorld(dir);

          const alecPath = join(dir, "characters/death_flag/alec.json");
          const alec = JSON.parse(readFileSync(alecPath, "utf8"));
          alec.colour = "#7fd9ff";
          writeFileSync(alecPath, JSON.stringify(alec));

          const elizabethPath = join(dir, "characters/death_flag/elizabeth.json");
          const elizabeth = JSON.parse(readFileSync(elizabethPath, "utf8"));
          elizabeth.colour = "#1a1a2e";
          writeFileSync(elizabethPath, JSON.stringify(elizabeth));
        },
      },
    );
    await openDashboard(page, engine);

    const checkEntry = async (container: Locator) => {
      const colors = await container.evaluate((root) => {
        const lines = Array.from(root.querySelectorAll(".speaker-line"));
        const alecSpeech = lines[0]?.querySelector(".speech") as HTMLElement | null;
        const elizabethSpeech = lines[2]?.querySelector(".speech") as HTMLElement | null;
        return {
          alec: alecSpeech ? getComputedStyle(alecSpeech).color : "",
          elizabeth: elizabethSpeech ? getComputedStyle(elizabethSpeech).color : "",
        };
      });
      expect(colors.alec).toBe("rgb(127, 217, 255)");
      expect(colors.elizabeth).not.toBe("");
      expect(colors.elizabeth).not.toBe("rgb(26, 26, 46)");
    };

    const logEntry = page.locator("#story-log .log-entry.narration").first();
    await expect(logEntry).toBeVisible();
    await checkEntry(logEntry);

    await page.locator('[data-tab="story-history"]').click();
    await expect(page.locator("#story-history-tab")).toHaveClass(/active/);
    const histEntry = page.locator('[data-part="story-history"] .story-history-msg.is-narration').first();
    await expect(histEntry).toBeVisible();
    await checkEntry(histEntry);
  },
);
