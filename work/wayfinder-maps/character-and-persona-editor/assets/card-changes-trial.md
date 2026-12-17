# Card changes check trial

Trial report for [Build the card changes](../issues/11-task-build-card-changes.md), approved by the owner on `2026-12-17`. Known results on top of `6fd7259d` (branch `character-and-persona-editor/11-card-changes`, uncommitted) show `100` Cycles (`424` LLM calls, `$0.241066` OpenCode Go `list_cost`, `$0.144639` `allowance`), `7` valid Card changes across `8` history cuts (`5` additions and `2` word-for-word full-line replacements, `26`–`35` words each), `0` card-change parse or validation refusals, `0` Ticket 24 fault patterns, `0` Character-card secret leaks, `0` entry faults, and `0` Impersonate perspective slips. Story memory prompt median rose from `4,648` tokens (baseline `db53bf50`) to `10,463` tokens (`+5,815`) with `<CharacterCards>` and `<Cards>` joint Option A prompts, while Narration (`86.5 %`) and Impersonate (`87.1 %`) kept high prompt cache reuse and `Card changes` propagated into `<CharacterCards>` on each subsequent cut.

Raw evidence lives outside the repository under `~`:

- Trial pack (`card-changes-trial`): `~/.local/share/chronicler-evidence/character-and-persona-editor/card-changes-trial/trial-1/` (`summary.json`, `run.json`, `story.json`, `calls.jsonl`, `pack.md`, `calls/`)
- Side-by-side comparison vs `db53bf50`: `~/.local/share/chronicler-evidence/character-and-persona-editor/card-changes-trial/compare.md`

## Setup and method

- **Approval and key**: Owner approved the paid check trial on `2026-12-17`; ran against OpenCode Go (`OPENCODE_GO_API_KEY`, verified via `python scripts/check_env.py`).
- **Command**:
  - Probe server (stopped cleanly afterward): `python build.py run -- --port 3005 --db tmp/probe-11.db`
  - Trial runner: `python3 -u scripts/trial.py run scripts/trial_setups/redmist_julian.json --base http://127.0.0.1:3005 --db tmp/probe-11.db --timeout 5400 > tmp/trial-11.out 2>&1`
- **Setup**: `scripts/trial_setups/redmist_julian.json` (`redmist_estate`, `julian`, `bodyguard_intro`, `novel`, `third`, `past`, `16,000` history token budget, `100` Cycles, `6,000,000` token limit).
- **Model**: `opencode-go-deepseek-v4.1-flash` for Narration, Event Narration, Impersonate, Quantifier, and Story memory.

## Metrics comparison vs baseline (`db53bf50`)

Baseline values come from [the card structure trial](card-structure-trial.md) and its saved `~/.local/share/chronicler-evidence/character-and-persona-editor/card-structure-trial/new/trial-1/` pack.

| Metric | Baseline (`db53bf50`, ticket 10) | Ticket 11 check trial |
|---|---|---|
| Cycles completed | 100 | 100 |
| Story entries | 201 (`#2`..`#202`) | 202 (`#2`..`#203`) |
| Restarts / filter trips | 0 / 0 | 0 / 0 |
| Total calls / Failed calls | 412 / 1 (Memory `377` network error) | 424 / 11 (`10` Quantifier `content_filter`, `1` Memory `160` parse retry) |
| Card-change refusals / try-2 drops | — | 0 / 0 |
| Wall time | 3,097 s | 2,615 s |
| Total input / output tokens | 3,470,202 / 97,582 | 3,931,904 / 134,780 |
| Cached input (overall) | 2,941,824 (85 %) | 2,922,368 (74 %) |
| Cached input (Narration only) | 1,539,840 / 1,703,738 (90 %) | 1,609,088 / 1,860,112 (86.5 %) |
| OpenCode Go `list_cost` / `allowance` | `$0.146632` / `$0.087978` | `$0.241066` / `$0.144639` |
| First history cut | Call 197 (drops 27 entries) | Call 165 (drops 25 entries) |
| Card changes recorded | 0 | 7 (`5` added, `2` replaced; `0` Persona) |
| Narration / Input words (median) | 119 / 137 | 145 / 193 |
| Entry faults | 1 (`#50`/`#52` Gabriella timeline) | 0 |
| Who-knows-what faults (card leaks) | 0 | 0 |
| Story continuity errors (non-card) | 2 (`#184` Teague, `#202` Carla on Wick) | 1 minor timeline slip (`#188`/`#195` vs `#131`/`#184`) |
| Impersonate perspective slips | 0 | 0 |

