import assert from "node:assert/strict";
import { test } from "node:test";

import { insertBrief, messageText, parseMarker, PIN_PREFIX } from "../../../.pi/extensions/proto-pin-brief/pin.ts";

const BRIEF = "[compaction-150-trial:pin:r1]\nGoal: build X.\nOutput: report.";
const user = (text: string) => ({ role: "user", content: [{ type: "text", text }], timestamp: 1 });
const summary = (text: string) => ({ role: "compactionSummary", summary: text, tokensBefore: 1, timestamp: 1 });
const assistant = (text: string) => ({ role: "assistant", content: [{ type: "text", text }] });

test("parseMarker reads arm and run, and rejects other text", () => {
	assert.deepEqual(parseMarker(BRIEF), { arm: "pin", run: "r1" });
	assert.equal(parseMarker("[compaction-150-trial:other:r1]"), undefined);
	assert.equal(parseMarker("[compaction-150-trial:<arm>:<run>]"), undefined);
	assert.equal(parseMarker("hello"), undefined);
});

test("messageText joins text blocks and accepts a string", () => {
	assert.equal(messageText({ content: "abc" }), "abc");
	assert.equal(messageText(user("x")), "x");
	assert.equal(messageText({}), "");
});

test("no compaction summary: nothing changes", () => {
	assert.equal(insertBrief([user(BRIEF), assistant("hi")], BRIEF), undefined);
});

test("inserts the brief right after the last summary", () => {
	const messages = [summary("old"), user("a"), summary("new"), assistant("tail")];
	const out = insertBrief(messages, BRIEF, 42)!;
	assert.equal(out.length, 5);
	assert.equal(out[3].role, "user");
	assert.equal(messageText(out[3]), PIN_PREFIX + BRIEF);
	assert.equal(out[3].timestamp, 42);
	assert.equal(out[2], messages[2]);
	assert.equal(out[4], messages[3]);
	assert.equal(messages.length, 4, "input is not mutated");
});

test("a user message that already holds the brief blocks the insert", () => {
	assert.equal(insertBrief([summary("s"), user("pre " + BRIEF + " post")], BRIEF), undefined);
});

test("a brief inside a non-user message does not block the insert", () => {
	assert.ok(insertBrief([summary(BRIEF), assistant(BRIEF)], BRIEF));
});

test("an empty brief changes nothing", () => {
	assert.equal(insertBrief([summary("s")], ""), undefined);
});

test("the prefix is the exact agreed sentence", () => {
	assert.equal(
		PIN_PREFIX,
		"Your original task brief, repeated in full because the conversation was compacted. The summary above may hold only its start.\n\n",
	);
});
