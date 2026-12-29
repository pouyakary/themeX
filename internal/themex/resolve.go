package themex

import (
	"cmp"
	"maps"
	"strings"
)

// Lookup turns a hex color, or the `.name` of one in colors, into a Color.
func Lookup(colors map[string]string, value string) (Color, bool) {
	if name, isReference := strings.CutPrefix(strings.TrimSpace(value), "."); isReference {
		value = colors[name]
	}
	return ParseColor(value)
}

// Color is Lookup with the variant's own named colors.
func (v *Variant) Color(value string) (Color, bool) {
	return Lookup(v.colors, value)
}

// ScopeColor is the color an editor would give a scope: the most specific matching
// rule wins, then the last one. It is not set when no rule matches.
func (v *Variant) ScopeColor(scope string) Color {
	color, longest := Color{}, 0
	for _, r := range v.Rules {
		scopes := r.Scopes
		if r.Scope != "" {
			scopes = strings.Split(r.Scope, ",")
		}
		for _, s := range scopes {
			s = strings.TrimSpace(s)
			if s != "" && len(s) >= longest && strings.HasPrefix(scope+".", s+".") {
				color, longest = r.Color, len(s)
			}
		}
	}
	return color
}

// Resolve completes a variant. Rules that cannot be used are left out.
func (d Definition) Resolve() Variant {
	v := Variant{
		Name:    d.Name,
		Mode:    cmp.Or(d.Mode, Dark),
		Palette: Palette{},
		Missing: map[ColorName]bool{},
		Editor:  Palette{},
		colors:  d.Colors,
	}
	for name, value := range d.palette() {
		v.Palette[name] = d.color(value)
		if _, ok := Lookup(d.Colors, value); !ok {
			v.Missing[name] = true
		}
	}
	for name, value := range d.Editor.byName() {
		if value != "" {
			v.Editor[name] = d.color(value)
		}
	}
	for _, r := range d.Rules {
		if r.Problem() == "" {
			v.Rules = append(v.Rules, ResolvedRule{r, d.color(r.Color)})
		}
	}
	return v
}

// color gives colors that are missing or invalid a readable fallback.
func (d Definition) color(value string) Color {
	if color, ok := Lookup(d.Colors, value); ok {
		return color
	}
	if d.Mode == Light {
		return black
	}
	return white
}

func (e Editor) byName() map[ColorName]string {
	return map[ColorName]string{
		Background:    e.Background,
		Foreground:    e.Foreground,
		Caret:         e.Caret,
		Invisibles:    e.Invisibles,
		LineHighlight: e.LineHighlight,
		Selection:     e.Selection,
		Comment:       e.Comment,
	}
}

// palette has a substitute for every color that is optional in a theme.
func (d Definition) palette() map[ColorName]string {
	editor, ui := d.Editor, d.Interface
	windowBackground := cmp.Or(ui.Window.Background, editor.Background)

	colors := editor.byName()
	maps.Copy(colors, map[ColorName]string{
		Red:    ".red",
		Green:  ".green",
		Blue:   ".blue",
		Pink:   ".pink",
		Orange: ".orange",

		WindowBackground:    windowBackground,
		WindowRaised:        cmp.Or(ui.Window.Raised, windowBackground),
		WindowBorder:        cmp.Or(ui.Window.Border, editor.Invisibles),
		WindowText:          cmp.Or(ui.Window.Text, editor.Foreground),
		WindowMutedText:     cmp.Or(ui.Window.MutedText, editor.Comment),
		HighlightBackground: cmp.Or(ui.Highlight.Background, editor.Selection),
		HighlightText:       cmp.Or(ui.Highlight.Text, editor.Foreground),
		StatusBarBackground: cmp.Or(ui.StatusBar.Background, windowBackground),
		StatusBarText:       cmp.Or(ui.StatusBar.Text, editor.Foreground),
		NavigationFolder:    cmp.Or(ui.Navigation.Folder, ui.Window.Text, editor.Foreground),
		NavigationActiveTab: cmp.Or(ui.Navigation.ActiveTab, editor.Foreground),
	})
	return colors
}
