package config

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"themex/internal/adapter"
	"themex/internal/themex"
)

const lenientTheme = `
version: 1.0.0
author: A
description: D
themes:
  - name: Dark
    baseColor: dark
    colors:
      red: FF0000
      blue: 0000FF
    settings:
      background: "111111"
      foreground: EEEEEE
      caret: .red
  - name: Light
    baseColor: light
    colors:
      red: AA0000
      blue: 0000AA
    settings:
      background: FFFFFF
      foreground: "222222"
rules:
  - name: Keyword
    scope: keyword
    color: .red
`

const strictTheme = "schema: themex/theme/v1" + lenientTheme

// resolve runs a project made of the given files all the way to one target.
func resolve(t *testing.T, target string, files map[string]string) (*adapter.Theme, error) {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "test.themex")
	for name, content := range files {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	p, err := Load(dir, []string{"vscode", "obsidian"})
	if err != nil {
		return nil, err
	}
	if err := p.Check(); err != nil {
		return nil, err
	}
	return p.Target(target)
}

func equal(t *testing.T, what string, got any, want string) {
	t.Helper()
	if got := fmt.Sprint(got); got != want {
		t.Errorf("%s: got %q, want %q", what, got, want)
	}
}

func fails(t *testing.T, err error, want string) {
	t.Helper()
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("got error %v, want one with %q", err, want)
	}
}

func TestSchema(t *testing.T) {
	broken := []struct{ name, old, new, want string }{
		{"unknown key", "caret:", "carret:", `unknown key "themes[0].settings.carret"`},
		{"invalid color", "caret: .red", "caret: .rde", `"settings.caret": ".rde"`},
		{"invalid named color", "red: FF0000", "red: FF000", `"colors.red"`},
		{"invalid rule color", "color: .red", "color: .rde", `"rules[0].color"`},
		{"misspelled base", "baseColor: dark", "baseColor: drak", `"baseColor" must be light or dark`},
		{"wrong kind", "scope: keyword", "scope: yes", `"rules[0].scope" must be text`},
	}
	for _, c := range broken {
		t.Run(c.name, func(t *testing.T) {
			_, err := resolve(t, "vscode", map[string]string{"theme.yml": strings.Replace(strictTheme, c.old, c.new, 1)})
			fails(t, err, c.want)
			if _, err := resolve(t, "vscode", map[string]string{"theme.yml": strings.Replace(lenientTheme, c.old, c.new, 1)}); err != nil {
				t.Errorf("without schema: %v", err)
			}
		})
	}

	_, err := resolve(t, "vscode", map[string]string{"theme.yml": "schema: themex/theme/v9" + lenientTheme})
	fails(t, err, `unsupported schema "themex/theme/v9", expected "themex/theme/v1"`)
	if _, err := resolve(t, "vscode", map[string]string{"theme.yml": strictTheme}); err != nil {
		t.Error(err)
	}
}

func TestInvalidColorsFallBackWithoutSchema(t *testing.T) {
	s, err := resolve(t, "vscode", map[string]string{"theme.yml": strings.Replace(lenientTheme, "caret: .red", "caret: .rde", 1)})
	if err != nil {
		t.Fatal(err)
	}
	equal(t, "caret", s.Variants[0].Editor[themex.Caret], "#FFFFFF")
	equal(t, "unset caret", s.Variants[1].Editor[themex.Caret], "")
	equal(t, "unset caret in palette", s.Variants[1].Palette[themex.Caret], "#000000")
	if !s.Variants[1].Missing[themex.Caret] || s.Variants[1].Missing[themex.Red] {
		t.Errorf("missing: %v", s.Variants[1].Missing)
	}
}

func TestMisspelledBaseIsDarkWithoutSchema(t *testing.T) {
	for base, want := range map[string]string{"drak": "dark", "Light": "light"} {
		s, err := resolve(t, "vscode", map[string]string{"theme.yml": strings.Replace(lenientTheme, "baseColor: dark", "baseColor: "+base, 1)})
		if err != nil {
			t.Fatal(err)
		}
		equal(t, base, s.Variants[0].Mode, want)
	}
}

func TestEmptyValueDoesNotSwallowTheNextLines(t *testing.T) {
	theme := strings.Replace(strictTheme, "background: \"111111\"\n      foreground: EEEEEE\n      caret: .red",
		"caret:\n      background: \"111111\"\n      foreground: EEEEEE\n      comment:", 1)
	s, err := resolve(t, "vscode", map[string]string{"theme.yml": theme})
	if err != nil {
		t.Fatal(err)
	}
	equal(t, "background", s.Variants[0].Editor[themex.Background], "#111111")
	equal(t, "caret", s.Variants[0].Editor[themex.Caret], "")
	equal(t, "second theme", s.Variants[1].Name, "Light")
}

