// How the Game settings save (mode and preset selection) interacts with the busy phases of one Game.
export const title = "Game settings selection and lock phases of one Game";

const modeName = (m) => (m === "novel" ? "Novel" : "Interactive Fiction");

export const state = (v) => {
  const h = v.holder[1];
  const m = modeName(v.gameMode[1]);
  if (h.kind === "run") return `Autoplay holds it (${m}, Save locked)`;
  if (h.kind === "job") {
    return h.sendFree ? `Job Send free (${m}, Save open)` : `Job active phase (${m}, Save locked)`;
  }
  return `Idle (${m}, Save open)`;
};

export const group = (v) => {
  const h = v.holder[1];
  if (h.kind === "run") return "Locked";
  if (h.kind === "job" && !h.sendFree) return "Locked";
  return h.kind === "none" ? "Idle" : "SendFree";
};

export const colors = { Idle: "teal", SendFree: "blue", Locked: "orange" };

export const step = (action, from, to) => {
  switch (action) {
    case "YouStartAJob": return "the player sends an Action";
    case "YouStartAutoplay": return "the player starts Autoplay";
    case "YouPressStop": return "the player presses Stop";
    case "TheOptionsRunFollows":
    case "TheJobSkipsTheOptionsRun":
      return to.holder[1].sendFree && !from.holder[1].sendFree ? "the Quantifier finishes and frees Send" : null;
    case "TheJobEnds": return "the Job ends";
    case "TheRunAccepts":
      if (to.holder[1].kind === "run") return null;
      return "the Autoplay run finishes";
    case "TheRunEnds": return "the Autoplay run ends";
    case "YouSaveTheGameSettings":
      return to.gameMode[1] === "novel" ? "save Game settings -> Novel" : "save Game settings -> Interactive Fiction";
  }
  return null;
};
