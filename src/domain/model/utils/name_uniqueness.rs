//! [DOC: docs/diataxis/reference/storage.md]

/// `except_id` exempts the entry being renamed so it never collides with itself.
pub(crate) fn name_is_available<'a>(
    existing: impl IntoIterator<Item = (&'a str, &'a str)>,
    candidate: &str,
    except_id: Option<&str>,
) -> bool {
    let normalized = candidate.trim().to_lowercase();
    existing
        .into_iter()
        .all(|(id, name)| except_id == Some(id) || name.trim().to_lowercase() != normalized)
}

/// Sorts cards by name ignoring letter case, then by key. `name_and_key` reads both from an item.
pub(crate) fn sort_by_name_then_key<T>(items: &mut [T], name_and_key: impl Fn(&T) -> (&str, &str)) {
    items.sort_by_cached_key(|item| {
        let (name, key) = name_and_key(item);
        (name.to_lowercase(), key.to_string())
    });
}
