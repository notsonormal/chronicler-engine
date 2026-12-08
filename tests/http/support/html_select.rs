use super::http_assertions::attribute_value;

#[derive(Debug, Clone)]
pub struct OptionTag {
    pub value: String,
    pub label: String,
    pub tag: String,
}

impl OptionTag {
    pub fn selected(&self) -> bool {
        self.tag.contains(" selected")
    }

    pub fn hidden(&self) -> bool {
        self.tag.contains(" hidden")
    }

    pub fn modes(&self) -> Vec<String> {
        attribute_value(&self.tag, "data-modes")
            .unwrap_or_default()
            .split_whitespace()
            .map(str::to_string)
            .collect()
    }
}

/// The value of the one option the select shows as chosen.
pub fn selected_value(html: &str, select_id: &str) -> String {
    let options = options_of_select(html, select_id);
    let selected: Vec<_> = options.iter().filter(|option| option.selected()).collect();
    assert_eq!(
        selected.len(),
        1,
        "{select_id} selects one option: {options:?}"
    );
    selected[0].value.clone()
}

/// The value the client shows as chosen: the option the markup marks selected, or the first
/// option when it marks none, which is the one a browser shows.
pub fn chosen_value(html: &str, select_id: &str) -> String {
    let options = options_of_select(html, select_id);
    let selected: Vec<_> = options.iter().filter(|option| option.selected()).collect();
    match selected.len() {
        0 => options
            .first()
            .unwrap_or_else(|| panic!("{select_id} has an option: {options:?}"))
            .value
            .clone(),
        1 => selected[0].value.clone(),
        many => panic!("{select_id} marks {many} options selected: {options:?}"),
    }
}

pub fn options_of_select(html: &str, select_id: &str) -> Vec<OptionTag> {
    let start = html
        .find(&format!(r#"id="{select_id}""#))
        .unwrap_or_else(|| panic!("the select {select_id} must render: {html}"));
    let select = &html[start..];
    let select = &select[..select.find("</select>").expect("the select closes")];
    select
        .split("<option ")
        .skip(1)
        .map(|option| {
            let (attributes, rest) = option.split_once('>').expect("the option tag closes");
            let tag = format!("<option {attributes}>");
            let label = rest.split_once("</option>").expect("the option closes").0;
            OptionTag {
                value: attribute_value(&tag, "value").expect("the option has a value"),
                label: label.to_string(),
                tag,
            }
        })
        .collect()
}
