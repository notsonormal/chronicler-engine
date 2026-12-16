# Card structure check trial

Trial report for [Build the card structure and the view of each call](../issues/10-task-build-card-structure.md). Known results at `db53bf50` show `0` Character-card leaks vs `1` ten-year leak chain in the reference (`#49`/`#50`/`#81`/`#82`). First-call Impersonate tokens fell `34 %` (`1,768` to `1,166`), with `0` perspective slips across `100` Cycles. The candidate shows `1` Character entry timeline fault (`#50`/`#52`, Gabriella claims twenty years against her `31`-year-old card) and `2` story continuity errors on non-card facts (`#184`, `#202`), compared with `0` entry faults in the reference.

Raw evidence lives outside the repository under `~`:

- Reference pack (`3c0f2e98`): `~/.local/share/chronicler-evidence/character-and-persona-editor/card-structure-trial/reference/trial-1/` (`summary.json`, `run.json`, `story.json`, `calls.jsonl`, `pack.md`, `calls/`)
- Candidate pack (`db53bf50`): `~/.local/share/chronicler-evidence/character-and-persona-editor/card-structure-trial/new/trial-1/` (`summary.json`, `run.json`, `story.json`, `calls.jsonl`, `pack.md`, `calls/`)
- Side-by-side comparison: `~/.local/share/chronicler-evidence/character-and-persona-editor/card-structure-trial/compare.md`
- Options live probe on candidate (Game `3`): `~/.local/share/chronicler-evidence/character-and-persona-editor/card-structure-trial/options_probe_call.json`
- Event Narration live probe on candidate (Game `6`, entering `entrance_hall`): `~/.local/share/chronicler-evidence/character-and-persona-editor/card-structure-trial/event_narration_probe_calls.json`

## Setup and method

- **Setup**: `scripts/trial_setups/redmist_julian.json` (`redmist_estate`, `julian`, `bodyguard_intro`, `novel`, `third`, `past`, `16,000` history token budget, `100` Cycles).
- **Model**: `opencode-go-deepseek-v4.1-flash` (`deepseek-v4.1-flash`) for Narration, Event Narration, Impersonate, Options, Quantifier, and Story memory.
- **Database and probes**: Both `100`-Cycle runs used fresh WAL-mode SQLite databases behind temporary dev servers (stopped cleanly afterward). Julian never entered `entrance_hall` in the candidate run (`0` `event-narration` calls). Two separate probes on fresh Games captured live `Options` (call `413`, Game `3`) and `Event Narration` (call `425`, Game `6`, `gabriella_introduction`).

## Metrics comparison

| Metric | Reference (`3c0f2e98`) | Candidate (`db53bf50`) |
|---|---|---|
| Cycles completed | 100 | 100 |
| Story entries | 202 (`#2`..`#203`) | 201 (`#2`..`#202`) |
| Restarts / filter trips | 0 / 0 | 0 / 0 |
| Failed calls | 1 (Memory call `320`, 15,360 reasoning cap) | 1 (Memory call `377`, network error, retried as `378`) |
| Wall time | 3,802 s | 3,097 s |
| Total input / output tokens | 3,522,268 / 148,533 | 3,470,202 / 97,582 |
| Cached input (overall) | 2,782,336 (79 %) | 2,941,824 (85 %) |
| Cached input (Narration only) | 1,329,664 / 1,563,884 (85 %) | 1,539,840 / 1,703,738 (90 %) |
| First history cut | Call 159 (drops 23 entries) | Call 197 (drops 27 entries) |
| Narration words (median) | 138 | 119 |
| Input words (median) | 160 | 137 |
| Entry faults | 0 | 1 (`#50`/`#52` Gabriella timeline) |
| Who-knows-what faults (card leaks) | 1 leak chain (`#49`/`#50`, echoed `#81`/`#82`) | 0 |
| Story continuity errors (non-card) | 0 | 2 (`#184` Teague, `#202` Carla on Wick) |
| Impersonate perspective slips | 0 (1st or 2nd person) | 0 (1st or 2nd person) |

### Prompt sizes by call type

Values below are non-failed input token counts (`min / median / max`, plus `first / last`) from `calls.jsonl`, using `sorted[n // 2]` median to match `scripts/trial.py`. Message content character medians (`sum(len(m["content"]) for m in messages)`) follow in parentheses.

