//! Lightweight preset metadata and URL helpers for Text in Image (https://textinimage.com/).

pub const HOMEPAGE_URL: &str = "https://textinimage.com/";

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub struct Preset {
    pub id: &'static str,
    pub ratio_or_scale: &'static str,
    pub description: &'static str,
}

const PRESETS: &[Preset] = &[
    Preset { id: "caption-top-strip", ratio_or_scale: "4:5", description: "add white header strip above photo with centered bold sans-serif caption" },
    Preset { id: "speech-bubble", ratio_or_scale: "1:1", description: "rounded comic dialogue bubble with dynamic tail anchor toward subject" },
    Preset { id: "dseg7-datestamp", ratio_or_scale: "3:2", description: "retro 90s digital camera orange 7-segment date stamp in bottom-right safe zone" },
    Preset { id: "circle-badge", ratio_or_scale: "1:1", description: "polar arc glyph placement around outer radius with balanced kerning" },
    Preset { id: "quote-overlay", ratio_or_scale: "4:5", description: "high-contrast quote typography with round-join outline and soft drop shadow" },
];

pub fn list_presets() -> &'static [Preset] {
    PRESETS
}

pub fn get_preset(id: &str) -> Option<Preset> {
    let needle = id.trim().to_ascii_lowercase();
    PRESETS.iter().copied().find(|p| p.id == needle)
}

pub fn build_workflow_url(path: &str) -> String {
    let clean = path.trim().trim_start_matches('/');
    if clean.is_empty() {
        return HOMEPAGE_URL.to_string();
    }
    format!("{}/{}", HOMEPAGE_URL.trim_end_matches('/'), clean)
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn test_presets() {
        assert!(list_presets().len() >= 5);
        assert_eq!(get_preset("caption-top-strip").unwrap().id, "caption-top-strip");
        assert_eq!(build_workflow_url(""), HOMEPAGE_URL);
    }
}
