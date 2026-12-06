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
