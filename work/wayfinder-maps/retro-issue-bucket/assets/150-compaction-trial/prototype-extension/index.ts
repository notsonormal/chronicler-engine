// proto-pin-brief: THROWAWAY prototype for issue 150 (see NOTES.md).
//
// Tests one idea: after a compaction, put the full first user message (the
// brief) back in front of the model through the `context` event. It acts only
// in a session whose first user message holds `[compaction-150-trial:<arm>:<run>]`.
// In any other session every handler returns undefined.
// @ts-nocheck

import { appendFileSync, existsSync, mkdirSync, readFileSync } from "node:fs";
import { join } from "node:path";

import { insertBrief, messageText, parseMarker, type Marker } from "./pin.ts";

const TRIAL_ROOT = "tmp/compaction-150/trial";

export default function protoPinBrief(pi) {
	/** undefined: first user message not seen yet. null: not a trial session. */
	let trial: (Marker & { brief: string }) | null | undefined;
	let loggedLoaded = false;
	let logged: { seen: Set<string>; inserted: Set<string> } | undefined;

	function log(ctx, entry) {
		const dir = join(ctx.cwd, TRIAL_ROOT, trial.run);
		mkdirSync(dir, { recursive: true });
		const line = { ts: new Date().toISOString(), arm: trial.arm, run: trial.run, ...entry };
		appendFileSync(join(dir, "pin.log"), JSON.stringify(line) + "\n");
	}

	/** Entry ids already logged, read back from pin.log so a resumed session does not log twice. */
	function loggedIds(ctx) {
		if (logged) return logged;
		logged = { seen: new Set(), inserted: new Set() };
		const file = join(ctx.cwd, TRIAL_ROOT, trial.run, "pin.log");
		if (!existsSync(file)) return logged;
		for (const raw of readFileSync(file, "utf8").split("\n")) {
			try {
				const row = JSON.parse(raw);
				if (row.event === "compaction-seen") logged.seen.add(row.entryId);
				if (row.event === "inserted") logged.inserted.add(row.entryId);
			} catch {}
		}
		return logged;
	}

	function firstUserText(ctx, prompt) {
		for (const entry of ctx.sessionManager.getBranch()) {
			if (entry.type === "message" && entry.message?.role === "user") return messageText(entry.message);
		}
		return prompt;
	}

	/** Decides once, from the first user message, whether this is a trial session. */
	function resolve(ctx, prompt) {
		if (trial !== undefined) return trial;
		const text = firstUserText(ctx, prompt);
		if (text === undefined) return undefined;
		const marker = parseMarker(text);
		trial = marker ? { ...marker, brief: text } : null;
		return trial;
	}

	function noteLoaded(ctx, reason) {
		if (!trial || loggedLoaded) return;
		loggedLoaded = true;
		log(ctx, { event: "loaded", reason });
	}

	/** Logs `compaction-seen` once per compaction entry of the branch. */
	function noteCompactions(ctx, extra) {
		const ids = loggedIds(ctx);
		const entries = ctx.sessionManager.getBranch().filter((e) => e.type === "compaction");
		if (extra && !entries.some((e) => e.id === extra.id)) entries.push(extra);
		for (const entry of entries) {
			if (ids.seen.has(entry.id)) continue;
			ids.seen.add(entry.id);
			log(ctx, { event: "compaction-seen", entryId: entry.id, tokensBefore: entry.tokensBefore });
		}
	}

	pi.on("session_start", (event, ctx) => {
		trial = undefined;
		loggedLoaded = false;
		logged = undefined;
		// A new child has no user message yet; `before_agent_start` then sees the prompt.
		if (resolve(ctx, undefined)) noteLoaded(ctx, event.reason);
		return undefined;
	});

	pi.on("before_agent_start", (event, ctx) => {
		if (resolve(ctx, event.prompt)) noteLoaded(ctx, "first-prompt");
		return undefined;
	});

	pi.on("session_compact", (event, ctx) => {
		if (!resolve(ctx, undefined)) return undefined;
		noteLoaded(ctx, "late");
		noteCompactions(ctx, event.compactionEntry);
		return undefined;
	});

	pi.on("context", (event, ctx) => {
		if (!resolve(ctx, undefined)) return undefined;
		noteLoaded(ctx, "late");
		noteCompactions(ctx, undefined);
		if (trial.arm !== "pin") return undefined;
		const messages = insertBrief(event.messages, trial.brief);
		if (!messages) return undefined;
		const compactions = ctx.sessionManager.getBranch().filter((e) => e.type === "compaction");
		const last = compactions[compactions.length - 1];
		const ids = loggedIds(ctx);
		if (last && !ids.inserted.has(last.id)) {
			ids.inserted.add(last.id);
			log(ctx, { event: "inserted", entryId: last.id, briefChars: trial.brief.length });
		}
		return { messages };
	});
}
