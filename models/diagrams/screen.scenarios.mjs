export const scenarios = {
  "screen-stale-page-refused": {
    title: "Stale page refused with 409 and no revision bump",
    steps: [
      'StaleRefused("other")',
      "ScreenBegin(CHOOSE r \\in ScreenReqs : TRUE)",
      "ScreenSnapshot(CHOOSE r \\in ScreenReqs : TRUE)",
      "ScreenRespond(CHOOSE r \\in ScreenReqs : TRUE)",
    ],
    rule: "RevNeverAheadOfState",
    spec: "[docs/specs/screen.md] SCENARIO: 4, 7",
  },
};
