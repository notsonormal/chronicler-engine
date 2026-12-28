export const title = "The life of one Game";
export const state = (v) => {
  if (!v.exists.g1) return "No Game";
  const who = v.active === "g1" ? "Active Game" : "Another Game is active";
  const job = !v.busy.g1
    ? "idle"
    : v.sendHeld.g1
      ? "a Job holds Send"
      : "Job tail runs, Send is free";
  return `${who}: ${job}`;
};
const words = {
  Create: "create a Game",
  Switch: "switch Games",
  Delete: "delete it",
  Reset: "reset it",
  JobStart: "a Job starts",
  JobReleaseSend: "Send is freed",
  JobCommit: "the Job ends",
  Stop: "press Stop",
};
export const step = (a) => words[a] ?? null;
export const group = (v) => (!v.exists.g1 ? "None" : v.busy.g1 ? "Busy" : "Idle");
export const colors = { None: "tan", Idle: "teal", Busy: "blue" };
