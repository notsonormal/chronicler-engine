"""Unit tests for scripts/eval/provider.py and scripts/eval/trial_context.py: the headers
and retries of the OpenCode Go transport, the cost count, the budget stop, the stop on
repeated provider failures, the cut-off rule, the limit of calls in flight and the shape of the Jev questions.

The HTTP function is a fake, so no test reaches a provider.
"""

from __future__ import annotations

import json
import sys
import tempfile
import threading
import time
import unittest
from pathlib import Path

SCRIPTS = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(SCRIPTS / "eval"))

import provider  # noqa: E402
import trial_context  # noqa: E402

KEY = "sk-secret-key-0000"


def chat_body(text="ok", finish="stop", cost=0.001, reasoning=0):
    return json.dumps(
        {
            "choices": [{"finish_reason": finish, "message": {"content": text}}],
            "usage": {
                "completion_tokens_details": {"reasoning_tokens": reasoning},
                "opencode": {"list_cost": cost},
            },
        }
    ).encode()


class ScriptedPost:
    def __init__(self, *replies):
        self.replies = list(replies)
        self.sent = []

    def __call__(self, url, headers, body, timeout):
        self.sent.append({"url": url, "headers": headers, "body": json.loads(body)})
        return self.replies.pop(0)


def client(post):
    return provider.OpenCodeGo(KEY, "trial-x:narrator", post=post, sleep=lambda seconds: None)


class TransportTests(unittest.TestCase):
    def test_a_chat_call_sends_the_session_header_a_custom_agent_and_the_key(self):
        post = ScriptedPost(provider.HttpReply(200, chat_body()))

        client(post).chat({"model": "m"})

        headers = post.sent[0]["headers"]
        self.assertEqual(post.sent[0]["url"], "https://opencode.ai/zen/go/v1/chat/completions")
        self.assertEqual(headers["x-opencode-session"], "trial-x:narrator")
        self.assertNotIn("Python-urllib", headers["User-Agent"])
        self.assertEqual(headers["Authorization"], f"Bearer {KEY}")

    def test_a_jev_call_goes_to_system_one_with_the_jev_model(self):
        post = ScriptedPost(provider.HttpReply(200, b'{"answers": {}}'))

        client(post).jev({"state": "s", "questions": {}})

        self.assertEqual(post.sent[0]["url"], "https://opencode.ai/inference/go/systemone/v1/systemone")
        self.assertEqual(post.sent[0]["body"]["model"], "jev-1.14")

    def test_a_server_error_is_retried_and_then_answers(self):
        post = ScriptedPost(provider.HttpReply(503, b"busy"), provider.HttpReply(None, b"reset"), provider.HttpReply(200, chat_body("fine")))

        response = client(post).chat({})

        self.assertEqual(provider.read_chat(response)["text"], "fine")
        self.assertEqual(len(post.sent), 3)

    def test_a_refused_request_fails_at_once_and_the_error_never_holds_the_key(self):
        post = ScriptedPost(provider.HttpReply(401, f"bad key {KEY}".encode()))

        with self.assertRaises(provider.ProviderError) as caught:
            client(post).chat({})

        self.assertEqual(len(post.sent), 1)
        self.assertNotIn(KEY, str(caught.exception))
        self.assertNotIn(KEY, repr(client(post)))

    def test_a_key_that_crosses_the_cut_of_the_error_text_is_still_hidden(self):
        body = ("x" * (provider.ERROR_DETAIL_CHARS - 5) + KEY + " tail").encode()
        post = ScriptedPost(provider.HttpReply(401, body))

        with self.assertRaises(provider.ProviderError) as caught:
            client(post).chat({})

        self.assertNotIn(KEY[:5], str(caught.exception))

    def test_a_call_that_keeps_failing_gives_up_after_its_tries(self):
        post = ScriptedPost(*[provider.HttpReply(500, b"down")] * 3)
        three_tries = provider.OpenCodeGo(KEY, "s", post=post, sleep=lambda seconds: None, attempts=3)

        with self.assertRaises(provider.ProviderError) as caught:
            three_tries.chat({})

        self.assertEqual(len(post.sent), 3)
        self.assertIn("gave up after 3 tries", str(caught.exception))

    def test_an_answer_whose_body_is_not_json_is_sent_again(self):
        post = ScriptedPost(provider.HttpReply(200, b""), provider.HttpReply(200, b'{"answers": {"answer": {"noul": 0.5}}}'))

        response = client(post).jev({"state": "s", "questions": {}})

        self.assertEqual(response["answers"], {"answer": {"noul": 0.5}})
        self.assertEqual(len(post.sent), 2)

    def test_an_answer_that_holds_an_error_is_sent_again_and_then_fails(self):
        error_body = b'{"error": {"type": "server_error", "message": "Upstream request failed: [502]"}}'
        post = ScriptedPost(*[provider.HttpReply(200, error_body)] * 3)
        three_tries = provider.OpenCodeGo(KEY, "s", post=post, sleep=lambda seconds: None, attempts=3)

        with self.assertRaises(provider.ProviderError) as caught:
            three_tries.chat({})

        self.assertEqual(len(post.sent), 3)
        self.assertIn("Upstream request failed", str(caught.exception))

    def test_rate_limited_calls_retry_one_at_a_time(self):
        state = {"in_retry": 0, "most": 0, "first": set()}
        lock = threading.Lock()

        def post(url, headers, body, timeout):
            caller = threading.current_thread().name
            with lock:
                if caller not in state["first"]:
                    state["first"].add(caller)
                    return provider.HttpReply(429, b"slow down")
                state["in_retry"] += 1
                state["most"] = max(state["most"], state["in_retry"])
            time.sleep(0.02)
            with lock:
                state["in_retry"] -= 1
            return provider.HttpReply(200, chat_body())

        shared = provider.OpenCodeGo(KEY, "s", post=post, sleep=lambda seconds: None)
        threads = [threading.Thread(target=shared.chat, args=({},), name=f"t{n}") for n in range(4)]
        for thread in threads:
            thread.start()
        for thread in threads:
            thread.join()

        self.assertEqual(state["most"], 1)

    def test_the_key_is_read_from_the_opencode_go_entry_of_the_auth_file(self):
        with tempfile.TemporaryDirectory() as directory:
            path = Path(directory) / "auth.json"
            path.write_text(json.dumps({"opencode-go": {"key": KEY, "type": "api"}}), encoding="utf-8")
            self.assertEqual(provider.read_key(path), KEY)
            path.write_text("{}", encoding="utf-8")
            with self.assertRaises(provider.KeyMissing):
                provider.read_key(path)
            with self.assertRaises(provider.KeyMissing) as caught:
                provider.read_key(Path(directory) / "absent.json")
            self.assertIn("absent.json", str(caught.exception))

    def test_the_payload_has_no_temperature_and_a_reasoning_effort_only_when_set(self):
        with_effort = provider.chat_payload("m", [], 2048, "low")
        without = provider.chat_payload("m", [], 2048, None)

        self.assertEqual(with_effort, {"model": "m", "messages": [], "stream": False, "max_tokens": 2048, "reasoning_effort": "low"})
        self.assertNotIn("reasoning_effort", without)

    def test_the_cost_is_the_list_cost_of_the_opencode_usage(self):
        result = provider.read_chat(json.loads(chat_body(cost=0.0025, reasoning=12)))

        self.assertEqual((result["cost"], result["reasoning_tokens"]), (0.0025, 12))


