"""The eval loop: replay stored chat calls with named text edits or presets, then score the answers.

Owner's rule: a trial that needs something the loop cannot do adds it to scripts/eval/ with
a test, in the trial's own branch; it does not write a script in the evidence folder. The
evidence folder keeps only data: jobs, answers, labels and reports.

A trial sends every case of a case set (``scripts/eval/cases/``), in the version
``base`` and in each version of a versions file, ``--repeats`` times, straight to
OpenCode Go with the model and the reasoning effort of a Connection. A Connection is read
from ``data/settings.json`` of the engine checkout (``CHRONICLER_ENGINE``) by its id; ``--reasoning-effort`` replaces its effort for the
trial, and ``trial.json`` records the effort that was sent. The trial stops at
``--budget`` dollars (default 2) and reports how far it got; the same command continues it.
``--repeats`` defaults to 1. Run 3 only when a decision depends on a difference of a few
cases, because two answers to the same request differ by about that much.

    python scripts/eval/loop.py run --cases quantifier-issue73 \\
        --connection opencode-go-deepseek-v4.1-flash --reasoning-effort none \\
        --trial quantifier-base-none
    python scripts/eval/loop.py run --cases narration-issue73 --versions tmp/own-words.json \\
        --connection opencode-go-deepseek-v4.1-flash --trial parroting-2
    python scripts/eval/loop.py run --cases <set> --connection opencode-go-deepseek-v4.1-flash \\
        --reasoning-effort low --max-tokens 16000 --trial <trial> --out <folder>
    python scripts/eval/loop.py score ~/.local/share/chronicler-evidence/prompt-evals/parroting-2
    python scripts/eval/loop.py score-pack <pack folder> --out <folder> \\
        [--kinds narration,impersonate] [--criteria too_often_a_question] [--passing-only]
    python scripts/eval/loop.py tokens <trial folder>
    python scripts/eval/loop.py cases list
    python scripts/eval/loop.py cases from-calls <database or calls.jsonl>... --name <set> --source-commit <sha>
    python scripts/eval/loop.py cases from-pack <pack folder> --name <set> --source-commit <sha>
    python scripts/eval/loop.py cases from-issue73-quantifier <issue-73/quantifier folder> --name <set> ...
    python scripts/eval/loop.py cases quantifier-candidates <pack folder>... --out <candidates.jsonl>
    python scripts/eval/loop.py cases select <candidates.jsonl> --out <selection.json> --seed <n>
    python scripts/eval/loop.py cases from-quantifier-packs --selection <selection.json> --name <set> --source-commit <sha>
    python scripts/eval/loop.py cases select <candidates.jsonl> --out <selection.json> --seed <n> --done-when [<sentences.json>]
    python scripts/eval/loop.py cases labels <set> --marks <marks.jsonl> [--objective ID=SENTENCE]
    python scripts/eval/loop.py cases sheet <set> [--ids c01,c02] [--out <file>]
    python scripts/eval/loop.py cases freeze <set>
    python scripts/eval/loop.py cases objective-and --parts <and-parts.json> --marks <marks.jsonl> --name <set> --source-commit <sha> ...
    python scripts/eval/loop.py cases objective-early --from <Quantifier set> --name <set>
    python scripts/eval/loop.py cases full-story-quantifier --from <Quantifier set> --name <set>
    python scripts/eval/loop.py ends <trial folder>... --marks <marks.jsonl> [--out <file>]
    python scripts/eval/loop.py cases from-ticket07-reference <ticket-07 evidence folder> --name <set> ...
    python scripts/eval/loop.py cases from-ticket03-reference <ticket-03 evidence folder> --blind-reading <folder> --name <set> ...
    python scripts/eval/loop.py agreement judge-reference-ticket07 --criterion skips_ahead \\
        --model glm-5.3-flash --half tuning --run agreement-skips-base

The ``objective`` kind is the request of the Objective call of decision 29 of ticket 21: the story
of the narrator, then the Objectives to judge (``objective_request.py``, with the story of
``full_story.py``). A version of an ``objective`` case can name a form of the question, ``whole``,
``list`` or ``parts`` (``versions.py``). ``cases objective-and`` and ``cases objective-early``
build its two case sets (``objective_cases.py``), and ``cases full-story-quantifier`` rebuilds a
Quantifier set with the full story (``full_story_quantifier.py``); the last two copy the frozen
labels of their source set, and ``cases freeze`` freezes the copy. ``score`` joins the answers of
the ``parts`` form (``objective_scoring.py``). ``ends`` reads trials of an ``objective`` set and
writes the end of each Objective in each version (``objective_ends.py``).

``run --stop-at-first-yes`` stops asking about each Objective of an ``objective`` case set, in one
version and one repeat, after its first "yes". Each Objective of a case forms a chain in Message
order, keyed by pack, Objective id, sentence, version and repeat, so a yes in one chain never closes
another. The cases after a chain's first yes are recorded as skipped, not answered. It refuses other
kinds and the ``parts`` form. The scores for each call then cover only the calls up to each first
"yes".

``agreement`` scores one checker against the frozen reference labels of a judge-reference
case set and prints its row of judges.md (``agreement.py``); it replays nothing, and it
judges each case ``--repeats`` times (default 3), because one run of a judge is noise.

``score --labels <file>`` scores a smoke trial of a set whose labels are not frozen yet,
against that labels file instead of the set's own labels.

``score-pack`` scores the answers a ``scripts/trial.py`` reading pack already holds, of the
kinds ``--kinds`` names, through the same checkers as a trial: the pack's answers are the
outputs, its one version is ``pack``, and no call goes to the model that made them.
``--passing-only`` keeps the checkers whose judge passed the check of ``JUDGES_REPORT``.
Its folder holds ``verdicts.jsonl``, which a second run continues, ``results.md``, and
``pack.json``, which names the pack the folder belongs to.

A versions file is described in ``versions.py``. A version is hand-written edits or the
name of a prompt preset. The loop swaps the preset in and checks every built prompt before
any call. A case set is described in ``case_sets.py``, the builders of its cases are in
``case_builders.py``, the checkers in ``scoring.py`` and the
``ctx`` they get in ``trial_context.py``, and the token use report in ``token_use.py``.
``--max-tokens`` replaces the ``max_tokens`` of every stored request. The raw answers, the verdicts and
``results.md`` go to ``~/.local/share/chronicler-evidence/prompt-evals/<trial>/`` unless
``--out`` names another folder. At most 4 calls are in flight at once.
"""

