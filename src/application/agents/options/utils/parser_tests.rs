use crate::application::agents::options::utils::parser::parse_options;

#[test]
fn parses_suggestion_tags() {
    let response = "<Suggestion>Search the desk</Suggestion>\n\
                    <Suggestion>Question the guard</Suggestion>\n\
                    <Suggestion>Leave through the gate</Suggestion>";
    assert_eq!(
        parse_options(response, 3),
        vec![
            "Search the desk".to_string(),
            "Question the guard".to_string(),
            "Leave through the gate".to_string(),
        ]
    );
}

#[test]
fn parses_numbered_list() {
    let response = "1. Attempt to communicate with the forest creatures.\n\
                    2. Bribe the corrupt city guard.\n\
                    3. Stage a fake ambush.";
    assert_eq!(
        parse_options(response, 3),
        vec![
            "Attempt to communicate with the forest creatures.".to_string(),
            "Bribe the corrupt city guard.".to_string(),
            "Stage a fake ambush.".to_string(),
        ]
    );
}

#[test]
fn parses_numbered_list_with_parenthesis_delimiter() {
    let response = "1) Look behind the tapestry\n2) Ask about the heir";
    assert_eq!(
        parse_options(response, 2),
        vec![
            "Look behind the tapestry".to_string(),
            "Ask about the heir".to_string(),
        ]
    );
}

#[test]
fn parses_suggestion_prefix_fallback() {
    let response = "Suggestion 1: Check the cellar\nSuggestion 2: Follow the cat";
    assert_eq!(
        parse_options(response, 2),
        vec!["Check the cellar".to_string(), "Follow the cat".to_string(),]
    );
}

#[test]
fn parses_suggestion_tags_case_insensitive_and_multiline() {
    let response =
        "<SUGGESTION>First\ncontinued line</SUGGESTION>\n<Suggestion>Second</Suggestion>";
    assert_eq!(
        parse_options(response, 2),
        vec!["First\ncontinued line".to_string(), "Second".to_string()]
    );
}

#[test]
fn first_matching_strategy_wins_no_shape_mixing() {
    let response = "<Suggestion>Tag option</Suggestion>\n1. Numbered option";
    assert_eq!(parse_options(response, 3), vec!["Tag option".to_string()]);
}

#[test]
fn trims_to_requested_count() {
    let response = "<Suggestion>One</Suggestion><Suggestion>Two</Suggestion>\
                    <Suggestion>Three</Suggestion><Suggestion>Four</Suggestion>";
    assert_eq!(parse_options(response, 3).len(), 3);
    assert_eq!(
        parse_options(response, 3),
        vec!["One".to_string(), "Two".to_string(), "Three".to_string()]
    );
}

#[test]
fn accepts_fewer_than_requested() {
    let response = "1. Only one option";
    assert_eq!(
        parse_options(response, 3),
        vec!["Only one option".to_string()]
    );
}

#[test]
fn unparseable_response_yields_empty() {
    assert!(parse_options("The model rambled about the weather.", 3).is_empty());
    assert!(parse_options("", 3).is_empty());
}

#[test]
fn empty_tag_bodies_are_skipped() {
    let response = "<Suggestion></Suggestion><Suggestion>  </Suggestion>\
                    <Suggestion>Real option</Suggestion>";
    assert_eq!(parse_options(response, 3), vec!["Real option".to_string()]);
}

#[test]
fn zero_count_still_returns_one_option() {
    let response = "<Suggestion>Only</Suggestion>";
    assert_eq!(parse_options(response, 0), vec!["Only".to_string()]);
}

#[test]
fn splits_suggestion_tags_when_inner_closing_tags_are_omitted() {
    let response = "<Suggestion>Strike up a conversation with the girl in the white bow.\n\
                    <Suggestion>Take a seat by the fountain and watch.\n\
                    <Suggestion>Ask at the parlor counter about the regulars.</Suggestion>\n\
                    Trailing commentary";
    assert_eq!(
        parse_options(response, 3),
        vec![
            "Strike up a conversation with the girl in the white bow.".to_string(),
            "Take a seat by the fountain and watch.".to_string(),
            "Ask at the parlor counter about the regulars.".to_string(),
        ]
    );
}

#[test]
fn splits_suggestion_tags_when_all_closing_tags_are_omitted() {
    let response = "Here are your choices:\n\
                    <Suggestion>First option\n\
                    <Suggestion>Second option\n\
                    <Suggestion>Third option";
    assert_eq!(
        parse_options(response, 3),
        vec![
            "First option".to_string(),
            "Second option".to_string(),
            "Third option".to_string(),
        ]
    );
}

#[test]
fn lone_unclosed_suggestion_tag_falls_back_to_numbered_list() {
    let response = "Use <Suggestion> tags:\n1. Left\n2. Right";
    assert_eq!(
        parse_options(response, 3),
        vec!["Left".to_string(), "Right".to_string()]
    );
}
