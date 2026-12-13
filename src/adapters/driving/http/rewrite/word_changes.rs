//! [DOC: docs/diataxis/reference/frontend/dashboard.md]

/// [TRIVIAL_ENUM]
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum WordChange {
    Kept,
    Cut,
    Added,
}

/// The space after the last word sits outside the mark that wraps `words`.
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct WordRun {
    pub change: WordChange,
    pub words: String,
    pub space_after: String,
}

struct Word<'t> {
    word: &'t str,
    space_after: &'t str,
}

/// Bounds the memory of the common-run table, which costs a cell per word pair.
const MOST_WORD_PAIRS: usize = 4_000_000;

/// Words compare without their surrounding space, so a reflowed line marks no change.
pub struct DraftChanges;

impl DraftChanges {
    pub fn between(before: &str, after: &str) -> Vec<WordRun> {
        let before = Self::words(before);
        let after = Self::words(after);
        let mut runs: Vec<WordRun> = Vec::new();
        for (change, word) in Self::changes(&before, &after) {
            Self::push(&mut runs, change, word);
        }
        Self::space_between(&mut runs);
        runs
    }

    fn words(text: &str) -> Vec<Word<'_>> {
        let mut words = Vec::new();
        let mut rest = text.trim_start();
        while !rest.is_empty() {
            let word_end = rest.find(char::is_whitespace).unwrap_or(rest.len());
            let (word, after_word) = rest.split_at(word_end);
            let space_end = after_word
                .find(|character: char| !character.is_whitespace())
                .unwrap_or(after_word.len());
            let (space_after, next) = after_word.split_at(space_end);
            words.push(Word { word, space_after });
            rest = next;
        }
        words
    }

    fn changes<'s, 't>(
        before: &'s [Word<'t>],
        after: &'s [Word<'t>],
    ) -> Vec<(WordChange, &'s Word<'t>)> {
        let start = before
            .iter()
            .zip(after)
            .take_while(|(a, b)| a.word == b.word)
            .count();
        let end = before[start..]
            .iter()
            .rev()
            .zip(after[start..].iter().rev())
            .take_while(|(a, b)| a.word == b.word)
            .count();
        let kept = |words: &'s [Word<'t>]| words.iter().map(|word| (WordChange::Kept, word));
        let mut changes: Vec<_> = kept(&after[..start]).collect();
        changes.extend(Self::middle_changes(
            &before[start..before.len() - end],
            &after[start..after.len() - end],
        ));
        changes.extend(kept(&after[after.len() - end..]));
        changes
    }

    fn middle_changes<'s, 't>(
        cut: &'s [Word<'t>],
        added: &'s [Word<'t>],
    ) -> Vec<(WordChange, &'s Word<'t>)> {
        let all_changed = || {
            cut.iter()
                .map(|word| (WordChange::Cut, word))
                .chain(added.iter().map(|word| (WordChange::Added, word)))
        };
        if cut.len().saturating_mul(added.len()) > MOST_WORD_PAIRS {
            return all_changed().collect();
        }
        let columns = added.len() + 1;
        let mut common = vec![0u32; (cut.len() + 1) * columns];
        for i in (0..cut.len()).rev() {
            for j in (0..added.len()).rev() {
                common[i * columns + j] = if cut[i].word == added[j].word {
                    common[(i + 1) * columns + j + 1] + 1
                } else {
                    common[(i + 1) * columns + j].max(common[i * columns + j + 1])
                };
            }
        }
        let mut changes = Vec::with_capacity(cut.len() + added.len());
        let (mut i, mut j) = (0, 0);
        while i < cut.len() && j < added.len() {
            if cut[i].word == added[j].word {
                changes.push((WordChange::Kept, &added[j]));
                i += 1;
                j += 1;
            } else if common[(i + 1) * columns + j] >= common[i * columns + j + 1] {
                changes.push((WordChange::Cut, &cut[i]));
                i += 1;
            } else {
                changes.push((WordChange::Added, &added[j]));
                j += 1;
            }
        }
        changes.extend(cut[i..].iter().map(|word| (WordChange::Cut, word)));
        changes.extend(added[j..].iter().map(|word| (WordChange::Added, word)));
        changes
    }

    fn push(runs: &mut Vec<WordRun>, change: WordChange, word: &Word<'_>) {
        match runs.last_mut() {
            Some(run) if run.change == change => {
                run.words.push_str(&run.space_after);
                run.words.push_str(word.word);
                run.space_after = word.space_after.to_string();
            }
            _ => runs.push(WordRun {
                change,
                words: word.word.to_string(),
                space_after: word.space_after.to_string(),
            }),
        }
    }

    /// A cut run keeps no paragraph break of the old text when another run follows it,
    /// and adjacent runs need at least one space where the old text had none.
    fn space_between(runs: &mut [WordRun]) {
        let count = runs.len();
        for run in runs.iter_mut().take(count.saturating_sub(1)) {
            if run.change == WordChange::Cut || run.space_after.is_empty() {
                run.space_after = " ".to_string();
            }
        }
    }
}
