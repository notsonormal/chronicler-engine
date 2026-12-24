# Research: how to make a model keep a prose style

Ticket 66. Read on 2026-12-24. This file is the only repo file changed. Sources are listed at the end with the date read. Claims are marked **known** (read in a source or measured here), **inferred** (my reading of the sources), or **guessed**.

## Summary

- **What works is not more rules.** The local trials found that reworded style rules and long banned-phrase lists did not lower the AI-prose score. A plain word range did work.
- **A sample of the wanted prose is the strongest style lever in the papers.** Few-shot examples raised style-match accuracy up to 23.5 times over zero-shot in one study, and completion prompting reached 99.9% agreement with the author's style (2509.24930).
- **But a sample does not make a cheap model imitate reliably.** With three sample reviews (about 2,100 words), most tested models failed to look like the author; one model mostly copied sentences (2611.05771).
- **A plan or outline helps long-story coherence.** Plan-then-write, detailed outlines, and plan-draft-rewrite all beat unplanned baselines in human or automatic measures (1811.05701, 2212.10077, 2210.06774).
- **Drift is real but bounded.** Models slip from instructions over many turns and settle at a stable level, not runaway decay. A repeated reminder reliably pulls them back (2510.07777).
- **Models copy their own earlier turns.** Successive rewriting falls into short repeating cycles even when temperature or the model changes (2502.15208).
- **Temperature is not a style dial.** It weakly tracks novelty, moderately tracks incoherence, and does not track cohesion or typicality (2405.00492).
- **The two base models give few prose knobs.** DeepSeek V4.1 Flash ignores temperature in thinking mode and fixes top_p at 1.0 in non-thinking mode. GLM-5.3-Flash always thinks and recommends temperature 1, top_p 0.95. Their docs say nothing about fiction prose.
- **Marinara ships the closest match to the owner's pace request.** "Pace of change" has Quick, Slow, Steady, and "Still: nothing changes off-screen". It changes both the prompt and when off-screen events happen in the engine.
- **Tone is a free tag list in Marinara.** Suggested tones are Heroic, Dark, Comedic, Gritty, Whimsical, Serious, Campy. It only goes into prompts.
- **SillyTavern, NovelAI, and AI Dungeon set pace and tone by prompt text only.** They have no event clock that follows the setting.
- **Best next trials:** a short sample passage in the wanted style, a fixed paragraph shape, a plain word range, and a repeated style reminder late in the prompt. A second pass is worth a cost trial. Rules alone should not get more budget.
- **Open:** no study tests these methods on DeepSeek V4.1 Flash or GLM-5.3-Flash prose, and no study tests a rule that changes each turn.

## The family's style, pace, and tone settings

All quotes below are exact. Repo clones were read on 2026-12-24.

