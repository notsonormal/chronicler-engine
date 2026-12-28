export const lanes = [
  { id: "Page", label: "Dashboard tab" },
  { id: "Server", label: "Server" },
  { id: "Ledger", label: "Revision ledger" },
];
const gameLabel = (g) => (g === "g1" ? "Game 1" : g === "g2" ? "Game 2" : "none");
export const message = (a, from, to) => {
  if (a === "StaleRefused") {
    return [
      { call: "POST with stale X-Chronicler-Game", from: "Page", to: "Server" },
      { refused: `409 active Game changed (no bump, rev ${to.rev})`, from: "Server", to: "Page" },
    ];
  }
  if (a === "ScreenBegin") {
    return [
      { call: "GET /screen", from: "Page", to: "Server" },
      { call: "stamp X-Revision before data", from: "Server", to: "Ledger" },
    ];
  }
  if (a === "ScreenSnapshot") {
    return [{ note: `snapshot active ${gameLabel(to.active)}`, over: "Server" }];
  }
  if (a === "ScreenRespond") {
    return [
      {
        answer: `200 X-Game=${gameLabel(from.inFlight.r1.game)}, X-Revision=${to.rev}`,
        from: "Server",
        to: "Page",
      },
    ];
  }
  return [];
};
