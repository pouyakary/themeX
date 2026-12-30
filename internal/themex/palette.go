package themex

// ColorName names a color that every palette has.
type ColorName string

const (
	Red    ColorName = "red"
	Green  ColorName = "green"
	Blue   ColorName = "blue"
	Pink   ColorName = "pink"
	Orange ColorName = "orange"

	Background    ColorName = "background"
	Foreground    ColorName = "foreground"
	Caret         ColorName = "caret"
	Invisibles    ColorName = "invisibles"
	LineHighlight ColorName = "lineHighlight"
	Selection     ColorName = "selection"
	Comment       ColorName = "comment"

	WindowBackground    ColorName = "windowBackground"
	WindowRaised        ColorName = "windowRaised"
	WindowBorder        ColorName = "windowBorder"
	WindowText          ColorName = "windowText"
	WindowMutedText     ColorName = "windowMutedText"
	HighlightBackground ColorName = "highlightBackground"
	HighlightText       ColorName = "highlightText"
	StatusBarBackground ColorName = "statusBarBackground"
	StatusBarText       ColorName = "statusBarText"
	NavigationFolder    ColorName = "navigationFolder"
	NavigationActiveTab ColorName = "navigationActiveTab"
)

type Palette map[ColorName]Color