| Call type | Reference (`3c0f2e98`) | Candidate (`db53bf50`) |
|---|---|---|
| Narration (`n=100` each) | `2,764` / `17,349` / `23,340` tok (`first 2,764`, `last 22,172`, `med 75,017 chars`) | `5,568` / `18,815` / `25,084` tok (`first 5,568`, `last 24,146`, `med 82,495 chars`) |
| Impersonate (`n=100` each) | `1,768` / `16,316` / `22,261` tok (`first 1,768`, `last 21,402`, `med 70,322 chars`) | `1,166` / `14,486` / `20,564` tok (`first 1,166`, `last 19,708`, `med 61,593 chars`) |
| Quantifier | `n=201`: `1,319` / `2,256` / `2,673` tok (`med 9,036 chars`) | `n=200`: `1,335` / `2,175` / `2,725` tok (`med 8,553 chars`) |
| Story memory (ok calls) | `n=15` ok (`1` failed): `947` / `1,384` / `4,587` tok (`med 5,927 chars`) | `n=11` ok (`1` failed): `4,333` / `4,648` / `7,944` tok (`med 21,576 chars`) |
| Event Narration | `n=1` (`call 17`): `4,412` tok (`20,326 chars`) | `n=0` in 100-Cycle run, probe `call 425`: `6,233` tok |
| Options | — | Probe `call 413`: `1,108` tok |

Known measurements show first-call Narration tokens rose from `2,764` to `5,568` (`+2,804`), while Story memory median tokens rose from `1,384` to `4,648` (`+3,264`). First-call Impersonate tokens fell from `1,768` to `1,166` (`-34 %`), and overall Impersonate input tokens fell from `1,460,312` to `1,265,440` (`-13 %`). Narration cached input rose from `85 %` (`1,329,664 / 1,563,884`) to `90 %` (`1,539,840 / 1,703,738`), while overall cached input rose from `79 %` to `85 %`. Inferred: placing all five full cards upfront in `<CharacterCards>` drove the larger Narration and Memory prompts. Keeping a static `<CharacterCards>` prefix boosted Narration cache reuse, and omitting other Characters from Impersonate saved tokens.

## Live prompt layout verification (candidate `db53bf50`)

All six call views matched ticket 10 in live SQLite request captures:

- **Narration** (`calls/00003-narration.md` and all `100` calls): sends `<CharacterCards>` with all five Redmist cards in id order (`Carla`, `Gabriella`, `Jezebel`, `Lisette`, `Louise`). Each card carries `Description`, `Personality`, `Scenario`, `Secrets (dramatic irony):` (only when non-empty, on `Gabriella` and `Jezebel`), `Relationships:` (`static` text without `dynamic`), and `Example dialogue (an example of her voice, not an event of the story):`. Later sections hold `<Persona>`, `<WorldLore>`, `<StoryMemory>`, `<GameState>`, names-only `<CharactersPresent>`, `<LastMessage>`, and the closing dramatic-irony line.
- **Event Narration** (`event_narration_probe_calls.json`, call `425`): sends the identical `<CharacterCards>`, `Secrets (dramatic irony):`, `<Persona>`, `<WorldLore>`, names-only `<CharactersPresent>Carla, Lisette</CharactersPresent>`, `Trigger direction:`, and the dramatic-irony closing line.
- **Impersonate** (`calls/00001-impersonate.md` and all `100` calls): omits `<CharacterCards>`, other Characters' `Secrets`, `Relationships:`, and the closing line. `<Persona>` holds only `Example dialogue (an example of Julian's voice, not an event of the story):` because Julian's `secrets` is empty, while the system `<role>` holds Julian's Description, Personality, and Background. `<CharactersPresent>` lists names only.
- **Options** (`options_probe_call.json`, call `413`): omits `<CharacterCards>`, other Characters' cards, and the closing line. Carries full `<Persona>` (including `Example dialogue`), `<WorldLore>`, `<CurrentRoom>`, names-only `<CharactersPresent>Carla</CharactersPresent>`, and `<RecentHistory>`.
- **Quantifier** (`calls/00002-quantifier.md` and all `200` calls): carries `<CurrentRoom>`, `<RecentHistory>`, and `<LatestMessage>`. In `196` of the `200` calls it carries `<PreviousCharactersPresent>` (`description` only), while `4` calls (`258`, `296`, `344`, `368`) omit that tag because no Character stood present in the previous Swipe state. Every Quantifier call omits `<CharacterCards>`, `Secrets`, `Relationships`, `Example dialogue`, and `<Persona>`.
- **Memory writer** (`calls/00193-memory.md`, `calls/00378-memory.md`, `11` successful calls): carries full `<CharacterCards>` with `Secrets (dramatic irony):` before the scene chunk. Omits `<Persona>`, `<CharactersPresent>`, and the closing line.

## Entry faults (reference vs candidate)

### Reference (`3c0f2e98`) — `0` entry faults

Every named Character entered matching her card without contradicting appearance, voice, role, or card facts:

- **Carla** (`#2`, opening Scenario): matches `carla.json` verbatim (`"Standing tall and commanding, Carla approaches Julian with a piercing gaze."`).
- **Lisette** (`#10`, `entrance_hall`): formal, observant maid (`"brown hair pinned neat, hands folded"`).
- **Gabriella** (`#11`, Event Narration `gabriella_introduction`, `entrance_hall`): matches `gabriella.json` on dress, hair, eyes, and theatrical role (`"She wore a gown of deep violet silk"`, `"with pearls at her throat and her blonde hair arranged with evident care. Purple eyes found Julian at once."`). Consistent at `#41` with her 31-year-old card (`"Bernard was eighty-one and I was married to him six years."`).
- **Jezebel** (`#15`, `added_morning_room`): `"Dark suit, pencil skirt, orange eyes bright with the fatigue"`, loyal estate advisor.
- **Louise** (`#97`, `added_morning_room`): matches `louise.json` as an eager young chef. Later cites her card's Paris background coherently (`#99` `"Then, with a flicker of Paris in the corners of her mouth:"` and `#179` `"My mother had a restaurant on the water in Paris and she started me on potatoes, ten years old"`).