from __future__ import annotations

import argparse
import json
import shlex
import sys
from collections import Counter
from pathlib import Path

EVAL_DIR = Path(__file__).resolve().parent
sys.path.append(str(EVAL_DIR.parent))

import agreement  # noqa: E402
import case_builders  # noqa: E402
import case_sets  # noqa: E402
import engine_checkout  # noqa: E402
import evidence  # noqa: E402
import first_yes  # noqa: E402
import full_story_quantifier  # noqa: E402
import objective_cases  # noqa: E402
import objective_ends  # noqa: E402
import quantifier_cases  # noqa: E402
import reference_labels  # noqa: E402
import replay  # noqa: E402
import request_staleness  # noqa: E402
import scoring  # noqa: E402
import token_use  # noqa: E402
from errors import EvalError  # noqa: E402
from full_story import pack_folder_of_case  # noqa: E402
from files import jsonl_text, read_jsonl, write_jsonl, read_jsonl_if_present, sha256_of_text  # noqa: E402
from objective_request import PARTS  # noqa: E402
import ticket03_reference  # noqa: E402
import ticket07_reference  # noqa: E402
from provider import OpenCodeGo, read_key  # noqa: E402
from trial_context import TrialContext  # noqa: E402
import versions as version_files  # noqa: E402

EVIDENCE = evidence.EVIDENCE_ROOT / "prompt-evals"
DEFAULT_BUDGET = 2.0
DEFAULT_REPEATS = 1
DEFAULT_AGREEMENT_BUDGET = 0.5
SUPPORTED_PROVIDER = "OpenCodeGo"
REASONING_EFFORTS = ("none", "minimal", "low", "medium", "high", "xhigh")
JUDGE_SESSION = "judge"


class LoopError(EvalError):
    pass


def load_connection(connection_id, reasoning_effort=None):
    settings = engine_checkout.data("settings.json")
    connections = json.loads(settings.read_text(encoding="utf-8")).get("connections", [])
    found = next((c for c in connections if c.get("id") == connection_id), None)
    if found is None:
        raise LoopError(f"{settings} has no Connection {connection_id}")
    if found.get("provider") != SUPPORTED_PROVIDER:
        raise LoopError(f"Connection {connection_id} uses {found.get('provider')}; the loop sends only to {SUPPORTED_PROVIDER}")
    connection = {key: found.get(key) for key in ("id", "provider", "model", "reasoning_effort")}
    if reasoning_effort is not None:
        connection["reasoning_effort"] = reasoning_effort
        connection["reasoning_effort_replaced"] = found.get("reasoning_effort")
    return connection


def spent_in(folder):
    folder = Path(folder)
    rows = replay.read_outputs(folder) + read_jsonl_if_present(folder / scoring.VERDICTS_FILE)
    return sum(row.get("cost") or 0.0 for row in rows)


def trial_folder(args):
    return Path(args.out).expanduser() if args.out else EVIDENCE / args.trial


def session_name(trial_name, session_owner):
    """Calls that share this ``x-opencode-session`` value share a provider cache."""
    return f"eval-{trial_name}:{session_owner}"


def split_names(value):
    return tuple(name.strip() for name in value.split(",") if name.strip())


def make_context(trial_name, session_owner, budget, spent):
    provider = OpenCodeGo(read_key(), session_name(trial_name, session_owner))
    return TrialContext(provider, budget, spent=spent, judge_session=session_name(trial_name, JUDGE_SESSION))


def refuse_preset_on_other_kinds(versions, cases):
    if not any(version.preset for version in versions):
        return
    unsupported = sorted({case["kind"] for case in cases} - set(version_files.PRESET_KINDS))
    if unsupported:
        supported = ", ".join(sorted(version_files.PRESET_KINDS))
        raise LoopError(
            f"a version names a preset, and the cases hold the kinds {', '.join(unsupported)}; "
            f"a preset version takes only the kinds {supported}; use --kinds to replay those"
        )


