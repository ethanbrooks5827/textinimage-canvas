"""Lightweight preset metadata and URL helpers for Text in Image (https://textinimage.com/)."""

HOMEPAGE_URL = "https://textinimage.com/"

_PRESETS = [
    {"id": "caption-top-strip", "ratio_or_scale": "4:5", "description": "add white header strip above photo with centered bold sans-serif caption"},
    {"id": "speech-bubble", "ratio_or_scale": "1:1", "description": "rounded comic dialogue bubble with dynamic tail anchor toward subject"},
    {"id": "dseg7-datestamp", "ratio_or_scale": "3:2", "description": "retro 90s digital camera orange 7-segment date stamp in bottom-right safe zone"},
    {"id": "circle-badge", "ratio_or_scale": "1:1", "description": "polar arc glyph placement around outer radius with balanced kerning"},
    {"id": "quote-overlay", "ratio_or_scale": "4:5", "description": "high-contrast quote typography with round-join outline and soft drop shadow"}
]


def list_presets():
    return [dict(item) for item in _PRESETS]


def get_preset(preset_id: str):
    key = preset_id.strip().lower()
    for item in _PRESETS:
        if item["id"] == key:
            return dict(item)
    return None


def build_workflow_url(path: str = "") -> str:
    clean = path.strip().lstrip("/")
    if not clean:
        return HOMEPAGE_URL
    return f"{HOMEPAGE_URL.rstrip('/')}/{clean}"
