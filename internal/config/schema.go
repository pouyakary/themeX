package config

import (
	"cmp"

	"themex/internal/adapter"
	"themex/internal/themex"
)

// The formats of the input files. New optional fields stay within a version.
// Renaming, removing or changing the meaning of a field needs a new version,
// and a function here that upgrades the old one.
const (
	themeV1   = "themex/theme/v1"
	overlayV1 = "themex/overlay/v1"
)

type themeFile struct {
	Schema         string `yaml:"schema"`
	Version        string `yaml:"version"`
	Author         string `yaml:"author"`
	Description    string `yaml:"description"`
	ColorSpaceName string `yaml:"colorSpaceName"`
	metadata
	Themes []themeEntry `yaml:"themes"`
	Rules  []ruleEntry  `yaml:"rules"`
}

// metadata may also live in a project.yml next to theme.yml, which wins.
type metadata struct {
	Name       string `yaml:"name"`
	Publisher  string `yaml:"publisher"`
	Repository string `yaml:"repository"`
	Title      string `yaml:"title"`
	ID         string `yaml:"id"`
	License    string `yaml:"license"`
}

type themeEntry struct {
	Name      string            `yaml:"name"`
	Style     string            `yaml:"style"`
	UUID      string            `yaml:"uuid"`
	BaseColor string            `yaml:"baseColor"`
	Colors    map[string]string `yaml:"colors"`
	Settings  settings          `yaml:"settings"`
	Interface interfaceColors   `yaml:"interface"`
}

// settings, interfaceColors and ruleEntry add the names in the file to the types
// in themex, so their fields have to be the same.

type settings struct {
	Background    string `yaml:"background"`
	Foreground    string `yaml:"foreground"`
	Caret         string `yaml:"caret"`
	Invisibles    string `yaml:"invisibles"`
	LineHighlight string `yaml:"lineHighlight"`
	Selection     string `yaml:"selection"`
	Comment       string `yaml:"comment"`
}

type interfaceColors struct {
	Window struct {
		Background string `yaml:"background"`
		Raised     string `yaml:"raised"`
		Border     string `yaml:"border"`
		Text       string `yaml:"text"`
		MutedText  string `yaml:"mutedText"`
	} `yaml:"window"`
	Highlight struct {
		Background string `yaml:"background"`
		Text       string `yaml:"text"`
	} `yaml:"highlight"`
	StatusBar struct {
		Background string `yaml:"background"`
		Text       string `yaml:"text"`
	} `yaml:"statusBar"`
	Navigation struct {
		Folder    string `yaml:"folder"`
		ActiveTab string `yaml:"activeTab"`
	} `yaml:"navigation"`
}

type ruleEntry struct {
	Name      string   `yaml:"name"`
	Scope     string   `yaml:"scope"`
	Scopes    []string `yaml:"scopes"`
	Color     string   `yaml:"color"`
	Bold      bool     `yaml:"bold"`
	Italic    bool     `yaml:"italic"`
	Underline bool     `yaml:"underline"`
}

func (t themeEntry) resolve(rules []ruleEntry) adapter.Variant {
	mode, _ := themex.ParseMode(cmp.Or(t.BaseColor, t.Style))
	d := themex.Definition{
		Name:      t.Name,
		Mode:      mode,
		Colors:    t.Colors,
		Editor:    themex.Editor(t.Settings),
		Interface: themex.Interface(t.Interface),
	}
	for _, r := range rules {
		d.Rules = append(d.Rules, themex.Rule(r))
	}
	return adapter.Variant{Variant: d.Resolve(), UUID: t.UUID}
}
