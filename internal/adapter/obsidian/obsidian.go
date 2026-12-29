// Package obsidian builds Obsidian themes.
package obsidian

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"themex/internal/adapter"
	"themex/internal/encoding"
	"themex/internal/themex"
)

const minVersion = "1.0.0"

type Adapter struct{}

func (Adapter) Name() string { return "obsidian" }

func (Adapter) About() string { return "Obsidian " + minVersion + " or later" }

type manifest struct {
	Name          string `json:"name"`
	Version       string `json:"version"`
	MinAppVersion string `json:"minAppVersion"`
	Author        string `json:"author"`
}

// Build makes one Obsidian theme for every pair of variants, as an Obsidian
// theme holds at most one light and one dark variant.
func (Adapter) Build(t *adapter.Theme) (adapter.Result, error) {
	result := adapter.Result{Warnings: t.MissingColors()}
	if err := t.Overlay.Only([]string{"native", "manifest"}, []string{"native"}); err != nil {
		return result, err
	}

	for i, variants := range pairVariants(t.Variants) {
		// Obsidian needs a unique name for each theme.
		name := t.Title
		if i > 0 {
			name = fmt.Sprintf("%s %d", name, i+1)
		}

		css := buildCSS(t, name, variants)
		for _, v := range variants {
			native, err := buildNative(v, t.Overlay)
			if err != nil {
				return result, err
			}
			css.Rules = append(css.Rules, native...)
		}
		result.Add(name+"/theme.css", css.Encode())

		m, err := t.Overlay.Manifest(manifest{
			Name:          name,
			Version:       t.Version,
			MinAppVersion: minVersion,
			Author:        t.Author,
		})
		if err != nil {
			return result, err
		}
		if err := result.AddJSON(name+"/manifest.json", m); err != nil {
			return result, err
		}
	}
	return result, nil
}

// Pairs the first light theme with the first dark one, the second with the
// second, and so on. A theme without a partner is on its own.
func pairVariants(all []adapter.Variant) [][]*themex.Variant {
	var pairs [][]*themex.Variant
	count := map[themex.Mode]int{}
	for i := range all {
		v := &all[i].Variant
		mode := v.Mode
		if count[mode] == len(pairs) {
			pairs = append(pairs, nil)
		}
		pairs[count[mode]] = append(pairs[count[mode]], v)
		count[mode]++
	}
	return pairs
}

func buildCSS(t *adapter.Theme, name string, variants []*themex.Variant) encoding.CSS {
	css := encoding.CSS{Header: t.Header(name + " for Obsidian")}
	for _, v := range variants {
		css.Rules = append(css.Rules, buildPalette(v))
	}
	css.Rules[0].Comment = "Palette"
	css.Rules = append(css.Rules, sharedRules...)
	return css
}

// The CSS variables of an overlay. They go last, so that they win over the
// shared rules.
func buildNative(v *themex.Variant, o adapter.Overlay) ([]encoding.CSSRule, error) {
	native, err := o.Native(v)
	if err != nil || len(native) == 0 {
		return nil, err
	}
	rule := encoding.CSSRule{Comment: "Overlay", Selector: modeSelector(v.Mode)}
	for _, property := range slices.Sorted(maps.Keys(native)) {
		if !strings.HasPrefix(property, "--") {
			return nil, fmt.Errorf("native %q: expected a CSS variable, such as --tag-color", property)
		}
		rule.Declarations = append(rule.Declarations, encoding.CSSDeclaration{property, cssColor(native[property])})
	}
	return []encoding.CSSRule{rule}, nil
}

