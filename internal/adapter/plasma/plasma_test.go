package plasma

import (
	"strings"
	"testing"

	"themex/internal/adapter"
	"themex/internal/themex"
)

func TestOverlay(t *testing.T) {
	theme := adapter.Theme{
		Metadata: adapter.Metadata{Title: "Test"},
		Variants: []adapter.Variant{{Variant: themex.Definition{Name: "Dark", Mode: themex.Dark}.Resolve()}},
	}
	build := func(shared map[string]any) (string, error) {
		theme.Overlay = adapter.Overlay{Shared: shared}
		result, err := Adapter{}.Build(&theme)
		if err != nil {
			return "", err
		}
		return string(result.Files[0].Data), nil
	}
	native := func(key string) map[string]any {
		return map[string]any{"native": map[string]any{key: "#010203"}}
	}

	for _, key := range []string{"Colors:View/DecorationFocus", "Colors:Header][Inactive/ForegroundLink", "WM/activeBlend"} {
		colors, err := build(native(key))
		if err != nil {
			t.Fatal(err)
		}
		if strings.Count(colors, "=1,2,3\n") != 1 {
			t.Errorf("%s was not applied once", key)
		}
	}
	if _, err := build(native("Colors:View/Typo")); err == nil {
		t.Error("an unknown key was accepted")
	}
	if _, err := build(map[string]any{"manifest": map[string]any{"a": "b"}}); err == nil {
		t.Error("a manifest was accepted")
	}
}
