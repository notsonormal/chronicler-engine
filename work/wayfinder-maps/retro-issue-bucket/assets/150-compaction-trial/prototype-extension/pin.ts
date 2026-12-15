// Pure helpers for the proto-pin-brief prototype: no pi imports, no I/O.

export type Arm = "control" | "pin" | "front";

export interface Marker {
	arm: Arm;
	run: string;
}

// `[compaction-150-trial:<arm>:<run>]`; the run is a plain folder name.
const MARKER_RE = /\[compaction-150-trial:(control|pin|front):([A-Za-z0-9_.-]+)\]/;

export const PIN_PREFIX =
	"Your original task brief, repeated in full because the conversation was compacted. The summary above may hold only its start.\n\n";

/** The arm and run named by the marker in a brief, or undefined when it has none. */
export function parseMarker(text: string): Marker | undefined {
	const m = MARKER_RE.exec(text);
	return m ? { arm: m[1] as Arm, run: m[2] } : undefined;
}

/** The text of a message whose content is a string or a list of blocks. */
export function messageText(message: any): string {
	const content = message?.content;
	if (typeof content === "string") return content;
	if (!Array.isArray(content)) return "";
	return content
		.filter((block: any) => block?.type === "text" && typeof block.text === "string")
		.map((block: any) => block.text)
		.join("");
}

/**
 * The messages with the brief re-inserted as a user message right after the
 * last compaction summary, or undefined when nothing must change: no summary,
 * or a user message already holds the brief.
 */
export function insertBrief(messages: any[], brief: string, now: number = Date.now()): any[] | undefined {
	if (brief.length === 0) return undefined;
	let lastSummary = -1;
	messages.forEach((message, index) => {
		if (message?.role === "compactionSummary") lastSummary = index;
	});
	if (lastSummary < 0) return undefined;
	const hasBrief = messages.some((message) => message?.role === "user" && messageText(message).includes(brief));
	if (hasBrief) return undefined;
	const pinned = {
		role: "user",
		content: [{ type: "text", text: PIN_PREFIX + brief }],
		timestamp: now,
	};
	return [...messages.slice(0, lastSummary + 1), pinned, ...messages.slice(lastSummary + 1)];
}