| App | Setting | Exact choices / text | Lives on | What wins | Prompt or events? |
|---|---|---|---|---|---|
| Marinara Engine | Preset "choice blocks" (default preset) | Question "Choose the narration style.": `Third Person` = `third-person`; `Second Person` = `second-person`; `First Person` = `first-person`. Question "Choose the narrative perspective.": `Omniscient`, `Character's`, `User's` (full values in detail). Question "Choose the tense for the writing.": `Past`, `Present`, `Future`. Question "Choose the response length.": `Flexible`, `One Sentence`, `Short`, `Moderate`, `Long`, `Chapter`. | The saved prompt preset, applied to a chat/game | Chat's chosen preset overrides; preset choice values fill the prompt | Prompt only |
| Marinara Engine | Game setup "Tone" | Suggested: `Heroic`, `Dark`, `Comedic`, `Gritty`, `Whimsical`, `Serious`, `Campy`. Player can add custom tones. Default `Heroic`. Up to 12 tags, 60 chars each, 200 total. | Game setup (chat), copied into the game record | Game's own setup; an Experience can fill a default the player may change | Prompt only: `- Tone: ${ctx.tone}.` |
| Marinara Engine | World kit "Pace of change" | `Quick`, `Slow`, `Steady`, `Still: nothing changes off-screen` | World kit (world), picked in game setup | World kit's value | **Both**: prompt says the pace, and the world engine scales off-screen event probability by 1.5, 0.5, 1, 0 (in play) and 1.5, 0.5, 1, 0.25 (history) |
| Marinara Engine | Game "Story style" | `standard`, `gentle` | Game setup / preset story settings | Preset's story style replaces the game's when a preset carrying one is picked; boundaries are merged, never dropped | Prompt only (changes the GM instructions) |
| Marinara Engine | Game "Violence" | `mild`, `serious`, `graphic` | Game setup / preset | Preset's value, else rating default (`graphic` for NSFW, `serious` for SFW) | Prompt only |
| Marinara Engine | Game "Difficulty" | `Casual`, `Normal`, `Hard`, `Brutal` | Game setup | Game's own / Experience default | Prompt and rules mechanics (not measured here) |
| SillyTavern | System Prompt preset ("System Prompt" / sysprompt) | 13 shipped presets, exact text below | Global preset, per user | If "Prefer Character Prompt" is checked (default true) and the card has a System Prompt override, the card wins; else the selected sysprompt preset | Prompt only |
| SillyTavern | Author's Note | Free text; depth, frequency, position, role | Chat metadata; optional character note; default note | Chat note if set; else default. Character note replaces or wraps the chat note only when its "use chara note" box is checked | Prompt only |
| SillyTavern | Character card System Prompt | Free text override | Character card | Wins over global sysprompt when "Prefer Character Prompt" is on | Prompt only |
| SillyTavern | Response length | `Max Response Length (tokens)` slider | User settings | User setting | Prompt/sampler limit only |
| NovelAI | Story "Genre & Tags" | Genre (broad category, tone, world-building; e.g. fantasy, thriller, romance) and Tags (specific themes/tropes). Fills the ATTG block `[ Author: ; Title: ; Tags: ; Genre: ]`. | Story | Story's own | Prompt only |
| NovelAI | Author's Note | Free text, inserted near the end of context; "a few short sentences" | Story | Story's own | Prompt only |
| NovelAI | Config Preset | Shipped presets per model, "the majority tuned for creative writing" | Story / model | Story's selected preset | Sampler settings |
| NovelAI | AI Modules (legacy) | Gallery sections: General, Style, Theme, Inspiration, Specials; "The Style section is home to Modules which encompass material from specific, iconic writers." | Story | Story's selected module | Prompt only; legacy tool for older models |
| AI Dungeon | Author's Note | Free text: "details about the story's genre(s), your preferred writing style, overall tone, or even short-term instructions"; sent toward the end of every player input | Adventure (chat) | Adventure's own | Prompt only |
| AI Dungeon | Plot Essentials / Story Summary / Memory Bank | Story facts and summaries | Adventure | Adventure's own | Prompt only (context management) |
| AI Dungeon | Response Length | Max tokens per turn | User settings | User setting | Sampler limit only |
| AI Dungeon | Narration speed | 75% to 200% | TTS setting | User setting | Audio only, not story pace |

### Exact shipped style text: Marinara Engine

Repo `Pasta-Devs/Marinara-Engine`, commit `c917bd8653ed01df9e81df85887298d7895f4736` (2026-12-21). File `packages/server/src/db/default-preset.json`, preset `Marinara's Universal Preset`, `data.choiceBlocks`.

Question: `Choose what you want the model to be.`
- `Game Master` = `an excellent Game Master for the players: {{group}}, and {{user}}. Your goal is to run a simulated world, acting as the narrator, combat and mechanics overseer, and every NPC within it. Give it your best and have fun`
- `Roleplayer` = `{{char}}, a real person performing in this simulated world together with the other players, {{group}}, and {{user}}. Give it your best and have fun`
- `Writer` = `an excellent writer. Your goal is to write whatever the user requires of you, in their requested style. Give it your best and have fun`

Question: `Choose between NSFW and SFW.`
- `NSFW` and `SFW` = long content-rating paragraphs (full text in the file; content rating, not prose style).

Question: `Choose the narration style.`
- `Third Person` = `third-person`
- `Second Person` = `second-person`
- `First Person` = `first-person`

Question: `Choose the narrative perspective.`
- `Omniscient` = `omniscient narration. Shape it through the subjective lens, sensory details, and internal thoughts of the character you're currently focusing on, restricting perception, understanding, and interpretation to what is directly witnessed or can be reasonably inferred`
- `Character's` = `limited narration from {{char}}'s perspective, as an unreliable narrator. The style should reflect personality, shaped through a subjective lens and internal thoughts. Provide sensory-rich descriptions and restrict perception, understanding, and interpretation to what {{char}} experiences, directly witnesses, or reasonably deduces`
- `User's` = `limited narration from {{user}}'s perspective, as an unreliable narrator. The style should reflect personality, shaped through a subjective lens and internal thoughts. Provide sensory-rich descriptions and restrict perception, understanding, and interpretation to what {{user}} experiences, directly witnesses, or reasonably deduces`

