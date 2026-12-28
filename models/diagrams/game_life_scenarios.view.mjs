export const lanes = [
  { id: "Player", label: "Player" },
  { id: "Engine", label: "Engine" },
  { id: "Model", label: "Model" },
];
const targetGame = (v) => (v.lastTarget === "g1" ? "Game 1" : v.lastTarget === "g2" ? "Game 2" : "Game");
export const message = (a, from, to) => {
  const g = targetGame(to);
  if (a === "Create") {
    return [
      { call: `create ${g}`, from: "Player", to: "Engine" },
      { answer: `${g} is active`, from: "Engine", to: "Player" },
    ];
  }
  if (a === "JobStart") {
    return [
      { call: `start Job on ${g}`, from: "Player", to: "Engine" },
      { call: `call model for ${g}`, from: "Engine", to: "Model" },
    ];
  }
  if (a === "Delete") {
    return [
      { call: `delete non-active ${g}`, from: "Player", to: "Engine" },
      { note: `kill ${g} Job, keep active Game intact`, over: "Engine" },
      { answer: `${g} deleted`, from: "Engine", to: "Player" },
    ];
  }
  if (a === "Reset") {
    return [
      { call: `reset active ${g}`, from: "Player", to: "Engine" },
      { note: `kill ${g} Job, bump incarnation`, over: "Engine" },
      { answer: `${g} reset and idle`, from: "Engine", to: "Player" },
    ];
  }
  if (a === "DropLate") {
    return [
      { answer: `late answer for ${g}`, from: "Model", to: "Engine" },
      { note: "drop late answer (old incarnation)", over: "Engine" },
    ];
  }
  return [];
};