def missing_world_texts_warning(versions, case_set):
    placed = {
        name
        for version in versions
        if version.preset
        for name in ("story_frame", "writing_style")
        if f"{{{{{name}}}}}" in version.preset.rendered()
    }
    missing = [case["case_id"] for case in case_set.cases if placed - set(case.get("item") or {})]
    if not missing:
        return []
    return [
        f"warning: {len(missing)} cases of {case_set.name} do not hold the World's {' and '.join(sorted(placed))}, "
        "which a preset version places; those requests leave the text out"
    ]


def cmd_run(args, make_ctx=make_context, out=print):
    connection = load_connection(args.connection, args.reasoning_effort)
    case_set = case_sets.load_case_set(args.cases)
    if case_set.meta.get("kind") == reference_labels.KIND:
        raise LoopError(f"case set {case_set.name} holds outputs with reference labels, not requests; score a checker against it with `loop.py agreement`")
    if args.kinds:
        kinds = set(split_names(args.kinds))
        case_set.cases = [case for case in case_set.cases if case["kind"] in kinds]
    if args.limit:
        case_set.cases = case_set.cases[: args.limit]
    if not case_set.cases:
        raise LoopError(f"case set {case_set.name} gives no case to replay")
    active_kinds = sorted({case["kind"] for case in case_set.cases})
    versions = version_files.load_versions(args.versions)
    refuse_preset_on_other_kinds(versions, case_set.cases)
    stop_at_first_yes = args.stop_at_first_yes
    if stop_at_first_yes:
        if active_kinds != ["objective"]:
            raise LoopError(
                f"--stop-at-first-yes takes only objective cases; the cases hold the kinds {', '.join(active_kinds)}"
            )
        parts_versions = [version.name for version in versions if version.form == PARTS]
        if parts_versions:
            raise LoopError(
                f"--stop-at-first-yes does not support the parts form (version {', '.join(parts_versions)})"
            )
    jobs = replay.build_jobs(case_set, versions, args.repeats, args.seed, args.max_tokens)
    chains = first_yes.build_plan(case_set, jobs) if stop_at_first_yes else None
    staleness = request_staleness.check_case_set(case_set, active_kinds)
    folder = trial_folder(args)
    role = case_set.cases[0]["role"]
    setup = {
        "trial": args.trial,
        "case_set": {
            "name": case_set.name,
            "cases": len(case_set.cases),
            "source_commit": case_set.meta["source_commit"],
            "labels_sha256": case_set.labels_sha256,
            "set_sha256": case_set.set_sha256,
        },
        "versions": [version.as_dict() for version in versions],
        "connection": connection,
        "repeats": args.repeats,
        "max_tokens_replaced_by": args.max_tokens,
        "stop_at_first_yes": stop_at_first_yes,
        "kinds": args.kinds,
        "seed": args.seed,
        "budget": args.budget,
        "session": session_name(args.trial, role),
        "checkout_commit": replay.checkout_commit(),
        "engine": {"kind": engine_checkout.kind(), "commit": engine_checkout.commit()},
        "request_code_changed_since_set": staleness.commits,
        **({"request_code_check_error": staleness.error} if staleness.error else {}),
    }
    replay.start_trial(folder, setup, jobs)
    for line in staleness.warning_lines() + missing_world_texts_warning(versions, case_set):
        out(line)
    ctx = make_ctx(args.trial, role, args.budget, spent_in(folder))
    report = replay.run_jobs(folder, jobs, ctx, connection, args.workers, chains=chains)
    out(f"trial folder: {folder}")
    for line in report.lines():
        out(line)
    return report


def cmd_score(args, make_ctx=make_context, out=print, checkers=scoring.CHECKERS):
    folder = Path(args.folder).expanduser()
    trial, jobs = replay.read_trial(folder)
    outputs = replay.read_outputs(folder)
    case_set = case_sets.load_case_set(trial["case_set"]["name"])
    labels_path = getattr(args, "labels", None)
    if labels_path:
        if case_set.labels_sha256 or case_set.labels:
            raise LoopError(f"case set {case_set.name} has frozen labels; drop --labels")
        labels = {}
        for row in read_jsonl(Path(labels_path).expanduser()):
            case_id = row.get("case") if isinstance(row, dict) else None
            if not isinstance(case_id, str):
                raise LoopError(f"{labels_path}: every label row needs a case id")
            if case_id in labels:
                raise LoopError(f"{labels_path}: case {case_id} has two labels")
            labels[case_id] = row
        case_set = case_sets.CaseSet(case_set.name, case_set.folder, case_set.meta, case_set.cases, labels)
    only = set(split_names(args.criteria)) if args.criteria else None
    loaded = scoring.load_checkers(checkers, only)
    budget = args.budget if args.budget is not None else trial["budget"]
    ctx = make_ctx(trial["trial"], JUDGE_SESSION, budget, spent_in(folder))
    report = scoring.score_trial(folder, trial, jobs, outputs, case_set, ctx, loaded, args.workers)
    out(f"{report.done} of {report.total} checker verdicts, ${ctx.spent:.4f} spent in the trial")
    if report.stop:
        out(f"stopped: {report.stop}")
    if report.failed_at_provider:
        out(f"{report.failed_at_provider} checker calls failed at the provider; run the same command again to send them again")
    if report.results_written:
        out(f"results: {folder / scoring.RESULTS_FILE}")
    return report