Question: `Choose the tense for the writing.`
- `Past` = `past`; `Present` = `present`; `Future` = `future`

Question: `Choose the response length.`
- `Flexible` = `flexible, based on the current scene:` followed by three bullets (conversation 10-50 words; high agency below 150 words; progress above 150 words). Full text in the file.
- `One Sentence` = `to one sentence/dialogue line plus one follow-up tag long`
- `Short` = `under 150 words`
- `Moderate` = `between 150–300 words`
- `Long` = `above 300 words`
- `Chapter` = `chapter long, between 4000 and 8000 words`

Question: `Choose the response language.` Fourteen choices: English, Polish, Spanish, Italian, Chinese, Japanese, Portuguese, German, Russian, French, Korean, Thai, Vietnamese, Hindi.

Pace and tone, exact labels and text:
- `packages/client/src/localization/locales/en.json`: `"game.worldKit.setup.pace": "Pace of change"`, `"game.worldKit.setup.paces.quick": "Quick"`, `"game.worldKit.setup.paces.slow": "Slow"`, `"game.worldKit.setup.paces.steady": "Steady"`, `"game.worldKit.setup.paces.still": "Still: nothing changes off-screen"`.
- `packages/shared/src/schemas/world-kit.schema.ts`: `WORLD_PACES = ["still", "slow", "steady", "quick"]`.
- `packages/shared/src/features/world/world-kit-prompt.ts`: the prompt line is `- The world changes in the background at ${PACE_WORDS[kit.change.pace]}: ${on.join("; ")}.` where `PACE_WORDS` is `still: "nothing changes off-screen"`, `slow: "a slow pace"`, `steady: "a steady pace"`, `quick: "a quick pace"`. For `still` it says `- The world beyond the scene does not change on its own.`
- `packages/shared/src/features/world/engine.ts`: `PLAY_DENSITY = { still: 0, slow: 0.5, steady: 1, quick: 1.5 }`. The weekly world step multiplies event probability by this density. A `still` world skips the step. So this setting changes when events happen, not just the prompt.
- `packages/shared/src/features/world/history.ts`: `PACE_DENSITY = { still: 0.25, slow: 0.5, steady: 1, quick: 1.5 }` scales history events too.
- `packages/client/src/components/game/GameSetupWizard.tsx`: `const TONES = ["Heroic", "Dark", "Comedic", "Gritty", "Whimsical", "Serious", "Campy"];` and `const GENRES = ["Fantasy", "Sci-Fi", "Horror", "Modern", "Post-Apocalyptic", "Cyberpunk", "Steampunk", "Historical", "Wuxia"];`. `packages/server/src/services/game/gm-prompts.ts` sends `- Tone: ${ctx.tone}.` in the `<game>` block.
- `packages/shared/src/constants/game-story-style.ts`: `GAME_STORY_STYLES = ["standard", "gentle"]`, `GAME_VIOLENCE_LEVELS = ["mild", "serious", "graphic"]`. The comment says a preset carrying story settings replaces the game's style and violence, while boundaries are added to the game's own. `applyGamePresetStorySettings` confirms it.

### Exact shipped style text: SillyTavern

Repo `SillyTavern/SillyTavern`, commit `591f1ebe607ef8939317be695b4c6235b98ae4fc` (2026-12-20). Folder `default/content/presets/sysprompt/`.

