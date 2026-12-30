// Package plasma builds KDE Plasma color schemes, styles and global themes.
package plasma

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strings"
	"unicode"

	"themex/internal/adapter"
	"themex/internal/encoding"
	"themex/internal/themex"
)

// The versions of the package formats, as Plasma numbers them.
const (
	styleAPIVersion       = "5.0"
	globalThemeAPIVersion = "2"
)

type Adapter struct{}

func (Adapter) Name() string { return "plasma" }

func (Adapter) About() string {
	return fmt.Sprintf("KDE Plasma, style API %s, global theme API %s", styleAPIVersion, globalThemeAPIVersion)
}

type colorGroup struct {
	Name       string
	Background themex.Color
	Alternate  themex.Color
	Foreground themex.Color
	Inactive   themex.Color
	Link       themex.Color
	Negative   themex.Color
	Neutral    themex.Color
	Positive   themex.Color
	Visited    themex.Color
	Decoration themex.Color
}

type colorScheme struct {
	ID       string // of the color scheme
	PluginID string // of the Plasma style and the global theme
	Name     string
	Palette  themex.Palette
	Groups   []colorGroup
}

// The metadata of a Plasma style or a global theme, which declare their API
// version under different keys.
type metadata struct {
	Structure       string `json:"KPackageStructure,omitempty"`
	Plugin          plugin `json:"KPlugin"`
	StyleAPIVersion string `json:"X-Plasma-API,omitempty"`
	APIVersion      string `json:"X-Plasma-APIVersion,omitempty"`
}

type plugin struct {
	Authors     []author `json:"Authors"`
	Description string   `json:"Description"`
	ID          string   `json:"Id"`
	License     string   `json:"License,omitempty"`
	Name        string   `json:"Name"`
	Version     string   `json:"Version,omitempty"`
}

type author struct {
	Name string `json:"Name"`
}

// Build makes a color scheme and a Plasma style for every variant, plus a
// global theme which selects both so Plasma can switch between light and dark.
func (Adapter) Build(t *adapter.Theme) (adapter.Result, error) {
	result := adapter.Result{Warnings: t.MissingColors()}
	if err := t.Overlay.Only([]string{"native"}, []string{"native"}); err != nil {
		return result, err
	}

	// Complementary colors stay dark in light schemes too.
	var dark themex.Palette
	for _, v := range t.Variants {
		if v.Mode == themex.Dark {
			dark = v.Palette
			break
		}
	}

	for i := range t.Variants {
		v := &t.Variants[i].Variant
		c := buildColorScheme(t, v, dark)
		native, err := t.Overlay.Native(v)
		if err != nil {
			return result, err
		}
		colors, err := encodeColorScheme(t, c, native)
		if err != nil {
			return result, fmt.Errorf("theme %q: %w", v.Name, err)
		}

		result.Add("color-schemes/"+c.ID+".colors", colors)
		if err := addStyle(&result, t, c, colors); err != nil {
			return result, err
		}
		if err := addGlobalTheme(&result, t, v, c); err != nil {
			return result, err
		}
	}
	return result, nil
}

func buildColorScheme(t *adapter.Theme, v *themex.Variant, dark themex.Palette) colorScheme {
	p := v.Palette
	if dark == nil {
		dark = p
	}

	// Selection also fills sliders and checkboxes, so it needs a strong color
	// with every foreground inverted.
	selection := buildGroup(p, "Colors:Selection", themex.Blue, themex.Selection, themex.Background, themex.Background)
	selection.Link = selection.Foreground
	selection.Negative = selection.Foreground
	selection.Neutral = selection.Foreground
	selection.Positive = selection.Foreground
	selection.Visited = selection.Foreground

	name := strings.ReplaceAll(v.Name, " - ", " ")

	return colorScheme{
		ID:       alphanumeric(name),
		PluginID: pluginID(t, v),
		Name:     name,
		Palette:  p,
		Groups: []colorGroup{
			buildGroup(p, "Colors:Button", themex.WindowRaised, themex.WindowBackground, themex.WindowText, themex.WindowMutedText),
			buildGroup(dark, "Colors:Complementary", themex.WindowBackground, themex.WindowRaised, themex.WindowText, themex.WindowMutedText),
			buildGroup(p, "Colors:Header", themex.WindowBackground, themex.WindowRaised, themex.WindowText, themex.WindowMutedText),
			buildGroup(p, "Colors:Header][Inactive", themex.WindowBackground, themex.WindowRaised, themex.WindowText, themex.WindowMutedText),
			selection,
			buildGroup(p, "Colors:Tooltip", themex.WindowBackground, themex.WindowRaised, themex.WindowText, themex.WindowMutedText),
			buildGroup(p, "Colors:View", themex.Background, themex.LineHighlight, themex.Foreground, themex.Comment),
			buildGroup(p, "Colors:Window", themex.WindowBackground, themex.WindowRaised, themex.WindowText, themex.WindowMutedText),
		},
	}
}

func buildGroup(p themex.Palette, name string, bg, alt, fg, inactive themex.ColorName) colorGroup {
	return colorGroup{
		Name:       name,
		Background: p[bg],
		Alternate:  p[alt],
		Foreground: p[fg],
		Inactive:   p[inactive],
		Link:       p[themex.Blue],
		Negative:   p[themex.Red],
		Neutral:    p[themex.Orange],
		Positive:   p[themex.Green],
		Visited:    p[themex.Pink],
		Decoration: p[themex.Caret],
	}
}

