#[cfg(test)]
use crate::adapters::driven::text_check::HarperTextChecker;
#[cfg(test)]
use crate::domain::model::settings::TextCheckMode;

#[test]
fn ignored_words_take_effect_without_rebuilding_the_checker() {
    let checker = HarperTextChecker::new();

    let flagged = checker.check("go to the casle", TextCheckMode::Spell, &[]);
    assert!(flagged.is_some());

    let ignored = checker.check(
        "go to the casle",
        TextCheckMode::Spell,
        &["casle".to_string()],
    );
    assert!(ignored.is_none());

    let flagged_again = checker.check("go to the casle", TextCheckMode::Spell, &[]);
    assert!(flagged_again.is_some());
}

#[test]
fn a_possessive_of_an_ignored_name_is_not_flagged() {
    let checker = HarperTextChecker::new();

    for text in ["take Thrandil's sword", "take Thrandil\u{2019}s sword"] {
        let checked = checker.check(text, TextCheckMode::Spell, &["Thrandil".to_string()]);
        assert!(checked.is_none(), "{checked:?}");
    }
}
