use scraper::{ElementRef, Html, Selector};

pub fn parse_document(html: &str) -> Html {
    Html::parse_document(html)
}

pub fn parse_fragment(html: &str) -> Html {
    Html::parse_fragment(html)
}

pub fn selector(css: &str) -> Selector {
    Selector::parse(css).unwrap_or_else(|error| panic!("invalid CSS selector `{css}`: {error}"))
}

pub fn select_all<'a>(html: &'a Html, css: &str) -> Vec<ElementRef<'a>> {
    let parsed = selector(css);
    html.select(&parsed).collect()
}

pub fn direct_children_matching<'a>(parent: ElementRef<'a>, css: &str) -> Vec<ElementRef<'a>> {
    let child_selector = selector(css);
    parent
        .children()
        .filter_map(ElementRef::wrap)
        .filter(|child| child_selector.matches(child))
        .collect()
}

pub fn parent_element(element: ElementRef<'_>) -> Option<ElementRef<'_>> {
    element.parent().and_then(ElementRef::wrap)
}

pub fn element_label(element: ElementRef<'_>) -> String {
    let tag = element.value().name();
    let suffix = element
        .attr("id")
        .filter(|id| !id.is_empty())
        .map(|id| format!("#{id}"))
        .or_else(|| {
            element
                .attr("class")
                .filter(|class| !class.trim().is_empty())
                .map(|class| {
                    format!(
                        ".{}",
                        class.split_whitespace().collect::<Vec<_>>().join(".")
                    )
                })
        })
        .unwrap_or_default();
    format!("<{tag}{suffix}>")
}

pub fn element_text(element: ElementRef<'_>) -> String {
    element.text().collect::<String>().trim().to_string()
}
