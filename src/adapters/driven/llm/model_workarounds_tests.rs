use crate::adapters::driven::llm::model_workarounds::ModelWorkarounds;
use crate::domain::model::llm_backend::LlmBackendType;
use crate::domain::model::prompt_part::PromptPart;
use crate::domain::model::settings::LlmConnection;
use crate::test_support::test_connection;

const CLOSED_CHANNEL: &str = "\n<|turn>model\n<|channel>thought\n<channel|>";

fn story_prompt() -> Vec<PromptPart> {
    vec![
        PromptPart::system("rules"),
        PromptPart::user("blocks before"),
        PromptPart::assistant("first narration"),
        PromptPart::user("an input"),
    ]
}

fn connection(provider: LlmBackendType, model: &str) -> LlmConnection {
    LlmConnection {
        model: model.into(),
        ..test_connection("workaround-connection", provider)
    }
}

#[test]
fn a_single_user_message_connection_sends_one_user_message_with_headed_system_and_assistant_parts()
{
    for provider in LlmBackendType::SELECTABLE {
        let workarounds = ModelWorkarounds::for_connection(&LlmConnection {
            single_user_message: true,
            ..connection(provider, "llama3")
        });

        let parts = workarounds.shape_prompt(&[
            PromptPart::system("system rules"),
            PromptPart::user(""),
            PromptPart::assistant("story"),
            PromptPart::user("user text"),
        ]);

        assert_eq!(
            parts,
            [PromptPart::user(
                "[SYSTEM]\nsystem rules\n\n[ASSISTANT]\nstory\n\nuser text"
            )],
            "{provider:?}"
        );
    }
}

#[test]
fn the_gemma4_close_goes_on_the_last_part_of_an_ollama_gemma4_connection() {
    for model in ["gemma4:latest", "Gemma-4-26b"] {
        let workarounds =
            ModelWorkarounds::for_connection(&connection(LlmBackendType::Ollama, model));

        let parts = workarounds.shape_prompt(&story_prompt());

        assert_eq!(
            parts[2],
            PromptPart::assistant("first narration"),
            "{model}"
        );
        assert_eq!(
            parts[3],
            PromptPart::user(format!("an input{CLOSED_CHANNEL}")),
            "{model}"
        );
    }
}

#[test]
fn the_gemma4_close_stays_off_for_another_model_or_another_provider() {
    for (provider, model) in [
        (LlmBackendType::Ollama, "llama3"),
        (LlmBackendType::OpenRouter, "google/gemma-4-26b"),
    ] {
        let workarounds = ModelWorkarounds::for_connection(&connection(provider, model));

        assert_eq!(
            workarounds.shape_prompt(&story_prompt()),
            story_prompt(),
            "{provider:?} {model}"
        );
    }
}

#[test]
fn a_line_break_tag_alone_on_a_line_is_removed() {
    assert_eq!(
        ModelWorkarounds::clean_answer("\"Read it.\"\n</br>"),
        "\"Read it.\""
    );
}

#[test]
fn a_line_break_tag_inside_a_line_becomes_a_space_in_each_form() {
    for answer in ["A<br>B", "A<br/>B", "A<br />B", "A</br>B", "A<BR>B"] {
        assert_eq!(ModelWorkarounds::clean_answer(answer), "A B", "{answer}");
    }
}