def cmd_score_pack(args, make_ctx=make_context, out=print, checkers=scoring.CHECKERS):
    folder = Path(args.out).expanduser()
    kinds = split_names(args.kinds)
    only = set(split_names(args.criteria)) if args.criteria else None
    loaded = scoring.load_checkers(checkers, only)
    if args.passing_only:
        loaded = [checker for checker in loaded if checker.judge.passed_check]
    if not loaded:
        raise LoopError("no checker is left to score this pack; drop --passing-only or name another --criteria")
    cases, evidence = case_builders.build_pack_scoring_inputs(Path(args.pack).expanduser(), kinds)
    ctx = make_ctx(folder.name, JUDGE_SESSION, args.budget, spent_in(folder))
    report = scoring.score_pack(folder, evidence, cases, ctx, loaded, args.workers)
    out(f"{report.done} of {report.total} checker verdicts, ${ctx.spent:.4f} spent in the scoring run")
    if report.stop:
        out(f"stopped: {report.stop}")
    if report.failed_at_provider:
        out(f"{report.failed_at_provider} checker calls failed at the provider; run the same command again to send them again")
    if report.results_written:
        out(f"results: {folder / scoring.RESULTS_FILE}")
    return report


def cmd_agreement(args, make_ctx=make_context, out=print, checkers=scoring.CHECKERS):
    case_set = case_sets.load_case_set(args.cases)
    [checker] = scoring.load_checkers(checkers, {args.criterion})
    folder = Path(args.out).expanduser() if args.out else EVIDENCE / args.run
    ctx = make_ctx(args.run, JUDGE_SESSION, args.budget, spent_in(folder))
    row, report = agreement.score_agreement(folder, case_set, checker, args.model, args.half, ctx, args.workers, args.repeats)
    out(f"run folder: {folder}")
    out(
        f"{report.done} of {report.total} verdicts of the {args.half} half, "
        f"{args.repeats} {'repeat' if args.repeats == 1 else 'repeats'}, ${ctx.spent:.4f} spent in the run"
    )
    if report.stop:
        out(f"stopped: {report.stop}")
    if report.failed_at_provider:
        out(f"{report.failed_at_provider} checker calls failed at the provider; run the same command again to send them again")
    if row is None:
        return None
    first = row.repeats[0]
    missing = sum(one.missing_verdicts for one in row.repeats)
    out(f"missing verdicts: {missing}; flagged labelled outputs: {first.precision.total}; labelled faults: {first.missed.total}")
    out(agreement.TABLE_HEAD)
    out(row.markdown())
    return row


def cmd_tokens(args, out=print):
    folder = Path(args.folder).expanduser()
    trial, _ = replay.read_trial(folder)
    case_set = case_sets.load_case_set(trial["case_set"]["name"])
    scoring.refuse_changed_case_set(trial, case_set)
    uses = token_use.kind_use(case_set, replay.read_outputs(folder))
    out(f"trial {trial['trial']}: max_tokens sent {trial.get('max_tokens_replaced_by') or 'as stored'}, "
        f"reasoning effort {trial['connection'].get('reasoning_effort')}")
    for line in token_use.report_lines(uses):
        out(line)
    return uses


def cmd_cases_list(args, out=print):
    for meta in case_sets.list_case_sets():
        out(f"{meta['name']}: {meta['cases']} {meta['kind']} cases, source commit {meta.get('source_commit')}, label sha256 {meta.get('labels_sha256')}")


def made_by():
    return shlex.join(["python", "scripts/eval/loop.py", *sys.argv[1:]]) if sys.argv[1:] else None


def case_set_source(args, description, source):
    return case_sets.CaseSetSource(
        description=description,
        source=source,
        source_commit=args.source_commit,
        source_commit_basis=args.source_commit_basis,
        made_by=made_by(),
    )


def cmd_cases_from_pack(args, out=print):
    kinds = split_names(args.kinds)
    call_ids = [int(value) for value in args.call_ids.split(",")] if args.call_ids else None
    cases = case_builders.build_from_pack(args.pack, kinds, args.points, call_ids)
    source = case_set_source(args, args.description or f"Calls of {args.pack}", str(Path(args.pack).resolve()))
    meta = case_sets.write_case_set(args.name, "+".join(kinds), source, cases)
    out(f"{args.name}: {meta['cases']} cases")


def cmd_cases_from_issue73(args, out=print):
    folder = Path(args.folder).expanduser()
    labels = (folder / case_sets.LABELS_FILE).read_text(encoding="utf-8")
    frozen = (folder / "labels.sha256").read_text(encoding="utf-8").split()[0]
    if sha256_of_text(labels) != frozen:
        raise LoopError(f"{folder}: {case_sets.LABELS_FILE} no longer matches labels.sha256")
    source = case_set_source(args, args.description, str(folder))
    frozen_at = (folder / "labels.frozen-at").read_text(encoding="utf-8").strip()
    cases = case_builders.build_issue73_quantifier(folder / case_sets.CASES_FILE)
    meta = case_sets.write_case_set(args.name, "quantifier", source, cases, labels, frozen_at)
    out(f"{args.name}: {meta['cases']} cases, labels sha256 {meta['labels_sha256']}")