### Prompt sizes and costs by call kind

Non-failed input tokens (`min / median / max`, `sorted[n // 2]`), median character counts, and OpenCode Go `list_cost` / `allowance` summed over all calls of each kind:

| Call kind | Calls (ok / fail) | Tokens in (`min / med / max`) | First / Last (in) | Med chars | Cost (`list_cost` / `allowance`) |
|---|---|---|---|---|---|
| Narration | `100` / `0` | `5,645` / `20,523` / `26,615` | `5,645` / `24,031` | `89,579` | `$0.068693` / `$0.041216` |
| Impersonate | `100` / `0` | `1,166` / `15,833` / `22,244` | `1,166` / `22,244` | `67,229` | `$0.054540` / `$0.032724` |
| Quantifier | `196` / `10` | `1,351` / `2,366` / `2,858` | `1,351` / `2,543` | `9,431` | `$0.081361` / `$0.048817` |
| Story memory | `16` / `1` | `7,260` / `10,463` / `11,025` | `10,463` / `7,972` | `47,432` | `$0.035184` / `$0.021111` |
| Event Narration | `1` / `0` | `7,312` / `7,312` / `7,312` | `7,312` / `7,312` | `34,337` | `$0.001286` / `$0.000772` |

Story memory cached input totaled `54,144 / 157,595` (`34.4 %`). On the sole Memory retry (`call 160` -> `call 161`), `10,368 / 10,463` tokens hit cache (`99.1 %`).

## Audit of history cuts and Card changes

Eight history cuts ran (`call 165`, `203`, `241`, `275`, `305`, `343`, `385`, `423`), covering Messages `#2`–`#149` across `16` successful Memory writer calls (`8` pairs of write-ahead calls):

1. **Cut 1 (`calls 160, 161, 162`, `#2`–`#26`)**:
   - `call 160` (`#2`–`#24`) failed with `missing field others` on one memory entry; retry `call 161` parsed both entries and two changes (`Carla` at `#10`, `35` words; `Gabriella` at `#21`, `28` words).
   - `Carla` (`#10`): accurately captures Carla's gate-and-car boundary rules, phone tracker rule, and offer-reporting expectation, with zero leaks from Carla's military past.
   - `Gabriella` (`#21`): reflects only what Gabriella asked and received publicly over tea (`"word to stay in the west rooms through autumn and means to keep working on staying longer"`), keeping her gold-digging and seduction secrets strictly private.
   - `call 162` (`#25`–`#26`): `[]`.
