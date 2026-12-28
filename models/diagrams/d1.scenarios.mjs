export const scenarios = {
  "d1-stop-during-narrator": {
    title: "Stop during narrator call",
    steps: [
      "Typing",
      'SendAccept(active, "typed")',
      "StopOn(active)",
      "LateAnswer(1)",
    ],
    rule: "StopLeavesIdle",
    spec: "[docs/specs/dashboard.md] SCENARIO: 4, 5",
  },
  "d1-late-options-dropped": {
    title: "Late Options dropped after a newer Narration",
    steps: [
      "Typing",
      'SendAccept(active, "typed")',
      "WriteOk(1)",
      "QuantifyOk(1, FALSE, FALSE, FALSE)",
      "Typing",
      'SendAccept(active, "typed")',
      "WriteOk(2)",
      "OptionsDone(1, TRUE)",
    ],
    rule: "LateOptionsDropped",
    spec: "[docs/specs/options.md] SCENARIO: 25",
  },
  "d1-stop-ends-autoplay": {
    title: "Stop ends an Autoplay run",
    steps: [
      "StartRun(active)",
      "RunNext(active)",
      "StopOn(active)",
      "LateAnswer(1)",
    ],
    rule: "StopLeavesIdle",
    spec: "[docs/specs/autoplay.md] SCENARIO: 8",
  },
};
