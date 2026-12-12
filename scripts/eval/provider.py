"""The transport of the eval loop: OpenCode Go chat completions and Jev through System One.

OpenCode Go answers 400 ``MissingSessionID`` to a chat call without an
``x-opencode-session`` header, and 403 to Python's default ``User-Agent``, so every call
sends both (map Notes, "Calling OpenCode Go from a script"). The header also decides
which calls share the prompt cache. The key comes from ``~/.pi/agent/auth.json``, provider
``opencode-go``; it is never printed, logged or written, and an error text never holds it.

A rate-limited call (429) retries in one lane, one call at a time, so that the waiting
calls do not all hit the limit again together. A server error, a network error, or a 200
whose body is not a whole answer (empty, or an upstream ``error``) retries in place. A
call that still fails raises ``ProviderError``; the trial context counts those and stops
the replay or the scoring pass when they repeat. Jev's fallback through OpenRouter is not
built: the auth file holds no OpenRouter key.
"""

from __future__ import annotations

import json
import threading
import time
import urllib.error
import urllib.request
from pathlib import Path
from typing import NamedTuple

from errors import EvalError

CHAT_URL = "https://opencode.ai/zen/go/v1/chat/completions"
JEV_URL = "https://opencode.ai/inference/go/systemone/v1/systemone"
JEV_MODEL = "jev-1.14"
USER_AGENT = "chronicler-engine-eval/1.0"
AUTH_PATH = Path.home() / ".pi/agent/auth.json"
AUTH_PROVIDER = "opencode-go"
SESSION_HEADER = "x-opencode-session"
OK = 200
RATE_LIMITED = 429
RETRY_IN_PLACE = frozenset({500, 502, 503, 504, 529})
ATTEMPTS = 5
BACKOFF_CAP_SECONDS = 30
REQUEST_TIMEOUT = 300
ERROR_DETAIL_CHARS = 300
CUT_OFF_FINISH_REASON = "length"
KEY_PLACEHOLDER = "<key>"


class ProviderError(EvalError):
    pass


class KeyMissing(EvalError):
    pass


class HttpReply(NamedTuple):
    """``status`` is ``None`` when no HTTP answer came: a network error or a timeout."""

    status: int | None
    body: bytes


def read_key(path=AUTH_PATH):
    try:
        with open(path, encoding="utf-8") as handle:
            entry = json.load(handle).get(AUTH_PROVIDER) or {}
    except (OSError, json.JSONDecodeError, AttributeError) as error:
        raise KeyMissing(f"cannot read the key of provider {AUTH_PROVIDER} from {path}: {error}") from error
    key = entry.get("key")
    if not key:
        raise KeyMissing(f"{path} holds no key for provider {AUTH_PROVIDER}")
    return key


def urllib_post(url, headers, body, timeout):
    request = urllib.request.Request(url, data=body, headers=headers, method="POST")
    try:
        with urllib.request.urlopen(request, timeout=timeout) as response:
            return HttpReply(response.status, response.read())
    except urllib.error.HTTPError as error:
        return HttpReply(error.code, error.read())
    except (urllib.error.URLError, TimeoutError, ConnectionError, OSError) as error:
        return HttpReply(None, str(error).encode())


def backoff_seconds(attempt):
    return min(2**attempt, BACKOFF_CAP_SECONDS)


def chat_payload(model, messages, max_tokens, reasoning_effort):
    """The engine's ``build_request_payload``; a trial measures the engine only when the payload
    matches."""
    payload = {"model": model, "messages": messages, "stream": False, "max_tokens": max_tokens}
    if reasoning_effort:
        payload["reasoning_effort"] = reasoning_effort
    return payload


def list_cost_of(response):
    list_cost = ((response.get("usage") or {}).get("opencode") or {}).get("list_cost")
    return float(list_cost) if list_cost is not None else None


def read_chat(response):
    choice = (response.get("choices") or [{}])[0] or {}
    usage = response.get("usage") or {}
    return {
        "text": (choice.get("message") or {}).get("content") or "",
        "finish_reason": choice.get("finish_reason"),
        "cost": list_cost_of(response),
        "reasoning_tokens": (usage.get("completion_tokens_details") or {}).get(
            "reasoning_tokens", 0
        ),
    }


def is_cut_off(result):
    return result["finish_reason"] == CUT_OFF_FINISH_REASON


class OpenCodeGo:
    def __init__(self, key, session, post=urllib_post, sleep=time.sleep, attempts=ATTEMPTS):
        self._key = key
        self.session = session
        self._post = post
        self._sleep = sleep
        self._attempts = attempts
        self._lane = threading.Lock()

    def __repr__(self):
        return f"OpenCodeGo(session={self.session!r})"

    def chat(self, payload, session=None):
        return self._send(CHAT_URL, payload, {SESSION_HEADER: session or self.session})

    def jev(self, payload):
        return self._send(JEV_URL, {"model": JEV_MODEL, **payload}, {})

    def _headers(self, extra):
        return {
            "Authorization": f"Bearer {self._key}",
            "Content-Type": "application/json",
            "User-Agent": USER_AGENT,
            **extra,
        }

    def _describe(self, reply):
        detail = reply.body.decode("utf-8", "replace").replace(self._key, KEY_PLACEHOLDER)
        detail = detail[:ERROR_DETAIL_CHARS] or "(empty body)"
        return f"HTTP {reply.status}: {detail}" if reply.status else f"network: {detail}"

    def _send(self, url, payload, extra_headers):
        headers = self._headers(extra_headers)
        body = json.dumps(payload).encode()
        last = ""
        for attempt in range(1, self._attempts + 1):
            reply = self._post(url, headers, body, REQUEST_TIMEOUT)
            answer = whole_answer(reply)
            if answer is not None:
                return answer
            last = self._describe(reply)
            if reply.status == RATE_LIMITED:
                return self._retry_in_lane(url, headers, body)
            if reply.status not in RETRY_IN_PLACE | {OK, None}:
                raise ProviderError(last)
            if attempt < self._attempts:
                self._sleep(backoff_seconds(attempt))
        raise ProviderError(f"gave up after {self._attempts} tries: {last}")

    def _retry_in_lane(self, url, headers, body):
        with self._lane:
            last = "HTTP 429"
            for attempt in range(1, self._attempts + 1):
                self._sleep(backoff_seconds(attempt))
                reply = self._post(url, headers, body, REQUEST_TIMEOUT)
                answer = whole_answer(reply)
                if answer is not None:
                    return answer
                last = self._describe(reply)
                if reply.status not in RETRY_IN_PLACE | {OK, RATE_LIMITED, None}:
                    raise ProviderError(last)
            raise ProviderError(f"rate limited, gave up after {self._attempts} tries: {last}")


def whole_answer(reply):
    """Jev at times sends 200 with an empty body, and OpenCode Go sends 200 with an upstream
    ``error``; both answer when sent again (prompt-evals ticket 07, 6,404 calls)."""
    if reply.status != OK:
        return None
    try:
        answer = json.loads(reply.body)
    except json.JSONDecodeError:
        return None
    if not isinstance(answer, dict) or "error" in answer:
        return None
    return answer
