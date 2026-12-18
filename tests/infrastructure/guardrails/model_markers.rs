use crate::Violation;

/// The one folder whose production code may name a chat-template marker: the model adapter
/// hands the rest of the engine text without them.
pub const MODEL_ADAPTER: &str = "adapters/driven/llm/";

/// The control tokens and reasoning tags of a model's chat template.
const CHAT_TEMPLATE_MARKERS: &[&str] = &[
    "<|channel>",
    "<channel|>",
    "<|turn>",
    "<turn|>",
    "<thought>",
    "</thought>",
];

/// A production file outside the model adapter that names a chat-template marker knows how one
/// model writes its answer. That knowledge belongs behind the Connection, in `model_workarounds.rs`.
pub fn check_names_no_chat_template_marker(path: &str, content: &str) -> Vec<Violation> {
    content
        .lines()
        .enumerate()
        .flat_map(|(index, line)| {
            // A regex writes `<\|channel>`: without its escapes the line names the marker.
            let unescaped = line.replace('\\', "");
            CHAT_TEMPLATE_MARKERS
                .iter()
                .filter(move |marker| unescaped.contains(**marker))
                .map(move |marker| {
                    Violation::new(
                        path,
                        index + 1,
                        format!(
                            "this file names the chat-template marker `{marker}`. Take it out: \
                             the model adapter cleans each answer in \
                             `src/adapters/driven/llm/model_workarounds.rs`, and the rest of the engine reads clean text."
                        ),
                    )
                })
        })
        .collect()
}
