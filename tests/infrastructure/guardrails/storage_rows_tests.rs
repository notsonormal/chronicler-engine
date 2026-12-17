use crate::storage_rows::check_stored_json_is_read_by_json_column;

#[test]
fn test_check_stored_json_rejects_a_hand_parse_of_a_column() {
    let source = "fn read(json: &str) -> Foo {\n    serde_json::from_str(json).unwrap()\n}\n";
    let violations =
        check_stored_json_is_read_by_json_column("adapters/driven/storage/worlds.rs", source);
    assert_eq!(violations.len(), 1, "{violations:?}");
    assert_eq!(violations[0].line, 2);
}

#[test]
fn test_check_stored_json_accepts_a_json_column_read() {
    let source = "let map: Json<MapDef> = row.get(2)?;\nlet text = serde_json::to_string(&map)?;\n";
    assert!(
        check_stored_json_is_read_by_json_column("adapters/driven/storage/worlds.rs", source)
            .is_empty()
    );
}

#[test]
fn test_check_stored_json_lets_a_migration_read_its_old_shape() {
    let source = "let old: Value = serde_json::from_str(&stored)?;\n";
    assert!(
        check_stored_json_is_read_by_json_column(
            "adapters/driven/storage/utils/options_mode_split_migration.rs",
            source
        )
        .is_empty()
    );
}

#[test]
fn test_check_stored_json_rejects_every_serde_json_reader() {
    for reader in ["from_value", "from_slice", "from_reader"] {
        let source = format!("let value = serde_json::{reader}(input)?;\n");
        let violations =
            check_stored_json_is_read_by_json_column("adapters/driven/storage/worlds.rs", &source);
        assert_eq!(violations.len(), 1, "{reader}: {violations:?}");
    }
}
