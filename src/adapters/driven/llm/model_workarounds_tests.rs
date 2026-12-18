use crate::adapters::driven::llm::model_workarounds::ModelWorkarounds;
use crate::domain::model::llm_backend::LlmBackendType;
use crate::domain::model::prompt_part::PromptPart;
use crate::domain::model::settings::LlmConnection;
use crate::test_support::test_connection;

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
fn a_connection_without_the_single_user_message_setting_sends_its_prompt_as_it_is() {
    let prompt = [
        PromptPart::system("system rules"),
        PromptPart::assistant("story"),
        PromptPart::user("user text"),
    ];
    let workarounds =
        ModelWorkarounds::for_connection(&connection(LlmBackendType::Ollama, "llama3"));

    assert_eq!(workarounds.shape_prompt(&prompt), prompt);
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