func TestOverlay(t *testing.T) {
	files := map[string]string{"theme.yml": lenientTheme, "overlays/vscode.yml": `
schema: themex/overlay/v1
description: Other
anything:
  a.b: .red
themes:
  - name: Dark
    baseColor: light
    mine: 1
    colors:
      red: FE0000
    settings:
      caret: ""
      foreground:
      selection: .blue
rules:
  - name: Extra
    scope: extra
    color: .blue
`}
	theme, err := resolve(t, "vscode", files)
	if err != nil {
		t.Fatal(err)
	}
	dark, light := theme.Variants[0], theme.Variants[1]
	equal(t, "top-level key", theme.Description, "Other")
	equal(t, "top-level key left alone", theme.Author, "A")
	equal(t, "key of a theme", dark.Mode, "light")
	equal(t, "color override reaches references", dark.Palette[themex.Red], "#FE0000")
	equal(t, "color left alone", dark.Palette[themex.Blue], "#0000FF")
	equal(t, "empty value unsets", dark.Editor[themex.Caret], "")
	equal(t, "key without a value", dark.Editor[themex.Foreground], "#EEEEEE")
	equal(t, "added setting", dark.Editor[themex.Selection], "#0000FF")
	equal(t, "setting left alone", dark.Editor[themex.Background], "#111111")
	equal(t, "other variant", light.Palette[themex.Red], "#AA0000")
	if len(dark.Rules) != 2 || dark.Rules[1].Name != "Extra" {
		t.Errorf("rules are not appended: %+v", dark.Rules)
	}

	// What is not part of theme.yml goes to the adapter as it is.
	want := adapter.Overlay{
		Shared:   map[string]any{"anything": map[string]any{"a.b": ".red"}},
		Variants: map[string]map[string]any{"Dark": {"mine": "1"}},
	}
	delete(theme.Overlay.Shared, "schema")
	if !reflect.DeepEqual(theme.Overlay, want) {
		t.Errorf("rest: got %v, want %v", theme.Overlay, want)
	}

	other, err := resolve(t, "obsidian", files)
	if err != nil {
		t.Fatal(err)
	}
	equal(t, "other target", other.Variants[0].Palette[themex.Red], "#FF0000")
	if len(other.Variants[0].Rules) != 1 || len(other.Overlay.Shared)+len(other.Overlay.Variants) != 0 {
		t.Error("the overlay reached another target")
	}
}

// theme.yml has no schema here, but overlays are strict all the same.
func TestOverlayErrors(t *testing.T) {
	const schema = "schema: themex/overlay/v1\n"
	for _, c := range []struct{ name, file, overlay, want string }{
		{"no schema", "vscode.yml", "native:\n  a: .red\n", "missing 'schema'"},
		{"wrong schema", "vscode.yml", "schema: themex/theme/v1\n", "unsupported schema"},
		{"unknown target", "vscdoe.yml", schema, "overlays/vscdoe.yml: expected"},
		{"unknown theme", "vscode.yml", schema + "themes:\n  - name: Drak\n", `named "Drak"`},
		{"themes is not a list", "vscode.yml", schema + "themes: Dark\n", `"themes" must be a list`},
		{"unknown setting", "vscode.yml", schema + "themes:\n  - name: Dark\n    settings:\n      carret: .red\n", `unknown key "themes[0].settings.carret"`},
		{"base", "vscode.yml", schema + "themes:\n  - name: Dark\n    baseColor: drak\n", `themes[0]: "baseColor" must be`},
		{"setting color", "vscode.yml", schema + "themes:\n  - name: Dark\n    settings:\n      caret: .rde\n", `themes[0]: "settings.caret": ".rde"`},
		{"required setting", "vscode.yml", schema + "themes:\n  - name: Dark\n    settings:\n      background: \"\"\n", "missing 'settings.background'"},
		{"rule without scope", "vscode.yml", schema + "rules:\n  - name: R\n    color: .red\n", "rules[0]: no scope"},
		{"rule color", "vscode.yml", schema + "rules:\n  - name: R\n    scope: s\n    color: .rde\n", `"rules[0].color"`},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, err := resolve(t, "vscode", map[string]string{"theme.yml": lenientTheme, "overlays/" + c.file: c.overlay})
			fails(t, err, c.want)
		})
	}
}

func TestProjectFileWins(t *testing.T) {
	theme, err := resolve(t, "vscode", map[string]string{
		"theme.yml":   strictTheme + "title: From theme\npublisher: P\n",
		"project.yml": "title: From project\nother: ignored\n",
	})
	if err != nil {
		t.Fatal(err)
	}
	equal(t, "title", theme.Title, "From project")
	equal(t, "publisher", theme.Publisher, "P")
}

func TestProjectFileErrors(t *testing.T) {
	_, err := resolve(t, "vscode", map[string]string{"theme.yml": lenientTheme, "project.yml": "title: T\npublisher"})
	fails(t, err, "parsing project.yml: line 2")
	if _, err := resolve(t, "vscode", map[string]string{"theme.yml": lenientTheme, "project.yml": "# nothing yet\n"}); err != nil {
		t.Errorf("empty project.yml: %v", err)
	}
}

func TestDuplicateThemeName(t *testing.T) {
	_, err := resolve(t, "vscode", map[string]string{"theme.yml": strings.Replace(lenientTheme, "name: Light", "name: Dark", 1)})
	fails(t, err, `theme 1: another theme is also named "Dark"`)
}