class FakeProvider:
    def __init__(self, *outcomes):
        self.outcomes = list(outcomes)
        self.payloads = []

    def chat(self, payload, session=None):
        self.payloads.append(payload)
        outcome = self.outcomes.pop(0)
        if isinstance(outcome, Exception):
            raise outcome
        return outcome

    def jev(self, payload):
        return self.chat(payload)


def answer(cost=0.5, finish="stop", text="ok"):
    return json.loads(chat_body(text=text, finish=finish, cost=cost))


class TrialContextTests(unittest.TestCase):
    def test_the_spend_adds_up_and_no_call_starts_once_it_reaches_the_budget(self):
        fake = FakeProvider(answer(1.5), answer(0.6), answer(0.1))
        ctx = trial_context.TrialContext(fake, budget=2.0)

        ctx.answer({})
        ctx.answer({})
        with self.assertRaises(trial_context.BudgetSpent) as caught:
            ctx.answer({})

        self.assertAlmostEqual(ctx.spent, 2.1)
        self.assertEqual(len(fake.payloads), 2)
        self.assertIn("2.1", str(caught.exception))

    def test_the_spend_of_an_earlier_session_counts_against_the_budget(self):
        ctx = trial_context.TrialContext(FakeProvider(answer()), budget=2.0, spent=2.0)

        with self.assertRaises(trial_context.BudgetSpent):
            ctx.answer({})

    def test_repeated_failures_stop_the_trial_and_a_success_resets_the_count(self):
        error = provider.ProviderError("HTTP 500")
        fake = FakeProvider(error, error, answer(0.0), error, error, error, answer(0.0))
        ctx = trial_context.TrialContext(fake, budget=2.0, failure_limit=3)

        for _ in range(2):
            with self.assertRaises(provider.ProviderError):
                ctx.answer({})
        ctx.answer({})
        for _ in range(2):
            with self.assertRaises(provider.ProviderError):
                ctx.answer({})
        with self.assertRaises(trial_context.ProviderFailing):
            ctx.answer({})
        with self.assertRaises(trial_context.ProviderFailing):
            ctx.answer({})

        self.assertEqual(len(fake.payloads), 6)
        self.assertEqual(len(ctx.failures), 5)

    def test_a_checker_chat_cut_off_at_max_tokens_raises_cut_off_and_still_costs(self):
        ctx = trial_context.TrialContext(FakeProvider(answer(0.2, finish="length")), budget=2.0)

        with self.assertRaises(trial_context.CutOff):
            ctx.chat("judge-model", [{"role": "user", "content": "q"}], 400, "low")

        self.assertAlmostEqual(ctx.spent, 0.2)

    def test_a_checker_chat_returns_the_contract_fields_and_sends_the_engine_payload(self):
        fake = FakeProvider(answer(0.2, text="verdict"))
        ctx = trial_context.TrialContext(fake, budget=2.0)

        result = ctx.chat("judge-model", [], 3000, None)

        self.assertEqual({key: result[key] for key in ("text", "finish_reason", "cost", "reasoning_tokens")}, {"text": "verdict", "finish_reason": "stop", "cost": 0.2, "reasoning_tokens": 0})
        self.assertEqual(fake.payloads[0], {"model": "judge-model", "messages": [], "stream": False, "max_tokens": 3000})

    def test_jev_gets_the_state_and_questions_and_its_cost_counts(self):
        fake = FakeProvider({"answers": {"answer": {"noul": 0.8}}, "usage": {"opencode": {"list_cost": 0.01}}})
        ctx = trial_context.TrialContext(fake, budget=2.0)

        answers = ctx.jev("story", "Julian is called you.")

        self.assertEqual(answers, {"answer": {"noul": 0.8}})
        self.assertEqual(fake.payloads[0], {"state": "story", "questions": {"answer": {"type": "noul", "instructions": "Julian is called you."}}})
        self.assertAlmostEqual(ctx.spent, 0.01)

    def test_the_rubric_is_read_from_the_rubrics_folder(self):
        with tempfile.TemporaryDirectory() as directory:
            (Path(directory) / "garbled.md").write_text("Rubric text", encoding="utf-8")
            ctx = trial_context.TrialContext(FakeProvider(), budget=2.0, rubrics=directory)
            self.assertEqual(ctx.rubric("garbled"), "Rubric text")


