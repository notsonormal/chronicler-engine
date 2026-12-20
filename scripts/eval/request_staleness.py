"""Warn before a replay when request-building code changed since the case set was recorded.

Each replayed call kind maps to the narrow set of repo paths that build its LLM request
(its messages and ``max_tokens``). Before the first model call, ``loop.py run`` runs
``git log --oneline <source_commit>..HEAD -- <paths>`` for the kinds being replayed,
prints any matching commits as a warning, and records them in ``trial.json`` under
``request_code_changed_since_set`` without blocking the run.

A kind in ``SCRIPT_BUILT_KINDS`` has no engine code that builds its request: the script that
makes the case set writes the request (the ``objective`` kind, ``objective_request.py``). It
has nothing to compare, so it is neither mapped nor warned about.
"""

from __future__ import annotations

import subprocess
from dataclasses import dataclass
from pathlib import Path

REPO_ROOT = Path(__file__).resolve().parents[2]

_NARRATOR_REQUEST_PATHS = (
    "src/application/narration/narrator.rs",
    "src/application/prompting/assembler.rs",
    "src/application/prompting/builders/sections.rs",
    "src/application/prompting/builders/story_memory.rs",
    "src/application/prompting/sanitize.rs",
    "src/application/prompting/token_budget.rs",
    "src/application/prompting/types.rs",
    "src/domain/model/history_cut.rs",
)

# Keep each list narrow to avoid noisy warnings: sanitize.rs is included because
# sanitize_prompt mutates outgoing messages, whereas prompt_preset.rs, template.rs,
# and settings.rs are excluded so shared plumbing/settings edits do not trigger false alarms
# (preset text changes are already tracked under data/prompt_presets/).
REQUEST_CODE_PATHS: dict[str, tuple[str, ...]] = {
    "quantifier": (
        "src/application/agents/quantifier/agent.rs",
        "src/application/agents/quantifier/prompt.rs",
        "src/application/agents/quantifier/types.rs",
        "src/application/agents/quantifier/utils/orchestration.rs",
        "src/application/agents/room_context.rs",
        "src/application/prompting/sanitize.rs",
        "data/prompt_presets/quantifier/",
    ),
    "objective-check": (
        "src/application/agents/objective_check/agent.rs",
        "src/application/agents/objective_check/utils/orchestration.rs",
        "src/application/agents/objective_check/utils/prompt.rs",
        "src/application/agents/utils/story_prompt.rs",
        "src/application/prompting/assembler.rs",
        "src/application/prompting/builders/sections.rs",
        "src/application/prompting/builders/story_memory.rs",
        "src/application/prompting/sanitize.rs",
        "src/application/prompting/token_budget.rs",
        "src/application/prompting/types.rs",
        "src/domain/model/history_cut.rs",
        "data/prompt_presets/objective_check/",
    ),
    "options": (
        "src/application/agents/options/agent.rs",
        "src/application/agents/options/utils/orchestration.rs",
        "src/application/agents/utils/story_prompt.rs",
        "src/application/prompting/assembler.rs",
        "src/application/prompting/builders/sections.rs",
        "src/application/prompting/builders/story_memory.rs",
        "src/application/prompting/sanitize.rs",
        "src/application/prompting/token_budget.rs",
        "src/application/prompting/types.rs",
        "src/domain/model/history_cut.rs",
        "data/prompt_presets/options/",
    ),
    "memory": (
        "src/application/agents/memory/agent.rs",
        "src/application/agents/memory/prompt.rs",
        "src/application/prompting/builders/sections.rs",
        "src/application/prompting/token_budget.rs",
        "src/application/prompting/sanitize.rs",
        "src/domain/model/history_cut.rs",
    ),
    "narration": (
        *_NARRATOR_REQUEST_PATHS,
        "data/prompt_presets/system/",
    ),
    "impersonate": (
        *_NARRATOR_REQUEST_PATHS,
        "data/prompt_presets/impersonate/",
    ),
    "event-narration": (
        *_NARRATOR_REQUEST_PATHS,
        "data/prompt_presets/system/",
    ),
}


SCRIPT_BUILT_KINDS = frozenset({"objective"})


