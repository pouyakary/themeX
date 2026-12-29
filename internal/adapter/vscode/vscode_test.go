package vscode

import (
	"encoding/json"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"

	"themex/internal/adapter"
	"themex/internal/themex"
)

func TestOverlay(t *testing.T) {
	background, _ := themex.ParseColor("#111111")
	foreground, _ := themex.ParseColor("#EEEEEE")
	theme := &adapter.Theme{
		Metadata: adapter.Metadata{Name: "test", Version: "1.0.0"},
		Variants: []adapter.Variant{{UUID: "uuid", Variant: themex.Variant{
			Name: "Dark", Mode: themex.Dark,
			Editor: themex.Palette{themex.Background: background, themex.Foreground: foreground},
		}}},
	}
	theme.Overlay = adapter.Overlay{
		Shared: map[string]any{
			"manifest": map[string]any{"version": "2.0.0", "contributes": map[string]any{"iconThemes": []any{"icons"}}},
		},
		Variants: map[string]map[string]any{"Dark": {"id": "id", "label": "Label", "native": map[string]any{
			"editor.background":         "#222222",
			"activityBar.border":        "#333333",
			"errorLens.errorBackground": "#444444",
		}}},
	}
	result, err := Adapter{}.Build(theme)
	if err != nil {
		t.Fatal(err)
	}

	var colors struct{ Colors map[string]string }
	if err := json.Unmarshal(result.Files[0].Data, &colors); err != nil {
		t.Fatal(err)
	}
	if colors.Colors["editor.background"] != "#222222" || colors.Colors["editor.foreground"] != "#EEEEEE" {
		t.Errorf("colors: %v", colors.Colors)
	}

	var manifest struct {
		Version     string
		Contributes struct {
			Themes     []themeContribution
			IconThemes []string
		}
	}
	if err := json.Unmarshal(result.Files[1].Data, &manifest); err != nil {
		t.Fatal(err)
	}
	if manifest.Version != "2.0.0" || len(manifest.Contributes.IconThemes) != 1 {
		t.Errorf("manifest: %+v", manifest)
	}
	if got := manifest.Contributes.Themes[0]; got.ID != "id" || got.Label != "Label" {
		t.Errorf("contribution: %+v", got)
	}

	if len(result.Warnings) != 1 || !strings.HasSuffix(result.Warnings[0], ":\nerrorLens: errorBackground") {
		t.Errorf("warnings: %q", result.Warnings)
	}
}

