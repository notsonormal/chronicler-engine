"""The Game that compare_game.py plays: World the_pk_girl, shipped data, Persona Jake Calloway."""

from __future__ import annotations

import json
import re

import compare_game as cg

WORDS = (
    "The evening goes on around you, warm and loud, and somebody laughs near the fountain. "
    "A scooter rattles past, a vendor folds his stall, and the lamps come on one after another. "
)
SETTINGS = {
    "display_name": "Compared Game",
    "narrator_mode": "interactive_fiction",
    "narrative_perspective": "second",
    "narrative_tense": "present",
    "system_preset_id": "system_if_default",
    "quantifier_preset_id": "quantifier_default",
    "objective_check_preset_id": "objective_check_default",
    "impersonate_preset_id": "impersonate_if_default",
    "options_preset_id": "options_if_default",
    "authors_note": "NOTE-ONE: keep every reply short.",
}


def stay(present):
    return json.dumps({"characters_present": present, "movement": {"type": None}})


def move(present, destination, **extra):
    movement = {"type": "entering", "destination": destination, **extra}
    return json.dumps({"characters_present": present, "movement": movement})


def done(*keys, quote=None):
    return json.dumps([{"key": key, "done": True, "quote": quote or f"Then {key} happened."} for key in keys])


def memory_answer(step):
    """One scene over all Messages of the call. It changes Laurie's Card once."""

    def answer(body):
        prompt = body["messages"][-1]["content"]
        leaving = [int(n) for n in re.findall(r"^\[#(\d+) ", prompt[prompt.rfind("<Messages>") :], re.M)]
        entry = {
            "from": leaving[0] if leaving else 0,
            "time": "Day 1, evening",
            "place": "Rittersburg",
            "took_part": ["Jake Calloway", "Laurie", "Cassie"],
            "others": [],
            "what_happened": f"MEMORY written in step {step}: Jake and the sisters kept moving.",
        }
        changes = []
        if "moved to Rittersburg" in prompt and leaving:
            changes.append(
                {
                    "card": "Laurie",
                    "field": "scenario",
                    "replaces": "moved to Rittersburg",
                    "text": "came to Rittersburg (CARD-CHANGED)",
                    "message": leaving[0],
                }
            )
        return json.dumps({"entries": [entry], "card_changes": changes})

    return answer


class Game:
    def __init__(self, run: cg.Run):
        self.run = run
        self.present: list[str] = []

    def default(self, kind, step, count):
        if kind == "narration":
            return f"Prose {step.split()[0]}.{count} ({step[3:]}). " + WORDS
        if kind == "quantifier":
            return stay(self.present)
        if kind == "objective_check":
            return "[]"
        if kind == "options":
            number = step.split()[0]
            return "".join(f"<Suggestion>Option {number}.{count}.{i}</Suggestion>" for i in (1, 2, 3))
        return memory_answer(step.split()[0])

    def step(self, title, action, replies=None, **more):
        return self.run.step(title, action, replies=replies, default=self.default, **more)


# ------------------------------------------------------------------------------ actions


def post(path, **form):
    return lambda side: [side.post(path, form)]


def say(command):
    return post("/action", command=command)


def on_last(path, **form):
    return lambda side: [side.post(path, {"message": side.last_id(), **form})]


def on_last_path(template, **form):
    return lambda side: [side.post(template.format(side.last_id()), form)]


def rewrite(request):
    return on_last("/rewrite", request=request)


def use_draft(side):
    message = side.last_id()
    panel = side.screen(f"rewrite-panel&rewrite_message={message}")
    drafts = re.findall(r'data-draft="(\d+)"', panel)
    return [side.post("/rewrite/use", {"message": message, "draft": drafts[-1]})]


def draft_and_use(step, what, item, kind):
    text = f"DRAFTED {what}: the same moment, told again in fewer words."
    step(f"Rewrite of the last {what}", rewrite("Make it shorter."), replies={"narration": [text]})
    step(
        f"use the Draft of the {what}",
        use_draft,
        checks={item: lambda c: last(c)["text"] == text and last(c)["kind"] == kind},
    )


