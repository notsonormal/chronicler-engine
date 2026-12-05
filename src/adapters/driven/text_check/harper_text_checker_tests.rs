#[cfg(test)]
use crate::domain::model::settings::TextCheckMode;
#[cfg(test)]
use crate::adapters::driven::text_check::HarperTextChecker;
#[cfg(test)]
use crate::application::ports::text_checker::TextChecker;

#[test]
fn ignored_words_take_effect_without_rebuilding_the_checker() {
    let checker = HarperTextChecker::new();

    let flagged = checker
        .check("go to the casle", TextCheckMode::Spell, &[])
        .unwrap();
    assert!(flagged.is_some());

    let ignored = checker
        .check(
            "go to the casle",
            TextCheckMode::Spell,
            &["casle".to_string()],
        )
        .unwrap();
    assert!(ignored.is_none());

    let flagged_again = checker
        .check("go to the casle", TextCheckMode::Spell, &[])
        .unwrap();
    assert!(flagged_again.is_some());
}
