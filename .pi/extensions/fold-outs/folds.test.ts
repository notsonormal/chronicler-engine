// Unit tests for the fold-out parsing and state. Run with:
// node --test .pi/extensions/fold-outs/folds.test.ts

import assert from "node:assert/strict";
import test from "node:test";

import { FoldStates, splitReplyIntoSegments, splitTitleMarkup } from "./folds.ts";

test("splits text around a complete details block", () => {
	const reply = "1. Use Postgres.\n<details><summary>Why not Redis?</summary>\nDurability.\n</details>\n2. Next.";
	assert.deepEqual(splitReplyIntoSegments(reply), [
		{ kind: "text", text: "1. Use Postgres." },
		{ kind: "fold", summary: "Why not Redis?", body: "Durability." },
		{ kind: "text", text: "2. Next." },
	]);
});

test("accepts attributes on the details tag", () => {
	assert.deepEqual(splitReplyIntoSegments('<details open><summary>S</summary>B</details>'), [
		{ kind: "fold", summary: "S", body: "B" },
	]);
});

test("keeps an unclosed details block as text, as while a reply streams", () => {
	const reply = "Intro\n<details><summary>Why not Redis?</summary>\nDurab";
	assert.deepEqual(splitReplyIntoSegments(reply), [{ kind: "text", text: reply }]);
});

test("splits a title into plain, code and bold parts without the markup", () => {
	assert.deepEqual(splitTitleMarkup("Why not leave `--json` **hidden**?"), [
		{ kind: "plain", text: "Why not leave " },
		{ kind: "code", text: "--json" },
		{ kind: "plain", text: " " },
		{ kind: "bold", text: "hidden" },
		{ kind: "plain", text: "?" },
	]);
});

test("keeps a title with an unpaired backtick as plain text", () => {
	assert.deepEqual(splitTitleMarkup("Why not `x?"), [{ kind: "plain", text: "Why not `x?" }]);
});

test("toggle opens a closed fold-out and closes it again", () => {
	const states = new FoldStates();
	states.toggle(1);
	assert.equal(states.isOpen(1), true);
	assert.equal(states.isOpen(0), false);
	states.toggle(1);
	assert.equal(states.isOpen(1), false);
});

test("toggleAll opens all when one is closed, and closes all when all are open", () => {
	const states = new FoldStates();
	states.toggle(0);
	states.toggleAll(3);
	assert.deepEqual([0, 1, 2].map((index) => states.isOpen(index)), [true, true, true]);
	states.toggleAll(3);
	assert.deepEqual([0, 1, 2].map((index) => states.isOpen(index)), [false, false, false]);
});
