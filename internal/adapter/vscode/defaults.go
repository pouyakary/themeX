package vscode

import (
	"cmp"
	"fmt"
	"maps"
	"slices"

	"themex/internal/themex"
)

// Window colors for themes that do not spell them out. A role is a color with
// one meaning, which themex/vscode/v1 lets an overlay change; it is empty for
// colors that only follow the palette.
var defaults = []struct {
	role    string
	palette themex.ColorName
	keys    []string
}{
	{"accent", themex.Blue, []string{
		"activityBar.activeBorder", "activityBar.foreground", "focusBorder", "panelTitle.activeBorder",
		"panelTitle.activeForeground", "progressBar.background", "textLink.foreground",
	}},
	{"error", themex.Red, []string{
		"debugConsole.errorForeground", "editorError.foreground", "editorGutter.deletedBackground",
		"editorOverviewRuler.deletedForeground", "errorForeground", "gitDecoration.deletedResourceForeground",
		"list.errorForeground",
	}},
	{"warning", themex.Orange, []string{
		"debugConsole.warningForeground", "editorWarning.foreground", "list.warningForeground",
	}},
	{"info", themex.Blue, []string{
		"debugConsole.infoForeground", "editorGutter.modifiedBackground", "editorInfo.foreground",
		"editorOverviewRuler.modifiedForeground", "gitDecoration.modifiedResourceForeground",
	}},
	{"success", themex.Green, []string{
		"editorGutter.addedBackground", "editorOverviewRuler.addedForeground",
		"gitDecoration.addedResourceForeground", "gitDecoration.untrackedResourceForeground",
	}},

	{"sidebar.background", themex.WindowBackground, []string{
		"activityBar.background", "editorGroupHeader.tabsBackground", "sideBar.background",
		"tab.inactiveBackground", "titleBar.activeBackground", "titleBar.inactiveBackground",
	}},
	{"sidebar.header", themex.WindowRaised, []string{"sideBarSectionHeader.background"}},
	{"sidebar.text", themex.WindowText, []string{
		"sideBar.foreground", "sideBarSectionHeader.foreground", "titleBar.activeForeground",
	}},
	{"sidebar.mutedText", themex.WindowMutedText, []string{
		"activityBar.inactiveForeground", "tab.inactiveForeground", "titleBar.inactiveForeground",
	}},
	{"sidebar.border", themex.WindowBorder, []string{"editorGroup.border", "tab.border"}},

	{"widget.background", themex.WindowRaised, []string{
		"dropdown.background", "editorWidget.background", "input.background", "menu.background",
	}},
	{"widget.text", themex.WindowText, []string{
		"dropdown.foreground", "editorWidget.foreground", "input.foreground", "menu.foreground",
	}},
	{"widget.border", themex.WindowBorder, []string{"dropdown.border", "editorWidget.border", "input.border"}},

	{"statusBar.background", themex.StatusBarBackground, []string{"statusBar.background", "statusBar.noFolderBackground"}},
	{"statusBar.text", themex.StatusBarText, []string{"statusBar.foreground", "statusBar.noFolderForeground"}},

	{"listActive.background", themex.HighlightBackground, []string{
		"list.activeSelectionBackground", "list.hoverBackground", "list.inactiveSelectionBackground",
	}},
	{"listActive.text", themex.HighlightText, []string{
		"list.activeSelectionForeground", "list.hoverForeground", "list.inactiveSelectionForeground",
	}},

	{"tabActive.background", themex.Background, []string{"tab.activeBackground"}},
	{"tabActive.text", themex.NavigationActiveTab, []string{"tab.activeBorder", "tab.activeForeground"}},

	{"button.background", themex.Blue, []string{
		"activityBarBadge.background", "badge.background", "button.background",
	}},
	{"button.text", themex.Background, []string{
		"activityBarBadge.foreground", "badge.foreground", "button.foreground",
	}},

	{"panel.background", themex.Background, []string{"panel.background", "terminal.background"}},
	{"panel.text", themex.Foreground, []string{"terminal.foreground"}},

	{"", themex.Red, []string{"terminal.ansiRed", "terminal.ansiBrightRed"}},
	{"", themex.Green, []string{"terminal.ansiGreen", "terminal.ansiBrightGreen"}},
	{"", themex.Orange, []string{"terminal.ansiYellow", "terminal.ansiBrightYellow"}},
	{"", themex.Blue, []string{
		"terminal.ansiBlue", "terminal.ansiBrightBlue", "terminal.ansiCyan", "terminal.ansiBrightCyan",
	}},
	{"", themex.Pink, []string{"terminal.ansiMagenta", "terminal.ansiBrightMagenta"}},
}

// addDefaults leaves out what the theme has no color for, as VS Code's own
// defaults are better than a fallback.
func addDefaults(colors map[string]themex.Color, v *themex.Variant, roles map[string]themex.Color) error {
	unused := maps.Clone(roles)
	for _, d := range defaults {
		color := v.Palette[d.palette]
		if v.Missing[d.palette] {
			color = themex.Color{}
		}
		if d.role != "" {
			color = cmp.Or(roles[d.role], color)
			delete(unused, d.role)
		}
		if !color.IsSet() {
			continue
		}
		for _, key := range d.keys {
			colors[key] = color
		}
	}
	if len(unused) > 0 {
		return fmt.Errorf("unknown role %q", slices.Sorted(maps.Keys(unused))[0])
	}
	return nil
}
