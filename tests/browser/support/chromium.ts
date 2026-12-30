/**
 * A test with one of these runs on Chromium also when the other tests run on Lightpanda.
 * Each constant says what the test reads or does that Lightpanda cannot give.
 */
const chromium = { tag: "@chromium" };

/**
 * The test reads the size, place or scroll of an element, or needs a control inside a small
 * window or a scroll box. Lightpanda's layout is a rough model, so such a check can pass there
 * although the page is wrong.
 */
export const needsLayout = chromium;

/** The test reads what a `::before` or `::after` rule draws, which Lightpanda does not compute. */
export const needsPseudoElementStyle = chromium;

/** The test reads what a `:placeholder-shown` rule shows, which Lightpanda does not match. */
export const needsPlaceholderShown = chromium;

/** The test reads that a file input is empty after a reset, which Lightpanda does not clear. */
export const needsFileInputReset = chromium;

/**
 * The test is here for its clicks: on Lightpanda a click does not prove that nothing covers the
 * control and that it is in its place. These tests and the other @chromium ones together click
 * the main controls. Some smaller ones, such as buttons inside a dialog and the Details of an
 * error, are clicked only on Lightpanda. The comment above each of these tests names its share, so
 * keep that control clicked, or tag another test that clicks it. A new main control needs one test
 * with this tag that clicks it. A test whose own claim is that a control takes clicks has this
 * constant too.
 */
export const needsRealClicks = chromium;

/**
 * The test opens an error detail, and any scroll closes one. Lightpanda can click before the
 * story log has scrolled to its new end, and then that scroll closes the detail.
 */
export const needsScrollBeforeClick = chromium;

/**
 * The test exercises browser-side persistence (`indexedDB`, `BroadcastChannel`, `navigator.locks`,
 * and `FormData` `Blob` parts) that Lightpanda does not provide.
 */
export const needsBrowserStorage = chromium;
