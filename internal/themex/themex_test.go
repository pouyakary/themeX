package themex

import "testing"

func TestResolve(t *testing.T) {
	d := Definition{
		Mode:   Dark,
		Colors: map[string]string{"red": "ff0000", "orange": "#FFA500"},
		Editor: Editor{Background: "111111", Foreground: "EEEEEE", Caret: ".rde", Selection: "33333380"},
		Rules:  []Rule{{Name: "No scope", Color: ".red"}, {Name: "Good", Scope: "a", Color: ".red"}},
	}
	d.Interface.Window.Raised = ".red"
	d.Interface.Window.Text = ".orange"
	v := d.Resolve()

	for name, want := range map[ColorName]string{
		Red:                 "#FF0000",
		Blue:                "#FFFFFF", // not defined
		Caret:               "#FFFFFF", // not a color
		WindowBackground:    "#111111", // from the editor
		WindowRaised:        "#FF0000",
		StatusBarBackground: "#111111", // from the window, which takes it from the editor
		HighlightBackground: "#33333380",
		NavigationFolder:    "#FFA500", // from the window text
		NavigationActiveTab: "#EEEEEE", // from the editor
	} {
		if v.Palette[name].String() != want {
			t.Errorf("%s: got %q, want %q", name, v.Palette[name], want)
		}
	}
	for name, want := range map[ColorName]bool{Blue: true, Caret: true, Red: false, WindowBackground: false} {
		if v.Missing[name] != want {
			t.Errorf("%s: missing is %v", name, v.Missing[name])
		}
	}
	if v.Editor[LineHighlight].IsSet() || v.Editor[Caret] != white {
		t.Errorf("editor: %+v", v.Editor)
	}
	if len(v.Rules) != 1 || v.Rules[0].Color != (Color{0xFF, 0, 0, 0xFF, 6}) {
		t.Errorf("rules: %+v", v.Rules)
	}
	if d.Rules[1].Color != ".red" {
		t.Error("the definition was changed")
	}
	if color, ok := v.Color(".red"); !ok || color.String() != "#FF0000" {
		t.Errorf("Color: %q, %v", color, ok)
	}
}

func TestFallbackContrastsWithMode(t *testing.T) {
	for _, c := range []struct {
		mode, want Mode
		fallback   Color
	}{{Light, Light, black}, {Dark, Dark, white}, {"", Dark, white}} {
		if v := (Definition{Mode: c.mode}).Resolve(); v.Mode != c.want || v.Palette[Blue] != c.fallback {
			t.Errorf("mode %q: got mode %q, fallback %q", c.mode, v.Mode, v.Palette[Blue])
		}
	}
}

func TestScopeColor(t *testing.T) {
	specific, general, first, last := Color{R: 1}, Color{R: 2}, Color{R: 3}, Color{R: 4}
	v := Variant{Rules: []ResolvedRule{
		{Rule{Scope: "string, keyword.control"}, specific},
		{Rule{Scope: "keyword"}, general},
		{Rule{Scopes: []string{"entity", "constant"}}, first},
		{Rule{Scope: "constant"}, last},
	}}
	for scope, want := range map[string]Color{
		"keyword.control.flow": specific,
		"keyword.operator":     general,
		"keywords":             {},
		"string":               specific,
		"entity.name":          first,
		"constant.numeric":     last,
		"comment":              {},
	} {
		if got := v.ScopeColor(scope); got != want {
			t.Errorf("%s: got %v, want %v", scope, got, want)
		}
	}
}

func TestParseColor(t *testing.T) {
	for value, want := range map[string]string{
		"61afef": "#61AFEF", " #61AFEF ": "#61AFEF", "#61AFEFFF": "#61AFEFFF", "01020304": "#01020304",
		"": "", "#": "", "12345": "", "#1234567": "", "12345G": "", "##123456": "", "1234": "",
	} {
		color, ok := ParseColor(value)
		if color.String() != want || ok != (want != "") || color.IsSet() != ok {
			t.Errorf("%q: got %q, %v", value, color, ok)
		}
	}
}

func TestHSL(t *testing.T) {
	for value, want := range map[string][3]int{
		"#61AFEF": {207, 82, 66},
		"#FF0000": {0, 100, 50},
		"#00FF00": {120, 100, 50},
		"#FF00FF": {300, 100, 50}, // between blue and red
		"#808080": {0, 0, 50},
	} {
		color, _ := ParseColor(value)
		if h, s, l := color.HSL(); [3]int{h, s, l} != want {
			t.Errorf("%s: got %d, %d, %d, want %v", value, h, s, l, want)
		}
	}
}