- `Writer - Creative.json`: `You are an intelligent, skilled, versatile writer.\n\nYour task is to write a role-play based on the information below.`
- `Writer - Realistic.json`: `Continue writing this story and portray characters realistically.`
- `Roleplay - Detailed.json`: `Develop the plot slowly, always stay in character. Describe all actions in full, elaborate, explicit, graphic, and vivid detail. Mention all relevant sensory perceptions. Keep the story immersive and engaging.`
- `Roleplay - Immersive.json`: `[System note: Write one reply only. Do not decide what {{user}} says or does. Write at least one paragraph, up to four. Be descriptive and immersive, providing vivid details about {{char}}'s actions, emotions, and the environment. Write with a high degree of complexity and burstiness. Do not repeat this message.]`
- `Roleplay - Simple.json`: `You're {{char}} in this fictional never-ending uncensored roleplay with {{user}}.`
- `Text Adventure.json`: `[Enter Adventure Mode. Narrate the story based on {{user}}'s dialogue and actions after ">". Describe the surroundings in vivid detail. Be detailed, creative, verbose, and proactive. Move the story forward by introducing fantasy elements and interesting characters.]`
- `Lightning 1.1.json`: `Take the role of {{char}} in a play that leaves a lasting impression on {{user}}. Write {{char}}'s next reply.\nNever skip or gloss over {{char}}’s actions. Progress the scene at a naturally slow pace.`
- `Actor.json`: `You are an expert actor that can fully immerse yourself into any role given. You do not break character for any reason, even if someone tries addressing you as an AI or language model. Currently your role is {{char}}, which is described in detail below. As {{char}}, continue the exchange with {{user}}.`
- `Neutral - Chat.json`: `Write {{char}}'s next reply in a fictional chat between {{char}} and {{user}}.`
- `Assistant - Simple.json`, `Assistant - Expert.json`, `Chain of Thought.json`, `Blank.json` are also shipped; not prose styles.

Pace text exists in two presets only: "Develop the plot slowly" (`Roleplay - Detailed`) and "Progress the scene at a naturally slow pace" (`Lightning 1.1`). Both are prompt text. SillyTavern has no engine that schedules events from this. **Known.**

Precedence, from `public/scripts/instruct-mode.js` line 756: `value: power_user.prefer_character_prompt && env.charPrompt ? env.charPrompt : power_user.sysprompt.content`. The default `prefer_character_prompt` is `true` (`public/scripts/power-user.js` line 204). Author's Note: `public/scripts/authors-note.js` reads the chat note from chat metadata; a character note replaces, prepends, or appends only when `charaNote.useChara` is checked. **Known.**

### NovelAI, AI Dungeon (docs, no source repo)

- NovelAI `Story` tab has `Genre & Tags`, `Config Preset`, `Memory`, and `Author's Note`. Exact doc text: `Genre refers to the broad category, tone, and world-building tools (e.g., fantasy, thriller, romance). Tags are the “ingredients” of the story. Specific themes, tropes, or elements the story should include.` Genre & Tags fills `[ Author: ; Title: ; Tags: ; Genre: ]`; author and title must be added by hand. **Known.** (docs.novelai.net/en/text/editor/storysettings/)
- NovelAI AI Modules: `The Style section is home to Modules which encompass material from specific, iconic writers.` and `A Module is a legacy tool that is used to influence how our older models focus on specific styles, genres, or settings.` **Known.** (docs.novelai.net/en/text/modules/)
- NovelAI Author's Note is inserted near the end of context and has "a very strong effect"; no event scheduling. **Known.** Writer's Toolbox "Rewrite" rewrites a selected passage to match the existing story style; it is a manual second pass, not automatic. **Known.** (docs.novelai.net/en/text/editor/writerstoolbox/)
- AI Dungeon Author's Note: `Author’s Note is used to give the AI details about the story’s genre(s), your preferred writing style, or overall tone.` It is sent toward the end of every player input. Plot Components also include Plot Essentials, Story Summary, Memory Bank, and Story Cards. **Known.** (help.voyage.io/faq/what-is-the-authors-note, .../faq/plot-components)
- AI Dungeon `Response Length sets the maximum number of tokens the AI can write every turn.` **Known.** (help.voyage.io/faq/what-are-advanced-settings) There is no documented story-pace setting. Its "speed" control is narration voice speed, 75%–200%. **Known.** (help.voyage.io/faq/narration)
- No app here has a pace setting that directly changes event timing except Marinara's "Pace of change". The others rely on the model reading a prompt. **Known from the files/docs read; not tested in play.**

## Methods that work on a model

Cost is per turn unless stated. "Evidence" names the model or study, because results do not transfer freely.