type colorEntry struct {
	key   string
	color themex.Color
}

// native replaces colors by `Group/Key`.
func encodeColorScheme(t *adapter.Theme, c colorScheme, native map[string]themex.Color) ([]byte, error) {
	unused := maps.Clone(native)
	section := func(name string, colors []colorEntry) encoding.INISection {
		s := encoding.INISection{Name: name}
		for _, e := range colors {
			id := name + "/" + e.key
			delete(unused, id)
			c := cmp.Or(native[id], e.color)
			s.Entries = append(s.Entries, encoding.INIEntry{Key: e.key, Value: fmt.Sprintf("%d,%d,%d", c.R, c.G, c.B)})
		}
		return s
	}

	ini := encoding.INI{Header: t.Header(c.Name + " for Plasma")}
	for _, g := range c.Groups {
		ini.Sections = append(ini.Sections, section(g.Name, []colorEntry{
			{"BackgroundAlternate", g.Alternate},
			{"BackgroundNormal", g.Background},
			{"DecorationFocus", g.Decoration},
			{"DecorationHover", g.Decoration},
			{"ForegroundActive", g.Link},
			{"ForegroundInactive", g.Inactive},
			{"ForegroundLink", g.Link},
			{"ForegroundNegative", g.Negative},
			{"ForegroundNeutral", g.Neutral},
			{"ForegroundNormal", g.Foreground},
			{"ForegroundPositive", g.Positive},
			{"ForegroundVisited", g.Visited},
		}))
	}

	background := c.Palette[themex.WindowBackground]
	ini.Sections = append(ini.Sections,
		encoding.INISection{Name: "General", Entries: []encoding.INIEntry{
			{Key: "ColorScheme", Value: c.ID},
			{Key: "Name", Value: c.Name},
		}},
		// Window decorations.
		section("WM", []colorEntry{
			{"activeBackground", background},
			{"activeBlend", background},
			{"activeForeground", c.Palette[themex.WindowText]},
			{"inactiveBackground", background},
			{"inactiveBlend", background},
			{"inactiveForeground", c.Palette[themex.WindowMutedText]},
		}),
	)

	if len(unused) > 0 {
		return nil, fmt.Errorf("native %q: expected Group/Key of a color in the color scheme, such as Colors:View/DecorationFocus",
			slices.Sorted(maps.Keys(unused))[0])
	}
	return ini.Encode(), nil
}

// The ID shared by the Plasma style and the global theme of a variant.
func pluginID(t *adapter.Theme, v *themex.Variant) string {
	namespace := cmp.Or(t.ID, "org.themex."+adapter.Slug(t.Title))
	variant := cmp.Or(adapter.Slug(strings.TrimPrefix(v.Name, t.Title)), string(v.Mode))
	return namespace + "." + variant
}

func buildMetadata(t *adapter.Theme, c colorScheme, id string) metadata {
	return metadata{Plugin: plugin{
		Authors:     []author{{Name: t.Author}},
		Description: fmt.Sprintf("Breeze with the %s palette", t.Title),
		ID:          id,
		License:     t.License,
		Name:        c.Name,
	}}
}

// A style without images of its own takes Breeze's and colors them with ours.
func addStyle(result *adapter.Result, t *adapter.Theme, c colorScheme, colors []byte) error {
	m := buildMetadata(t, c, c.PluginID)
	m.Plugin.Version = t.Version
	m.StyleAPIVersion = styleAPIVersion

	dir := "desktoptheme/" + c.PluginID
	result.Add(dir+"/colors", colors)
	return result.AddJSON(dir+"/metadata.json", m)
}

func addGlobalTheme(result *adapter.Result, t *adapter.Theme, v *themex.Variant, c colorScheme) error {
	id := c.PluginID + ".desktop"
	m := buildMetadata(t, c, id)
	m.Structure = "Plasma/LookAndFeel"
	m.APIVersion = globalThemeAPIVersion

	icons := "breeze"
	if v.Mode == themex.Dark {
		icons = "breeze-dark"
	}
	defaults := encoding.INI{Sections: []encoding.INISection{
		{Name: "kdeglobals][KDE", Entries: []encoding.INIEntry{{Key: "widgetStyle", Value: "Breeze"}}},
		{Name: "kdeglobals][General", Entries: []encoding.INIEntry{{Key: "ColorScheme", Value: c.ID}}},
		{Name: "kdeglobals][Icons", Entries: []encoding.INIEntry{{Key: "Theme", Value: icons}}},
		{Name: "plasmarc][Theme", Entries: []encoding.INIEntry{{Key: "name", Value: c.PluginID}}},
	}}

	dir := "look-and-feel/" + id
	result.Add(dir+"/contents/defaults", defaults.Encode())
	return result.AddJSON(dir+"/metadata.json", m)
}

func alphanumeric(s string) string {
	return strings.Map(func(c rune) rune {
		if unicode.IsLetter(c) || unicode.IsDigit(c) {
			return c
		}
		return -1
	}, s)
}