class InFlightTests(unittest.TestCase):
    def test_at_most_four_calls_are_in_flight_whatever_the_number_of_threads(self):
        state = {"now": 0, "most": 0}
        lock = threading.Lock()

        class SlowProvider:
            def chat(self, payload, session=None):
                with lock:
                    state["now"] += 1
                    state["most"] = max(state["most"], state["now"])
                time.sleep(0.05)
                with lock:
                    state["now"] -= 1
                return answer(0.0)

        ctx = trial_context.TrialContext(SlowProvider(), budget=2.0)
        threads = [threading.Thread(target=ctx.answer, args=({},)) for _ in range(10)]
        for thread in threads:
            thread.start()
        for thread in threads:
            thread.join()

        self.assertEqual(state["most"], 4)


class CostMissingTests(unittest.TestCase):
    def test_a_call_without_a_list_cost_stops_every_later_call(self):
        fake = FakeProvider({"choices": []}, answer())
        ctx = trial_context.TrialContext(fake, budget=2.0)

        with self.assertRaises(trial_context.CostMissing) as caught:
            ctx.answer({})
        with self.assertRaises(trial_context.CostMissing):
            ctx.answer({})

        self.assertIn("list_cost", str(caught.exception))
        self.assertEqual(len(fake.payloads), 1)


class JevQuestionTests(unittest.TestCase):
    def test_choices_as_a_mapping_make_a_choice_and_as_a_list_a_scale(self):
        choice = trial_context.jev_questions("Where?", {"kitchen": "The kitchen"})
        scale = trial_context.jev_questions("How much?", ["none", "some", "much"])

        self.assertEqual(choice["answer"], {"type": "choice", "instructions": "Where?", "criteria": {"kitchen": "The kitchen"}})
        self.assertEqual(scale["answer"]["type"], "score")
        self.assertEqual(scale["answer"]["criteria"], ["none", "some", "much"])

    def test_nouls_are_added_by_name_or_by_number(self):
        named = trial_context.jev_questions("Q", nouls={"carla": "Carla is here."})
        numbered = trial_context.jev_questions("Q", nouls=["A.", "B."])

        self.assertEqual(named["carla"], {"type": "noul", "instructions": "Carla is here."})
        self.assertEqual(sorted(numbered), ["answer", "noul_1", "noul_2"])

    def test_nouls_without_a_question_are_the_only_questions(self):
        questions = trial_context.jev_questions(None, nouls={"carla": "Carla is here."})

        self.assertEqual(questions, {"carla": {"type": "noul", "instructions": "Carla is here."}})
        with self.assertRaises(ValueError):
            trial_context.jev_questions(None)

    def test_a_whole_questions_object_is_sent_as_it_is(self):
        whole = {"room": {"type": "choice", "instructions": "x", "criteria": {}}}

        self.assertIs(trial_context.jev_questions(whole), whole)
        with self.assertRaises(ValueError):
            trial_context.jev_questions(whole, choices={"a": "b"})


if __name__ == "__main__":
    unittest.main()
