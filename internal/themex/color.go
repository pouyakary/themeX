package themex

import (
	"encoding/hex"
	"fmt"
	"math"
	"strings"
)

// Color is a parsed color. The zero value means that no color is set.
type Color struct {
	R, G, B, A uint8
	digits     uint8 // in its hex form: 6, or 8 when the author gave an alpha
}

var (
	black = Color{A: 0xFF, digits: 6}
	white = Color{R: 0xFF, G: 0xFF, B: 0xFF, A: 0xFF, digits: 6}
)

// ParseColor reads RRGGBB or RRGGBBAA, with or without a leading #.
func ParseColor(s string) (Color, bool) {
	channels, err := hex.DecodeString(strings.TrimPrefix(strings.TrimSpace(s), "#"))
	if err != nil {
		return Color{}, false
	}
	switch len(channels) {
	case 3:
		return Color{channels[0], channels[1], channels[2], 0xFF, 6}, true
	case 4:
		return Color{channels[0], channels[1], channels[2], channels[3], 8}, true
	}
	return Color{}, false
}

func (c Color) IsSet() bool { return c.digits > 0 }

// String returns #RRGGBB or #RRGGBBAA, or "" when no color is set.
func (c Color) String() string {
	switch c.digits {
	case 0:
		return ""
	case 6:
		return fmt.Sprintf("#%02X%02X%02X", c.R, c.G, c.B)
	}
	return fmt.Sprintf("#%02X%02X%02X%02X", c.R, c.G, c.B, c.A)
}

// MarshalText makes JSON hold the hex form.
func (c Color) MarshalText() ([]byte, error) {
	return []byte(c.String()), nil
}

// HSL returns the hue in degrees, and the saturation and lightness in percent.
func (c Color) HSL() (int, int, int) {
	r, g, b := float64(c.R)/255, float64(c.G)/255, float64(c.B)/255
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
