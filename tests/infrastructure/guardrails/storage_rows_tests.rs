use crate::storage_rows::{
    check_stored_json_is_read_by_json_column, check_test_support_writes_through_storage,
};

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

#[test]
fn test_check_test_support_rejects_a_raw_sql_game_write() {
    let source = "fn seed() {\n    conn.execute(\"insert into games (id) values (1)\", []);\n}\n";
    let violations = check_test_support_writes_through_storage("test_support/fixtures.rs", source);
    assert_eq!(violations.len(), 1, "{violations:?}");
    assert_eq!(violations[0].line, 2);
}

#[test]
fn test_check_test_support_rejects_the_database_pool_and_connection() {
    for line in [
        "fn seed(pool: &DbPool) { pool.conn().execute(sql, []); }",
        "fn seed() { storage.with_conn(call, |conn| write(conn)); }",
        "fn seed() { storage.with_conn_and_writes(call, |conn, _| write(conn)); }",
        "fn seed() { Tx::write_game_row(conn, request); }",
    ] {
        let violations =
            check_test_support_writes_through_storage("test_support/fixtures.rs", line);
        assert_eq!(violations.len(), 1, "{line}: {violations:?}");
    }
}

#[test]
fn test_check_test_support_accepts_a_read_only_query_helper() {
    let source = "pub fn test_row_count(storage: &Storage, id: u64) -> i64 {\n    storage\n        .with_connection(|conn| {\n            conn.query_row(\n                \"SELECT COUNT(*) FROM games WHERE id = ?1\",\n                rusqlite::params![id as i64],\n                |row| row.get(0),\n            )\n        })\n        .expect(\"the row count reads\")\n}\n";
    assert!(
        check_test_support_writes_through_storage("test_support/fixtures.rs", source).is_empty()
    );
}

#[test]
fn test_check_test_support_rejects_a_write_through_the_read_helper() {
    let source = "fn seed() {\n    storage.with_connection(|conn| {\n        conn.execute(\"INSERT INTO games (id) VALUES (1)\", rusqlite::params![])\n    });\n}\n";
    let violations = check_test_support_writes_through_storage("test_support/fixtures.rs", source);
    assert_eq!(violations.len(), 1, "{violations:?}");
    assert!(
        violations[0].message.contains("insert into"),
        "{violations:?}"
    );
    assert_eq!(violations[0].line, 3);
}

#[test]
fn test_check_test_support_skips_comments_and_accepts_writes_through_a_transaction() {
    let source = "// INSERT INTO games is what production does\nfn seed() {\n    storage.transaction_new_game(&game, token, |id, _tx| Ok(id));\n}\n";
    assert!(
        check_test_support_writes_through_storage("test_support/fixtures.rs", source).is_empty()
    );
}
