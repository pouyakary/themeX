package obsidian

import (
	"strings"
	"testing"

	"themex/internal/adapter"
	"themex/internal/encoding"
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
	for _, c := range []struct {
		name    string
		variant map[string]any
		want    string
	}{
		{"a key that is not a CSS variable", map[string]any{"native": map[string]any{"tag-color": "#ABCDEF"}}, "expected a CSS variable"},
		{"a keyword of VS Code", map[string]any{"native": map[string]any{"--tag-color": "default"}}, `"default" is not a hex color`},
		{"a label", map[string]any{"label": "Label"}, `unknown key "label"`},
	} {
		if _, err := build(c.variant); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: got error %v, want one with %q", c.name, err, c.want)
		}
	}
}

func TestTextFollowsRules(t *testing.T) {
	palette := func(rules ...themex.Rule) string {
		v := themex.Definition{
			Mode:   themex.Dark,
			Colors: map[string]string{"red": "#FF0000", "orange": "#FFA500", "green": "#00FF00", "blue": "#0000FF"},
			Editor: themex.Editor{Foreground: "#EEEEEE"},
			Rules:  rules,
		}.Resolve()
		return string(encoding.CSS{Rules: []encoding.CSSRule{buildPalette(&v)}}.Encode())
	}
	check := func(css string, want map[variable]string) {
		t.Helper()
		for name, color := range want {
			if line := string(name) + ": " + color + ";"; !strings.Contains(css, line) {
				t.Errorf("no %q in:\n%s", line, css)
			}
		}
	}

	// A rule for strings in code says nothing about links or inline code.
	check(palette(themex.Rule{Scope: "string", Color: "#123456"}), map[variable]string{
		heading: "#eeeeee", bold: "#eeeeee", italic: "#eeeeee", link: "#0000ff", inlineCode: "#eeeeee",
	})
	check(palette(
		themex.Rule{Scope: "markup.heading", Color: "#111111"},
		themex.Rule{Scope: "markup.bold", Color: "#222222"},
		themex.Rule{Scope: "markup.italic", Color: "#333333"},
		themex.Rule{Scope: "markup.underline.link", Color: "#444444"},
		themex.Rule{Scope: "markup.inline.raw", Color: "#555555"},
		themex.Rule{Scope: "markup.fenced_code", Color: "#666666"},
	), map[variable]string{
		heading: "#111111", bold: "#222222", italic: "#333333", link: "#444444", inlineCode: "#555555",
	})
	check(palette(themex.Rule{Scope: "markup.fenced_code", Color: "#666666"}), map[variable]string{inlineCode: "#666666"})
}
