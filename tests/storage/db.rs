use chronicler_engine::adapters::driven::storage::db::DbPool;
use rusqlite::Connection;

#[test]
fn file_backed_pool_opens_in_wal_and_allows_a_reader_during_a_write_transaction() {
    let dir = tempfile::tempdir().expect("temp folder for the database");
    let path = dir.path().join("wal.db");
    let path = path.to_str().expect("UTF-8 database path");
    let pool = DbPool::new(path).expect("the file-backed database opens");

    let mode: String = pool
        .conn()
        .query_row("PRAGMA journal_mode", [], |row| row.get(0))
        .expect("the journal mode reads");
    assert_eq!(mode, "wal", "the file-backed database opens in WAL mode");

    pool.conn()
        .execute_batch(
            "CREATE TABLE writer_probe (value TEXT);
             INSERT INTO writer_probe VALUES ('committed');",
        )
        .expect("the baseline row commits");
    let writer = pool.conn();
    writer
        .execute_batch("BEGIN EXCLUSIVE; INSERT INTO writer_probe VALUES ('pending');")
        .expect("the write transaction opens");

    let reader = Connection::open(path).expect("the second connection opens");
    let seen: i64 = reader
        .query_row("SELECT COUNT(*) FROM writer_probe", [], |row| row.get(0))
        .expect("the reader reads while the write transaction is open");
    assert_eq!(
        seen, 1,
        "the reader sees the committed row and not the uncommitted write"
    );

    writer
        .execute_batch("ROLLBACK")
        .expect("the write rolls back");
}
