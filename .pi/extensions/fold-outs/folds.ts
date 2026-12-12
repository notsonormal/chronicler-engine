// The parts of the fold-outs extension that do not need pi: finding
// `<details>` blocks in a reply, and the open or closed state of each one.

export type TitlePart = { kind: "plain" | "code" | "bold"; text: string };

export type ReplySegment = { kind: "text"; text: string } | { kind: "fold"; summary: string; body: string };

const DETAILS_BLOCK = /<details(?:\s[^>]*)?>\s*<summary>([\s\S]*?)<\/summary>([\s\S]*?)<\/details>/g;

export function hasFoldMarkup(text: string): boolean {
	return text.includes("<details");
}

/** An unclosed `<details>` stays text: while a reply streams, its block shows as a fold-out only once it is complete. */
export function splitReplyIntoSegments(text: string): ReplySegment[] {
	const segments: ReplySegment[] = [];
	let end = 0;
	for (const match of text.matchAll(DETAILS_BLOCK)) {
		const before = text.slice(end, match.index).trim();
		if (before) segments.push({ kind: "text", text: before });
		segments.push({ kind: "fold", summary: match[1].trim(), body: match[2].trim() });
		end = match.index + match[0].length;
	}
	const rest = text.slice(end).trim();
	if (rest) segments.push({ kind: "text", text: rest });
	return segments;
}

const TITLE_MARKUP = /`([^`]+)`|\*\*([^*]+)\*\*/g;

/**
 * A fold-out title is one styled line, not a Markdown block, so it handles only the inline markup
 * that models put in titles: `code` and **bold**. Anything else stays as written.
 */
export function splitTitleMarkup(title: string): TitlePart[] {
	const parts: TitlePart[] = [];
	let end = 0;
	for (const match of title.matchAll(TITLE_MARKUP)) {
		if (match.index > end) parts.push({ kind: "plain", text: title.slice(end, match.index) });
		parts.push(match[1] !== undefined ? { kind: "code", text: match[1] } : { kind: "bold", text: match[2] });
		end = match.index + match[0].length;
	}
	if (end < title.length) parts.push({ kind: "plain", text: title.slice(end) });
	return parts;
}

/** Open or closed state of the fold-outs of one reply, by their order in the reply. All start closed. */
export class FoldStates {
	private readonly open = new Map<number, boolean>();

	isOpen(foldIndex: number): boolean {
		return this.open.get(foldIndex) ?? false;
	}

	toggle(foldIndex: number): void {
		this.open.set(foldIndex, !this.isOpen(foldIndex));
	}

	/** Opens every fold-out when one or more is closed; closes them all when all are open. */
	toggleAll(foldCount: number): void {
		const anyClosed = Array.from({ length: foldCount }, (_, index) => index).some((index) => !this.isOpen(index));
		for (let index = 0; index < foldCount; index++) this.open.set(index, anyClosed);
	}
}
