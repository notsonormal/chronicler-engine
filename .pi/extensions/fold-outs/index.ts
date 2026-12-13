// Fold-outs: shows each complete `<details><summary>…</summary>…</details>`
// block in an assistant reply as one line that opens on a click or on alt+o.
//
// pi has no hook for this, so the extension wraps
// AssistantMessageComponent.updateContent, as pi-better-render does. pi's own
// click-to-show for thinking blocks works the same way. The stored message
// does not change, so the session and the model keep the original text. If a
// pi update breaks the wrapper, replies show the raw `<details>` text.
//
// The extension also tells the model that this host renders `<details>`.
// Only the extension can say so truthfully: without it, the tags show raw.

import { AssistantMessageComponent, type ExtensionAPI, type ExtensionContext } from "@earendil-works/pi-coding-agent";
import { type Component, Container, Markdown, MouseRegion, Spacer, Text, type TUI } from "@earendil-works/pi-tui";

import { FoldStates, hasFoldMarkup, splitReplyIntoSegments, splitTitleMarkup } from "./folds.ts";

const TOGGLE_LATEST_SHORTCUT = "alt+o";

const MODEL_INSTRUCTION = `## Fold-outs in replies

This terminal shows a \`<details><summary>Title</summary>Body</details>\` block in your reply text as a closed fold-out: one line with the title, which the person clicks, or opens with ${TOGGLE_LATEST_SHORTCUT}. Use it for detail the person may skip, such as the rationale and alternatives behind a proposal. Markdown works in the body. No other HTML renders.`;

type MarkdownTheme = ConstructorParameters<typeof Markdown>[3];

type ReplyComponent = AssistantMessageComponent & {
	lastMessage?: unknown;
	markdownTheme: MarkdownTheme;
	outputPad: number;
	foldStates?: FoldStates;
	foldCount?: number;
};

const PATCH_MARKER = Symbol.for("chronicler.fold-outs.patch");

let tui: TUI | undefined;
/** The newest reply that has fold-outs: the one alt+o toggles. */
let newestReplyWithFolds: WeakRef<ReplyComponent> | undefined;

/** Draws a child with a muted bar on its left, so an open fold-out reads as one block apart from the reply. */
class LeftBar implements Component {
	private readonly child: Component;
	private readonly indent: number;
	private readonly bar: (text: string) => string;

	constructor(child: Component, indent: number, bar: (text: string) => string) {
		this.child = child;
		this.indent = indent;
		this.bar = bar;
	}

	render(width: number): string[] {
		const prefix = " ".repeat(this.indent) + this.bar("│") + " ";
		return this.child.render(Math.max(10, width - this.indent - 2)).map((line) => prefix + line);
	}

	invalidate(): void {
		this.child.invalidate();
	}
}

/**
 * pi-better-render may already have swapped pi's Markdown for its own renderer, so each text part is
 * built with the same renderer as the block it comes from. Its constructor takes (text, options).
 */
function textBlockLike(original: Component, text: string, theme: MarkdownTheme): Component {
	const fields = original as unknown as { paddingX?: number; options?: unknown };
	if (original instanceof Markdown) return new Markdown(text, fields.paddingX ?? 1, 0, theme, undefined, fields.options as never);
	const Renderer = original.constructor as new (text: string, options: unknown) => Component;
	return new Renderer(text, fields.options);
}

/** Each part is styled on its own, because a code span's colour reset would end a colour that wraps the whole title. */
function styleTitle(title: string, theme: MarkdownTheme): string {
	return splitTitleMarkup(title)
		.map((part) => {
			if (part.kind === "code") return theme.code(part.text);
			if (part.kind === "bold") return theme.bold(theme.quote(part.text));
			return theme.italic(theme.quote(part.text));
		})
		.join("");
}

function rebuild(reply: ReplyComponent): void {
	if (reply.lastMessage) reply.updateContent(reply.lastMessage as never);
}