def settings(**changes):
    return lambda side: [side.post(f"/games/{side.game()}/settings", {**SETTINGS, **changes})]


# ------------------------------------------------------------------------------ predicates


def calls(c, kind):
    return [call for call in c["calls"] if call["kind"] == kind]


def rows(c, when="after"):
    return c[when]["narration_history_tail"]


def last(c):
    return rows(c)[-1]


def new_rows(c):
    top = max(row["id"] for row in rows(c, "before"))
    return [row for row in rows(c) if row["id"] > top]


def new_kinds(c):
    return [row["kind"] for row in new_rows(c)]


def objective(c, key, when="after"):
    return next(o for o in c[when]["objectives"] if o["key"] == key)


def narrator_text(c):
    return "\n".join(call["text"] for call in calls(c, "narration"))


def room(c, when="after"):
    return c[when]["current_room_id"]


def accepted(c):
    return all(answer == "200" for answer in c["answers"])


def banner(c):
    return " ".join(cg.tokens(c["screen"]["failure-banner"]))


def play(run: cg.Run):
    game = Game(run)
    step = game.step

    step("settings with an Author's Note", settings())
    step(
        "Retry of the opening",
        on_last("/swipe/new"),
        checks={
            "Retry of the opening": lambda c: len(rows(c)) == 1 and rows(c)[0]["text"] != rows(c, "before")[0]["text"],
            "Author's Note": lambda c: "NOTE-ONE" in narrator_text(c),
        },
    )
    step("switch the opening back to its first Swipe", post("/message/1/swipe/0"))

    game.present = ["laurie", "cassie", "monika"]
    step(
        "typed Input, move to a map Room",
        say("I walk into the mall and buy two scoops of vanilla."),
        replies={"quantifier": [move(game.present, "mall_center")]},
        checks={
            "typed Input": lambda c: new_kinds(c) == ["typed_input", "narration"],
            "movement to a map Room": lambda c: room(c) == "mall_center" != room(c, "before"),
        },
    )
    step(
        "Continue",
        say(""),
        replies={"quantifier": [stay(game.present), move(["laurie", "monika"], "mall_front")]},
        checks={
            "Continue": lambda c: new_kinds(c)[0] == "narration",
            "a Trigger fires an event Narration": lambda c: "event_narration" in new_kinds(c)
            and "cassie_taken" in c["after"]["fired_triggers"],
            "an event Narration moves the player": lambda c: room(c) == "mall_front" != room(c, "before"),
            "Objective ended by an event (done_by)": lambda c: objective(c, "an_evening_at_the_mall")["state"] == "done"
            and "quote" not in objective(c, "an_evening_at_the_mall"),
        },
    )
    game.present = ["laurie", "monika"]
    step(
        "Retry of the event Narration",
        on_last("/swipe/new"),
        replies={"quantifier": [move(game.present, "mall_entrance")]},
        checks={
            "Retry of an event Narration": lambda c: last(c)["kind"] == "event_narration"
            and last(c)["text"] != rows(c, "before")[-1]["text"],
        },
    )
    step(
        "delete the last Message, the event Narration",
        on_last("/history/delete"),
        checks={"deletion of the last Message": lambda c: last(c)["kind"] == "narration" and not new_rows(c)},
    )
    step(
        "Retrigger",
        on_last("/retrigger"),
        checks={"Retrigger": lambda c: new_kinds(c) == ["event_narration"]},
    )
    draft_and_use(step, "event Narration", "a Draft used on an event Narration",
                  "event_narration")
    step("Continue after the event", say(""), checks={"Continue": lambda c: new_kinds(c) == ["narration"]})
    step("Retrigger on a Narration with no event record", on_last("/retrigger"))
    step(
        "Impersonate",
        say("/impersonate"),
        checks={"Impersonate": lambda c: new_kinds(c) == ["impersonate_input"]},
    )
    step(
        "Retry of the Impersonate",
        on_last("/swipe/new"),
        checks={
            "Retry of an Impersonate": lambda c: last(c)["kind"] == "impersonate_input"
            and last(c)["text"] != rows(c, "before")[-1]["text"],
        },
    )
    step(
        "Continue; the Objective check ends the_chase with a quote",
        say(""),
        replies={"objective_check": [done("the_chase", quote="Laurie follows the helicopter to the bridge.")]},
        checks={
            "Objective ended by the Objective check with a quote": lambda c: objective(c, "the_chase")["state"] == "done"
            and objective(c, "the_chase").get("quote") == "Laurie follows the helicopter to the bridge.",
        },
    )
    step("/options", say("/options"), checks={"/options": lambda c: len(c["after"]["current_options"]) == 3})
    step(
        "take an offered option",
        lambda side: [side.post("/action", {"command": side.state()["current_options"][1]})],
        checks={
            "an offered option": lambda c: new_kinds(c)[0] == "typed_input"
            and new_rows(c)[0]["text"] == c["before"]["current_options"][1],
        },
    )
    step(
        "Retry of the Narration",
        on_last("/swipe/new"),
        checks={
            "Retry of a Narration": lambda c: last(c)["kind"] == "narration"
            and last(c)["text"] != rows(c, "before")[-1]["text"],
        },
    )
    step("switch to the older Swipe", on_last_path("/message/{}/swipe/0"))
    step(
        "go on from the older Swipe",
        say("I look for a sign of the helicopter."),
        checks={
            "switching Swipes and going on from the older one": lambda c: rows(c, "before")[-1]["text"][:40]
            in narrator_text(c),
        },
    )

    # ---- the chase ends at the bridge; a nudge with `every`, failures of the two calls
    game.present = ["laurie"]
    step(
        "ride to Langston Bridge",
        say("We ride on to Langston Bridge."),
        replies={"quantifier": [move(game.present, "roadside")]},
        checks={"movement to a map Room": lambda c: room(c) == "roadside"},
    )
    step("a long typed Input", say("I search the roadside. " + "I look under every bush and stone. " * 70))
    step("Continue at the bridge", say(""))
    step(
        "Quantifier answers HTTP 500",
        say(""),
        replies={"quantifier": cg.Always(cg.Fail())},
        checks={"a Quantifier that answers HTTP 500": lambda c: c["failed"] == ["quantifier"]
        and new_kinds(c) == ["narration"]},
    )
    step(
        "Quantifier answers unusable text",
        say(""),
        replies={"quantifier": cg.Always("I cannot tell.")},
        checks={"a Quantifier with unusable text": lambda c: c["failed"] == ["quantifier"]},
    )
    step(
        "Objective check fails, Quantifier succeeds",
        say(""),
        replies={"objective_check": cg.Always(cg.Fail())},
        checks={"a failed Objective check while the Quantifier succeeds": lambda c: c["failed"] == ["objectivecheck"]},
    )
    step(
        "Quantifier fails, Objective check ends the_bridge_lead",
        say(""),
        replies={"quantifier": cg.Always(cg.Fail()), "objective_check": [done("the_bridge_lead")]},
        checks={"a failed Quantifier while the Objective check succeeds": lambda c: c["failed"] == ["quantifier"]
        and objective(c, "the_bridge_lead")["state"] == "done"},
    )

    # ---- added Rooms, one for each answer of new_room_region; a nudge without `every`
    for label, name, extra, region in (
        ("left out", "Noodle Stand", {}, "langston_bridge"),
        ("a known Region", "Tram Shelter", {"new_room_region": "plaza_district"}, "plaza_district"),
        ("an unknown Region", "Lost Arcade", {"new_room_region": "nowhere_land"}, "plaza_district"),
        ("a wrong type", "Back Office", {"new_room_region": 7}, "plaza_district"),
        ("null", "Open Water", {"new_room_region": None}, None),
    ):
        key = "added_" + name.lower().replace(" ", "_")
        movement = move(game.present, name, new_room_description=f"The {name} of the test.", **extra)
        step(
            f"added Room, new_room_region {label}",
            say(f"I walk to the {name}."),
            replies={"quantifier": [movement]},
            checks={f"added Room, new_room_region {label}": lambda c, key=key, region=region: room(c) == key
            and c["added_rooms"][key] == region},
        )
    step("Continue in the added Room", say(""))
    step("Continue once more in the added Room", say(""))
    step(
        "Room change by hand",
        on_last_path("/message/{}/room", room_id="alley_east"),
        checks={"a Room change by hand": lambda c: room(c) == "alley_east" != room(c, "before")},
    )
    step("Continue in the east alley", say(""))
    draft_and_use(step, "Narration", "a Draft used on a Narration", "narration")

    # ---- an Objective is skipped, events in the grey building
    step(
        "Objective check ends the_run, the_small_window is skipped",
        say("I climb through the small window and run for the cellar."),
        replies={"objective_check": [done("the_run")]},
        checks={"a skipped Objective": lambda c: objective(c, "the_small_window")["state"] == "skipped"},
    )
    step("another long typed Input", say("I creep down the hall. " + "I listen at every door and wait. " * 70))
    step("Continue in the grey building", say(""))
    step("Continue in the grey building again", say(""))
    step(
        "the_rescue ends",
        say("I pull Cassie free."),
        replies={"objective_check": [done("the_rescue")]},
    )
    game.present = ["laurie", "cassie", "monika"]
    step(
        "away_from_the_grey_building ends at Monika's",
        say("We ride to Monika's house."),
        replies={
            "quantifier": [move(game.present, "living_room")],
            "objective_check": [done("away_from_the_grey_building")],
        },
    )
    step(
        "monikas_house ends, two Objectives are current",
        say("We sleep until the morning."),
        replies={"objective_check": [done("monikas_house")]},
        checks={"two Objectives current at once": lambda c: {o["key"] for o in c["after"]["objectives"]
        if o["state"] == "current"} >= {"ethan_and_rosa", "the_plaza"}},
    )

    # ---- a failed narrator call, the next try, a Draft of a typed Input
    step(
        "failed narrator call",
        say("I pour the coffee."),
        replies={"narration": cg.Always(cg.Fail())},
        checks={"a failed narrator call": lambda c: c["failed"] == ["narrator"] and not new_rows(c)},
    )
    step(
        "the next try",
        say("I pour the coffee."),
        checks={"the next try after a failed narrator call": lambda c: new_kinds(c) == ["typed_input", "narration"]},
    )
    step("delete the last Narration, the typed Input stays", on_last("/history/delete"))
    draft_and_use(step, "typed Input", "a Draft used on a typed Input", "typed_input")
    step("Continue after the drafted Input", say(""))

    # ---- Options after Narration, their failures, a change of the settings
    step(
        "Options after Narration on, new Author's Note and perspective",
        settings(options_always_on="true", authors_note="NOTE-TWO: name the weather.",
                 narrative_perspective="third"),
    )
    step(
        "Continue with Options",
        say(""),
        checks={
            "Options after Narration": lambda c: len(c["after"]["current_options"]) == 3,
            "a change of the Game settings in the middle": lambda c: "NOTE-TWO" in narrator_text(c),
        },
    )
    step(
        "Continue, the Options call fails",
        say(""),
        replies={"options": cg.Always(cg.Fail())},
        checks={"an Options failure after a Narration": lambda c: c["failed"] == ["options"]},
    )
    step(
        "/options fails",
        say("/options"),
        replies={"options": cg.Always(cg.Fail())},
        checks={"an Options failure on /options": lambda c: c["failed"] == ["options"]},
    )
    step("/options with a direction", say("/options be careful"))
    step("Options after Narration off", settings(authors_note="NOTE-TWO: name the weather.",
                                                  narrative_perspective="third"))
    step("Continue without Options", say(""))

    # ---- edit, delete, Autoplay
    edited = "EDITED: the kettle was already cold."
    step(
        "edit of an older Message",
        lambda side: [side.post(f"/history/{side.last_id() - 1}", {"text": edited})],
        checks={"an edit of a Message": lambda c: edited in [row["text"] for row in rows(c)]},
    )
    step("Continue after the edit", say(""))
    step(
        "Autoplay, two cycles",
        post("/autoplay", cycles="2"),
        quiet=2.0,
        checks={"a short Autoplay run": lambda c: new_kinds(c).count("impersonate_input") >= 1
        and new_kinds(c).count("narration") >= 1},
    )

    # ---- a second Game, with two Retries of its opening, and the switch back
    step(
        "start a Game with a form that lacks the settings",
        post("/games", world_key="the_pk_girl", persona_key="jake_calloway", display_name="No Game"),
    )
    step(
        "start a second Game",
        post("/games", **{**SETTINGS, "world_key": "the_pk_girl", "persona_key": "jake_calloway",
                          "display_name": "Second Game"}),
        checks={"a second Game started": lambda c: c["game"] != "1" and len(rows(c)) == 1},
    )
    game.present = []
    step("Retry of the second opening", on_last("/swipe/new"))
    step("second Retry of the second opening", on_last("/swipe/new"))
    step("switch the second opening to Scenario 2", on_last_path("/message/{}/swipe/1"))
    step("Retry of the second opening on Scenario 2", on_last("/swipe/new"))
    step("switch the second opening to Scenario 1", on_last_path("/message/{}/swipe/0"))
    step(
        "Retry of the second opening on Scenario 1, the Quantifier fails",
        on_last("/swipe/new"),
        replies={"quantifier": cg.Always(cg.Fail())},
    )
    step("switch the second opening to Scenario 2 again", on_last_path("/message/{}/swipe/1"))
    game.present = ["laurie", "cassie", "monika"]
    step("typed Input in the second Game", say("I say good morning."))
    step(
        "switch back to the first Game",
        post("/games/1/switch"),
        checks={"the switch back": lambda c: c["game"] == "1" and len(rows(c)) == 5},
    )
    step("Continue in the first Game", say(""))

    run.happened("story memory written before a cut", memory_written(before_the_narrator=True))
    run.happened("story memory written ahead", memory_written(before_the_narrator=False))
    run.happened("a Card change by the memory writer", narration_holds("CARD-CHANGED"))
    run.happened("a nudge with `every` shows, does not show, shows again", every_nudge)
    run.happened("a nudge without `every`", one_shot_nudge)
    run.happened("a nudge of a current Objective", narration_holds(BRIDGE, BRIDGE_NUDGE))
    run.happened("an Objective with keyed material that started before a history cut",
                 narration_holds("<ObjectiveStarted>", "Still active from earlier in the story"))

    run.stored_story("before the restart")
    run.records = cg.compare_records(run)
    run.export_game(1)
    run.restart()
    step(
        "Reset",
        post("/reset"),
        checks={"a Reset at the very end": lambda c: len(rows(c)) == 1 and rows(c)[0]["kind"] == "opening_narration"},
    )
    run.stored_story("after the Reset")


