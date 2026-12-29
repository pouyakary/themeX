package main

import (
	"cmp"
	"fmt"
	"math"
	"strconv"
	"strings"
)

// Palette flattens a theme into resolved `#RRGGBB` colors for the Obsidian and
// Plasma builders, which style more than the editor.
func Palette(t *Theme) map[string]string {
	s, ui := t.Settings, t.Interface
	windowBackground := cmp.Or(ui.Window.Background, s.Background)

	p := map[string]string{
		"red":    ".red",
		"green":  ".green",
		"blue":   ".blue",
		"pink":   ".pink",
		"orange": ".orange",

		"background":    s.Background,
		"foreground":    s.Foreground,
		"caret":         s.Caret,
		"invisibles":    s.Invisibles,
		"lineHighlight": s.LineHighlight,
		"selection":     s.Selection,
		"comment":       s.Comment,

		"windowBackground":    windowBackground,
		"windowRaised":        cmp.Or(ui.Window.Raised, windowBackground),
		"windowBorder":        cmp.Or(ui.Window.Border, s.Invisibles),
		"windowText":          cmp.Or(ui.Window.Text, s.Foreground),
		"windowMutedText":     cmp.Or(ui.Window.MutedText, s.Comment),
		"highlightBackground": cmp.Or(ui.Highlight.Background, s.Selection),
		"highlightText":       cmp.Or(ui.Highlight.Text, s.Foreground),
		"statusBarBackground": cmp.Or(ui.StatusBar.Background, windowBackground),
		"statusBarText":       cmp.Or(ui.StatusBar.Text, s.Foreground),
		"navigationFolder":    cmp.Or(ui.Navigation.Folder, ".orange"),
		"navigationActiveTab": cmp.Or(ui.Navigation.ActiveTab, ".orange"),
	}
	for name, color := range p {
		p[name] = ResolveColor(t, color)
	}
	return p
}

func channels(hex string) (int, int, int) {
	v, _ := strconv.ParseUint(strings.TrimPrefix(hex, "#")[:6], 16, 32)
	return int(v >> 16), int(v >> 8 & 0xFF), int(v & 0xFF)
}

func rgbList(hex, separator string) string {
	r, g, b := channels(hex)
	return fmt.Sprintf("%d%s%d%s%d", r, separator, g, separator, b)
}

func hsl(hex string) (int, int, int) {
	ri, gi, bi := channels(hex)
	r, g, b := float64(ri)/255, float64(gi)/255, float64(bi)/255
	high := math.Max(r, math.Max(g, b))
	low := math.Min(r, math.Min(g, b))
	delta := high - low
	light := (high + low) / 2
	if delta == 0 {
		return 0, 0, int(math.Round(light * 100))
	}

	var hue float64
	switch high {
	case r:
		hue = math.Mod((g-b)/delta+6, 6)
	case g:
		hue = (b-r)/delta + 2
	default:
		hue = (r-g)/delta + 4
	}
	saturation := delta / (1 - math.Abs(2*light-1))
	return int(hue * 60), int(math.Round(saturation * 100)), int(math.Round(light * 100))
}