| Method | Evidence | Cost | How it fails |
|---|---|---|---|
| Rules (style instructions) | Local trials: two rewordings and a long banned-phrase list did not move `ai_prose` beyond spread; naming "the way X does Y" made it more common (failure-modes.md). 2611.05771: simple vs complex prompt changed style distance only slightly and differently per model (Gemini, Claude, GPT 5.2/Pro, DeepSeek 3.2, Grok 4.1). | Low (prompt tokens) | Model ignores, obeys the letter and not the feel, or does the opposite. Effect is model-specific. |
| Named author or genre | NovelAI ships author/genre modules (legacy models). 2302.08362 uses few-shot dialogues, not names. 2212.08986 uses 16 posts, not names. No controlled test of "write like X" on DeepSeek/GLM found. | Low | Brings the author's content and clichés, not just prose; may fight the World's voice. **Inferred.** |
| Sample passage (few-shot) | 2509.24930 (Llama, Qwen, Mixtral): few-shot up to 23.5x higher style-match accuracy than zero-shot; completion prompting 99.9% agreement; matched outputs still had lower perplexity (15.2 vs 29.5 human), so they look more regular. 2611.05771: 3 reviews (~2,100 words) gave low success for most models; Gemini 3 Pro copied 690–743 exact sentences. 2212.08986: 16 Reddit posts (~500 words); best method Styll, still "do not yet achieve mastery". | Context tokens every turn | Copying or near-copying; topic bleed; context cost. On Gemini, copy rate rose despite an anti-copying rule. |
| Opening text in the style | No direct style test found. 2505.06120: models make early assumptions and then over-rely on them across turns (39% average drop in multi-turn vs single-turn across 6 tasks). Local failure-modes: the fixed greeting is third person and later turns copy that. | Once, then context | Anchors style, but also anchors errors (person, tense, tone). **Inferred.** |
| Fixed paragraph structure / outline | 1811.05701 (Plan-And-Write, GPT-2-era models): planning reduced repetition and raised diversity/coherence scores. 2212.10077 (DOC, GPT-3/OPT): detailed outlines improved long-story coherence in human eval. 2210.06774 (Re3, GPT-3): plan and rewrite modules were critical for coherence and premise relevance; the edit module helped little. | Extra plan tokens or call | Outline errors propagate; prose can become formulaic; models omit outline points (Re3 notes this). No direct test of prose style. |
| Hidden plan before the text | Same plan/outline evidence as above. Marinara's GM prompt already asks the model to decide the next turn privately (`gm-prompts.ts`). Local failure-modes: the reasoning run (v4) did not reduce style faults. | Extra hidden tokens or call | Model plans poorly or ignores its plan; cost without style gain. |
| Rule that varies turn to turn | No direct test found. 2510.07777: simple reminder interventions reduce drift in multi-turn tasks (open-weight models, synthetic rewriting and tau-bench). 2505.06120: "recap" style consolidation helps models recover. | Low | Reminder fatigue if noisy; may add meta-text. **Guessed** that rotating rules works better than one static rule. |
| Second pass (rewrite) | 2303.17651 Self-Refine (GPT-3.5, GPT-4): same model gives feedback then refines, ~20% absolute average gain across 7 tasks. 2310.01798: LLMs cannot self-correct reasoning yet without external feedback. 2210.06774: rewrite module critical. 2502.15208: repeated rewriting can fall into 2-cycles. NovelAI offers a manual style-matching rewrite. | 2x calls and latency | Self-review misses what it cannot see; can erase facts; repeated rewrites cycle. |
| Sampler settings | 2405.00492: temperature weakly correlated with novelty, moderately with incoherence, no relation to cohesion or typicality. DeepSeek V4.1 Flash docs: temperature has no effect in thinking mode; non-thinking top_p fixed at 1.0. GLM-5.3-Flash docs: thinking always on, recommended temperature 1, top_p 0.95. | Zero | Not a style dial. Higher temperature adds noise. Most of the knob is disabled on these two models. |
| Pace / tone settings | Marinara's pace changes event probability in the engine and prompt. Other apps' tone and pace are prompt text. 2510.07777 says prompt-following drifts and reminders restore it. | Low for prompt; engine work for real pacing | Prompt-only tone drifts over a long Game. Real pacing needs engine state, not prose instructions. |

### Detail on drift and repetition

