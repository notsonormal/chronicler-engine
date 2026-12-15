// The two failures that the dashboard of one Game shows and the atomic status read that inspects them.
export const title = "The failure line, the Options failure, and status read of one Game";

const line = (v) => (v.failLine[1] === 0 ? "No failure line" : "A failure line");
const options = (v) => (v.optFail[1] === 0 ? "no Options failure" : "an Options failure");
const statusLabel = (s) => {
  if (s === "busy") return "; status read: Busy";
  if (s === "failed") return "; status read: Failure line";
  if (s === "idle") return "; status read: Ready";
  return "";
};

export const state = (v) => `${line(v)}, ${options(v)}${statusLabel(v.statusAns[1])}`;

export const group = (v) => (v.failLine[1] === 0 && v.optFail[1] === 0 ? "Clear" : "Failure");
export const colors = { Clear: "teal", Failure: "orange" };

export const step = (action, from, to) => {
  switch (action) {
    case "YouStartAJob": return "the accept of a request";
    case "TheAcceptCannotRead": return "an accept cannot read the story";
    case "YouPressStop": return "the player presses Stop";
    case "YouReadStatus": return `status read answers ${to.statusAns[1]}`;
    case "YouSwitchOrDeleteASwipe": return "a Swipe switch or delete";
    case "TheTextIsSaved": return "the save of a Narration";
    case "TheUsedDraftIsSaved": return "the save of a used Draft of a Narration";
    case "TheOptionsAreSaved":
      return to.optFail[1] === 0 ? "the save of a set of Options" : "the save of the Options failure";
    case "TheFailureLineIsSaved": return "the save of the failure line of a Job";
    case "TheJobEnds": return "the Job ends";
    case "TheOptionsRunFollows":
    case "TheJobSkipsTheOptionsRun":
      return "Send is freed";
    case "TheRunAccepts":
      return to.failLine[1] === 0 ? "the accept of a request" : "an accept cannot read the story";
    case "TheRunEnds": return "the Autoplay run ends";
  }
  return null;
};