# ------------------------------------------------------------------------------ over several steps


def narrations(entries):
    """Each narrator call of one side with its step number."""
    return [(number, call["text"]) for number, made in entries for call in made if call["kind"] == "narration"]


def memory_written(before_the_narrator):
    def found(entries):
        steps = []
        for number, made in entries:
            kinds = [call["kind"] for call in made]
            if "memory" not in kinds or "narration" not in kinds:
                continue
            if (kinds.index("memory") < kinds.index("narration")) == before_the_narrator:
                steps.append(number)
        return steps if len(steps) > 1 else []

    return found


def narration_holds(*words):
    return lambda entries: sorted(
        {number for number, text in narrations(entries) if all(word in text for word in words)}
    )[:3]


BRIDGE = "The white helicopter is lost in the dark"
BRIDGE_NUDGE = "Laurie grows restless watching the dark road"
WINDOW = "The grey office building across from the bar is locked up"
WINDOW_NUDGE = "Laurie catches movement inside the building"


def every_nudge(entries):
    seen = [(number, BRIDGE_NUDGE in text) for number, text in narrations(entries) if BRIDGE in text]
    wanted, steps = [True, False, True], []
    for number, shown in seen:
        if len(steps) < 3 and shown == wanted[len(steps)]:
            steps.append(number)
    return steps if len(steps) == 3 else []


def one_shot_nudge(entries):
    seen = [(number, WINDOW_NUDGE in text) for number, text in narrations(entries) if WINDOW in text]
    shown = [number for number, present in seen if present]
    later = [number for number, present in seen if shown and number > shown[0] and not present]
    return [shown[0], later[0]] if shown and later else []