func TestGroupKeys(t *testing.T) {
	got := groupKeys([]string{"foreground", "foreground.a", "git.blame.text", "git.closed", "issues.open"})
	want := []string{"foreground", "foreground: a", "git: blame.text, closed", "issues: open"}
	if !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

func testVariant(name string) adapter.Variant {
	return adapter.Variant{Variant: themex.Definition{
		Name: name, Mode: themex.Dark,
		Colors: map[string]string{"blue": "0000FF", "green": "00FF00"},
		Editor: themex.Editor{Background: "101010"},
	}.Resolve()}
}

func buildColors(shared, dark map[string]any) ([]map[string]string, error) {
	result, err := Adapter{}.Build(&adapter.Theme{
		Variants: []adapter.Variant{testVariant("Dark"), testVariant("Other")},
		Overlay:  adapter.Overlay{Shared: shared, Variants: map[string]map[string]any{"Dark": dark}},
	})
	if err != nil {
		return nil, err
	}
	var colors []map[string]string
	for _, file := range result.Files[:2] {
		var theme struct{ Colors map[string]string }
		if err := json.Unmarshal(file.Data, &theme); err != nil {
			return nil, err
		}
		colors = append(colors, theme.Colors)
	}
	return colors, nil
}

func TestColorPrecedence(t *testing.T) {
	colors, err := buildColors(
		map[string]any{"vscode": map[string]any{
			"schema": rolesV1,
			"roles":  map[string]any{"accent": ".green", "sidebar": map[string]any{"text": "111111"}},
			"themes": []any{map[string]any{"name": "Dark", "roles": map[string]any{"sidebar": map[string]any{"text": "222222"}}}},
		}},
		map[string]any{"native": map[string]any{"focusBorder": "#123456", "sideBar.background": unset}})
	if err != nil {
		t.Fatal(err)
	}
	for key, want := range map[string][2]string{
		"textLink.foreground":    {"#00FF00", "#00FF00"}, // shared role
		"sideBar.foreground":     {"#222222", "#111111"}, // the role of a variant wins
		"focusBorder":            {"#123456", "#00FF00"}, // native wins over a role
		"editorInfo.foreground":  {"#0000FF", "#0000FF"}, // same palette color, other role
		"activityBar.background": {"#101010", "#101010"},
		"sideBar.background":     {"", "#101010"}, // unset
		"editorError.foreground": {"", ""},        // the theme has no red
	} {
		for i := range want {
			if colors[i][key] != want[i] {
				t.Errorf("variant %d, %s: got %q, want %q", i, key, colors[i][key], want[i])
			}
		}
	}
}

func TestOverlayErrors(t *testing.T) {
	roles := func(roles map[string]any) map[string]any {
		return map[string]any{"vscode": map[string]any{"schema": rolesV1, "roles": roles}}
	}
	for _, c := range []struct {
		name         string
		shared, dark map[string]any
		want         string
	}{
		{"unknown key", map[string]any{"nativ": nil}, nil, `unknown key "nativ"`},
		{"unknown key of a variant", nil, map[string]any{"lable": "L"}, `theme "Dark": unknown key "lable"`},
		{"label is not text", nil, map[string]any{"label": true}, `"label" must be text`},
		{"native color", map[string]any{"native": map[string]any{"a": ".rde"}}, nil, `native "a": ".rde"`},
		{"roles without schema", map[string]any{"vscode": map[string]any{}}, nil, "vscode: missing 'schema'"},
		{"unknown key in the section", map[string]any{"vscode": map[string]any{"schema": rolesV1, "role": nil}}, nil, `vscode: unknown key "role"`},
		{"unknown theme", map[string]any{"vscode": map[string]any{"schema": rolesV1, "themes": []any{map[string]any{"name": "Drak"}}}}, nil, `named "Drak"`},
		{"unknown role", roles(map[string]any{"acent": ".blue"}), nil, `unknown role "acent"`},
		{"role without its part", roles(map[string]any{"sidebar": ".blue"}), nil, `unknown role "sidebar"`},
		{"role color", roles(map[string]any{"accent": unset}), nil, `vscode role "accent"`},
	} {
		t.Run(c.name, func(t *testing.T) {
			if _, err := buildColors(c.shared, c.dark); err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("got error %v, want one with %q", err, c.want)
			}
		})
	}
}

func TestKnownColors(t *testing.T) {
	files, err := knownColorsFile.ReadDir("known_colors")
	if err != nil || len(files) != 1 {
		t.Errorf("want one list, got %v, %v", files, err)
	}
	for key, want := range map[string]bool{
		"focusBorder":        true,
		"sideBar.background": true,
		"sidebar.background": false,
		"sideBar-background": false,
	} {
		if isKnownColor(key) != want {
			t.Errorf("%s: known is %v", key, !want)
		}
	}
}

func TestDefaultKeys(t *testing.T) {
	seen := map[string]bool{}
	for _, d := range defaults {
		for _, key := range d.keys {
			if seen[key] {
				t.Errorf("%s has two defaults", key)
			}
			seen[key] = true
			// These come from the built-in Git extension, and are not in the list of
			// every release.
			if !isKnownColor(key) && !strings.HasPrefix(key, "gitDecoration.") {
				t.Errorf("%s is not a VS Code color", key)
			}
		}
	}
}

// The JSON schema is for editors and written by hand.
func TestRolesInSchema(t *testing.T) {
	data, err := os.ReadFile("../../../schemas/overlay.v1.json")
	if err != nil {
		t.Fatal(err)
	}
	type section struct {
		Properties map[string]any `json:"properties"`
	}
	var schema struct {
		Definitions struct {
			Roles struct {
				Properties map[string]section `json:"properties"`
				Patterns   map[string]any     `json:"patternProperties"`
			} `json:"roles"`
		} `json:"definitions"`
	}
	if err := json.Unmarshal(data, &schema); err != nil {
		t.Fatal(err)
	}

	var got, want []string
	for name, s := range schema.Definitions.Roles.Properties {
		if len(s.Properties) == 0 {
			got = append(got, name)
		}
		for key := range s.Properties {
			got = append(got, name+"."+key)
		}
	}
	for _, d := range defaults {
		if d.role != "" {
			want = append(want, d.role)
		}
	}
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("the schema has the roles %v, want %v", got, want)
	}
	for pattern := range schema.Definitions.Roles.Patterns {
		for _, role := range want {
			if strings.Contains(role, ".") && !regexp.MustCompile(pattern).MatchString(role) {
				t.Errorf("the schema does not accept %q as one key", role)
			}
		}
	}
}
