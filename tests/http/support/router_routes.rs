use std::collections::BTreeSet;

const ROUTER_SOURCE: &str = include_str!("../../../src/adapters/driving/http/builders/router.rs");

pub fn router_routes_of_method(method_prefix: &str) -> BTreeSet<String> {
    ROUTER_SOURCE
        .split(".route(")
        .skip(1)
        .filter_map(|call| {
            let mut parts = call.splitn(3, '"');
            parts.next()?;
            let path = parts.next()?;
            let rest = parts.next()?.trim_start_matches(',').trim_start();
            rest.starts_with(method_prefix).then(|| path.to_string())
        })
        .collect()
}

pub fn is_dialog_get_route(path: &str) -> bool {
    path.starts_with("/fragment/") || path == "/worlds/:key/edit"
}