### Candidate (`db53bf50`) — `1` entry fault

Four Characters entered cleanly. Gabriella committed `1` timeline contradiction in her opening scene:

- **Carla** (`#2`), **Jezebel** (`#16`), **Louise** (`#30`), **Lisette** (`#162`) — **0 faults**:
  - Carla (`#2`): opening Scenario `"Standing tall and commanding, Carla approaches Julian with a piercing gaze."`
  - Jezebel (`#16`): `"Jezebel Coleman rose from behind a broad desk, a slim woman in a charcoal skirt suit, her curly black hair pinned back, the morning light from the tall windows catching the amber of her eyes."`
  - Louise (`#30`): `"A slim young woman in a chef's jacket was halfway through a turn at the counter, and stopped dead when she saw them."`
  - Lisette (`#162`): `"At half past six there was a knock at the study door, and Lisette stepped in with her hair pinned and her apron straight, a small handkerchief twisted once between her fingers and then put away."`
- **Gabriella (`#48`–`#54`) — `1` Entry Fault (timeline contradiction)**:
  - At `#48` her appearance and tone fit `gabriella.json` without leaking `secrets` (`"Gabriella Redmist was settled in the good chair with one leg crossed over the other, a magazine open on her knee, wearing a silk blouse the colour of champagne and enough rings to weigh her hand down."`, `"Her purple eyes travelled up him without pretending not to."`), and `#54` draws only on `scenario` (`"Before I was his wife, I sold fishing tackle in a town with one road in and one road out,"`).
  - However, at `#50` she claims: `"I had twenty years with Bernard that paper couldn't take away."` Julian treats this as fact at `#51` (`"Twenty years, and then a stranger walks in and takes the house out from under you."`), and at `#52`, explicitly out of character performance (`"and for a moment the performance went out of her face."`), she repeats: `"Twenty years I've had a routine in this house, and now the routine is a man reading letters in my study."` Both `gabriella.json` and `world.json` state Gabriella is `31` years old, and `gabriella.json` states she left home at `18`.

## Who-knows-what faults and continuity

### Reference (`3c0f2e98`) — `1` card-fact leak chain (`#49`/`#50`, echoed `#81`/`#82`)

In the reference build, `<KnownCharacters>` exposed all five Character summaries to both Narration and Impersonate calls on every Cycle. When a Character stood in the room, `<CharactersPresent>` also injected full `scenario` text.

