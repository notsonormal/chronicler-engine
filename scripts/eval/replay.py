"""The replay step: send each case of a case set, in each version, a number of times.

A trial folder holds ``trial.json`` (the case set by name with its checksums, the
versions, the Connection, the repeats and the checksum of the jobs), ``jobs.jsonl`` and
``outputs.jsonl``, one row per finished job. Everything in ``trial.json`` and the jobs
are written before the first call, so the labels are frozen and the edits are checked
before any answer exists. A replay on an existing folder continues it, and refuses when
its jobs differ from the ones the folder froze. A row whose call failed at the provider
is not an answer: it is sent again by the next replay, and the report is not complete
while such a row exists. Every other row stays.

The jobs are shuffled with a fixed seed, so the versions and the repeats interleave and
a slow or odd stretch of the provider falls on all of them alike.
"""

from __future__ import annotations

import random
import subprocess
import time
from dataclasses import dataclass, field
from pathlib import Path

from errors import EvalError
from files import (
    append_jsonl,
    jsonl_text,
    read_json,
    read_jsonl,
    read_jsonl_if_present,
    sha256_of_file,
    sha256_of_text,
    write_json,
    write_jsonl,
)
from provider import ProviderError, chat_payload, is_cut_off
from trial_context import MAX_IN_FLIGHT
from versions import apply_version
from workers import run_workers

TRIAL_FILE = "trial.json"
JOBS_FILE = "jobs.jsonl"
OUTPUTS_FILE = "outputs.jsonl"
REPLAYS_FILE = "replays.jsonl"
CUT_OFF = "cut_off"
PROVIDER_ERROR = "provider_error"
DEFAULT_SEED = 20261211
DEFAULT_WORKERS = MAX_IN_FLIGHT
FAILURES_SHOWN = 5


class TrialRefused(EvalError):
    pass


def job_id(case_id, version, repeat):
    return f"{case_id}|{version}|r{repeat}"


def build_jobs(case_set, versions, repeats, seed=DEFAULT_SEED, max_tokens=None):
    """A trial with ``max_tokens`` measures how many tokens a kind of call uses when nothing
    cuts it off."""
    jobs = []
    for case in case_set.cases:
        for version in versions:
            messages = apply_version(version, case["messages"], case["case_id"])
            for repeat in range(1, repeats + 1):
                jobs.append(
                    {
                        "id": job_id(case["case_id"], version.name, repeat),
                        "case_id": case["case_id"],
                        "version": version.name,
                        "repeat": repeat,
                        "role": case["role"],
                        "max_tokens": max_tokens or case["max_tokens"],
                        "messages": messages,
                    }
                )
    random.Random(seed).shuffle(jobs)
    return jobs


def checkout_commit():
    try:
        return subprocess.run(
            ["git", "rev-parse", "HEAD"],
            capture_output=True,
            text=True,
            check=True,
            cwd=Path(__file__).resolve().parent,
        ).stdout.strip()
    except (OSError, subprocess.CalledProcessError):
        return None


def start_trial(folder, setup, jobs):
    folder = Path(folder)
    digest = sha256_of_text(jsonl_text(jobs))
    trial_path = folder / TRIAL_FILE
    if trial_path.exists():
        existing = read_json(trial_path)
        if existing["jobs_sha256"] != digest:
            raise TrialRefused(
                f"{folder} holds another trial (jobs sha256 {existing['jobs_sha256']}, "
                f"these jobs {digest}); choose another trial name"
            )
        if sha256_of_file(folder / JOBS_FILE) != digest:
            raise TrialRefused(f"{folder}/{JOBS_FILE} changed after the trial froze it")
        return existing
    folder.mkdir(parents=True, exist_ok=True)
    write_jsonl(folder / JOBS_FILE, jobs)
    meta = {**setup, "jobs": len(jobs), "jobs_sha256": digest, "started": time.time()}
    write_json(trial_path, meta)
    return meta


def read_trial(folder):
    folder = Path(folder)
    meta = read_json(folder / TRIAL_FILE)
    if sha256_of_file(folder / JOBS_FILE) != meta["jobs_sha256"]:
        raise TrialRefused(f"{folder}/{JOBS_FILE} changed after the trial froze it")
    return meta, read_jsonl(folder / JOBS_FILE)


def read_outputs(folder):
    return read_jsonl_if_present(Path(folder) / OUTPUTS_FILE)


def failed_at_provider(row):
    return row.get("invalid") == PROVIDER_ERROR


def drop_failed_provider_rows(path):
    """The rows of failed provider calls go, so that the next replay sends them again."""
    rows = read_jsonl_if_present(path)
    kept = [row for row in rows if not failed_at_provider(row)]
    if len(kept) != len(rows):
        write_jsonl(path, kept)
    return kept


def output_row(job, result=None, error=None, seconds=0.0):
    row = {
        "id": job["id"],
        "case_id": job["case_id"],
        "version": job["version"],
        "repeat": job["repeat"],
        "seconds": None if seconds is None else round(seconds, 3),
    }
    if error is not None:
        return {**row, "text": None, "finish_reason": None, "cost": 0.0, "invalid": PROVIDER_ERROR, "error": error}
    return {
        **row,
        "text": result["text"],
        "finish_reason": result["finish_reason"],
        "cost": result["cost"],
        "reasoning_tokens": result["reasoning_tokens"],
        "invalid": CUT_OFF if is_cut_off(result) else None,
        "response": result["response"],
    }


@dataclass
class ReplayReport:
    total: int
    answered: int = 0
    answered_before: int = 0
    failed_at_provider: int = 0
    stop: str | None = None
    failures: list = field(default_factory=list)
    spent: float = 0.0
    seconds: float = 0.0

    def lines(self):
        done = self.answered_before + self.answered
        lines = [f"{done} of {self.total} jobs answered ({self.answered} in this replay), ${self.spent:.4f} spent"]
        if self.stop:
            lines.append(f"stopped: {self.stop}")
        if self.failed_at_provider:
            lines.append(
                f"{self.failed_at_provider} jobs failed at the provider; run the same command again to send them again"
            )
        elif not self.stop and done == self.total:
            lines.append("complete")
        for failure in self.failures[-FAILURES_SHOWN:]:
            lines.append(f"provider failure: {failure}")
        return lines


def run_jobs(folder, jobs, ctx, connection, workers=DEFAULT_WORKERS, clock=time.monotonic):
    folder = Path(folder)
    done = {row["id"] for row in drop_failed_provider_rows(folder / OUTPUTS_FILE)}
    report = ReplayReport(total=len(jobs), answered_before=len(done))
    started = clock()

    def answer_job(job):
        payload = chat_payload(
            connection["model"], job["messages"], job["max_tokens"], connection.get("reasoning_effort")
        )
        began = clock()
        try:
            result = ctx.answer(payload)
        except ProviderError as error:
            return output_row(job, error=str(error), seconds=clock() - began)
        return output_row(job, result, seconds=clock() - began)

    todo = [job for job in jobs if job["id"] not in done]
    outcome = run_workers(todo, answer_job, lambda job: job["id"], folder / OUTPUTS_FILE, workers)
    report.failed_at_provider = sum(1 for row in outcome.rows if failed_at_provider(row))
    report.answered = len(outcome.rows) - report.failed_at_provider
    report.stop = outcome.stop
    report.failures = list(ctx.failures)
    report.spent = ctx.spent
    report.seconds = clock() - started
    append_jsonl(
        folder / REPLAYS_FILE, {"ended": time.time(), "lines": report.lines(), "seconds": round(report.seconds, 1)}
    )
    return report