// The only rule that differs between themes: everything in sharedRules
// refers to the variables declared here.
func buildPalette(v *themex.Variant) encoding.CSSRule {
	p := v.Palette
	rule := encoding.CSSRule{Selector: modeSelector(v.Mode)}
	add := func(v variable, value string) {
		rule.Declarations = append(rule.Declarations, encoding.CSSDeclaration{string(v), value})
	}

	colors := []struct {
		variable variable
		color    themex.ColorName
	}{
		{comment, themex.Comment},
		{foreground, themex.Foreground},
		{blue, themex.Blue},
		{green, themex.Green},
		{red, themex.Red},
		{pink, themex.Pink},
		{orange, themex.Orange},
		{caret, themex.Caret},
		{background, themex.Background},
		{lineHighlight, themex.LineHighlight},
		{selection, themex.Selection},
		{windowBackground, themex.WindowBackground},
		{windowRaised, themex.WindowRaised},
		{windowBorder, themex.WindowBorder},
		{windowText, themex.WindowText},
		{windowMutedText, themex.WindowMutedText},
		{highlightBackground, themex.HighlightBackground},
		{highlightText, themex.HighlightText},
		{statusBarBackground, themex.StatusBarBackground},
		{statusBarText, themex.StatusBarText},
		{folder, themex.NavigationFolder},
		{activeTab, themex.NavigationActiveTab},
	}
	for _, c := range colors {
		add(c.variable, cssColor(p[c.color]))
	}

	// Text and code follow the theme's rules, or the palette where no rule
	// matches. The first scope that a rule matches wins.
	scoped := []struct {
		variable variable
		fallback themex.ColorName
		scopes   []string
	}{
		{heading, themex.Foreground, []string{"markup.heading.markdown"}},
		{bold, themex.Foreground, []string{"markup.bold.markdown"}},
		{italic, themex.Foreground, []string{"markup.italic.markdown"}},
		{link, themex.Blue, []string{"markup.underline.link.markdown", "meta.link.inline.markdown"}},
		{inlineCode, themex.Foreground, []string{"markup.inline.raw.string.markdown", "markup.fenced_code.block.markdown"}},

		{codeFunction, themex.Red, []string{"entity.name.function"}},
		{codeKeyword, themex.Pink, []string{"keyword.control"}},
		{codeOperator, themex.Foreground, []string{"keyword.operator"}},
		{codeProperty, themex.Red, []string{"variable.other.property"}},
		{codePunctuation, themex.Foreground, []string{"punctuation.separator"}},
		{codeString, themex.Green, []string{"string.quoted.double"}},
		{codeTag, themex.Blue, []string{"entity.name.tag"}},
		{codeValue, themex.Blue, []string{"constant.numeric"}},
	}
	for _, s := range scoped {
		var color themex.Color
		for _, scope := range s.scopes {
			color = cmp.Or(color, v.ScopeColor(scope))
		}
		add(s.variable, cssColor(cmp.Or(color, p[s.fallback])))
	}

	add(redRGB, cssChannels(p[themex.Red]))
	add(greenRGB, cssChannels(p[themex.Green]))
	add(blueRGB, cssChannels(p[themex.Blue]))
	add(pinkRGB, cssChannels(p[themex.Pink]))
	add(orangeRGB, cssChannels(p[themex.Orange]))
	add(cyanRGB, cssChannels(p[themex.Caret]))

	h, s, l := p[themex.Blue].HSL()
	add(accentH, strconv.Itoa(h))
	add(accentS, fmt.Sprintf("%d%%", s))
	add(accentL, fmt.Sprintf("%d%%", l))

	return rule
}

var bothModes = modeSelector(themex.Light) + ",\n" + modeSelector(themex.Dark)