function foldOut(reply: ReplyComponent, foldIndex: number, summary: string, body: string): Component {
	const states = (reply.foldStates ??= new FoldStates());
	const theme = reply.markdownTheme;
	const isOpen = states.isOpen(foldIndex);
	const marker = theme.quoteBorder(isOpen ? "▼" : "▶");
	const header = new Text(`${marker} ${styleTitle(summary, theme)}`, reply.outputPad, 0);

	// Blank lines around every fold-out, so its title stands apart from the text it explains.
	const fold = new Container();
	fold.addChild(new Spacer(1));
	fold.addChild(
		new MouseRegion(header, (event) => {
			if (event.type !== "click" || event.button !== "left") return undefined;
			states.toggle(foldIndex);
			rebuild(reply);
			return { handled: true };
		}),
	);
	if (isOpen) fold.addChild(new LeftBar(new Markdown(body, 0, 0, theme), reply.outputPad, theme.quoteBorder));
	fold.addChild(new Spacer(1));
	return fold;
}

function replaceDetailsBlocks(reply: ReplyComponent): void {
	const children = reply.contentContainer?.children as Component[] | undefined;
	if (!Array.isArray(children)) return;
	let foldCount = 0;
	const rebuilt: Component[] = [];
	for (const child of children) {
		const text = (child as unknown as { text?: unknown }).text;
		if (typeof text !== "string" || !hasFoldMarkup(text)) {
			rebuilt.push(child);
			continue;
		}
		for (const segment of splitReplyIntoSegments(text)) {
			rebuilt.push(
				segment.kind === "text"
					? textBlockLike(child, segment.text, reply.markdownTheme)
					: foldOut(reply, foldCount++, segment.summary, segment.body),
			);
		}
	}
	if (foldCount === 0) return;
	// pi builds replies oldest first, also when it reopens a session, so the first build of a reply is the newest one.
	if (reply.foldCount === undefined) newestReplyWithFolds = new WeakRef(reply);
	reply.foldCount = foldCount;
	reply.contentContainer.clear();
	for (const child of rebuilt) reply.contentContainer.addChild(child);
}

function patchAssistantReplies(): void {
	const prototype = AssistantMessageComponent.prototype as ReplyComponent & { [PATCH_MARKER]?: true };
	if (prototype[PATCH_MARKER]) return;
	const original = prototype.updateContent;
	prototype.updateContent = function (this: ReplyComponent, message: never, isStreaming?: boolean) {
		original.call(this, message, isStreaming);
		try {
			replaceDetailsBlocks(this);
		} catch {
			// Keep pi's own rendering: the reply then shows the raw text.
		}
	};
	prototype[PATCH_MARKER] = true;
}

/** pi gives extensions no render request, but a widget factory receives the TUI. */
function captureTui(ctx: ExtensionContext): void {
	const probeKey = "fold-outs:probe";
	ctx.ui.setWidget(probeKey, (instance) => {
		tui = instance;
		return { render: () => [], invalidate() {} };
	});
	ctx.ui.setWidget(probeKey, undefined);
}

export default function (pi: ExtensionAPI) {
	patchAssistantReplies();

	pi.on("session_start", (_event, ctx) => {
		if (ctx.hasUI) captureTui(ctx);
	});

	pi.on("before_agent_start", (event, ctx) => {
		if (!ctx.hasUI) return undefined;
		return { systemPrompt: `${event.systemPrompt}\n\n${MODEL_INSTRUCTION}` };
	});

	pi.registerShortcut(TOGGLE_LATEST_SHORTCUT, {
		description: "Open or close the fold-outs of the newest reply that has them",
		handler: async () => {
			const reply = newestReplyWithFolds?.deref();
			if (!reply?.foldCount) return;
			(reply.foldStates ??= new FoldStates()).toggleAll(reply.foldCount);
			rebuild(reply);
			tui?.requestRender();
		},
	});
}