@dataclass(frozen=True)
class RequestStaleness:
    case_set_name: str
    source_commit: str | None
    kinds: tuple[str, ...]
    commits: list[str] | None
    error: str | None = None
    unmapped_kinds: tuple[str, ...] = ()

    def warning_lines(self) -> list[str]:
        lines: list[str] = []
        no_path_map_error = self.error is not None and self.error.startswith("no request-code path map")
        if self.unmapped_kinds and not no_path_map_error:
            lines.append(
                f"warning: no request-code path map for kind(s) {', '.join(self.unmapped_kinds)} "
                f"in case set {self.case_set_name}"
            )
        if self.error is not None:
            lines.append(
                f"warning: {self.error} for case set {self.case_set_name}; "
                "cannot check whether request code changed since the set"
            )
            return lines
        if self.commits:
            mapped_kinds = [kind for kind in self.kinds if kind in REQUEST_CODE_PATHS]
            kinds_label = ", ".join(mapped_kinds)
            lines.append(
                f"warning: request code for {kinds_label} changed since case set "
                f"{self.case_set_name} ({self.source_commit}):"
            )
            lines.extend(f"  {commit}" for commit in self.commits)
        return lines


def paths_for_kinds(kinds) -> tuple[list[str], tuple[str, ...]]:
    unique_kinds = sorted(set(kinds) - SCRIPT_BUILT_KINDS)
    unmapped = tuple(kind for kind in unique_kinds if kind not in REQUEST_CODE_PATHS)
    paths = sorted({path for kind in unique_kinds if kind in REQUEST_CODE_PATHS for path in REQUEST_CODE_PATHS[kind]})
    return paths, unmapped


def check_request_staleness(
    case_set_name: str,
    source_commit: str | None,
    kinds,
    repo_root: Path | None = None,
) -> RequestStaleness:
    root = repo_root or REPO_ROOT
    unique_kinds = tuple(sorted(set(kinds)))
    if set(unique_kinds) <= SCRIPT_BUILT_KINDS:
        return RequestStaleness(case_set_name, source_commit, unique_kinds, commits=[])
    paths, unmapped = paths_for_kinds(unique_kinds)
    if not source_commit:
        return RequestStaleness(
            case_set_name=case_set_name,
            source_commit=source_commit,
            kinds=unique_kinds,
            commits=None,
            error="missing source_commit",
            unmapped_kinds=unmapped,
        )
    if not paths:
        return RequestStaleness(
            case_set_name=case_set_name,
            source_commit=source_commit,
            kinds=unique_kinds,
            commits=None,
            error=f"no request-code path map for kind(s) {', '.join(unmapped) or 'none'}",
            unmapped_kinds=unmapped,
        )
    try:
        result = subprocess.run(
            ["git", "log", "--oneline", f"{source_commit}..HEAD", "--", *paths],
            cwd=root,
            capture_output=True,
            text=True,
            check=False,
        )
    except OSError as exc:
        return RequestStaleness(
            case_set_name=case_set_name,
            source_commit=source_commit,
            kinds=unique_kinds,
            commits=None,
            error=f"git could not run ({exc})",
            unmapped_kinds=unmapped,
        )
    if result.returncode != 0:
        stderr = result.stderr.strip()
        lowered = stderr.lower()
        if "bad revision" in lowered or "unknown revision" in lowered:
            error = f"git does not know source_commit {source_commit}"
        else:
            error = stderr or f"git exited with code {result.returncode}"
        return RequestStaleness(
            case_set_name=case_set_name,
            source_commit=source_commit,
            kinds=unique_kinds,
            commits=None,
            error=error,
            unmapped_kinds=unmapped,
        )
    commits = [line for line in result.stdout.splitlines() if line.strip()]
    return RequestStaleness(
        case_set_name=case_set_name,
        source_commit=source_commit,
        kinds=unique_kinds,
        commits=commits,
        unmapped_kinds=unmapped,
    )


def check_case_set(case_set, kinds, repo_root: Path | None = None) -> RequestStaleness:
    return check_request_staleness(
        case_set.name,
        case_set.meta.get("source_commit"),
        kinds,
        repo_root=repo_root,
    )