// Obsidian's own variables and elements, in terms of the palette variables.
var sharedRules = []encoding.CSSRule{
	{Comment: "Obsidian variables", Selector: bothModes, Declarations: []encoding.CSSDeclaration{
		{"--color-red", red.ref()},
		{"--color-orange", orange.ref()},
		{"--color-yellow", orange.ref()},
		{"--color-green", green.ref()},
		{"--color-cyan", caret.ref()},
		{"--color-blue", blue.ref()},
		{"--color-purple", pink.ref()},
		{"--color-pink", pink.ref()},
		{"--color-yellow-rgb", orangeRGB.ref()},
		{"--color-purple-rgb", pinkRGB.ref()},

		{"--background-primary", background.ref()},
		{"--background-primary-alt", lineHighlight.ref()},
		{"--background-secondary", windowBackground.ref()},
		{"--background-secondary-alt", windowRaised.ref()},
		{"--background-modifier-border", windowBorder.ref()},

		{"--text-normal", foreground.ref()},
		{"--text-muted", foreground.ref()},
		{"--text-faint", comment.ref()},
		{"--text-selection", selection.ref()},
		{"--text-highlight-bg", orangeRGB.alpha(0.25)},
		{"--caret-color", caret.ref()},

		{"--h1-color", heading.ref()},
		{"--h2-color", heading.ref()},
		{"--h3-color", heading.ref()},
		{"--h4-color", heading.ref()},
		{"--h5-color", heading.ref()},
		{"--h6-color", heading.ref()},
		{"--inline-title-color", heading.ref()},
		{"--bold-color", bold.ref()},
		{"--italic-color", italic.ref()},

		{"--link-color", link.ref()},
		{"--link-color-hover", pink.ref()},
		{"--link-external-color", link.ref()},
		{"--link-external-color-hover", pink.ref()},
		{"--link-unresolved-color", pink.ref()},

		{"--list-marker-color", comment.ref()},
		{"--blockquote-border-color", pink.ref()},
		{"--tag-color", pink.ref()},
		{"--tag-background", pinkRGB.alpha(0.12)},

		{"--code-background", lineHighlight.ref()},
		{"--code-normal", foreground.ref()},
		{"--code-comment", comment.ref()},
		{"--code-function", codeFunction.ref()},
		{"--code-important", orange.ref()},
		{"--code-keyword", codeKeyword.ref()},
		{"--code-operator", codeOperator.ref()},
		{"--code-property", codeProperty.ref()},
		{"--code-punctuation", codePunctuation.ref()},
		{"--code-string", codeString.ref()},
		{"--code-tag", codeTag.ref()},
		{"--code-value", codeValue.ref()},

		{"--graph-node", blue.ref()},
		{"--graph-node-unresolved", comment.ref()},
		{"--graph-node-tag", pink.ref()},
		{"--graph-node-attachment", orange.ref()},
		{"--graph-node-focused", caret.ref()},
	}},
	{Comment: "Navigation", Selector: bothModes, Declarations: []encoding.CSSDeclaration{
		{"--titlebar-background", windowBackground.ref()},
		{"--titlebar-background-focused", windowBackground.ref()},
		{"--titlebar-text-color", windowText.ref()},
		{"--ribbon-background", windowBackground.ref()},
		{"--tab-container-background", windowBackground.ref()},
		{"--tab-background-active", windowBackground.ref()},
		{"--tab-outline-color", windowBorder.ref()},
		{"--tab-text-color", windowMutedText.ref()},
		{"--tab-text-color-focused", windowMutedText.ref()},
		{"--tab-text-color-active", activeTab.ref()},
		{"--tab-text-color-focused-active", activeTab.ref()},
		{"--tab-text-color-focused-active-current", activeTab.ref()},
		{"--nav-item-color", windowText.ref()},
		{"--nav-item-color-hover", highlightText.ref()},
		{"--nav-item-color-active", highlightText.ref()},
		{"--nav-item-background-hover", highlightBackground.ref()},
		{"--nav-item-background-active", highlightBackground.ref()},
		{"--nav-collapse-icon-color", folder.ref()},
		{"--status-bar-background", statusBarBackground.ref()},
		{"--status-bar-text-color", statusBarText.ref()},
		{"--status-bar-border-color", statusBarBackground.ref()},
	}},
	{Selector: ".nav-folder-title", Declarations: []encoding.CSSDeclaration{
		{"color", folder.ref()},
	}},
	{Selector: ".workspace-sidedock-vault-profile", Declarations: []encoding.CSSDeclaration{
		{"color", red.ref()},
	}},
	{Selector: ".workspace-ribbon", Declarations: []encoding.CSSDeclaration{
		{"--icon-color", highlightText.ref()},
	}},
	{Selector: ".workspace-tabs.mod-active .workspace-tab-header.is-active", Declarations: []encoding.CSSDeclaration{
		{"box-shadow", "inset 0 -1px 0 " + activeTab.ref()},
	}},
	{Selector: ".status-bar", Declarations: []encoding.CSSDeclaration{
		{"--icon-color", statusBarText.ref()},
	}},
	{Comment: "Details that variables do not cover", Selector: ".markdown-source-view.mod-cm6 .cm-active.cm-line", Declarations: []encoding.CSSDeclaration{
		{"background-color", lineHighlight.ref()},
	}},
	{Comment: "Inline code", Selector: ".markdown-rendered :not(pre) > code,\n.cm-s-obsidian span.cm-inline-code", Declarations: []encoding.CSSDeclaration{
		{"color", inlineCode.ref()},
	}},
}
