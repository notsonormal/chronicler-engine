export const title = "Screen sync, GET /screen order, and dialog wait";
export const group = (v) => {
  const r = v.inFlight.r1;
  if (r.open) return "screen";
  if (v.pendingBumps > 0) return "pending";
  if (v.dialogWait > 0) return "waiting";
  if (v.rev > 0 && !v.lastWriteOK) return "refused";
  return "ready";
};
export const state = (v) => {
  const r = v.inFlight.r1;
  if (r.open) {
    return r.hasSnap ? "GET /screen: snapshot taken" : "GET /screen: X-Revision stamped";
  }
  if (v.pendingBumps > 0) return "Committed, bump pending";
  if (v.dialogWait > 0) return "Dialog saved, waiting for screen";
  if (v.rev > 0 && !v.lastWriteOK) return "Stale or rejected (no bump)";
  return "Synced";
};
const writes = new Set([
  "CommitData",
  "GameCreate",
  "GameSwitch",
  "GameDelete",
  "GameReset",
  "BusyStart",
  "PendingClear",
  "BusyEnd",
]);
export const step = (a, from, to) => {
  if (writes.has(a)) return "commit visible change";
  if (a === "Bump") return "bump revision";
  if (a === "ScreenBegin") return "GET /screen stamps X-Revision";
  if (a === "ScreenSnapshot") return "GET /screen takes snapshot";
  if (a === "ScreenRespond") return "GET /screen replies 200";
  if (a === "StaleRefused") return "stale X-Chronicler-Game (409)";
  if (a === "WriteRejected") return "write refused";
  if (a === "PostStamp" && to.dialogWait > from.dialogWait) return "dialog save waits";
  return null;
};
export const colors = {
  ready: "teal",
  pending: "orange",
  screen: "blue",
  waiting: "purple",
  refused: "pink",
};