def write_reference_set(args, built, sources, out):
    cases, rows, reference = built
    source = case_set_source(args, args.description, sources)
    meta = case_sets.write_case_set(args.name, reference_labels.KIND, source, cases, jsonl_text(rows), reference=reference)
    out(f"{args.name}: {meta['cases']} cases, {len(rows)} label rows, labels sha256 {meta['labels_sha256']}")


def cmd_cases_from_ticket07_reference(args, out=print):
    built = ticket07_reference.build_ticket07_reference(args.folder, args.seed)
    write_reference_set(args, built, str(Path(args.folder).expanduser().resolve()), out)


def cmd_cases_from_ticket03_reference(args, out=print):
    built = ticket03_reference.build_ticket03_reference(args.folder, args.blind_reading, args.seed)
    sources = f"{Path(args.folder).expanduser().resolve()} + {Path(args.blind_reading).expanduser().resolve()}"
    write_reference_set(args, built, sources, out)


def cmd_cases_from_calls(args, out=print):
    cases = case_builders.build_from_calls(
        args.sources,
        split_names(args.kinds),
        binary=getattr(args, "binary", None),
        data_dir=getattr(args, "data", None),
    )
    source = case_set_source(
        args,
        args.description or f"Stored calls of {', '.join(args.sources)}",
        ", ".join(str(Path(path).resolve()) for path in args.sources),
    )
    kinds = sorted({case["kind"] for case in cases})
    meta = case_sets.write_case_set(args.name, "+".join(kinds), source, cases)
    out(f"{args.name}: {meta['cases']} cases of kinds {', '.join(kinds)}")


def cmd_cases_quantifier_candidates(args, out=print):
    rows = []
    for folder in args.packs:
        rows += quantifier_cases.candidate_rows(case_builders.load_pack(folder))
    write_jsonl(Path(args.out).expanduser(), rows)
    out(f"{len(rows)} Quantifier calls of {len(args.packs)} packs written to {args.out}")


def cmd_cases_select(args, out=print):
    done_when = getattr(args, "done_when", None)
    if done_when is not None:
        sentences_path = None if done_when is True else done_when
        selection = quantifier_cases.write_selection_rows(
            quantifier_cases.select_done_when_calls(
                read_jsonl(Path(args.candidates).expanduser()), sentences_path
            ),
            args.out,
        )
    else:
        selection = quantifier_cases.write_selection(
            args.candidates,
            args.out,
            args.seed,
            keyword_cases=args.keyword_cases,
            random_cases=args.random_cases,
            keyword_hits=args.keyword_hits,
        )
    strata = Counter(row["stratum"] for row in selection)
    out(f"{len(selection)} calls written to {args.out}: " + ", ".join(f"{count} {stratum}" for stratum, count in strata.items()))


def cmd_cases_from_quantifier_packs(args, out=print):
    selection = quantifier_cases.read_selection(args.selection)
    cases = quantifier_cases.build_from_selection(selection)
    source = case_set_source(
        args,
        args.description or f"{len(cases)} Quantifier calls of Autoplay packs, chosen by {args.selection}",
        ", ".join(sorted({str(Path(row["pack"]).expanduser().resolve()) for row in selection})),
    )
    meta = case_sets.write_case_set(args.name, "quantifier", source, cases)
    out(f"{args.name}: {meta['cases']} cases; write labels.jsonl in the set folder, then `cases freeze {args.name}`")


AND_DESCRIPTION = (
    "One case for each Narration and event Narration in the window of each Objective of the PK Girl runs that asks "
    "an 'and' sentence, for the objective kind; the story of each request is the story of the stored narrator call "
    "that wrote the Narration."
)
EARLY_DESCRIPTION = (
    "The cases of {source}, for the objective kind: the same ids and labels, the sentence that the stored call asked "
    "as Objective 1 and 'Cassie is free.' as Objective 2, in the whole form; the story of each request is the story "
    "of the stored narrator call."
)
FULL_STORY_DESCRIPTION = (
    "The cases of {source} with the full story: the same ids and labels, each request rebuilt from the story of the "
    "stored narrator call (decision 30 of ticket 21)."
)


def derived_set_source(args, source_set, description):
    args.source_commit = args.source_commit or source_set.meta["source_commit"]
    args.source_commit_basis = args.source_commit_basis or (
        f"inherited from {source_set.name}: {source_set.meta['source_commit_basis']}"
    )
    return case_set_source(args, args.description or description.format(source=source_set.name), source_set.meta["source"])


