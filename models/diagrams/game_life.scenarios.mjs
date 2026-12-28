export const scenarios = {
  "game-life-delete-or-reset-while-busy": {
    title: "Delete or reset of a Game during a running Job",
    steps: [
      "Create(CHOOSE g \\in Games : ~exists[g])",
      "Create(CHOOSE g \\in Games : ~exists[g])",
      "JobStart(CHOOSE g \\in Games : g # active)",
      "Delete(CHOOSE g \\in Games : g # active)",
      "DropLate(CHOOSE g \\in Games : late[g] > 0)",
      "JobStart(active)",
      "Reset(active)",
      "DropLate(CHOOSE g \\in Games : late[g] > 0)",
    ],
    rule: "DeleteNeverRemovesActive",
    spec: "[docs/specs/games.md] SCENARIO: 14, 20; [docs/specs/reset.md] SCENARIO: 3, 8",
  },
};
