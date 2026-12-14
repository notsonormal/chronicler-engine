// The lanes and the messages of the gate, for the sequence diagrams of `/statechart`: the
// scenarios of `scenarios.mjs`, and the path of a broken rule. An action has no arguments
// here, so each message reads the Job, the Autoplay run or the Game from the change between the two
// states.
export const lanes = [
  { id: "You", label: "Player" },
  { id: "C", label: "GameCatalogue" },
  { id: "P", label: "ActiveGame" },
  { id: "G", label: "GameWriter" },
  { id: "R1", label: "Autoplay run 1" },
  { id: "R2", label: "Autoplay run 2" },
  { id: "J1", label: "Job 1" },
  { id: "J2", label: "Job 2" },
  { id: "J3", label: "Job 3" },
  { id: "L", label: "LLM" },
];

const changed = (a = {}, b = {}) => {
  for (const k of Object.keys(b)) if (JSON.stringify(a[k]) !== JSON.stringify(b[k])) return k;
  return undefined;
};
const added = (a, b) => b.find((x) => !a.includes(x));

// The Game that a request names: the first Game whose holder or failure fields change,
// else the active Game.
const requestGame = (from, to) =>
  changed(from.holder, to.holder) ??
  changed(from.failLine, to.failLine) ??
  changed(from.optFail, to.optFail) ??
  changed(from.gameMode, to.gameMode) ??
  String(from.active);

const holderWords = (h) => {
  if (h.kind === "job") {
    const tail = h.tail && h.tail.length > 0 ? ` (+tail ${h.tail.join(",")})` : "";
    if (h.job === 0) return `tail Jobs ${h.tail.join(",")}`;
    return h.sendFree ? `Job ${h.job} (Send free${tail})` : `Job ${h.job}${tail}`;
  }
  if (h.kind === "run") return `Autoplay run ${h.run}`;
  return "nobody";
};

const failures = (v, g) => {
  const line = v.failLine[g] === 0 ? "no failure line" : "a failure line";
  const options = v.optFail[g] === 0 ? "no Options failure" : "an Options failure";
  return `The Game shows ${line} and ${options}`;
};

const jobKinds = {
  action: "an Action",
  options: "Options",
  impersonate: "an Impersonate Input",
  continue: "a Narration",
  draft: "a Draft",
  use: "a used Draft",
};

const requestWords = { options: "ask for Options", draft: "ask for a Draft", use: "use a Draft" };

const gone = (v, g) => {
  const rows = v.exists.includes(Number(g)) ? `Game ${g} still exists` : `Game ${g} is gone`;
  return v.holder[g].kind === "none" ? `${rows}, with no holder` : `${rows}, and ${holderWords(v.holder[g])} still holds it`;
};

