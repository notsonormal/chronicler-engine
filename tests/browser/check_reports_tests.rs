use std::time::Duration;

use super::*;

#[test]
fn timings_line_prints_each_check_name_duration_and_status() {
    let reports = [
        CheckReport {
            name: "check_x".to_string(),
            duration: Duration::from_millis(902),
            passed: true,
            failure_notes: Vec::new(),
        },
        CheckReport {
            name: "check_y".to_string(),
            duration: Duration::from_millis(500),
            passed: false,
            failure_notes: Vec::new(),
        },
    ];

    assert_eq!(
        format_timings_line(&reports),
        "  timings: check_x 0.902 OK check_y 0.500 FAIL"
    );
}
