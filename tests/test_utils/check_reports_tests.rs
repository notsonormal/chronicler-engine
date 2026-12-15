use std::time::Duration;

use super::check_reports::format_timings_line;

#[test]
fn timings_line_prints_each_check_name_duration_and_status() {
    let reports = [
        ("check_x", Duration::from_millis(902), true),
        ("check_y", Duration::from_millis(500), false),
    ];

    assert_eq!(
        format_timings_line(&reports),
        "  timings: check_x 0.902 OK check_y 0.500 FAIL"
    );
}
