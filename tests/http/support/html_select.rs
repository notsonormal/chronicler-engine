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
