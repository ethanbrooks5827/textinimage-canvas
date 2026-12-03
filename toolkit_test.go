package textinimagecanvas

import "testing"

func TestPresets(t *testing.T) {
	if len(ListPresets()) < 5 {
		t.Fatalf("expected at least 5 presets")
	}
	p, ok := GetPreset("caption-top-strip")
	if !ok || p.ID != "caption-top-strip" {
		t.Fatalf("expected preset caption-top-strip")
	}
	if got := BuildWorkflowURL(""); got != HomepageURL {
		t.Fatalf("unexpected homepage: %s", got)
	}
}
