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

	for _, c := range []struct{ group, key string }{
		{"Colors:View", "DecorationFocus"},
		{"Colors:Header][Inactive", "ForegroundLink"},
		{"WM", "activeBlend"},
	} {
		colors, err := build(native(c.group + "/" + c.key))
		if err != nil {
			t.Fatal(err)
		}
		_, group, _ := strings.Cut(colors, "["+c.group+"]\n")
		group, _, _ = strings.Cut(group, "\n[")
		if !strings.Contains(group, c.key+"=1,2,3\n") {
			t.Errorf("%s is not set in [%s]:\n%s", c.key, c.group, group)
		}
		if strings.Count(colors, "=1,2,3\n") != 1 {
			t.Errorf("%s/%s also changed other colors", c.group, c.key)
		}
	}
	for want, overlay := range map[string]map[string]any{
		"expected Group/Key":     native("Colors:View/Typo"),
		`unknown key "manifest"`: {"manifest": map[string]any{"a": "b"}},
	} {
		if _, err := build(overlay); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("got error %v, want one with %q", err, want)
		}
	}
}
