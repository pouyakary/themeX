// Package vscode builds a Visual Studio Code extension.
package vscode

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strings"

	"themex/internal/adapter"
	"themex/internal/themex"
)

//go:generate go run gen_known_colors.go 1.151.1

// unset, in place of a native color, leaves the choice to VS Code.
const unset = "default"

// The oldest VS Code the extension can be installed in.
const minVersion = "1.60.0"

// ColorID is VS Code's own name for a color, such as sideBar.background.
type ColorID string

type Adapter struct{}

func (Adapter) Name() string { return "vscode" }

func (Adapter) About() string {
	return fmt.Sprintf("VS Code %s or later, color keys from %s", minVersion, knownColorsVersion)
}

type colorTheme struct {
	Schema      string                   `json:"$schema,omitempty"`
	Name        string                   `json:"name"`
	Type        themex.Mode              `json:"type"`
	Colors      map[ColorID]themex.Color `json:"colors"`
	TokenColors []tokenColor             `json:"tokenColors"`
}

type tokenColor struct {
	Name     string        `json:"name,omitempty"`
	Scope    any           `json:"scope,omitempty"`
	Settings tokenSettings `json:"settings"`
}

type tokenSettings struct {
	Foreground themex.Color `json:"foreground"`
	FontStyle  string       `json:"fontStyle,omitempty"`
}

type extensionManifest struct {
	Name        string            `json:"name"`
	DisplayName string            `json:"displayName"`
	Description string            `json:"description"`
	Version     string            `json:"version"`
	Publisher   string            `json:"publisher,omitempty"`
	Author      string            `json:"author,omitempty"`
	License     string            `json:"license,omitempty"`
	Repository  *repositoryRef    `json:"repository,omitempty"`
	Engines     map[string]string `json:"engines"`
	Categories  []string          `json:"categories"`
	Contributes contributes       `json:"contributes"`
}

type repositoryRef struct {
	Type string `json:"type"`
	URL  string `json:"url"`
}

type contributes struct {
	Themes []themeContribution `json:"themes"`
}

type themeContribution struct {
	ID      string `json:"id,omitempty"`
	Label   string `json:"label"`
	UITheme string `json:"uiTheme"`
	Path    string `json:"path"`
}

func (Adapter) Build(t *adapter.Theme) (adapter.Result, error) {
	o := t.Overlay
	var result adapter.Result
	var contributions []themeContribution
	unknown := map[string]bool{}

	if err := o.Only([]string{"native", "manifest", "vscode"}, []string{"id", "label", "native"}); err != nil {
		return result, err
	}
	allRoles, err := roles(t)
	if err != nil {
		return result, err
	}

	for i := range t.Variants {
		v := &t.Variants[i].Variant
		id, err := text(o, v.Name, "id")
		if err != nil {
			return result, err
		}
		label, err := text(o, v.Name, "label")
		if err != nil {
			return result, err
		}
		native, err := o.Native(v, unset)
		if err != nil {
			return result, err
		}

		theme := buildColorTheme(v)
		if err := addDefaults(theme.Colors, v, allRoles[v.Name]); err != nil {
			return result, fmt.Errorf("theme %q: %w", v.Name, err)
		}
		for key, color := range native {
			id := ColorID(key)
			if color.IsSet() {
				theme.Colors[id] = color
			} else {
				delete(theme.Colors, id)
			}
			if !isKnownColor(id) {
				unknown[key] = true
			}
		}

		file := fileName(v.Name) + "-color-theme.json"
		if err := result.AddJSON(file, theme); err != nil {
			return result, err
		}
		contributions = append(contributions, themeContribution{
			ID:      cmp.Or(id, t.Variants[i].UUID),
			Label:   cmp.Or(label, v.Name),
			UITheme: uiTheme(v),
			Path:    "./" + file,
		})
	}

	if len(unknown) > 0 {
		result.Warnings = append(result.Warnings, fmt.Sprintf(
			"VS Code %s does not know these color keys. This is fine if they come from an extension:\n%s",
			knownColorsVersion, strings.Join(groupKeys(slices.Sorted(maps.Keys(unknown))), "\n")))
	}

	manifest, err := o.Manifest(buildManifest(t, contributions))
	if err != nil {
		return result, err
	}
	return result, result.AddJSON("package.json", manifest)
}

