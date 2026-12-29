package obsidian

import (
	"fmt"
	"strings"

	"themex/internal/themex"
)

// variable is a CSS variable that buildPalette declares and sharedRules use.
type variable string

const (
	comment             variable = "--themex-comment"
	foreground          variable = "--themex-foreground"
	blue                variable = "--themex-blue"
	green               variable = "--themex-green"
	red                 variable = "--themex-red"
	pink                variable = "--themex-pink"
	orange              variable = "--themex-orange"
	caret               variable = "--themex-caret"
	background          variable = "--themex-background"
	lineHighlight       variable = "--themex-line-highlight"
	selection           variable = "--themex-selection"
	windowBackground    variable = "--themex-ui-window-background"
	windowRaised        variable = "--themex-ui-window-raised"
	windowBorder        variable = "--themex-ui-window-border"
	windowText          variable = "--themex-ui-window-text"
	windowMutedText     variable = "--themex-ui-window-muted-text"
	highlightBackground variable = "--themex-ui-highlight-background"
	highlightText       variable = "--themex-ui-highlight-text"
	statusBarBackground variable = "--themex-ui-status-bar-background"
	statusBarText       variable = "--themex-ui-status-bar-text"
	folder              variable = "--themex-ui-folder"
	activeTab           variable = "--themex-ui-active-tab"

	heading    variable = "--themex-heading"
	bold       variable = "--themex-bold"
	italic     variable = "--themex-italic"
	link       variable = "--themex-link"
	inlineCode variable = "--themex-inline-code"

	codeFunction    variable = "--themex-code-function"
	codeKeyword     variable = "--themex-code-keyword"
	codeOperator    variable = "--themex-code-operator"
	codeProperty    variable = "--themex-code-property"
	codePunctuation variable = "--themex-code-punctuation"
	codeString      variable = "--themex-code-string"
	codeTag         variable = "--themex-code-tag"
	codeValue       variable = "--themex-code-value"

	// Obsidian's own, which it needs as a list of channels.
	redRGB    variable = "--color-red-rgb"
	greenRGB  variable = "--color-green-rgb"
	blueRGB   variable = "--color-blue-rgb"
	pinkRGB   variable = "--color-pink-rgb"
	orangeRGB variable = "--color-orange-rgb"
	cyanRGB   variable = "--color-cyan-rgb"

	accentH variable = "--accent-h"
	accentS variable = "--accent-s"
	accentL variable = "--accent-l"
)

func (v variable) ref() string {
	return "var(" + string(v) + ")"
}

// alpha makes a variable that holds a list of channels see-through.
func (v variable) alpha(alpha float64) string {
	return fmt.Sprintf("rgba(%s, %g)", v.ref(), alpha)
}

func modeSelector(m themex.Mode) string {
	return ".theme-" + string(m)
}

func cssColor(c themex.Color) string {
	return strings.ToLower(c.String())
}

func cssChannels(c themex.Color) string {
	return fmt.Sprintf("%d, %d, %d", c.R, c.G, c.B)
}
