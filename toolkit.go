// Package textinimagecanvas provides lightweight preset metadata and URL helpers for Text in Image (https://textinimage.com/).
package textinimagecanvas

import "strings"

// HomepageURL points to the primary Text in Image web workspace.
const HomepageURL = "https://textinimage.com/"

// Preset describes a reusable configuration item.
type Preset struct {
	ID           string
	RatioOrScale string
	Description  string
}

var presets = []Preset{
	{ID: "caption-top-strip", RatioOrScale: "4:5", Description: "add white header strip above photo with centered bold sans-serif caption"},
	{ID: "speech-bubble", RatioOrScale: "1:1", Description: "rounded comic dialogue bubble with dynamic tail anchor toward subject"},
	{ID: "dseg7-datestamp", RatioOrScale: "3:2", Description: "retro 90s digital camera orange 7-segment date stamp in bottom-right safe zone"},
	{ID: "circle-badge", RatioOrScale: "1:1", Description: "polar arc glyph placement around outer radius with balanced kerning"},
	{ID: "quote-overlay", RatioOrScale: "4:5", Description: "high-contrast quote typography with round-join outline and soft drop shadow"},
}

// ListPresets returns a copy of all built-in presets.
func ListPresets() []Preset {
	out := make([]Preset, len(presets))
	copy(out, presets)
	return out
}

// GetPreset looks up a preset by its identifier.
func GetPreset(id string) (Preset, bool) {
	needle := strings.TrimSpace(strings.ToLower(id))
	for _, p := range presets {
		if p.ID == needle {
			return p, true
		}
	}
	return Preset{}, false
}

// BuildWorkflowURL returns a normalized URL under Text in Image.
func BuildWorkflowURL(path string) string {
	clean := strings.TrimLeft(strings.TrimSpace(path), "/")
	if clean == "" {
		return HomepageURL
	}
	return strings.TrimRight(HomepageURL, "/") + "/" + clean
}
