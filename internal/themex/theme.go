// Package themex turns the colors an author picked into complete palettes. It knows
// nothing about files or targets.
package themex

import "strings"

type Mode string

const (
	Light Mode = "light"
	Dark  Mode = "dark"
)

func ParseMode(s string) (Mode, bool) {
	switch mode := Mode(strings.ToLower(s)); mode {
	case Light, Dark:
		return mode, true
	}
	return "", false
}

// Definition is a variant as its author describes it. Colors are hex values or
// the `.name` of one in Colors, and most are optional.
type Definition struct {
	Name      string
	Mode      Mode // Light, or else Dark
	Colors    map[string]string
	Editor    Editor
	Interface Interface
	Rules     []Rule
}

// Variant is a resolved Definition.
type Variant struct {
	Name string
	Mode Mode
	// Always complete: colors the theme leaves out get a readable fallback.
	Palette Palette
	// Names in Palette that hold such a fallback.
	Missing map[ColorName]bool
	// The colors of the text area, without those the theme does not set.
	Editor Palette
	Rules  []ResolvedRule

	colors map[string]string // from the Definition
}

// Editor holds the colors of the text area. Most are optional.
type Editor struct {
	Background    string
	Foreground    string
	Caret         string
	Invisibles    string
	LineHighlight string
	Selection     string
	Comment       string
}

// Interface holds the colors of the window around the editor, all optional.
type Interface struct {
	Window struct {
		Background string
		Raised     string
		Border     string
		Text       string
		MutedText  string
	}
	Highlight struct {
		Background string
		Text       string
	}
	StatusBar struct {
		Background string
		Text       string
	}
	Navigation struct {
		Folder    string
		ActiveTab string
	}
}

// Rule has either Scope, which may be a comma-separated list, or Scopes.
type Rule struct {
	Name      string
	Scope     string
	Scopes    []string
	Color     string
	Bold      bool
	Italic    bool
	Underline bool
}

// ResolvedRule has the final color in place of what the author wrote.
type ResolvedRule struct {
	Rule
	Color Color
}

// Problem is why a rule cannot be used, or "" when it can.
func (r Rule) Problem() string {
	switch {
	case r.Scope == "" && len(r.Scopes) == 0:
		return "no scope/scopes"
	case r.Color == "":
		return "no color"
	}
	return ""
}
