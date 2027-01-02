// The server stores nothing of "Try it", so the browser holds the answers: a reload of the screen, after an
// edit of the World for one, plays the same answers again.
(() => {
  const storageKey = (form) => "chronicle.try." + form.dataset.try;

  // Keeps the answers of the form, or takes up the held ones on a form that the screen has just opened.
  function settle() {
    const form = document.querySelector("form[data-try]");
    if (!form) return;
    const play = form.elements.play.value;
    fillDraft(form);
    try {
      if (!form.hasAttribute("data-try-fresh")) {
        sessionStorage.setItem(storageKey(form), play);
        plainAddress(form);
        return;
      }
      form.removeAttribute("data-try-fresh");
      const held = sessionStorage.getItem(storageKey(form));
      if (!held || held === play) return;
      form.elements.play.value = held;
      form.requestSubmit();
    } catch (e) {
    }
  }

  // What is typed for the next Narration is part of the run, so it is held beside the answers: a load of the
  // screen, and an answer of the server, draw the form anew.
  const DRAFTS = ["text", "room"];
  const draftKey = (form) => storageKey(form) + ".next";

  function heldDraft(form) {
    try {
      return JSON.parse(sessionStorage.getItem(draftKey(form))) || {};
    } catch (e) {
      return {};
    }
  }

  function fillDraft(form) {
    const draft = heldDraft(form);
    DRAFTS.forEach((name) => {
      const field = form.elements[name];
      if (field && name in draft) field.value = draft[name];
    });
  }

  document.addEventListener("input", (evt) => {
    const form = evt.target.closest?.("form[data-try]");
    if (!form || !DRAFTS.includes(evt.target.name)) return;
    try {
      sessionStorage.setItem(draftKey(form), JSON.stringify({ ...heldDraft(form), [evt.target.name]: evt.target.value }));
    } catch (e) {
    }
  });

  // The next Narration uses up what was typed for it.
  document.addEventListener("htmx:beforeSwap", (evt) => {
    const form = evt.target.closest?.("form[data-try]");
    if (form && !evt.detail.isError && evt.detail.requestConfig.parameters.do === "next") {
      sessionStorage.removeItem(draftKey(form));
    }
  });

  // The address of a screen can name the start, as "Try it from here" does. Once the answers are kept,
  // the address names the screen alone, so that a later load takes them up.
  function plainAddress(form) {
    const plain = "world/" + form.dataset.try + "/try";
    if (!screenRoot.dataset.worldsAddress?.startsWith(plain + "/")) return;
    adoptWorldsAddress(plain);
    writeWorldsHash(plain);
  }

  // A load of the screen morphs it in, and a Narration is a swap of htmx into the form, after which the
  // newest Narration comes into view.
  document.addEventListener("screen:loaded", settle);
  document.addEventListener("htmx:afterSettle", (evt) => {
    if (!evt.target.closest?.("form[data-try]")) return;
    settle();
    document.querySelector(".try-results li:last-child")?.scrollIntoView({ block: "start" });
  });
})();
