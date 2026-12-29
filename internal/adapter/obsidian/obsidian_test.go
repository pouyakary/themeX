package obsidian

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
	build := func(variant map[string]any) (string, error) {
		theme.Overlay = adapter.Overlay{Variants: map[string]map[string]any{"Dark": variant}}
		result, err := Adapter{}.Build(&theme)
		if err != nil {
			return "", err
		}
		return string(result.Files[0].Data), nil
	}

	css, err := build(map[string]any{"native": map[string]any{"--tag-color": "#ABCDEF"}})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(css, ".theme-dark {\n  --tag-color: #abcdef;\n}\n") {
		t.Errorf("the overlay does not come last:\n%s", css[len(css)-200:])
	}
	for name, variant := range map[string]map[string]any{
		"a key that is not a CSS variable": {"native": map[string]any{"tag-color": "#ABCDEF"}},
		"a keyword of VS Code":             {"native": map[string]any{"--tag-color": "default"}},
		"a label":                          {"label": "Label"},
	} {
		if _, err := build(variant); err == nil {
			t.Errorf("accepted %s", name)
		}
	}
}
