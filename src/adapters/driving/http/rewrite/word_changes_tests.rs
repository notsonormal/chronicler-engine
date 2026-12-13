use super::word_changes::{DraftChanges, WordChange, WordRun};

fn run(change: WordChange, words: &str, space_after: &str) -> WordRun {
    WordRun {
        change,
        words: words.to_string(),
        space_after: space_after.to_string(),
    }
}

fn marked(before: &str, after: &str) -> String {
    DraftChanges::between(before, after)
        .into_iter()
        .map(|run| {
            let words = match run.change {
                WordChange::Kept => run.words,
                WordChange::Cut => format!("[-{}-]", run.words),
                WordChange::Added => format!("{{+{}+}}", run.words),
            };
            words + &run.space_after
        })
        .collect()
}

#[test]
fn test_equal_texts_are_one_kept_run() {
    assert_eq!(
        DraftChanges::between("The door opens.", "The door opens."),
        vec![run(WordChange::Kept, "The door opens.", "")]
    );
}

#[test]
fn test_a_replaced_word_is_cut_then_added() {
    assert_eq!(
        marked("The old door opens.", "The new door opens."),
        "The [-old-] {+new+} door opens."
    );
}

#[test]
fn test_cut_words_at_the_end_keep_a_space_from_the_kept_words() {
    assert_eq!(
        marked("The door opens slowly.", "The door"),
        "The door [-opens slowly.-]"
    );
}

#[test]
fn test_added_words_at_the_start_are_marked() {
    assert_eq!(marked("door.", "A door."), "{+A+} door.");
}

#[test]
fn test_a_new_line_break_alone_marks_nothing() {
    assert_eq!(marked("One two.", "One\n\ntwo."), "One\n\ntwo.");
}

#[test]
fn test_a_cut_line_break_before_its_replacement_becomes_a_space() {
    assert_eq!(
        marked("It ends.\n\nNext part.", "It stops. Next part."),
        "It [-ends.-] {+stops.+} Next part."
    );
}

#[test]
fn test_a_cut_line_break_before_kept_words_becomes_a_space() {
    assert_eq!(
        marked("It ends.\n\nNext part.", "It Next part."),
        "It [-ends.-] Next part."
    );
}

#[test]
fn test_empty_texts_are_all_cut_or_all_added() {
    assert_eq!(marked("", "New words"), "{+New words+}");
    assert_eq!(marked("Old words", ""), "[-Old words-]");
    assert!(DraftChanges::between("", "  ").is_empty());
}

#[test]
fn test_moved_words_keep_the_longest_common_run() {
    assert_eq!(marked("a b c d e", "c d e a b"), "[-a b-] c d e {+a b+}");
}
