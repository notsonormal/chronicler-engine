use serde_json::json;

use crate::domain::model::generation_parameters::GenerationParameters;

#[test]
fn parameters_read_from_a_json_object_with_missing_fields() {
    let parameters: GenerationParameters =
        serde_json::from_value(json!({"temperature": 0.7, "custom": {"top_k": 40}})).unwrap();

    assert_eq!(parameters.temperature, Some(0.7));
    assert_eq!(parameters.max_tokens, None);
    assert_eq!(parameters.custom["top_k"], json!(40));
}
