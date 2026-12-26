"""Warn before a replay when request-building code changed since the case set was recorded."""

from __future__ import annotations

from dataclasses import dataclass

import engine_checkout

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
RUST_REQUEST_CODE_PATHS: dict[str, tuple[str, ...]] = {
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


_GO_SHARED_PATHS = (
    "internal/application/jobsteps/model.go",
    "internal/application/jobsteps/storyview.go",
    "internal/application/prompt/",
    "internal/domain/story/history_cut.go",
)

GO_REQUEST_CODE_PATHS: dict[str, tuple[str, ...]] = {
    "quantifier": (
        "internal/application/jobsteps/model.go",
        "internal/application/prompt/sanitize.go",
        "internal/application/quantifier/",
        "data/prompt_presets/quantifier/",
    ),
    "objective-check": (
        *_GO_SHARED_PATHS,
        "internal/application/jobsteps/objectivecheck.go",
        "internal/application/objectivecheck/",
        "data/prompt_presets/objective_check/",
    ),
    "options": (*_GO_SHARED_PATHS, "data/prompt_presets/options/"),
    "memory": (
        "internal/application/jobsteps/memory.go",
        "internal/application/memory/agent.go",
        "internal/application/prompt/budget.go",
        "internal/application/prompt/layers.go",
        "internal/application/prompt/sanitize.go",
        "internal/application/prompt/story_memory.go",
        "internal/domain/story/history_cut.go",
    ),
    "narration": (*_GO_SHARED_PATHS, "data/prompt_presets/system/"),
    "impersonate": (*_GO_SHARED_PATHS, "data/prompt_presets/impersonate/"),
    "event-narration": (*_GO_SHARED_PATHS, "data/prompt_presets/system/"),
}

REQUEST_CODE_PATHS = {"go": GO_REQUEST_CODE_PATHS, "rust": RUST_REQUEST_CODE_PATHS}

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
            mapped_kinds = [kind for kind in self.kinds if kind not in self.unmapped_kinds]
            kinds_label = ", ".join(mapped_kinds)
            lines.append(
                f"warning: request code for {kinds_label} changed since case set "
                f"{self.case_set_name} ({self.source_commit}):"
            )
            lines.extend(f"  {commit}" for commit in self.commits)
        return lines


def paths_for_kinds(kinds, engine) -> tuple[list[str], tuple[str, ...]]:
    unique_kinds = sorted(set(kinds) - SCRIPT_BUILT_KINDS)
    mapped = REQUEST_CODE_PATHS[engine]
    unmapped = tuple(kind for kind in unique_kinds if kind not in mapped)
    paths = sorted({path for kind in unique_kinds if kind in mapped for path in mapped[kind]})
    return paths, unmapped


def check_request_staleness(
    case_set_name: str,
    source_commit: str | None,
    kinds,
) -> RequestStaleness:
    unique_kinds = tuple(sorted(set(kinds)))
    if set(unique_kinds) <= SCRIPT_BUILT_KINDS:
        return RequestStaleness(case_set_name, source_commit, unique_kinds, commits=[])
    paths, unmapped = paths_for_kinds(unique_kinds, engine_checkout.kind())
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
    result = engine_checkout.git(
        "log", "--oneline", f"{source_commit}..HEAD", "--", *paths, ":(exclude)*_test.go"
    )
    if result.returncode != 0:
        stderr = result.stderr.strip()
        lowered = stderr.lower()
        if "bad revision" in lowered or "unknown revision" in lowered:
            error = (
                f"the {engine_checkout.kind()} engine does not know source_commit {source_commit}, "
                "so another engine or a lost branch made its requests"
            )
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


def check_case_set(case_set, kinds) -> RequestStaleness:
    return check_request_staleness(
        case_set.name,
        case_set.meta.get("source_commit"),
        kinds,
    )