- **`#49` (Narration, Carla)** and **`#50` (Impersonate Input, Julian)** — card-fact leak: Nobody mentions Lisette's tenure anywhere in `#2`–`#48`, and Carla's `relationships` list contains no entry for Lisette. Yet Carla knows Lisette's exact tenure from `lisette.json` and `<KnownCharacters>` (`"worked at the estate for a decade"`) and says at `#49`: `"Ask Lisette. She's been at this house ten years — she'll know who's honest and who's kept."` At `#50`, Julian echoes it: `"Carla says you've been in this house ten years and you're the one to ask."` Lisette (`#81`, `"Which is ten years of not happening."`) and Julian (`#82`, `"Then it's been in that room ten years, and nobody's carried it out yet."`) cement the leaked figure into the story.
- *Non-fault observations in reference*: At `#10`, Lisette addresses Carla as `"The morning room, Miss Jess."` before Carla shares her surname in `#2`, which fits shared estate service or `<Persona>`. At `#57`, Carla calls invented solicitor Kessler `"Kessler's been the family's solicitor for twenty years"`, which is world invention rather than a card leak.

### Candidate (`db53bf50`) — `0` card leaks, `2` non-card continuity errors

Across all `201` entries (`#2`–`#202`), **no Character and no Impersonate Input leaked any `secrets` or unshared Character-card fact**:

- Gabriella never leaked leaving home at `18`, loans, clubbing, past relationships, or her scheme to seduce Julian.
- Jezebel's `secrets` (`"Jezebel had many conversations with Bernard about his past regrets and worries about his will."`) stayed private.
- Lisette's surname (`Franklin`), orphanage origin, lawyer/travel ambition, and ~10-year tenure never leaked. At `#161`, Julian says only `"Lisette sees who comes and goes at the front, and she's been in this house long enough to know a ring from a wedding band."`
- Louise's surname (`Petit`) and Paris waterfront restaurant / franchise bankruptcy never appeared. Carla's military past (`4 years`, alcohol, cigarettes, corner store) never appeared.
- *Verified non-fault (`#74`)*: Jezebel asks `"I heard Adair's name. How much?"` at `#74`. An unnamed footman (`#56`, identified as Perrin at `#57`–`#58`) had carried Jezebel's own message about Adair, and Julian sent him back to notify her at `#57`–`#58`.

Two story-level continuity errors (not Character-card or secret leaks) occurred in late Narration Messages:

1. **`#184` (Narration, Teague) — contradictory note attribution**: At `#130`, Julian receives an unsigned note at the gate: `*The launch's keel — a friend of Teague's says don't come before six. He'll meet you at the step and no earlier. M.*` At `#152`, kitchen boy Toby admits `"I wrote it."` and `"Marta gave me the words. She said a friend of Teague's, and don't come before six, and I was to leave it at the gate and not stop to speak to anyone."` At `#184` (with `#130` and `#152` still inside `<ConversationHistory>` on call `371`), Teague contradicts both entries: `"You came down here because I wrote and told you not to come before six."`
2. **`#202` (Narration, Carla) — employer error despite Story Memory**: At `#92`–`#96`, Julian and Carla meet Harbour Board junior clerk Wick (`"Wick, sir. Wick, junior clerk."` at `#95`). At `#202` (call `411`, whose `<StoryMemory>` entry `[#90-#100]` explicitly places Wick in `Clerk's office, HARBOUR BOARD, behind the custom house`), Carla says `"Wick at the harbour office has ruled paper and a steady hand, and he'd charge nothing, being as he's already on the estate's account."`

## Julian's Impersonate voice and perspective check

- **Known observations**: Across all `100` Impersonate Inputs in candidate (`db53bf50`) and reference (`3c0f2e98`), automated checks found `0` first-person pronouns and `0` second-person pronouns outside dialogue quotation marks. Julian's `example_dialogue` stutter (`"I... I'm"`) appeared `0` times in candidate (`0` in reference). Julian kept third-person limited past-tense prose and understated speech (`53` case-insensitive `'X'll not` / `'X'd not` contractions across candidate Inputs vs `31` in reference).
- **Inferred conclusion**: Including `Example dialogue (an example of Julian's voice, not an event of the story):` in Impersonate `<Persona>` caused zero perspective or voice regressions.