def cmd_cases_objective_and(args, out=print):
    cases, windows = objective_cases.build_and_cases(
        read_jsonl(Path(args.marks).expanduser()), objective_cases.read_parts(args.parts), case_builders.load_pack
    )
    source = case_set_source(args, args.description or AND_DESCRIPTION, ", ".join(sorted({folder for folder, _, _ in windows})))
    meta = case_sets.write_case_set(args.name, objective_cases.OBJECTIVE_KIND, source, cases)
    out(f"{args.name}: {meta['cases']} cases of {len(windows)} Objectives; run `cases labels {args.name} --marks {args.marks}`, then `cases freeze {args.name}`")


def cmd_cases_objective_early(args, out=print):
    source_set = case_sets.load_case_set(args.source_set)
    cases = objective_cases.build_early_cases(
        source_set.cases, case_builders.load_pack, lambda case: pack_folder_of_case(case, source_set.meta["source"])
    )
    source = derived_set_source(args, source_set, EARLY_DESCRIPTION)
    meta = case_sets.write_case_set(args.name, objective_cases.OBJECTIVE_KIND, source, cases)
    case_sets.copy_labels(source_set, args.name)
    out(f"{args.name}: {meta['cases']} cases, the labels of {source_set.name} copied; run `cases freeze {args.name}`")


def cmd_cases_full_story_quantifier(args, out=print):
    source_set = case_sets.load_case_set(args.source_set)
    cases = full_story_quantifier.build_full_story_cases(source_set.cases, source_set.meta["source"], case_builders.load_pack)
    source = derived_set_source(args, source_set, FULL_STORY_DESCRIPTION)
    meta = case_sets.write_case_set(args.name, "quantifier", source, cases)
    case_sets.copy_labels(source_set, args.name)
    out(f"{args.name}: {meta['cases']} cases, the labels of {source_set.name} copied; run `cases freeze {args.name}`")


def cmd_ends(args, out=print):
    table = objective_ends.end_table(args.folders, read_jsonl(Path(args.marks).expanduser()))
    if args.out:
        Path(args.out).expanduser().write_text(table, encoding="utf-8")
        out(f"table of ends written to {args.out}")
    else:
        out(table)


def cmd_cases_labels(args, out=print):
    path, labels = quantifier_cases.write_labels_for_set(
        args.name, args.marks, args.objective, getattr(args, "out", None)
    )
    out(f"{args.name}: {len(labels)} labels written to {path}")


def cmd_cases_sheet(args, out=print):
    case_set = case_sets.load_case_set(args.name)
    ids = split_names(args.ids) if args.ids else None
    text = quantifier_cases.case_sheets(case_set, ids)
    if args.out:
        Path(args.out).expanduser().write_text(text, encoding="utf-8")
        out(f"sheet of {case_set.name} written to {args.out}")
    else:
        out(text)


def cmd_cases_freeze(args, out=print):
    meta = case_sets.freeze_labels(args.name)
    out(f"{meta['name']}: labels frozen, sha256 {meta['labels_sha256']}")


def add_reference_set_arguments(command, folder_help):
    command.add_argument("folder", help=folder_help)
    command.add_argument("--name", required=True)
    command.add_argument("--seed", type=int, required=True, help="the seed of the split into a tuning and a held-out half")
    command.add_argument("--source-commit", required=True)
    command.add_argument("--source-commit-basis", required=True)
    command.add_argument("--description", required=True)


