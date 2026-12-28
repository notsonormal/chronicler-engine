export const title = "Steps of a single Job";
const labels = {
  Write: "Writing Narration",
  Quantify: "Quantifying",
  Event: "Generating event",
  Options: "Making Options",
  WriteAhead: "Writing story memory",
};
const holds = (j) =>
  ["Write", "Quantify", "Event"].includes(j.step) ||
  j.kind === "Opts" ||
  j.fail !== "none" ||
  (j.step === "WriteAhead" && !j.narr);
export const group = (v) => {
  const j = v.jb["1"];
  if (j.st === "new") return "ready";
  if (j.st === "live") {
    return holds(j) ? "held" : "free";
  }
  if (v.G.g1.box === "sent" || v.G.g1.failure !== "none") return "failed";
  return "ready";
};
export const state = (v) => {
  const j = v.jb["1"];
  if (j.st === "new") return "Idle";
  if (j.st === "live") {
    if (j.step === "Options" && j.fail !== "none") return "Making Options (failed, Send held)";
    return labels[j.step];
  }
  if (v.G.g1.box === "sent") return "Done: Action returned to box";
  if (v.G.g1.failure !== "none") return "Done: failure line shown";
  if (j.st === "dead") return "Done: stopped";
  return "Done: idle";
};
export const step = (a, from, to) => {
  const j1 = from.jb["1"];
  const j2 = to.jb["1"];
  if (a === "Typing" || a === "LateAnswer") return null;
  if (a === "SendAccept") return "press Send";
  if (a === "Stop" || a === "StopOn") {
    if (j1.step === "Write") {
      return to.G.g1.box === "sent"
        ? "press Stop, Action returned"
        : "press Stop (new text in box)";
    }
    return "press Stop";
  }
  if (a === "WriteOk") return "Narration saved";
  if (a === "WriteFails") {
    return to.G.g1.box === "sent"
      ? "Narrator call fails, Action returned"
      : "Narrator call fails (new text in box)";
  }
  if (a === "QuantifyOk") {
    if (j2.step === "Event") return "Trigger fires";
    if (j2.step === "Options") return "reading saved, Options on";
    if (j2.step === "WriteAhead") return "reading saved, write ahead";
    return "reading saved";
  }
  if (a === "QuantifyFails") {
    return j2.step === "Options" ? "reading fails, Options on" : "reading fails";
  }
  if (a === "EventOk") return "event Narration saved";
  if (a === "EventFails") {
    return j2.step === "Options" ? "event fails, Options on" : "event fails";
  }
  if (a === "OptionsDone") {
    return j2.step === "WriteAhead" ? "Options finish, write ahead" : "Options finish";
  }
  if (a === "WriteAheadDone") return "story memory finishes";
  return null;
};
export const colors = { ready: "teal", held: "orange", free: "blue", failed: "pink" };
