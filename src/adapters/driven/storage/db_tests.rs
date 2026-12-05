use crate::adapters::driven::storage::db::DbPool;

#[test]
fn test_db_v14_drops_starting_room_id_column() {
    let pool = DbPool::new(":memory:").unwrap();
    let conn = pool.conn();
    let count: i64 = conn
        .query_row(
            "SELECT COUNT(*) FROM pragma_table_info('worlds') WHERE name='starting_room_id'",
            [],
            |row| row.get(0),
        )
        .unwrap();
    assert_eq!(
        count, 0,
        "worlds.starting_room_id column must be dropped in v14"
    );
}

#[test]
fn test_db_message_swipes_flat_input_columns() {
    let pool = DbPool::new(":memory:").unwrap();
    let conn = pool.conn();
    let count: i64 = conn
        .query_row(
            "SELECT COUNT(*) FROM pragma_table_info('message_swipes') WHERE name IN ('impersonated', 'guide_text', 'impersonate_direction')",
            [],
            |row| row.get(0),
        )
        .unwrap();
    assert_eq!(
        count, 3,
        "message_swipes must carry the flattened input columns after v22"
    );
    let merged: i64 = conn
        .query_row(
            "SELECT COUNT(*) FROM pragma_table_info('message_swipes') WHERE name='steering_instruction'",
            [],
            |row| row.get(0),
        )
        .unwrap();
    assert_eq!(
        merged, 0,
        "message_swipes.steering_instruction must be split by the v26 migration"
    );
    let replay: i64 = conn
        .query_row(
            "SELECT COUNT(*) FROM pragma_table_info('message_swipes') WHERE name='replay'",
            [],
            |row| row.get(0),
        )
        .unwrap();
    assert_eq!(
        replay, 0,
        "message_swipes.replay must be dropped by the v22 migration"
    );
}