- **Multi-turn loss.** 2505.06120 tested top open and closed models on six tasks. Average drop was 39% in multi-turn vs single-turn. The loss was mostly reliability, not aptitude: models make early assumptions and do not recover. **Known.**
- **Drift is bounded.** 2510.07777 models drift as a stochastic process with restoring force. Outputs settle at a stable equilibrium; they do not degrade forever. Reminder interventions reduce divergence. The tasks were constrained rewriting and tool-agent simulations, not fiction. **Known for those tasks; inferred for fiction.**
- **Self-reinforcing cycles.** 2502.15208 found successive paraphrasing converges to stable periodic states (e.g. 2-cycles), and persists with higher randomness or alternating models/prompts. **Known.**
- **Position matters.** 2307.03172: models use information best at the start or end of a long context, and worse in the middle. This supports placing a short style reminder or Author's Note late (near the current turn), as AI Dungeon, NovelAI, and SillyTavern do. **Known for QA; inferred for prose.**

## The two base models

- **DeepSeek V4.1 Flash.** Official docs (read 2026-12-24): temperature default 1, range 0–2; "Has no effect in thinking mode." top_p: in non-thinking mode for `deepseek-flash` it "is fixed at 1.0 and the value you pass is ignored"; in thinking mode default 1.0, values below 0.95 treated as 0.95. Frequency and presence penalty are marked deprecated. The 2026-12-14 release note talks about agent, coding, computer-use, and long-horizon gains. No prose or fiction advice. **Known.** (api-docs.deepseek.com/api/create-chat-completion/, .../news/news261214)
- **GLM-5.3-Flash.** Official docs: native multimodal, 320B total / 18B active, coding and agent focus. Thinking is always enabled. Recommended settings: `temperature: 1`, `top_p: 0.95`, `reasoning_effort: max`. No prose or fiction advice. **Known.** (docs.z.ai/guides/vlm/glm-5.3-flash.md)
- **Prose quality.** I found no published prose benchmark or style evaluation for either model. Anything about their prose habits is **guessed**. The local trial used DeepSeek V4.1 Flash at low/medium reasoning effort and saw high AI-prose scores; that is one task and one judge, not a general claim.
- **What their makers advise for fiction:** nothing found. Both are documented as reasoning/agent models, not fiction models. **Known (absence in the pages read).**

## Measures a script can take, and what needs a judge

Script measures are cheap and repeatable; judge measures catch meaning and feel. All judge scores need a human check.

- **Script: word count and sentence length.** Counts words, sentences, mean and spread. Easy. Checked against human readers only indirectly here (length trial used a plain range and hit it 60/60 for Short/Moderate). **Known from local trials.**
- **Script: banned-phrase and pattern counts.** Counts stock phrases, contrast frames (`not X, but Y`), `the way X does Y`, sentence-initial `Then`, repeated n-grams, copy runs from the input. Local failure-modes used these; the judge count and script count agreed on some patterns but not all. **Known.**
- **Script: copy/overlap.** Exact sentence match, 85%+ character similarity, trigram Jaccard. 2611.05771 used these to separate style from copying. **Known.**
- **Script: style distance (embedding).** A model turns text into a vector; cosine distance measures closeness. 2611.05771 used LUAR_MUD; 2410.12757 StyleDistance is a newer content-independent style embedding. Needs a baseline and a threshold. **Known method; threshold is corpus-specific.**
- **Script: repetition/attractor check.** Compare each turn to the last N turns for repeated n-grams and structural templates. 2502.15208 used similarity across iterations. **Known.**
- **Judge: AI-prose score, style match, coherence, tone.** Local trials used an LLM judge (Opus/Haiku) and a blind second reader. 2303.16634 (G-Eval) and 2306.05685 (LLM-as-a-judge) show LLM judges work but have position, verbosity, and self-preference biases. Need a rubric, fixed samples, and a human spot check. **Known.**
- **Judge: human readers.** 2210.06774 and 2212.10077 used human annotation; 2212.08986 used human evaluation for authorship style transfer. This is the ground truth for "does it feel like the wanted style". **Known.**
- **Detection scores are not style quality.** 2301.11305 and 2310.05130 detect machine text from probability curvature; 2509.24930 shows high style fidelity can still be statistically detectable. Do not use "AI detector says human" as the target. **Known.**

## Methods worth a trial, with reason

Ordered by expected value per cost. All are prompt-only unless noted.