def parser():
    top = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    commands = top.add_subparsers(dest="command", required=True)

    run = commands.add_parser("run", help="replay a case set in each version")
    run.add_argument("--cases", required=True, help="a case set name under scripts/eval/cases/")
    run.add_argument("--versions", help="a versions JSON file; without it only base is replayed")
    run.add_argument("--connection", required=True, help="a Connection id of data/settings.json")
    run.add_argument("--reasoning-effort", choices=REASONING_EFFORTS)
    run.add_argument("--trial", required=True, help="the trial name, also its evidence folder name")
    run.add_argument("--repeats", type=int, default=DEFAULT_REPEATS)
    run.add_argument("--max-tokens", type=int, help="send this max_tokens instead of the stored one")
    run.add_argument("--budget", type=float, default=DEFAULT_BUDGET)
    run.add_argument("--workers", type=int, default=replay.DEFAULT_WORKERS)
    run.add_argument("--seed", type=int, default=replay.DEFAULT_SEED)
    run.add_argument("--kinds", help="replay only the cases of these comma-separated kinds")
    run.add_argument("--limit", type=int, help="replay only the first N cases, for a smoke replay")
    run.add_argument(
        "--stop-at-first-yes",
        action="store_true",
        help="stop asking about each Objective of an objective case set after its first yes",
    )
    run.add_argument("--out", help="the trial folder; default the evidence folder of the trial")
    run.set_defaults(handler=cmd_run)

    score = commands.add_parser("score", help="score a finished trial and write results.md")
    score.add_argument("folder")
    score.add_argument("--labels", help="a labels JSONL file for a set whose labels are not frozen yet, for a smoke replay")
    score.add_argument("--criteria", help="comma-separated criteria; default every checker")
    score.add_argument("--workers", type=int, default=replay.DEFAULT_WORKERS)
    score.add_argument("--budget", type=float, help="raise the trial's budget to finish a stopped scoring pass")
    score.set_defaults(handler=cmd_score)

    score_pack = commands.add_parser("score-pack", help="score the answers a trial.py reading pack already holds")
    score_pack.add_argument("pack", help="a reading pack folder of scripts/trial.py")
    score_pack.add_argument("--out", required=True, help="the scoring folder, where verdicts.jsonl and results.md go")
    score_pack.add_argument("--kinds", default=",".join(case_builders.DEFAULT_PACK_CASE_KINDS))
    score_pack.add_argument("--criteria", help="comma-separated criteria; default every checker")
    score_pack.add_argument("--passing-only", action="store_true", help="keep only the checkers whose judge passed its check")
    score_pack.add_argument("--workers", type=int, default=replay.DEFAULT_WORKERS)
    score_pack.add_argument("--budget", type=float, default=DEFAULT_BUDGET)
    score_pack.set_defaults(handler=cmd_score_pack)

    agree = commands.add_parser("agreement", help="score a checker against the reference labels of a judge-reference set")
    agree.add_argument("cases", help="a judge-reference case set name under scripts/eval/cases/")
    agree.add_argument("--criterion", required=True)
    agree.add_argument("--model", help="the judge model; default the checker's own judge")
    agree.add_argument("--half", choices=(*reference_labels.HALVES, reference_labels.BOTH_HALVES), default=reference_labels.TUNING)
    agree.add_argument("--run", required=True, help="the run name, also its evidence folder name; a changed judge needs a new one")
    agree.add_argument("--budget", type=float, default=DEFAULT_AGREEMENT_BUDGET)
    agree.add_argument("--repeats", type=int, default=agreement.DEFAULT_REPEATS, help="how many times each case is judged; the row judges the mean")
    agree.add_argument("--workers", type=int, default=replay.DEFAULT_WORKERS)
    agree.add_argument("--out", help="the run folder; default the evidence folder of the run")
    agree.set_defaults(handler=cmd_agreement)

    ends = commands.add_parser("ends", help="write the end of each Objective in the stored run and in each version of objective trials")
    ends.add_argument("folders", nargs="+", help="trial folders of an objective case set")
    ends.add_argument("--marks", required=True, help="the marks JSONL file")
    ends.add_argument("--out", help="write the table to this file")
    ends.set_defaults(handler=cmd_ends)

    tokens = commands.add_parser("tokens", help="report the reasoning and answer tokens of a trial per call kind")
    tokens.add_argument("folder")
    tokens.set_defaults(handler=cmd_tokens)

    cases = commands.add_parser("cases", help="list, make or freeze case sets")
    case_commands = cases.add_subparsers(dest="cases_command", required=True)
    case_commands.add_parser("list").set_defaults(handler=cmd_cases_list)
    from_pack = case_commands.add_parser("from-pack", help="make a Narration or Impersonate case set from a trial.py pack")
    from_pack.add_argument("pack")
    from_pack.add_argument("--name", required=True)
    from_pack.add_argument("--source-commit", required=True, help="the commit the Autoplay run played")
    from_pack.add_argument("--source-commit-basis", default="named by the person who made the set")
    from_pack.add_argument("--kinds", default=",".join(case_builders.DEFAULT_PACK_CASE_KINDS))
    from_pack.add_argument("--points", type=int, default=20)
    from_pack.add_argument("--call-ids")
    from_pack.add_argument("--description")
    from_pack.set_defaults(handler=cmd_cases_from_pack)
    from_calls = case_commands.add_parser(
        "from-calls",
        help="make a case set of stored calls of any kind from databases, export JSON files, or calls.jsonl files",
    )
    from_calls.add_argument(
        "sources",
        nargs="+",
        help="engine databases, saved `chronicler export` JSON files, or calls.jsonl files of packs",
    )
    from_calls.add_argument("--name", required=True)
    from_calls.add_argument("--source-commit", required=True, help="the commit the calls were made with")
    from_calls.add_argument("--source-commit-basis", default="named by the person who made the set")
    from_calls.add_argument("--kinds", default=",".join(case_builders.CALL_CASE_KINDS))
    from_calls.add_argument("--description")
    from_calls.add_argument(
        "--binary",
        default=None,
        help="path to a Go chronicler binary that supports `export`",
    )
    from_calls.add_argument(
        "--data",
        default=None,
        help="data directory passed to `chronicler export --data`",
    )
    from_calls.set_defaults(handler=cmd_cases_from_calls)
    issue73 = case_commands.add_parser(
        "from-issue73-quantifier", help="carry over the labelled Quantifier cases of issue 73 with their frozen labels"
    )
    issue73.add_argument("folder", help="the issue 73 quantifier evidence folder")
    issue73.add_argument("--name", required=True)
    issue73.add_argument("--source-commit", required=True)
    issue73.add_argument("--source-commit-basis", required=True)
    issue73.add_argument("--description", required=True)
    issue73.set_defaults(handler=cmd_cases_from_issue73)
    ticket07 = case_commands.add_parser(
        "from-ticket07-reference", help="make the judge-reference set of prompt-evals ticket 07, labels frozen and split in two halves"
    )
    add_reference_set_arguments(ticket07, "the ticket 07 evidence folder")
    ticket07.set_defaults(handler=cmd_cases_from_ticket07_reference)
    ticket03 = case_commands.add_parser(
        "from-ticket03-reference", help="make the Options judge-reference set of prompt-evals ticket 03, labels frozen and split in two halves"
    )
    add_reference_set_arguments(ticket03, "the ticket 03 evidence folder")
    ticket03.add_argument("--blind-reading", required=True, help="the folder of the blind reading (chunks, labels, scenes.json)")
    ticket03.set_defaults(handler=cmd_cases_from_ticket03_reference)
    candidates = case_commands.add_parser(
        "quantifier-candidates", help="list the Quantifier calls of reading packs, for choosing cases"
    )
    candidates.add_argument("packs", nargs="+", help="reading pack folders of scripts/trial.py")
    candidates.add_argument("--out", required=True)
    candidates.set_defaults(handler=cmd_cases_quantifier_candidates)
    select = case_commands.add_parser(
        "select", help="draw the strata of a Quantifier selection from the candidates of quantifier-candidates"
    )
    select.add_argument("candidates", help="the file written by quantifier-candidates")
    select.add_argument("--out", required=True, help="the selection file for from-quantifier-packs")
    select.add_argument("--seed", type=int, required=True)
    select.add_argument("--done-when", nargs="?", const=True, default=None, metavar="SENTENCES_JSON", help="select every candidate that asks a done-when question, or only those that ask one of the sentences in a JSON list file")
    select.add_argument("--keyword-cases", type=int, default=quantifier_cases.DEFAULT_KEYWORD_CASES)
    select.add_argument("--random-cases", type=int, default=quantifier_cases.DEFAULT_RANDOM_CASES)
    select.add_argument("--keyword-hits", type=int, default=quantifier_cases.DEFAULT_KEYWORD_HITS, help="movement words that put a latest message in the keyword stratum")
    select.set_defaults(handler=cmd_cases_select)
    from_quantifier = case_commands.add_parser(
        "from-quantifier-packs", help="make a Quantifier case set of chosen calls of reading packs"
    )
    from_quantifier.add_argument("--selection", required=True, help="a JSON list of {pack, call, stratum}")
    from_quantifier.add_argument("--name", required=True)
    from_quantifier.add_argument("--source-commit", required=True, help="the commit the Autoplay runs played")
    from_quantifier.add_argument("--source-commit-basis", default="named by the person who made the set")
    from_quantifier.add_argument("--description")
    from_quantifier.set_defaults(handler=cmd_cases_from_quantifier_packs)
    labels = case_commands.add_parser("labels", help="write labels.jsonl of a Quantifier case set from a marks.jsonl file")
    labels.add_argument("name")
    labels.add_argument("--marks", required=True, help="the marks JSONL file")
    labels.add_argument("--objective", action="append", default=[], help="an extra Objective the check asks, as ID=SENTENCE")
    labels.add_argument("--out", help="write the labels to this file instead of labels.jsonl of the set")
    labels.set_defaults(handler=cmd_cases_labels)
    sheet = case_commands.add_parser("sheet", help="print the Quantifier cases of a set as a reader labels them")
    sheet.add_argument("name")
    sheet.add_argument("--ids", help="comma-separated case ids; default every case")
    sheet.add_argument("--out", help="write the sheet to this file")
    sheet.set_defaults(handler=cmd_cases_sheet)
    objective_and = case_commands.add_parser(
        "objective-and", help="make the objective case set of the windows of the Objectives that ask an 'and' sentence"
    )
    objective_and.add_argument("--parts", required=True, help="the parts file: each 'and' sentence with its endings")
    objective_and.add_argument("--marks", required=True, help="the marks JSONL file")
    objective_and.add_argument("--name", required=True)
    objective_and.add_argument("--source-commit", required=True, help="the commit the runs played")
    objective_and.add_argument("--source-commit-basis", default="named by the person who made the set")
    objective_and.add_argument("--description")
    objective_and.set_defaults(handler=cmd_cases_objective_and)
    for name, help_text, handler in (
        ("objective-early", "make an objective case set from a Quantifier set, asking its sentence and 'Cassie is free.'", cmd_cases_objective_early),
        ("full-story-quantifier", "rebuild a Quantifier set with the full story the narrator saw", cmd_cases_full_story_quantifier),
    ):
        derived = case_commands.add_parser(name, help=help_text)
        derived.add_argument("--from", dest="source_set", required=True, help="the Quantifier case set to build from; its labels are copied")
        derived.add_argument("--name", required=True)
        derived.add_argument("--source-commit", help="default: the source commit of the set it is built from")
        derived.add_argument("--source-commit-basis", help="default: the basis of the set it is built from")
        derived.add_argument("--description")
        derived.set_defaults(handler=handler)
    freeze = case_commands.add_parser("freeze", help="freeze the labels of a case set")
    freeze.add_argument("name")
    freeze.set_defaults(handler=cmd_cases_freeze)
    return top


def main(argv=None):
    args = parser().parse_args(argv)
    try:
        args.handler(args)
    except (EvalError, engine_checkout.EngineCheckoutError) as error:
        print(f"error: {error}", file=sys.stderr)
        return 1
    return 0


if __name__ == "__main__":
    sys.exit(main())
