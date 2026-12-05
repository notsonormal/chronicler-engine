use super::memory_entry::{MemoryEntries, MemoryEntry};

fn entry(from: u64, to: u64) -> MemoryEntry {
    MemoryEntry {
        from,
        to,
        time: "Evening".to_string(),
        place: "The gate".to_string(),
        took_part: vec!["Mara".to_string()],
        others: Vec::new(),
        what_happened: format!("Messages {from} to {to} happened."),
    }
}

fn entries_covering(ranges: &[(u64, u64)]) -> MemoryEntries {
    MemoryEntries::new(ranges.iter().map(|(from, to)| entry(*from, *to)).collect())
}

#[test]
fn test_an_entry_whose_messages_are_all_kept_is_held_back() {
    let list = entries_covering(&[(1, 4), (5, 9)]);

    let shown = list.shown_before(Some(5));

    assert_eq!(shown.entries(), &[entry(1, 4)]);
}

#[test]
fn test_an_entry_whose_first_message_left_shows_while_its_last_is_kept() {
    let list = entries_covering(&[(1, 4), (5, 9)]);

    let shown = list.shown_before(Some(7));

    assert_eq!(shown.entries(), &[entry(1, 4), entry(5, 9)]);
}

#[test]
fn test_with_no_kept_message_every_entry_shows() {
    let list = entries_covering(&[(1, 4), (5, 9)]);

    assert_eq!(list.shown_before(None), list);
}

#[test]
fn test_the_shown_entries_keep_their_order() {
    let list = entries_covering(&[(1, 2), (3, 4), (5, 6), (7, 9)]);

    let shown = list.shown_before(Some(6));

    assert_eq!(
        shown.entries(),
        &[entry(1, 2), entry(3, 4), entry(5, 6)],
        "oldest first, and the entry that spans the first kept Message stays last"
    );
}
