export const lanes = [
  { id: "Player", label: "Player" },
  { id: "Engine", label: "Engine" },
  { id: "Model", label: "Model" },
  { id: "Dock", label: "Options dock" },
];
const currentJob = (from, to) => {
  for (const id of Object.keys(to.jb)) {
    if (from.jb[id]?.step !== to.jb[id]?.step || from.jb[id]?.st !== to.jb[id]?.st) return id;
  }
  return "";
};
export const message = (a, from, to) => {
  if (a === "Typing") return [{ call: "type Action", from: "Player", to: "Engine" }];
  if (a === "SendAccept") {
    const id = String(to.next - 1);
    return [
      { call: `POST /action (Job ${id})`, from: "Player", to: "Engine" },
      { call: `call Narrator (Job ${id})`, from: "Engine", to: "Model" },
    ];
  }
  if (a === "StartRun") return [{ call: "start Autoplay run", from: "Player", to: "Engine" }];
  if (a === "RunNext") {
    const id = String(to.next - 1);
    const j = to.jb[id];
    const kind = j && j.kind === "Imp" ? "Impersonate" : "Action";
    return [
      { note: `Autoplay starts ${kind} Job ${id}`, over: "Engine" },
      { call: `call Narrator (Job ${id})`, from: "Engine", to: "Model" },
    ];
  }
  if (a === "WriteOk") {
    const id = currentJob(from, to);
    return [
      { answer: `Narration text (Job ${id})`, from: "Model", to: "Engine" },
      { note: `save Narration ${id}, clear dock`, over: ["Engine", "Dock"] },
      { call: `call Quantifier (Job ${id})`, from: "Engine", to: "Model" },
    ];
  }
  if (a === "QuantifyOk") {
    const id = currentJob(from, to);
    const out = [{ answer: `state update (Job ${id})`, from: "Model", to: "Engine" }];
    if (id && to.jb[id]?.step === "Options" && from.jb[id]?.step === "Quantify") {
      out.push({ note: `Send is free, Job ${id} enters Options tail`, over: "Engine" });
      out.push({ call: `call Options Agent (Job ${id})`, from: "Engine", to: "Model" });
    }
    return out;
  }
  if (a === "OptionsDone") {
    const id = currentJob(from, to);
    const stale = from.G.g1.narr > Number(id) || from.G.g1.dockSet > Number(id);
    const failed = to.G.g1.dockFail !== from.G.g1.dockFail;
    return [
      { answer: failed ? `Options call fails (Job ${id})` : `Options set (Job ${id})`, from: "Model", to: "Engine" },
      stale
        ? { refused: `drop late Options from Job ${id} (newer Narration saved)`, from: "Engine", to: "Dock" }
        : failed
          ? { refused: `show Options failure in dock (Job ${id})`, from: "Engine", to: "Dock" }
          : { call: `show Options from Job ${id} in dock`, from: "Engine", to: "Dock" },
    ];
  }
  if (a === "StopOn" || a === "Stop") {
    const gaveBack = from.G.g1.box === "empty" && to.G.g1.box === "sent";
    const wasRun = from.G.g1.run === "on" && to.G.g1.run === "off";
    return [
      { call: "POST /status/reset-busy", from: "Player", to: "Engine" },
      {
        answer: wasRun
          ? "clear Autoplay run and Job (idle)"
          : gaveBack
            ? "idle, return Action to box"
            : "idle",
        from: "Engine",
        to: "Player",
      },
    ];
  }
  if (a === "LateAnswer") {
    return [
      { answer: "late model answer", from: "Model", to: "Engine" },
      { note: "dropped: Job stopped, nothing written", over: "Engine" },
    ];
  }
  return [];
};
