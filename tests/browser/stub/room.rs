use super::support::{after_settle, eval_string, start_current, StubRunner};
use super::*;

const EXERCISE_ROOM_DIALOG: &str = concat!(
    "async () => {",
    after_settle!(),
    r#"
    const btn = document.querySelector('#story-log .room-btn');
    if (!btn) return 'no Room button on the last Message';
    await afterSettle(() => btn.click());
    const select = document.getElementById('room-select');
    const description = document.getElementById('room-select-description');
    const newFields = document.getElementById('room-new-fields');
    const nameInput = document.getElementById('room-new-name');
    if (!select || !description || !newFields || !nameInput) {
        return 'Room dialog fields missing';
    }
    if (description.textContent.trim() !== 'Warm hearth and oak benches.') {
        return 'initial description mismatch: ' + description.textContent;
    }
    if (!newFields.hidden) return 'new-Room fields should start hidden';

    select.value = 'library';
    select.dispatchEvent(new Event('change', { bubbles: true }));
    if (description.textContent.trim() !== 'Tall mahogany shelves and quiet lamplight.') {
        return 'second Room description mismatch: ' + description.textContent;
    }
    if (!newFields.hidden) return 'new-Room fields should stay hidden for an existing Room';

    select.value = '__new__';
    select.dispatchEvent(new Event('change', { bubbles: true }));
    if (!description.hidden) return 'description preview should hide for a new Room';
    if (newFields.hidden) return 'new-Room fields should show for Create a new Room';
    if (!nameInput.required) return 'Room name should be required when creating a new Room';
    if (document.activeElement !== nameInput) return 'Room name should be focused';

    select.value = 'tavern';
    select.dispatchEvent(new Event('change', { bubbles: true }));
    if (!newFields.hidden) return 'new-Room fields should hide when switching back';
    if (nameInput.required) return 'Room name should no longer be required';
    if (description.hidden || description.textContent.trim() !== 'Warm hearth and oak benches.') {
        return 'first Room description did not return: ' + description.textContent;
    }
    return '';
}"#
);

// [docs/specs/browser_room.md] SCENARIO: 50.1
async fn check_room_dialog_previews_descriptions_and_toggles_new_room_fields(
    page: playwright_rs::Page,
    _stub: StubServer,
) {
    start_current(&page).await;
    let error = eval_string(&page, EXERCISE_ROOM_DIALOG).await;
    assert!(error.is_empty(), "{error}");
}

pub(super) async fn run_checks(runner: &mut StubRunner) {
    runner
        .run(
            StubActionOutcome::Pending,
            check_room_dialog_previews_descriptions_and_toggles_new_room_fields,
        )
        .await;
}
