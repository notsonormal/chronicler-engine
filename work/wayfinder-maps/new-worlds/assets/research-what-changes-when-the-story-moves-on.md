# Research: what changes when the story moves on

Status: research pack for ticket 16. All sources were read on 2026-12-18.
Repos were cloned under `/tmp/research/<name>/` and read at the commit named in each section.
The family overview is in [research-scenarios-and-objectives-in-the-family.md](research-scenarios-and-objectives-in-the-family.md). This pack does not repeat it. It cites it as "the family pack".

Marks: `known` means a cited source or code path says it. `inferred` means this pack draws the conclusion from cited facts. `guessed` means no source supports it.

## Summary

Mechanisms by kind. The "who sets it" column matters most.

**Gate by count** (a message or turn number):
- `known`: SillyTavern Delay, Sticky and Cooldown. V3 `@@activate_only_after` and `@@activate_only_every`. RisuAI (which counts all messages, not only assistant ones). Marinara `delay`. NovelAI Numeric Comparison on `currentStep`. AI Dungeon `info.actionCount`.
- `known`: Reported failures: Delay counts from the start of the chat only (ST #3421). A Retry or Swipe advances the count (Marinara #10187 and #10188, AI Dungeon Revamped History). Sticky state in groups is lost (ST #2762).

**Gate by variable** (a value the author or a script sets):
- `known`: SillyTavern has no condition field (#5193). Maintainers advise a sentinel word in an earlier entry read through a NOT key. Authors can switch a paragraph on a variable inside an entry with `{{if}}`. RisuAI and AI Dungeon have scripts that set a variable and flip lorebook or card flags. Marinara has `activationConditions` on game-state fields. ink and StoryNexus gate on a variable or quality as their base design.
- `known`: Reported failures: scripts write to the character record and not the chat (RisuAI code reading, `inferred`). Lua writes do not persist in some events (RisuAI #1041). Macro side effects fire on every evaluation (ST, family pack).

**Gate by event** (the story did something):
- `known`: Marinara Decision field (a small model answers yes or no). Story Arc beats, closed by a model call that quotes two messages. RisuAI `v2RunLLM` and `v2CheckSimilarity` as effects. AI Dungeon scripts that read the text. V3 `@@keep_activate_after_match` (the event is a key word).
- `known`: Reported failures: a model judge answers no on timeout or on an instruction-shaped statement (Marinara docs). A beat closed on a clause no character noticed (Story Arc ADR-0008). Models treat "not an instruction" text as a goal (ADR-0008).

**Add versus replace** (who a character is):
- `known`: Replace the card text: RisuAI `v2SetCharacterDesc`, AI Dungeon `updateStoryCard`, Marinara Card Evolution Auditor (exact-match edit, a person approves, a stale edit is added and not replaced). Add: Marinara trackers and `partyArcs`, Story Arc ledger with a history whose last entry is current, ink and Inform 7 which keep a base text and print a state-dependent part.
- `known`: Reported failures: compaction reverted characters the story had changed (Story Arc ADR-0007). A regenerated Entry loses the old text unless it is parked in Notes (AI Dungeon).

**Secrets** (the model knows, must not say):
- `known`: No secret-specific feature was found in SillyTavern, V3, RisuAI or NovelAI. A character filter keeps lore from other characters (Marinara, ST). Marinara keeps secrets out of the party agent's prompt. Story Arc prints a secret under a "do not reveal" line only from its reveal phase. AI Dungeon and NovelAI Hide conceal text from the reader and not from the model.
- `known`: Reported failures: a trigger action that told a character to act on a secret made the character confess it, and added instructions did not fix it (Story Arc ADR-0006). A stated release condition got contrived. A rule against omniscience "names no fact, so it loses to the scene" (ADR-0007).

**Cross-cutting**:
- `known`: Staged state that a Swipe or Retry can undo is the most reported defect (Marinara #10178 has 59 fixes in 98 commits, AI Dungeon scripts, ST timed effects).
- `known`: Storylet practice requires each piece of content to state its prerequisite and its effect on state.



## SillyTavern World Info

Read at `SillyTavern/SillyTavern@210c84f12f8e44d4df1fda517a4f4135da458093` (2026-12-17), file `public/scripts/world-info.js`, and the docs page https://docs.sillytavern.app/usage/core-concepts/worldinfo/.

### What it does

`known`: Each entry is gated by keys, never by story position. The docs say that evaluation "is stateless" apart from Timed Effects.

`known`: Timed effects count messages, "not pairs of messages". Three kinds exist:

- **Sticky N**: the entry stays active for N messages after it activated. It skips probability rolls while sticky.
- **Cooldown N**: the entry cannot activate for N messages after it activated. It can chain after a sticky.
- **Delay N**: the entry cannot activate unless the chat holds at least N messages. The code is `if (this.#chat.length < entry.delay)` in `#checkDelayEffect`.

`known`: Sticky and cooldown state sits in `chat_metadata.timedWorldInfo`, keyed by world name and entry uid. The docs say "Branches inherit the state of the parent chat". They also say active effects "are removed if the chat doesn't advance, e.g. if the last message was swiped or deleted", and that editing an entry removes its effect.

`inferred`: Delay is a gate by count, measured from the start of the whole chat. It is not measured from any story event. A story that reaches "phase three" at message 40 in one chat and message 90 in another cannot use one delay value for both.

`known`: **Delay until recursion** holds an entry back from the first scan pass. It can match only when another activated entry's text contains its key. A level number groups these, and the smallest level matches first. The docs say this controls "how and when deeper layers of information are revealed during recursion". The reveal is a chain of keys inside one generation, not a story stage.

`known`: **Inclusion groups** choose one winner among entries of the same group that activated together. The choice is random by weight, or by highest Order with Prioritize Inclusion. A group gives "fallback sequences", not stages. The group choice is made before probability and stickiness. Issue #2762 reports that a winner could lose its sticky effect on the next message, because stickiness "is not taken in account when checking for inclusion groups" (maintainer Wolfsblvt, 2024-09-03). The issue was closed, and the reporter still saw two sticky entries of one group in later tests.

`known`: **Character filter** limits an entry to named characters or tags, or excludes them. **Triggers** limit it to generation types: Normal, Continue, Impersonate, Swipe, Regenerate, Quiet. Neither looks at story position. The code checks both in the scan loop before any timed effect (`checkWorldInfo`).

`known`: **Outlets** put an entry's text in a named slot that a prompt template pulls with `{{outlet::Name}}`. The docs say outlet macros cannot sit inside lore entries or in character card fields. This controls where text goes, not when.

`known`: Only two decorators exist: `const KNOWN_DECORATORS = ['@@activate', '@@dont_activate']`. `@@activate` forces an entry on and `@@dont_activate` forces it off. They are static text at the top of the content. See the V3 section and the family pack for the others.

`known`: **Automation ID** runs an STscript command when its entry activates. The docs say the command "runs only once" when several entries with that ID activate. So an entry's activation can set a variable.

`known`: STscript can change entries at run time. `/setentryfield file=<book> uid=<n> field=<name> <value>` sets any entry field, and `/wi-set-timed-effect` starts or stops a sticky or cooldown effect. `/getentryfield` and `/wi-get-timed-effect` read them. The help text says timed effects apply "for the current chat".

### Gating an entry on a variable

`known`: There is no condition field. The maintainers say so. Feature request #5193 (open, created 2026-02-20, labels Approved and Low Priority) asks for `condition: Memory["current_active"] == "A"` and lists these missing pieces: "There is no native `condition` field to check global or conversation memory variables". The reporter writes that setting probability to 0 with `/setentryfield` "breaks reactivation".

`known`: Wolfsblvt (maintainer) replied on 2026-04-18:

> the "easiest" way to do something like this with the current world info architecture is using keyword matching, especially with the secondary keywords as a NOT condition, and including the relevant *triggers* as part of the world info itself. You can use something like `[Triggers: MyBlah]` inside the content of your first entry. And then use this as a trigger key on entry 2, while using this as a NOT key on entry 3.

He adds that this text enters the prompt unless a Regex script removes it, and that he has "thought many times about a good way to build chains of world info entries" but has no concept yet. His idea is to let keys name other entries by uid.

`known`: Keys are macro-expanded before matching (`substituteParams(key)` in the scan loop). Content is macro-expanded when the entry is chosen (`entry.content = substituteParams(entry.content)`). The default macro engine at this commit has `{{if cond}}...{{else}}...{{/if}}`, and its own examples include `{{if {{getvar::showHeader}}}}# Header{{/if}}` and `{{if .myvar}}` (`public/scripts/macros/definitions/core-macros.js`, behind `power_user.experimental_macro_engine`, default `true` in `power-user.js`).

`inferred`: So an author can gate a paragraph inside an always-on entry on a variable with `{{if .phase}}`. A variable test on a whole entry is not possible. The entry still activates and costs its slot and budget, and its macros run, so a `{{setvar}}` inside it fires.

`known`: Wolfsblvt on a request for a dynamic stat sheet (#2701, closed as stale 2025-03-13): the entry reads `Strength: {{getvar::currentStrength}}`, and a person or a Quick Reply runs `/addvar key=currentStrength 1`. He adds that if an entry increases a variable, "if you trigger it more than one time, it'll increase it again and again".

`known`: **Who sets the variable.** The person, a Quick Reply or STscript set it. No model writes it by default. Macros with side effects are a known trap, see the family pack, issues #3263 and #5857.

### Other reported failures

- `known`: #3421 (open, 2025-02-03): "there is only delay relative to the beginning of the whole chat history. That means the delay effect is only useful for the beginning of the roleplay." The reporter's workaround is a second entry in an inclusion group with sticky 5, which "doubles the amount of world info entries".
- `known`: #2762, sticky entries in a group, as above.
- `known`: Timed effects vanish when the last message is swiped or deleted (docs rule 3). This is correct for a Retry, but it also means the state is not a recorded fact. It is recomputed from message counts.

### What this gives Chronicler

`inferred`: The family's most used lore tool has timed gates by message count only. Its maintainers confirm that a state-gated entry does not exist. Authors fake it with a sentinel text planted in an earlier entry and read through a NOT key.

[SillyTavern issue #5193](https://github.com/SillyTavern/SillyTavern/issues/5193), [#3421](https://github.com/SillyTavern/SillyTavern/issues/3421), [#2762](https://github.com/SillyTavern/SillyTavern/issues/2762), [#2701](https://github.com/SillyTavern/SillyTavern/issues/2701).

## Character Card V3 lorebook decorators

Read at `kwaroran/character-card-spec-v3@f3a86af019fbd99f788f7a1155f399655b34ab35` (spec file `SPEC_V3.md`, last commit 2024-07-20).

`known`: Decorators are lines that start with `@@` at the top of an entry's `content`. Unknown ones "SHOULD" be ignored. A fallback syntax with `@@@` lets an author name a second decorator for apps that lack the first.

`known`: These decorators bear on staging:

- `@@activate_only_after N`: the entry is not a match until the chat's assistant (character) message count is at least N.
- `@@activate_only_every N`: the entry is not a match when the assistant message count divided by N leaves a remainder.
- `@@keep_activate_after_match`: once the entry matched more than once, it stays a match "IN ANY CASE".
- `@@dont_activate_after_match`: once it matched more than once, it is never a match again.
- `@@activate` and `@@dont_activate`: force an entry on or off.
- `@@additional_keys` and `@@exclude_keys`: extra AND and NOT keys.
- `@@is_greeting N`: match only when greeting N is active (see the family pack).

`known`: The spec has no decorator that reads a variable, a flag or a story event. Every gate is a message count, a match history or a key.

`inferred`: "After N messages" and "after it matched once" are the only two stage ideas in the spec. The second one is closest to "after a story point", because the author picks a key word as the story point. The key word must then appear in the chat text.

`known`: Spec says to count assistant messages. RisuAI counts differently, see below.

## RisuAI

Read at `kwaroran/RisuAI@729f192b5a276bffc40975bf394c19e74013992c` (2026-12-18), files `src/ts/process/lorebook.svelte.ts`, `src/ts/process/triggers.ts`, `src/ts/parser/chatVar.svelte.ts`, `src/ts/cbs.ts`.

### Lorebook gates

`known`: `loadLoreBookV3Prompt` loops over entries until nothing new matches. It implements `activate_only_after`, `activate_only_every`, `keep_activate_after_match`, `dont_activate_after_match`, `is_greeting`, `additional_keys`, `exclude_keys`, `activate`, `dont_activate`, `probability` and more (`switch(name)` at lines 311 to 512).

`known`: `chatLength = currentChat.length + 1 //includes first message` (line 87). So `@@activate_only_after 10` counts every message, user ones too. The spec says assistant messages. `inferred`: A card written to the spec triggers about twice as early in RisuAI.

`known`: The "has matched" memory of `keep_activate_after_match` and `dont_activate_after_match` is a hidden chat variable, `__internal_ka_<id>` or `__internal_da_<id>`, set when the entry first activates (lines 333 to 349 and 589 to 593).

`known`: Entry keys are plain text. They are not macro-expanded. Entry content is evaluated with RisuAI's own macro language CBS when it reaches the prompt. A comment in the code says the token count uses text "(e.g. {{#if}}, {{getglobalvar}})" with `runVar` left false so that "this evaluation has no side effects like setvar". CBS has `{{#when::A::is::B}}...{{/when}}` and `{{getvar::name}}` (`src/ts/cbs.ts` lines 2409 to 2420).

`inferred`: As in SillyTavern, the author can gate text inside an entry on a variable with `{{#when}}`. The entry itself is still chosen by keys, and a variable cannot switch it off.

### Variables and triggers

`known`: Chat variables sit in `chat.scriptstate`, one map per chat, keys prefixed `$` (`chatVar.svelte.ts`). A card can set defaults in `defaultVariables`.

`known`: A trigger script has a type (`start`, `manual`, `output`, `input`, `display`, `request`), conditions on a variable, a value or the chat index, and a list of effects (`triggers.ts` lines 20 to 80). The V2 effect list has `setvar`, `v2If`, `v2SetVar`, `v2GetMessageCount`, `v2SetLorebookActivation`, `v2SetLorebookAlwaysActive`, `v2ModifyLorebook`, `v2SetCharacterDesc`, `v2SetPersonaDesc`, `v2SetAuthorNote`, `v2RunLLM` and `v2CheckSimilarity`. Lua and `triggercode` scripts are also allowed.

`known`: `v2SetCharacterDesc` writes the new text to `db.characters[selectedCharId].desc` (lines 2123 to 2131). That is the character record, not the chat. `v2SetLorebookAlwaysActive` and `v2SetLorebookActivation` write to `db.characters[...].globalLore`, also the character record. `v2SetAuthorNote` writes `chat.note`, which is per chat.

`inferred`: A trigger that replaces the description replaces it for every chat with that character. The same is true of lorebook switches that go through `globalLore`. Only variables and the Author's Note are per chat. This is code reading only. No report was found that shows the leak in use. `guessed`: a card author who stages a story with `v2SetCharacterDesc` would see the second chat start in the later stage.

`known`: A trigger can ask a model. `v2RunLLM` and `v2CheckSimilarity` are effects, so an author can build "ask the model whether the event happened, then set a variable".

### Reported failures

- `known`: #1041 (open, 2025-09-11): Lua `upsertLocalLoreBook` "works correctly in `onButtonClick` events but fails to persist changes" in `onStart` and `onOutput`. No error is shown. The reporter traces it to a chat object reference that differs by event type.
- `known`: PR #1552 (closed, 2026-07-25, translated from Korean): the code before it "creates the internal variable even for lorebooks that have no decorator" after one entry with `@@keep_activate_after_match` was processed. The PR says old variables are not cleaned up.
- `known`: #1530 (closed): regex lorebook keys "silently fail on later scanned messages" because the key list was changed during the scan.
- `inferred`: Several fixes in the list concern state that travels between entries and events. The staged-lore machinery of a mature front end still has state bugs of the kind that Chronicler would avoid by keeping state in one record.

Issues: https://github.com/kwaroran/RisuAI/issues/1041, /pull/1552, /issues/1530.

I found no RisuAI documentation that says what a Swipe does to chat variables. A grep of `scriptstate` shows no per-message snapshot, so `inferred`: variables do not roll back on a Swipe.

## Marinara Engine

Read at `Pasta-Devs/Marinara-Engine@743be3a04298f1286cf2120dda72fd12ec5badc5` (the same commit as the family pack, still the head on 2026-12-18). Files: `docs/lorebooks/entries.md`, `docs/prompts/conditional-prompts.md`, `docs/agents/*.md`, `packages/shared/src/types/lorebook.ts`, `packages/server/src/services/lorebook/keyword-scanner.ts`, `packages/server/src/services/agents/agent-executor.ts`, `packages/server/src/services/game/gm-prompts.ts`. Quest Tracker, Secret Plot, `partyArcs` and Smart-Memory are in the family pack. This section adds only what the family pack lacks.

### Staged lore: four gates, one of them judged by a model

`known`: A lorebook entry has `sticky`, `cooldown`, `delay` (messages) and `ephemeral` (activations, then the entry turns itself off). The docs example for delay: "A twist at 20 stays hidden at first" (`docs/lorebooks/entries.md`).

`known`: An entry also has `activationConditions`, a list of `{field, operator, value}` rules against the game state. Operators are `equals`, `not_equals`, `contains`, `not_contains`, `gt`, `lt`. The game state has `location`, `time`, `date`, `weather`, `temperature`, `presentCharacters` and any other field (`keyword-scanner.ts` lines 80 to 131). A `schedule` limits an entry to in-game times, dates and locations.

`known`: The scanner is permissive: "No game state = conditions pass (permissive)" (line 95). `inferred`: A late-stage entry gated on a game-state field would activate in a chat that has no game state at all. I found no mention of `activationConditions` in `docs/lorebooks/` and no hit in `packages/client/src`, so `inferred`: the field is not in the editor at this commit.

`known`: A **Decision** field holds a statement that a small "Decision model" answers yes or no about the recent chat. Modes: Off, Require (the entry also needs the statement to be true), Trigger (the statement can activate the entry with no key). Inside content, `{{#if decision:"..." until:"..." sticky:3 every:3}}` trims text of an entry that already activated.

`known`: The docs list the failure modes under "No answer means no". A decision reads false when no Decision model is set, when it times out (1.5 s by default on a hosted account) or when it fails. The docs advise: "Use a decision to add or trim guidance, never to carry content the story depends on", "Give every decision block a default", "Do not chain decisions so that one wrong answer changes several others", and "Avoid mood words ... and hidden intentions ("Mira is lying")". `known`: A statement that is not an instruction reads better, because "Small models often answer no to an instruction, so the block never runs."

`known`: A turn limit exists, "Decision statements per turn" (default 32). Statements past it read as no.

`inferred`: Marinara is the only family member found that gates lore by a model judgement of story events. Its own docs steer authors away from relying on it for a fact the story needs.

`known`: A **character filter** on an entry keeps it out of other characters' replies. The docs: "Use it for secrets that only one character knows." In a merged narrator reply every filtered character in the chat counts.

### Retry and Swipe: reported failures

`known`: #10187 (closed, 2026-12-03, fixed in staging): "Regenerating a reply (a reroll / new swipe) advances lorebook timing as if a new message had been sent." Five rerolls of one reply ended a 3-message sticky hold and spent five ephemeral uses. The maintainers' expected behaviour: "A reroll is another take on the same reply, not a step forward in the story."

`known`: #10188 (closed, 2026-12-03): "A rerolled swipe scans lorebooks from the timing the original reply already advanced." A cooldown entry the original activated was blocked on the reroll, and a delay entry fired a turn early. The accepted interim only skipped the save on a regenerate. The issue names the real design: record "the reply's pre-turn timing and ephemeral state on the swipe's extra", and notes that chat variables already rewind this way.

`known`: #10178 (closed, 2026-12-03) is the umbrella: "Since 2026-09-01, 98 commits touching the server's swipe and regenerate state, 59 of them fixes". Its remedy is "one handler list for per-swipe state" with a guard test that every table with a `swipeIndex` column is registered.

`inferred`: Timed and counted lore state is a swipe-state problem. Chronicler's Swipe state already holds each Swipe's own state, which is the design that Marinara's maintainers moved to.

### How a character changes

`known`: **Card Evolution Auditor** "watches how a character changes during play and suggests edits to that character's card. It never edits automatically" (`docs/agents/built-in-agents.md`). It runs every 8 messages. Each edit is an exact-match `oldText` to new text on one card field. The agent is sent the whole card, with description, personality, scenario, backstory, appearance, first message, examples, system prompt and post-history instructions (`agent-executor.ts` lines 3213 to 3232, comment: "so it can emit exact-match oldText edits"). The person reviews a Before and After pair. Approval "raises the character's version number and saves a version-history entry" (`docs/agents/approvals-and-agent-suite.md`).

`known`: When the card changed after the proposal, the edit is marked stale. Overriding a stale edit "adds the stale text to the field instead of replacing text that no longer matches". So the conflict between two writers on the same field is handled by a stale mark and a person.

`known`: **Character Tracker** keeps mood, outfit, thoughts and stats per present character as tracker data, not as card text. **Relationship Tracker** keeps a relationship web with manual locks that stop automatic changes.

`known`: Marinara keeps the author's text and the changing state apart. The card is edited only by the Auditor with approval. Mood and goals live in tracker state or in `partyArcs`, written by a model (family pack).

`inferred`: Replacement is by exact-text match on a card field and needs the old text to still be there. That makes a conflict visible. It also makes an author-written stage change a poor fit for a model that rewrites the same field.

### Secrets

`known`: The game master prompt wraps the hidden arc in `<story_arc_secret>` and `<plot_twists_secret>` tags (`gm-prompts.ts` lines 770 to 781). The party agent does not receive them. Its prompt says: "There is a hard GM/PARTY information boundary: party dialogue must never reveal or hint at hidden arcs, plot twists, unrevealed motives, plans, encounter scripting, or any other GM-only/meta knowledge unless they learned it in-world." (line 2275).

`known`: The twist format the setup prompt asks for: "revelation | clue | false explanation | reveal trigger | fallout" (line 3020). So each twist carries its own reveal trigger as text for the model to judge.

`known`: An inventory line marked FAKE is shown to the party under its false name: "let the truth show only through what it does" (line 2706). Reveal is by a tag the model writes: `[inventory: action="reveal" ...]`.

`inferred`: Marinara's secret handling is separation by prompt, not by wording alone. The party agent never holds the secret. That is only possible because the game has two model calls with two prompts. A single narrator call that must know the secret has no such boundary.

Issues: https://github.com/Pasta-Devs/Marinara-Engine/issues/10187, /10188, /10178.

## Story Arc (SillyTavern extension)

Read at `coragon77/StoryArc@707b6d9f9775f7f9638b1d0c09900460c9700c9f` (commit dated 2026-12-08), files `lib/injection/builder.js`, `lib/injection/pacing.js`, `GLOSSARY.md` and `docs/adr/0006`, `0007`, `0008`, `0010`. The family pack covers its beats, milestones and uptake check. This section covers secrets and character change, and the maintainer's own failure records. Each record is an architecture decision record (ADR) that names the chat and the date of the failure.

### Secrets: three states, and a phase gate

`known`: A plan secret is not shown until its reveal phase. `shouldShowSecret(revealPhase, phase)` compares phase order (`pacing.js` line 130). A shown secret goes in under the line `SECRETS (guard these carefully — do not reveal directly):`. With the knowledge tracker on, the line ends `(known only to: ...)` (`builder.js` lines 206 to 217). A disclosed secret is no longer printed as a secret.

`inferred`: So the narrator sees a secret in one of three states. Hidden: not in the prompt. Guarded: in the prompt with a "do not reveal" rule and holders. Disclosed: now a story fact. The staging is the phase gate. The guarding is a sentence.

`known`: A trigger tied to a secret is shown only once the secret is shown or disclosed (`isTriggerShown`, lines 266 to 271).

### Reported failures (the maintainer's own records)

- `known`, ADR-0006: A trigger action told the narrator to have a character "panic over her brother's clinic scholarship". The same section listed that fact under SECRETS as "do not reveal". "The narrator followed the specific instruction and the character confessed" (Paragon chat, 2026-10-30). Two fixes that "only added instructions failed": a header sentence on the TRIGGERS block, and generator rules against secrets in triggers. The code comment at `builder.js` line 222 still says the header "says which rule wins".
- `known`, ADR-0006: The fix is a third model call that checks every plan before it is stored. It rewrites trigger actions that give a secret away and ties each trigger to the secret it touches. A word-overlap check in code was tried and rejected. "A harmless pressure shared 4 words with its secret, the two leaks 5 each."
- `known`, ADR-0006: A "may come out only when ..." condition printed next to each secret was rejected: "a stated condition is a destination, and the narrator can contrive it".
- `known`, ADR-0007: The narrator "writes every character from one context that holds the whole chat and the plan's secrets, and nothing tells it which character knows which fact". A character was written as if he knew a fact from an off-screen scene, and the model invented a phone call to explain it. "A rule against omniscience names no fact, so it loses to the scene." The fix is a ledger of who knows which fact and how, filled by a model call after each reply, and printed near the end of the prompt.
- `known`, ADR-0007 (2026-11-17): after the history was compacted, "the narrator reverted characters the story had changed". The player had written 146 out-of-character corrections, about half of them about how someone is now.
- `known`, ADR-0008: Beat fulfillments were printed in the prompt with "They are not instructions — do not steer the scene toward them". "The narrator read them as goals anyway." So the narrator never sees a fulfillment now. Recognition is by a separate call.
- `known`, ADR-0008 amendment (2026-12-03): a beat closed on a clause that no character noticed. The owner's ruling: "if the characters do not notice, its the same as it being not disclosed". A beat now closes on two quotes from two messages, the event and a later reaction.

### Character change: add a history, replace by a turning point

`known`: Story Arc keeps character details in its ledger, not in the card. Each detail (role, relation, status, appearance) is "a short history whose last entry is the current value" (ADR-0007, 2026-11-05). A later value needs an on-screen change. A value that keeps every word of the stored one counts as a refinement and replaces it.

`known`: A standing state (style, manner, stances toward one other person) changes only on "a turning point the story shows", and the extraction must give a quote that code finds in a covered message. "An unquoted item is dropped." A player's out-of-character line can set it. A scene direction cannot (ADR-0007, 2026-11-17). The restatement rule: "behaviour that merely differs is the narrator drifting, and the stored state stays."

`known`: Milestones run in order and the narrator gets only the current milestone's pressure. When the story fulfils a later milestone, every earlier open one becomes `skipped`, "obsolete, not failed" (ADR-0010).

`known`: Rollback: a completion records its message. "Deleting or swiping that message ... reopens the beat and undoes what the completion did" (ADR-0008). A fact in the ledger "has to record which message and swipe it came from".

`inferred`: Three things carry over. Staging works best as a gate that the engine owns, not as a sentence that the narrator must obey. A secret printed next to its release condition gets contrived. State that a later turn can undo must carry the message it came from.

### Smart-Memory

Read at `senjinthedragon/Smart-Memory@a7f6c8e67efb0442921d060e048b40fab00caa07` (commit dated 2026-10-01). The family pack covers it. The point for this ticket is small. A model extracts the State Ledger's `active_goal` per character from the chat. So it follows the story and cannot be authored ahead of it.

## NovelAI lorebook

Read on 2026-12-18: https://docs.novelai.net/en/text/lorebook/. This is documentation only. The app is closed source, so no code was read.

`known`: An entry activates when a key is found in the recent story. Keys can be regex, and `&` joins keys that must all be in the search window. **Always On** forces an entry. The entry title is invisible to the model.

`known`: The Search Range is up to 10000 characters of the story. So an entry reflects the recent text and not the story position. This is the same gate as a World Info key.

`known`: **Advanced Conditions** exist only on the Xialong and GLM-4.6 models. They include Numeric Comparison on `currentStep`, `paragraphCount` and `characterCount`, Lore Entry Active, Story Mode, Random Chance, AND, OR and NOT. The docs say the main use of the numeric condition is "a sort of countdown clock until a specific story event happens". Several top-level conditions use OR.

`inferred`: This is a gate by count, like Delay in SillyTavern. A "Lore Entry Active" condition gives a chain: entry B appears when entry A is active. A chain still depends on A's key being in the recent text.

`known`: **Hide** conceals an entry from the person who plays a shared scenario. The docs say it helps "to conceal details from the player". This hides lore from the reader. It does not hide it from the model.

`known`: **Categories** group entries and share default placement. They do not stage anything.

`inferred`: No variable gate and no story-event gate exists in the documented lorebook. No failure reports were read for NovelAI. Its Discord is not a primary source I could reach.

## AI Dungeon Story Cards and scripting

Read on 2026-12-18: https://help.aidungeon.com/faq/story-cards, https://help.aidungeon.com/scripting (now served at help.voyage.io/scripting), and https://github.com/helpfulduckie/Revamped-History. No source code of the platform exists. The scripting documentation is the contract.

### Story Cards

`known`: A card goes into the context when a Trigger appears in the input or output. It stays "for a variable period depending on your context size". A pinned card is sent every turn. The AI sees only the Entry, prefaced "World Lore:". The Name and Notes are invisible to it. An Entry has a limit of 2,000 characters.

`known`: "Triggers are not instant": a card triggered in the middle of a reply is available only from the next output.

`known`: The guide tells authors to link cards "through Entry information" so that one card brings the next, and to use the Context Viewer because "It's very common to mistakenly write Triggers that occur at the wrong times".

`known`: The Story Card Generator has a setting, Log Generations in Notes. A regenerated Entry keeps the previous Entry in Notes "so you can recover or combine details you liked". So replacement is a rewrite with the old text parked out of the prompt.

`known`: Player Preview lets a creator mark a card as a Spoiler, which hides it "from Players who look at your Scenario page". The model still sees it.

### Scripts that change cards and notes

`known`: A script has hooks Input, Context and Output. The `state` object persists across turns. Scripts can call `addStoryCard`, `updateStoryCard` ("Replaces the contents of a Story Card") and `removeStoryCard`. They can change `keys`, `entry` and `isPinned`. They can write Plot Essentials, the Author's Note and `frontMemory`, text "placed at the very end of what the AI reads". `info.actionCount` gives a turn count.

`inferred`: So AI Dungeon has all three gates. By count: `info.actionCount`. By variable: any `state` value, applied by a script that pins a card or rewrites an entry. By event: a script that reads the player's input or the AI's output text and sets state. Staged lore is code the author writes. Nothing is declarative.

`known`: A script change to Plot Essentials made in Output "reaches the AI on the next turn". With Optimized Context on, a Context script "can only add text to the end" and changes to Plot Essentials are "set back to what the player had". The platform shows the notice: "Some of this scenario's script effects are disabled while Optimized Context is on".

`known`: Several attached scripts share `state.memory`, and the last one in the list wins. Each script has its own `state`.

### Reported failures

`known`: The Revamped History library README, by a script author: "AID's `info.actionCount` can't tell a retry from a new turn". A retry adds one to it before `onModelContext` and takes it back after `onOutput`, so "anything a script does 'once per turn' happens again on every retry". Its example is a bomb that goes off after ten responses. The library keeps that counter steady on retry, rewind and redo. AID's `history` also holds only the last 100 actions, which is "less than the model sees".

`inferred`: This is the same Retry defect as Marinara #10187, found in a count gate. A gate by count must be measured on accepted turns, not on calls. The platform leaves it to each script author.

`known`: A scenario script that raises an error stops the turn and nothing it did in that step is saved. The player sees "This Scenario has a bug in its Input Modifier".

## Interactive fiction and game-writing practice

These sources are by authors of shipped work. They bear on one question: how a system decides which text to show when state changes.

### Storylets and quality-based narrative (Failbetter, Emily Short)

Read on 2026-12-18: https://emshort.blog/2019/11/29/storylets-you-want-them/, https://emshort.blog/2016/04/12/beyond-branching-quality-based-and-salience-based-narrative-structures/, https://www.failbettergames.com/news/storynexus-developer-diary-2-fewer-spreadsheets-less-swearing.

`known`: Short's storylet definition: content, "prerequisites that determine when the content can play", and "effects on the world state that result after the content has played".

`known`: Failbetter's rule for StoryNexus: "after every choice you have to describe the effects of that choice with quality changes. This naturally brings the story back to the same place". The author who agrees "we won't advance this storyline quality without checking" can add storylets "like coral". Stories need not be complete to be playable.

`known`: Short's murder example: four storylets, "find out means", "find out motive", "find out opportunity" and one gated "accuse murderer (available when qualities show we've accomplished 1-3)". The gate is a quality, not a count. She notes that multi-step arcs need bookkeeping, "A available, then A complete, B available", that other systems give for free.

`known`: Short's **salience-based** approach picks the best-fitting content from a pool by the world state. A broad default is the base, and more specific content is added later. Short names a risk: if no arc sits outside the matching, "the player plays along happily for an act or two" and meets an ending that nothing planned. She suggests that "state variables ... based on dramatic arc considerations" can address it.

`known`: Time caves, where each piece depends on the exact route, are "the most annoying" to build with storylets.

`inferred`: The match for Chronicler: a stage is a named state. Content is eligible when its prerequisite holds, and playing it must change state. The author writes the effect, so the next stage is reachable by an authored rule. The spec of SillyTavern and V3 has the prerequisite and lacks the effect.

### ink

Read on 2026-12-18: https://github.com/inkle/ink/blob/master/Documentation/WritingWithInk.md.

`known`: Text can vary on state at the point of printing: `{met_blofeld.learned_his_name: Franz|a secret}`. Sequences, cycles and once-only alternatives track how many times a block was seen. `TURNS_SINCE(-> knot)` gives turns since a scene was visited, and -1 if never.

`known`: A global such as `VAR knowledge_of_the_cure = false` gates both options and text. ink offers lists as flags: `LIST Facts = (Fogg_is_fairly_odd), first_name_phileas`, tested with `Facts ? first_name_phileas`.

`known`: The ink documentation's worked example of "Incremental knowledge": "Each list is a chain of facts. Each fact supersedes the fact before". Reaching a later fact sets all earlier ones in its chain. Story Arc's skipped milestones do the same.

`inferred`: Knowledge here is a game variable, held apart from the text. The author decides when a fact becomes known. A reader cannot see an unreached fact because the text for it is not printed.

### Inform 7

Read on 2026-12-18: https://ganelson.github.io/inform-website/book/WI_3_11.html, and the intfiction.org threads on re-describing things.

`known`: An object has two descriptions. The "initial appearance" is used "until the first time player picks the ring up". It "normally describes things in their original, undisturbed context". The plain description is used after. The change is by the "handled" flag, which the engine sets.

`known`: Authors ask on the forum how to give a character a different initial description on a second meeting (thread 5942). The common answer is a text substitution, `[one of]...[or]...[stopping]`, or a condition such as `If the wheelbarrow has not been handled`. Another thread (6305) shows a torch that was put back in its room. It showed the default "You can see a torch here" and not its custom text.

`inferred`: Inform keeps a base description and a lead-in that is shown only in the original state. That is "replace on a state flag" with the engine setting the flag. `guessed`: the torch case comes from the same flag, set once and not reset.

## What this suggests for Chronicler

All of this section is `inferred` unless marked. It is input for the grilling. It is not a decision.

1. Stage needs a recorded state, not a message count. Every count gate in the family has a failure report. A state that is a named fact on a Swipe survives Retry (Marinara moved to this after 59 fixes).
2. Eligibility and effect belong together, as in a storylet. The family has the prerequisite and no effect. SillyTavern authors plant a sentinel word in an earlier entry to fake one.
3. Replace by stage is safer as "add a stage text over a base" than as a rewrite of the card. Rewrites hit stale text (Marinara Auditor), cross-chat leaks (RisuAI) or lost old text (AI Dungeon).
4. A secret has three states: hidden, guarded, disclosed. Hidden should mean not in the prompt at all. Guarded text works only as well as the model's rule following. Story Arc's records show that guarding with a sentence fails once a trigger or scene points at the secret.
5. A model judge for "did the event happen" is the weak point in every system that has one. Marinara's own docs say not to carry story-critical content on it. `guessed`: a person-confirmed or code-owned stage change is the safe default.
6. The person's own corrections should be able to set stage state. Story Arc found about half of 146 corrections were about how someone is now.

## Open questions

- Does Chronicler's narrator get one prompt or several? Marinara's separation of secrets depends on two prompts.
- Where does the stage live: on the Swipe, on the Game, or on the Objective? The Answer of ticket 12 may already decide this.
- Who changes the stage: the person, a rule on state, or a model judge? No source gives a reliable all-model answer.
- Is a replaced description a new text or an added text with a precedence? No source shows a long-run user study.
- Does hiding a secret from the model require a second call, or is a gate in code enough? Only Story Arc and Marinara give evidence, and each has one design.
- How should a stage change behave on a Swipe sibling? Marinara records it on the swipe. Nobody else is known to.

## Sources I could not reach or did not cover

- NovelAI app source and user complaint threads. The Discord is not public. Only the docs were read.
- AI Dungeon user complaints about Story Cards and scripts. The help site and one script library were read. The Discord and the Latitude forum were not.
- Other V3 front ends beyond RisuAI. I did not check which others implement the decorators.
- StoryNexus and Fallen London internal documentation. Only the Failbetter blog and Emily Short's essays were read.
- Inform 7 and ink user-failure reports beyond a few forum threads. Inform "knowledge tracking" in the sense of a player-knowledge model was not read.
- Marinara `activationConditions` in the editor. Only a grep of the client found no mention.
