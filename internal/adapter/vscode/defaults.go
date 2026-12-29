package vscode

import (
	"cmp"
	"fmt"
	"maps"
	"slices"

	"themex/internal/themex"
)

// From VS Code's built-in Git extension. Which of them are in the generated list
// depends on the release.
const (
	gitAddedForeground     ColorID = "gitDecoration.addedResourceForeground"
	gitDeletedForeground   ColorID = "gitDecoration.deletedResourceForeground"
	gitModifiedForeground  ColorID = "gitDecoration.modifiedResourceForeground"
	gitUntrackedForeground ColorID = "gitDecoration.untrackedResourceForeground"
)

// Window colors for themes that do not spell them out. A role is a color with
// one meaning, which themex/vscode/v1 lets an overlay change; it is empty for
// colors that only follow the palette.
var defaults = []struct {
	role    string
	palette themex.ColorName
	keys    []ColorID
}{
	{"accent", themex.Blue, []ColorID{
		ActivityBarActiveBorder, ActivityBarForeground, FocusBorder, PanelTitleActiveBorder,
		PanelTitleActiveForeground, ProgressBarBackground, TextLinkForeground,
	}},
	{"error", themex.Red, []ColorID{
		DebugConsoleErrorForeground, EditorErrorForeground, EditorGutterDeletedBackground,
		EditorOverviewRulerDeletedForeground, ErrorForeground, gitDeletedForeground,
		ListErrorForeground,
	}},
	{"warning", themex.Orange, []ColorID{
		DebugConsoleWarningForeground, EditorWarningForeground, ListWarningForeground,
	}},
	{"info", themex.Blue, []ColorID{
		DebugConsoleInfoForeground, EditorGutterModifiedBackground, EditorInfoForeground,
		EditorOverviewRulerModifiedForeground, gitModifiedForeground,
	}},
	{"success", themex.Green, []ColorID{
		EditorGutterAddedBackground, EditorOverviewRulerAddedForeground,
		gitAddedForeground, gitUntrackedForeground,
	}},

	{"sidebar.background", themex.WindowBackground, []ColorID{
		ActivityBarBackground, EditorGroupHeaderTabsBackground, SideBarBackground,
		TabInactiveBackground, TitleBarActiveBackground, TitleBarInactiveBackground,
	}},
	{"sidebar.header", themex.WindowRaised, []ColorID{SideBarSectionHeaderBackground}},
	{"sidebar.text", themex.WindowText, []ColorID{
		SideBarForeground, SideBarSectionHeaderForeground, TitleBarActiveForeground,
	}},
	{"sidebar.mutedText", themex.WindowMutedText, []ColorID{
		ActivityBarInactiveForeground, TabInactiveForeground, TitleBarInactiveForeground,
	}},
	{"sidebar.border", themex.WindowBorder, []ColorID{EditorGroupBorder, TabBorder}},

	{"widget.background", themex.WindowRaised, []ColorID{
		DropdownBackground, EditorWidgetBackground, InputBackground, MenuBackground,
	}},
	{"widget.text", themex.WindowText, []ColorID{
		DropdownForeground, EditorWidgetForeground, InputForeground, MenuForeground,
	}},
	{"widget.border", themex.WindowBorder, []ColorID{DropdownBorder, EditorWidgetBorder, InputBorder}},

	{"statusBar.background", themex.StatusBarBackground, []ColorID{StatusBarBackground, StatusBarNoFolderBackground}},
	{"statusBar.text", themex.StatusBarText, []ColorID{StatusBarForeground, StatusBarNoFolderForeground}},

	{"listActive.background", themex.HighlightBackground, []ColorID{
		ListActiveSelectionBackground, ListHoverBackground, ListInactiveSelectionBackground,
	}},
	{"listActive.text", themex.HighlightText, []ColorID{
		ListActiveSelectionForeground, ListHoverForeground, ListInactiveSelectionForeground,
	}},

	{"tabActive.background", themex.Background, []ColorID{TabActiveBackground}},
	{"tabActive.text", themex.NavigationActiveTab, []ColorID{TabActiveBorder, TabActiveForeground}},

	{"button.background", themex.Blue, []ColorID{
		ActivityBarBadgeBackground, BadgeBackground, ButtonBackground,
	}},
	{"button.text", themex.Background, []ColorID{
		ActivityBarBadgeForeground, BadgeForeground, ButtonForeground,
	}},

	{"panel.background", themex.Background, []ColorID{PanelBackground, TerminalBackground}},
	{"panel.text", themex.Foreground, []ColorID{TerminalForeground}},

	{"", themex.Red, []ColorID{TerminalAnsiRed, TerminalAnsiBrightRed}},
	{"", themex.Green, []ColorID{TerminalAnsiGreen, TerminalAnsiBrightGreen}},
	{"", themex.Orange, []ColorID{TerminalAnsiYellow, TerminalAnsiBrightYellow}},
	{"", themex.Blue, []ColorID{
		TerminalAnsiBlue, TerminalAnsiBrightBlue, TerminalAnsiCyan, TerminalAnsiBrightCyan,
	}},
	{"", themex.Pink, []ColorID{TerminalAnsiMagenta, TerminalAnsiBrightMagenta}},
}

// addDefaults leaves out what the theme has no color for, as VS Code's own
// defaults are better than a fallback.
func addDefaults(colors map[ColorID]themex.Color, v *themex.Variant, roles map[string]themex.Color) error {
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
