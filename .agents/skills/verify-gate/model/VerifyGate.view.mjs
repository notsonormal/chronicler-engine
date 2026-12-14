export const title = "The gate of one Game";

const live = (j) => j.pc !== "idle" && j.pc !== "done";

const holderWords = (h) => {
  if (h.kind === "job") {
    const tail = h.tail && h.tail.length > 0 ? ` (+ ${h.tail.length} tail)` : "";
    if (h.job === 0) return `tail Jobs finish${tail}`;
    return h.sendFree ? `Job ${h.job} (Send free${tail})` : `a Job runs${tail}`;
  }
  if (h.kind === "run") return h.job === 0 ? "a run holds it, between two Jobs" : "a Job of a run runs";
  return "idle";
};

export const state = (v) => {
  const games = Object.keys(v.holder);
  const shown = games.find((g) => v.exists.includes(Number(g))) ?? games[0];
  let words = `Game ${shown}: ${holderWords(v.holder[shown])}`;
  if (v.failLine[shown] !== 0) words += ", with a failure line";
  const cutLive = Object.keys(v.job).some((j) => v.cut.includes(Number(j)) && live(v.job[j]));
  if (cutLive) words += "; a cut-off Job still runs";
  if (v.pending.delete.length > 0) words += "; a delete passed its check";
  if (v.pending.switch.length > 0) words += "; a switch read its Game";
  return words;
};

export const group = (v) => {
  const busy = Object.values(v.holder).some((h) => h.kind !== "none");
  return busy ? "Busy" : "Idle";
};

export const colors = { Idle: "teal", Busy: "blue" };

const labels = {
  ClientLoadsScreen: "the screen loads the active Game",
  ClientTypesDraft: "the player starts typing an Action",
  ClientClearsDraft: "the typed draft clears",
  YouStartAJob: "you send an Action, ask for Options or a Draft, or use a Draft",
  TheAcceptCannotRead: "the accept cannot read the story",
  YouStartAutoplay: "you start Autoplay",
  YouPressStop: "you press Stop",
  YouReadStatus: "status read checks the Game",
  TheStatusReadsFailLine: "status read finishes its second step",
  YouResetTheGame: "you reset the Game",
  TheResetMovesThePointer: "the new Game becomes active",
  YouCreateAGame: "you create a Game",
  TheCreateMovesThePointer: "the created Game becomes active",
  YouDeleteAGame: "you delete another Game, and it is not the active one",
  TheDeleteRemovesTheGame: "the delete removes the Game",
  YouSwitchTheGame: "you switch to another Game, and it exists",
  TheSwitchSetsThePointer: "the switch moves the pointer",
  YouEditAMessage: "you edit a Message",
  YouShowADraft: "you show another Draft",
  YouSwitchOrDeleteASwipe: "you switch a Swipe or delete the last Message",
  YouSaveTheGameSettings: "you save the Game settings",
  TheConfigSaveLands: "a deferred settings write commits",
  AJobStartsAGeneration: "the Job starts its narrator call or its story memory writer call",
  TheMemoryWriterAnswers: "the story memory writer answers",
  TheDraftMemoryWriterAnswers: "the story memory writer answers",
  TheDraftMemoryIsSaved: "the memory entries are saved on the Message that the Draft rewrites",
  TheMemoryWriterFails: "the story memory writer call fails",
  TheNextMemoryCallStarts: "the Job starts its next story memory writer call",
  TheNarrationStepReturns: "the Job starts its narrator call",
  TheNarratorAnswers: "the narrator answers",
  TheNarratorFails: "the narrator call fails",
  TheDraftCallAnswers: "the Draft call answers",
  TheDraftCallFails: "the Draft call fails",
  TheDraftIsSaved: "the Draft is saved",
  TheUsedDraftIsSaved: "the used Draft is saved as a new Swipe",
  TheTextIsSaved: "the text is saved",
  TheAnalysisStarts: "the analysis starts",
  TheAnalysisAnswers: "the analysis answers",
  TheStateIsSaved: "the new state is saved",
  TheOptionsRunFollows: "the Options run follows",
  TheJobSkipsTheOptionsRun: "the Job has no Options run",
  TheOptionsRunStarts: "the Options call starts",
  TheOptionsCallEnds: "the Options call ends",
  TheOptionsAreSaved: "the Options are saved or fenced out",
  TheWriteAheadPlans: "the Job plans the next history cut, and writes ahead or ends",
  TheWriteAheadCallAnswers: "the story memory writer answers",
  TheWriteAheadCallFails: "the story memory writer call fails",
  TheWriteAheadIsSaved: "the memory entries are saved",
  TheWriteAheadSaveFails: "the save of the memory entries fails",
  TheNextWriteAheadCallStarts: "the Job starts its next story memory writer call",
  TheFailureLineIsSaved: "the failure line is saved",
  TheJobEnds: "the Job ends",
  TheRunAccepts: "the run takes its next step",
  TheRunSeesItsJobEnd: "the run sees its Job end",
  TheRunEnds: "the run ends",
};

export const step = (action) => labels[action] ?? action;

export { lanes, message } from "../diagrams/sequence.view.mjs";