export const message = (action, from, to) => {
  const j =
    Object.keys(to.job).find((id) => from.job[id]?.pc !== to.job[id]?.pc) ??
    changed(from.job, to.job);
  const r = changed(from.run, to.run);
  const J = `J${j}`;
  const R = `R${r}`;
  const moved =
    j !== undefined &&
    to.job[j].pc === "done" &&
    to.job[j].fail === "moved" &&
    from.job[j].pc !== "done";
  const refused = (what) => [
    { refused: `${what}: refused, the holder moved`, from: J, to: "G" },
    { note: `Job ${j} ends and writes nothing more`, over: J },
  ];
  const step = (call, llm) =>
    moved
      ? refused("set the step")
      : [
          { call, from: J, to: "G" },
          { call: llm, from: J, to: "L" },
        ];
  switch (action) {
    case "ClientLoadsScreen":
      return [{ note: `screen loads active Game ${to.shownGame}`, over: "You" }];
    case "ClientTypesDraft":
      return [{ note: `player types a draft for Game ${to.draftGame}`, over: "You" }];
    case "ClientClearsDraft":
      return [{ note: "typed draft clears", over: "You" }];
    case "YouStartAJob": {
      const kind = to.job[from.nextJob].kind;
      const g = to.job[from.nextJob].g;
      const hadTail = from.holder[g].kind === "job" && from.holder[g].job !== 0;
      return [
        { call: requestWords[kind] ?? "send an Action", from: "You", to: "G" },
        {
          note:
            kind === "draft"
              ? `in one hold: the request is saved, and Job ${from.nextJob} holds Game ${g}`
              : hadTail
                ? `Job ${from.holder[g].job} moves to tail; Job ${from.nextJob} holds Game ${g}`
                : `Job ${from.nextJob} holds Game ${g}`,
          over: "G",
        },
      ];
    }
    case "TheAcceptCannotRead":
      return [
        { call: "send an Action", from: "You", to: "G" },
        { note: "the accept cannot read the story: it saves a failure line, and no Job starts", over: "G" },
      ];
    case "YouStartAutoplay":
      return [
        { call: "start Autoplay", from: "You", to: "G" },
        { note: `Autoplay run ${from.nextRun} holds Game ${to.run[from.nextRun].g}`, over: "G" },
      ];
    case "YouPressStop": {
      const g = requestGame(from, to);
      const h = from.holder[g];
      const what =
        h.kind === "none" ? "the Game is idle" : `the holder (${holderWords(h)}) goes, and its work is cut off`;
      return [
        { call: "press Stop", from: "You", to: "G" },
        { note: `${what}. ${failures(to, g)}`, over: "G" },
      ];
    }
    case "YouReadStatus": {
      const g = changed(from.statusAns, to.statusAns) ?? String(from.active);
      return [
        { call: "read status", from: "You", to: "G" },
        { answer: `status: ${to.statusAns[g]}`, from: "G", to: "You" },
      ];
    }
    case "TheStatusReadsFailLine":
      return [{ note: "deferred second status read", over: "G" }];
    case "YouResetTheGame": {
      const n = added(from.exists, to.exists);
      return [
        { call: `reset Game ${from.active}`, from: "You", to: "C" },
        { call: "take the lock of the pointer", from: "C", to: "P" },
        { call: `create Game ${n}, remove Game ${from.active}`, from: "C", to: "G" },
        { note: `in one hold: Game ${n} exists. ${gone(to, from.active)}`, over: "G" },
      ];
    }
    case "TheResetMovesThePointer":
      return [
        { call: `make Game ${to.active} active`, from: "C", to: "P" },
        { note: `Game ${to.active} is active. The lock goes`, over: "P" },
      ];
    case "YouCreateAGame": {
      const n = added(from.exists, to.exists);
      return [
        { call: "create a Game", from: "You", to: "C" },
        { call: "take the lock of the pointer", from: "C", to: "P" },
        { call: `create Game ${n}`, from: "C", to: "G" },
      ];
    }
    case "TheCreateMovesThePointer":
      return [
        { call: `make Game ${to.active} active`, from: "C", to: "P" },
        { note: `Game ${to.active} is active. The lock goes`, over: "P" },
      ];
    case "YouDeleteAGame": {
      const g = added(from.pending.delete, to.pending.delete);
      return [
        { call: `delete Game ${g}`, from: "You", to: "C" },
        { call: "take the lock of the pointer", from: "C", to: "P" },
        { answer: `Game ${from.active} is active`, from: "P", to: "C" },
      ];
    }
    case "TheDeleteRemovesTheGame": {
      const g = added(to.pending.delete, from.pending.delete);
      return [
        { call: `remove Game ${g}`, from: "C", to: "G" },
        { note: `in one hold: ${gone(to, g)}`, over: "G" },
        { note: "the lock of the pointer goes", over: "P" },
      ];
    }
    case "YouSwitchTheGame": {
      const g = added(from.pending.switch, to.pending.switch);
      return [
        { call: `switch to Game ${g}`, from: "You", to: "C" },
        { call: "take the lock of the pointer", from: "C", to: "P" },
        { note: `Game ${g} exists`, over: "C" },
      ];
    }
    case "TheSwitchSetsThePointer":
      return [
        { call: `make Game ${to.active} active`, from: "C", to: "P" },
        { note: `Game ${to.active} is active. The lock goes`, over: "P" },
      ];
    case "YouEditAMessage":
      return [
        { call: "edit a Message", from: "You", to: "G" },
        { note: to.storyBusy ? "the Game is busy, and the edit lands" : "the Game is idle, so the edit lands", over: "G" },
      ];
    case "YouShowADraft":
      return [
        { call: "show another Draft", from: "You", to: "G" },
        { note: to.storyBusy ? "the Game is busy, and the show lands" : "the Game is idle, so the show lands", over: "G" },
      ];
    case "YouSwitchOrDeleteASwipe":
      return [
        { call: "switch a Swipe", from: "You", to: "G" },
        {
          note: `the Swipe switch lands. ${failures(to, requestGame(from, to))}`,
          over: "G",
        },
      ];
    case "YouSaveTheGameSettings": {
      const g = requestGame(from, to);
      const modeWord = to.gameMode[g] === "novel" ? "Novel" : "Interactive Fiction";
      const locked = from.holder[g].kind === "run" || (from.holder[g].kind === "job" && !from.holder[g].sendFree);
      return [
        { call: `save Game settings (${modeWord})`, from: "You", to: "G" },
        {
          note: locked
            ? "held during locked phase, and the Save lands"
            : `mode and presets verified inside hold; saved (${modeWord})`,
          over: "G",
        },
      ];
    }
    case "TheConfigSaveLands":
      return [{ note: "deferred Game settings write commits", over: "G" }];
    case "AJobStartsAGeneration": {
      const writes = to.job[j].pc === "memory";
      const call = from.job[j].kind === "draft" ? "Draft call" : "narrator call";
      return step("set the step", writes ? "story memory writer call" : call);
    }
    case "TheMemoryWriterAnswers":
      return [{ answer: "the memory entries", from: "L", to: J }];
    case "TheDraftMemoryWriterAnswers":
      return [{ answer: "the memory entries", from: "L", to: J }];
    case "TheDraftMemoryIsSaved":
      return moved
        ? refused("save the memory entries")
        : [{ call: "save the memory entries on the Message that the Draft rewrites", from: J, to: "G" }];
    case "TheMemoryWriterFails":
      return [
        { failed: "the call fails", from: "L", to: J },
        { note: "the Job keeps the earlier memory entries", over: J },
      ];
    case "TheNextMemoryCallStarts":
      return step("set the step", "story memory writer call");
    case "TheNarrationStepReturns":
      return step("set the step", from.job[j].kind === "draft" ? "Draft call" : "narrator call");
    case "TheNarratorAnswers":
      return [{ answer: "the text", from: "L", to: J }];
    case "TheNarratorFails":
      return [{ failed: "the call fails", from: "L", to: J }];
    case "TheDraftCallAnswers":
      return [{ answer: "the Draft", from: "L", to: J }];
    case "TheDraftCallFails":
      return [{ failed: "the call fails", from: "L", to: J }];
    case "TheDraftIsSaved":
      return moved ? refused("save the Draft") : [{ call: "save the Draft", from: J, to: "G" }];
    case "TheUsedDraftIsSaved":
      return moved
        ? refused("save the Draft as a Swipe")
        : [{ call: "save the Draft as a new Swipe, and mark the Draft used", from: J, to: "G" }];
    case "TheTextIsSaved": {
      const firstOfAction = from.job[j].kind === "action" && from.job[j].gen === "first";
      const save = firstOfAction ? "save the Input and its text" : "save the text";
      if (moved) return refused(save);
      return [{ call: save, from: J, to: "G" }];
    }
    case "TheAnalysisStarts":
      return step("set the step", "Quantifier call");
    case "TheAnalysisAnswers":
      return [{ answer: "the Quantifier result", from: "L", to: J }];
    case "TheStateIsSaved": {
      if (moved) return refused("save the state");
      const fires = to.job[j].gen === "event" && from.job[j].gen === "first";
      return [
        { call: "save the state", from: J, to: "G" },
        ...(fires ? [{ note: "a Trigger fired: an event Narration follows", over: J }] : []),
      ];
    }
    case "TheOptionsRunFollows": {
      const g = from.job[j].g;
      const freed = to.holder[g].kind === "job" && to.holder[g].sendFree && !from.holder[g].sendFree;
      return [
        ...(moved ? refused("release Send") : freed ? [{ call: "release Send (send_free)", from: J, to: "G" }] : []),
        { note: "the Options run follows", over: J },
      ];
    }
    case "TheJobSkipsTheOptionsRun": {
      const g = from.job[j].g;
      const freed = to.holder[g].kind === "job" && to.holder[g].sendFree && !from.holder[g].sendFree;
      return [
        ...(moved ? refused("release Send") : freed ? [{ call: "release Send (send_free)", from: J, to: "G" }] : []),
        { note: "the Job has no Options run", over: J },
      ];
    }
    case "TheOptionsRunStarts":
      return step("set the step", "Options call");
    case "TheOptionsCallEnds":
      return to.job[j].optRes === "offered"
        ? [{ answer: "the Options", from: "L", to: J }]
        : [{ failed: "the call fails", from: "L", to: J }];
    case "TheOptionsAreSaved": {
      if (moved) return refused("save the Options");
      const g = from.job[j].g;
      const fenced = !from.job[j].canOpt || from.job[j].optStale;
      if (fenced) {
        return [{ refused: "save the Options: dropped by tail fence", from: J, to: "G" }];
      }
      return [
        {
          call: from.job[j].optRes === "unavailable" ? "save the Options failure" : "save the Options",
          from: J,
          to: "G",
        },
      ];
    }
    case "TheWriteAheadPlans":
      return to.job[j].pc === "drop"
        ? [{ note: "the plan of the next history cut finds no Message to write", over: J }]
        : [
            { note: "the next history cut drops Messages that no memory entry covers", over: J },
            ...step("set the step", "story memory writer call"),
          ];
    case "TheWriteAheadCallAnswers":
      return [{ answer: "the memory entries", from: "L", to: J }];
    case "TheWriteAheadCallFails":
      return [
        { failed: "the call fails", from: "L", to: J },
        { note: "the Job keeps the memory entries it saved, and ends with no failure line", over: J },
      ];
    case "TheWriteAheadIsSaved":
      return moved
        ? refused("save the memory entries")
        : [{ call: "save the memory entries", from: J, to: "G" }];
    case "TheWriteAheadSaveFails":
      return moved
        ? refused("save the memory entries")
        : [
            { call: "save the memory entries", from: J, to: "G" },
            { failed: "the save fails", from: "G", to: J },
            { note: "the Job ends with no failure line", over: J },
          ];
    case "TheNextWriteAheadCallStarts":
      return step("set the step", "story memory writer call");
    case "TheFailureLineIsSaved":
      return moved
        ? refused("save the failure line")
        : [{ call: "save the failure line", from: J, to: "G" }];
    case "TheJobEnds": {
      const h = to.holder[from.job[j].g];
      const stays =
        h.kind === "none"
          ? "the holder goes"
          : `the holder stays (${holderWords(h)})`;
      return [
        { call: "let go of the Game", from: J, to: "G" },
        { note: stays, over: "G" },
      ];
    }
    case "TheRunAccepts": {
      const b = to.run[r];
      let answer;
      if (b.pc === "job") answer = `accepted: Job ${b.job} writes ${jobKinds[to.job[b.job].kind]}`;
      else if (b.end === "budget") answer = "the budget is spent. The holder goes";
      else if (b.end === "notAccepted") answer = "the story cannot be read. A failure line, and the holder goes";
      else answer = "the Autoplay run holds the Game no more";
      return [
        { call: "accept the next Job", from: R, to: "G" },
        ...(b.done > from.run[r].done ? [{ note: `cycle ${b.done} is counted`, over: "G" }] : []),
        { answer, from: "G", to: R },
      ];
    }
    case "TheRunSeesItsJobEnd": {
      const b = to.run[r];
      let note = "its Job ended, so the Autoplay run accepts the next Job";
      if (b.pc === "end") note = b.end === "jobFailed" ? "its Job failed, so the Autoplay run ends" : "its Job was cut off, so the Autoplay run ends";
      return [{ note, over: R }];
    }
    case "TheRunEnds": {
      const h = to.holder[from.run[r].g];
      let note = "the holder goes";
      if (h.kind !== "none") note = `the holder is ${holderWords(h)}, so it stays`;
      else if (from.holder[from.run[r].g].kind === "none") note = "the Game is already idle";
      return [
        { call: "end the Autoplay run", from: R, to: "G" },
        { note, over: "G" },
      ];
    }
  }
  return [{ note: action, over: "G" }];
};
