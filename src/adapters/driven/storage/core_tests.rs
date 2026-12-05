use crate::adapters::driven::storage::{Storage, StorageCall, TestOverride};

#[test]
fn test_clear_restores_operation() {
    let (storage, handle) = Storage::new_in_memory().with_test_failures();

    handle.set(
        StorageCall::GetGame,
        TestOverride::internal("simulated failure"),
    );
    handle.clear(StorageCall::GetGame);

    let result = storage.get_game(0);
    assert!(result.is_ok());
}

#[test]
fn test_clear_all_removes_all_overrides() {
    let (storage, handle) = Storage::new_in_memory().with_test_failures();

    handle.set(StorageCall::GetGame, TestOverride::internal("fail1"));
    handle.set(StorageCall::ListGames, TestOverride::config("fail2"));

    handle.clear_all();

    assert!(storage.get_game(0).is_ok());
    assert!(storage.list_games().is_ok());
}