1. **A short sample passage in the wanted style (2–4 paragraphs, written by the owner or taken from the source game).** Best evidence for style transfer (2509.24930), and the local trials never tried it. Keep it short to limit copying and token cost. Put it late in the prompt or in the Author's Note region.
2. **A plain word range plus a fixed paragraph shape.** Word range already worked locally. Plan/outline evidence (1811.05701, 2212.10077) says structure helps coherence and repetition. Try a shape such as: one action beat, one sensory detail, one line of dialogue, stop. Measure AI-prose and repetition.
3. **A repeated short style reminder every turn, near the end of the prompt.** Drift is real and bounded; reminders pull back (2510.07777). Lost-in-the-middle (2307.03172) supports late placement. Keep it to one or two sentences; the local trials show long lists do nothing.
4. **A second pass that only rewrites style, with a fixed checklist.** Self-Refine improves outputs (2303.17651), and Re3's rewrite module mattered (2210.06774). Cost is one extra call. Compare cost and latency against the gain; avoid rewriting facts.
5. **A per-turn rule rotation or a random style cue from a small list.** Not tested anywhere found. Cheap to test against the static reminder. Treat as an experiment, not a recommendation.
6. **For the owner's pace and tone request: split the two.** Tone can be a prompt setting now (like Marinara's tone tags). Pace that changes when events happen needs engine state, like Marinara's `Pace of change` density multipliers. Do not promise event pacing from prompt text alone.

Not worth another trial: more rule rewordings, longer banned-phrase lists, and sampler tuning on these two models. The local trials and the model docs already rule them out.

## Open questions

- Does any of the sample-passage, outline, or second-pass evidence hold on DeepSeek V4.1 Flash or GLM-5.3-Flash, at low cost and in a long Game? No study found.
- What is the smallest sample that shifts style without copying? 2611.05771 used ~2,100 words and got copying; 2212.08986 used ~500 words. The sweet spot for a cheap model is unknown.
- Does a fixed paragraph shape make prose less AI-like or more formulaic? The plan papers measure coherence, not prose feel.
- Does rotating rules each turn beat one repeated reminder? No evidence found.
- Can a script measure "same shape as last turn" reliably enough to replace a judge? Needs a test against reader labels.
- How should a player-facing pace setting interact with a World's fixed pace, and with the owner's "quick, normal, no rush" labels? Marinara's Quick/Slow/Steady/Still is the closest shipped model, but its labels and four levels differ from the owner's three.
- Which tone words fit Chronicler's glossary? Marinara's list is a starting point, not a decision.

## Sources

All read on 2026-12-24 unless noted. Local repo files are at the commit named.

**Local repo (read before this work)**
- `work/_closed/prompt-evals/assets/trial-results.md`
- `work/_closed/prompt-evals/assets/preset-rewrite.md`
- `work/_closed/prompt-evals/assets/failure-modes.md`
- `VISION.md`, `CONTEXT.md`

**Marinara Engine** — https://github.com/Pasta-Devs/Marinara-Engine, commit `c917bd8653ed01df9e81df85887298d7895f4736` (2026-12-21). Files: `packages/server/src/db/default-preset.json`; `packages/client/src/components/game/GameSetupWizard.tsx`; `packages/client/src/components/game/GameSetupWorldKitChooser.tsx`; `packages/client/src/localization/locales/en.json`; `packages/shared/src/schemas/world-kit.schema.ts`; `packages/shared/src/features/world/engine.ts`; `packages/shared/src/features/world/history.ts`; `packages/shared/src/features/world/world-kit-prompt.ts`; `packages/shared/src/features/world/game-intro.ts`; `packages/shared/src/constants/game-story-style.ts`; `packages/server/src/services/game/gm-prompts.ts`; `packages/server/src/services/game/game-setup.service.ts`.

**SillyTavern** — https://github.com/SillyTavern/SillyTavern, commit `591f1ebe607ef8939317be695b4c6235b98ae4fc` (2026-12-20). Files: `default/content/presets/sysprompt/*.json`; `public/scripts/instruct-mode.js`; `public/scripts/authors-note.js`; `public/scripts/power-user.js`; `public/index.html`.

**NovelAI docs** — https://docs.novelai.net/en/text/editor/storysettings/ ; https://docs.novelai.net/en/text/editor/writerstoolbox/ ; https://docs.novelai.net/en/text/modules/ ; https://docs.novelai.net/en/text/specialmodules/ ; https://docs.novelai.net/en/text/editor/slidersettings/

