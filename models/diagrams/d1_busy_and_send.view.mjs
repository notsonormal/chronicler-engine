export const title = "When can I press Send?";
const live = (v) => Object.values(v.jb).filter((j) => j.st === "live");
const holds = (j) =>
  ["Write", "Quantify", "Event"].includes(j.step) ||
  j.kind === "Opts" ||
  j.fail !== "none" ||
  (j.step === "WriteAhead" && !j.narr);
const front = (v) => live(v).find(holds);
export const group = (v) => {
  if (v.G.g1.run === "on") return "autoplay";
  if (front(v)) return "held";
  if (live(v).length) return "free";
  return v.G.g1.failure !== "none" ? "failed" : "ready";
};
export const state = (v) => {
  if (v.G.g1.run === "on") {
    return live(v).length ? "No: Autoplay runs a Job" : "No: Autoplay holds Send";
  }
  const f = front(v);
  if (f) {
    return f.step === "Write" ? "No: writing Narration" : "No: reading story";
  }
  if (live(v).length) return "Yes: Options run in tail";
  return v.G.g1.failure !== "none" ? "Yes: failure line shows" : "Yes: idle";
};
const words = {
  Typing: null,
  SendAccept: "press Send",
  StartRun: "start Autoplay",
  RunNext: "Autoplay starts Job",
  RunRelease: "Budget ends Autoplay",
  StopOn: "press Stop",
  Stop: "press Stop",
  WriteOk: "Narration saved",
  WriteFails: "call fails",
  QuantifyOk: "reading saved",
  EventOk: "event saved",
  OptionsDone: "Options finish",
  LateAnswer: null,
};
export const step = (a) => (a in words ? words[a] : null);
export const colors = { autoplay: "blue", held: "orange", free: "teal", ready: "teal", failed: "pink" };