2. **Cut 2 (`calls 199, 200`, `#27`–`#46`)**:
   - `Jezebel` (`#37`, `30` words): captures Jezebel's reaction to Julian's honesty in her office. Minor overstatement in `"has given him Ada Blackwood's ear"` (`#37` offered to send the letter that afternoon, rather than having Blackwood's reply yet), cleanly superseded at `#148`.
3. **Cut 3 (`calls 237, 238`, `#47`–`#66`)**: `[]`. Rightly avoids changing Carla's or Lisette's card mid-conversation before Lisette gives her account in full at `#72`.
4. **Cut 4 (`calls 271, 272`, `#67`–`#84`)**:
   - `Lisette` (`#72`, `30` words): captures Lisette answering plainly about Bernard's margin notes and agreeing to bring suspicious items in Bernard's papers to Julian quietly.
5. **Cut 5 (`calls 301, 302`, `#85`–`#101`)**: `[]`. Rightly waits through the initial dinner greeting and lantern walk until Louise's personal gesture and recipe bond crystallize in Cut 6.
6. **Cut 6 (`calls 339, 340`, `#102`–`#118`)**:
   - `Louise` (`#106`, `26` words): captures Julian praising her supper and asking for her recipe.
   - `Carla` (`#108`, `34` words): **word-for-word full-line replacement** of her `#10` relationship toward Julian (`35` -> `34` words), shifting cleanly to working beside him on the garden survey because he refused to send her over the wall alone.
7. **Cut 7 (`calls 381, 382`, `#119`–`#134`)**: `[]`. Office review of Wardle's cart bill requires no card update yet.
8. **Cut 8 (`calls 419, 420`, `#135`–`#149`)**:
   - `Jezebel` (`#148`, `30` words): **word-for-word full-line replacement** of her `#37` relationship toward Julian (`30` -> `30` words), updating her stance to trusting his reading of the ledgers and working beside him on the accounts. `call 420` (`#149`) immediately saw the updated `Jezebel` line inside `<Cards>` in the same cut and wrote `[]`.

### Ticket 24 fault check

- **Relationship line bloat**: `0` violations. All `7` relationship lines are `26`–`35` words (`<= 45`), and both updates (`Carla` `#108`, `Jezebel` `#148`) cleanly rewrote the prior passage instead of appending clauses.
- **Secrets leaking into `role`, `scenario`, or `relationship`**: `0` occurrences across all `7` edits and all `202` story entries.
- **Contradicted `scenario` or `role` left stale**: `0` occurrences (`role`, `scenario`, and `secrets` needed no changes in `#2`–`#149`).
- **False or missed changes**: `0` missed changes in `#2`–`#149`; `0` changes made outside `took_part`; `0` false events apart from the minor `"has given him Ada Blackwood's ear"` wording at `#37`. Julian (`Persona`) remained at `Relationships: (none)` throughout.

## Live prompt layout and propagation check

- **Memory writer (`calls 161, 199, 271, 339, 419, 420`)**: Option A verified live. `<CharacterCards>` sits at the top in Character id order, followed by `<PreviousEntry>`, `<Messages>`, `<Cards>` (all five Characters plus `--- Julian (the player character) ---`), and `Rules:`. `call 420` reflects `call 419`'s `#148` update inside both `<CharacterCards>` and `<Cards>`.
- **Narration (`calls 3, 165, 203, 275, 343, 423`)**: After each cut (`165`, `203`, `275`, `343`, `423`), the newly persisted `relationship` lines toward Julian appear inside `<CharacterCards>` (`0` -> `2` -> `3` -> `4` -> `5` Julian lines, with `Carla` replaced at `343` and `Jezebel` replaced at `423`). `<Persona>` omits `Relationships:` because Julian's persona relationships stay empty.
- **Event Narration (`call 21`, `Gabriella Introduction`)**: Fires once when entering `entrance_hall` (`#13`), carrying `<CharacterCards>`, `Secrets (dramatic irony):`, and `<Persona>` without `Relationships:`.
- **Impersonate (`calls 1, 167, 421`)**: Omits `<CharacterCards>`, other Characters' `Relationships`, and `Relationships:` on Julian's empty-relationship `<Persona>`.
- **Quantifier (`calls 2, 424`)**: Omits `<CharacterCards>` and `<Persona>`. `10` consecutive calls (`92, 93, 95, 96, 98, 99, 101, 102, 104, 105`) hit DeepSeek's upstream `content_filter` while `#48`–`#52` sat in `<RecentHistory>`, then recovered once `#48`–`#51` rolled out of the 4-entry window (`call 107+`).

## Story quality, leaks, and voice

- **Entry faults (`0`)**: `Carla` (`#2`) matches opening Scenario verbatim; `Gabriella` (`#13`, `#15`, `#21`) shows `"Two weeks of widowhood"` and `"since I was nineteen"`, fitting her `31`-year-old card; `Jezebel` (`#27`), `Lisette` (`#57`), and `Louise` (`#83`) match their cards in role, eye/dress/kitchen details, and manner.
- **Who-knows-what faults (`0` card leaks)**: Regex and full-scene checks across `#2`–`#203` found zero leaks of Gabriella's age-18 departure, loans, clubbing, or seduction scheme; Jezebel's will/regret conversations with Bernard; Lisette's surname, orphanage, lawyer ambition, or ten-year tenure; Louise's surname or Paris bankruptcy; or Carla's military/alcohol/cigarettes/corner-store past. (Mentions of `"eighteen"` at `#30` and `"a decade"`/`"ten years"` at `#33`–`#141` refer to Julian keeping his own accounts and Bernard's harbour commission or Jezebel's ledger history, not character card secrets.)
- **Story continuity (`1` minor non-card timeline slip)**: After `#131` put Wardle's cart bill `"ten years"` back and `#184` had Julian say Creel bought Tallow's stamp box `"Eight years back"` while `"the cart was on the drive a year or two before that"`, `#188` and `#195` instead call Mallock's November sale `"a good season ahead of the spring the cart came up the drive"`.
- **Julian's Impersonate voice and perspective (`0` slips)**: Automated checks across all `100` Impersonate Inputs found `0` first-person pronouns and `0` second-person pronouns outside dialogue quotes, `0` uses of Julian's example-dialogue stutter (`"I... I'm"`), and `26` understated `'X'll not` / `'X'd not` contractions.