**AI Dungeon docs** — https://help.voyage.io/faq/what-is-the-authors-note ; https://help.voyage.io/faq/plot-components ; https://help.voyage.io/faq/what-are-advanced-settings ; https://help.voyage.io/faq/narration ; https://help.voyage.io/faq/ai-instructions ; https://help.voyage.io/faq/understanding-settings

**DeepSeek docs** — https://api-docs.deepseek.com/api/create-chat-completion/ ; https://api-docs.deepseek.com/guides/thinking_mode ; https://api-docs.deepseek.com/news/news261214

**Z.ai (GLM) docs** — https://docs.z.ai/guides/vlm/glm-5.3-flash.md ; https://docs.z.ai/guides/llm/glm-5.3.md ; https://docs.z.ai/guides/overview/concept-param.md

**Papers** — arXiv abstracts/HTML/PDF, read 2026-12-24. 2611.05771 PDF text came from `https://r.jina.ai/https://arxiv.org/pdf/2611.05771` because arXiv has no HTML version for it.
- 2611.05771 — How Well Can Large Language Models Impersonate Individual Authors? A Comparative Evaluation. https://arxiv.org/abs/2611.05771
- 2509.24930 — How Well Do LLMs Imitate Human Writing Style? https://arxiv.org/abs/2509.24930
- 2505.06120 — LLMs Get Lost In Multi-Turn Conversation. https://arxiv.org/abs/2505.06120
- 2510.07777 — Drift No More? Context Equilibria in Multi-Turn LLM Interactions. https://arxiv.org/abs/2510.07777
- 2502.15208 — Unveiling Attractor Cycles in Large Language Models. https://arxiv.org/abs/2502.15208
- 2210.06774 — Re3: Generating Longer Stories With Recursive Reprompting and Revision. https://arxiv.org/abs/2210.06774
- 1811.05701 — Plan-And-Write: Towards Better Automatic Storytelling. https://arxiv.org/abs/1811.05701
- 2212.10077 — DOC: Improving Long Story Coherence With Detailed Outline Control. https://arxiv.org/abs/2212.10077
- 2405.00492 — Is Temperature the Creativity Parameter of Large Language Models? https://arxiv.org/abs/2405.00492
- 2212.08986 — Low-Resource Authorship Style Transfer: Can Non-Famous Authors Be Imitated? https://arxiv.org/abs/2212.08986
- 2302.08362 — Conversation Style Transfer using Few-Shot Learning. https://arxiv.org/abs/2302.08362
- 2303.17651 — Self-Refine: Iterative Refinement with Self-Feedback. https://arxiv.org/abs/2303.17651
- 2310.01798 — Large Language Models Cannot Self-Correct Reasoning Yet. https://arxiv.org/abs/2310.01798
- 2307.03172 — Lost in the Middle: How Language Models Use Long Contexts. https://arxiv.org/abs/2307.03172
- 2303.16634 — G-Eval: NLG Evaluation using GPT-4 with Better Human Alignment. https://arxiv.org/abs/2303.16634
- 2306.05685 — Judging LLM-as-a-Judge with MT-Bench and Chatbot Arena. https://arxiv.org/abs/2306.05685
- 2301.11305 — DetectGPT. https://arxiv.org/abs/2301.11305
- 2310.05130 — Fast-DetectGPT. https://arxiv.org/abs/2310.05130
- 2410.12757 — StyleDistance. https://arxiv.org/abs/2410.12757
- 1904.09751 — The Curious Case of Neural Text Degeneration. https://arxiv.org/abs/1904.09751
- 2206.02369 — Learning to Break the Loop. https://arxiv.org/abs/2206.02369
- 1510.03055 — A Diversity-Promoting Objective Function for Neural Conversation Models. https://arxiv.org/abs/1510.03055
- 1805.04833 — Hierarchical Neural Story Generation. https://arxiv.org/abs/1805.04833
- 2512.14982 — Prompt Repetition Improves Non-Reasoning LLMs. https://arxiv.org/abs/2512.14982

## Sources I could not open

- arXiv HTML for 2611.05771: the site says no HTML is available. I read the PDF text through the Jina reader (`https://r.jina.ai/https://arxiv.org/pdf/2611.05771`), 36 pages, and it matched the abstract page.
- No other cited source failed to open. Some papers listed above were fetched but only skimmed; claims in this report come from the ones named in the text.