// groupKeys puts sorted color keys with the same prefix on one line, such as
// "git: added, removed" for git.added and git.removed.
func groupKeys(keys []string) []string {
	var lines []string
	last := ""
	for _, key := range keys {
		prefix, name, found := strings.Cut(key, ".")
		switch {
		case !found:
			lines = append(lines, key)
			prefix = "" // it has no group for the next key to join
		case prefix == last:
			lines[len(lines)-1] += ", " + name
		default:
			lines = append(lines, prefix+": "+name)
		}
		last = prefix
	}
	return lines
}

func text(o adapter.Overlay, variant, key string) (string, error) {
	value := o.Variants[variant][key]
	s, ok := value.(string)
	if !ok && value != nil {
		return "", fmt.Errorf("theme %q: %q must be text", variant, key)
	}
	return s, nil
}

func buildColorTheme(v *themex.Variant) colorTheme {
	theme := colorTheme{
		Schema:      "vscode://schemas/color-theme",
		Name:        v.Name,
		Type:        v.Mode,
		Colors:      map[ColorID]themex.Color{},
		TokenColors: []tokenColor{},
	}

	for key, name := range map[ColorID]themex.ColorName{
		EditorBackground:              themex.Background,
		EditorForeground:              themex.Foreground,
		EditorCursorForeground:        themex.Caret,
		EditorWhitespaceForeground:    themex.Invisibles,
		EditorLineHighlightBackground: themex.LineHighlight,
		EditorSelectionBackground:     themex.Selection,
	} {
		if color := v.Editor[name]; color.IsSet() {
			theme.Colors[key] = color
		}
	}

	if color := v.Editor[themex.Comment]; color.IsSet() {
		theme.TokenColors = append(theme.TokenColors, tokenColor{
			Name:     "Comment",
			Scope:    "comment",
			Settings: tokenSettings{Foreground: color},
		})
	}
	for _, r := range v.Rules {
		theme.TokenColors = append(theme.TokenColors, buildTokenColor(r))
	}
	return theme
}

func buildTokenColor(r themex.ResolvedRule) tokenColor {
	var styles []string
	if r.Bold {
		styles = append(styles, "bold")
	}
	if r.Italic {
		styles = append(styles, "italic")
	}
	if r.Underline {
		styles = append(styles, "underline")
	}

	token := tokenColor{
		Name:     r.Name,
		Scope:    r.Scopes,
		Settings: tokenSettings{Foreground: r.Color, FontStyle: strings.Join(styles, " ")},
	}
	if r.Scope != "" {
		token.Scope = r.Scope
	}
	return token
}

func buildManifest(t *adapter.Theme, contributions []themeContribution) extensionManifest {
	m := extensionManifest{
		Name:        adapter.Slug(t.Name),
		DisplayName: t.Title,
		Description: t.Description,
		Version:     t.Version,
		Publisher:   t.Publisher,
		Author:      t.Author,
		License:     t.License,
		Engines:     map[string]string{"vscode": "^" + minVersion},
		Categories:  []string{"Themes"},
		Contributes: contributes{Themes: contributions},
	}
	if t.Repository != "" {
		m.Repository = &repositoryRef{Type: "git", URL: t.Repository}
	}
	return m
}

func uiTheme(v *themex.Variant) string {
	if v.Mode == themex.Light {
		return "vs"
	}
	return "vs-dark"
}

// Same slugification as the original TypeScript (lowercase, spaces removed).
func fileName(name string) string {
	return strings.ToLower(strings.ReplaceAll(name, " ", ""))
}

func isKnownColor(id ColorID) bool {
	_, known := slices.BinarySearch(knownColors, id)
	return known
}
