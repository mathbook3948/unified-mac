package menubar

import (
	"fmt"
	"strconv"
	"strings"
)

// The tints a Look can have.
const (
	TintNone     = ""
	TintSolid    = "solid"
	TintGradient = "gradient"
)

// Look is how the menu bar is tinted. Tint is TintNone, TintSolid in
// Color, or TintGradient from Color on the left to Color2 on the right,
// at Opacity from 0 to 1. Rounded draws the tint as a capsule, and Border
// outlines it in BorderColor. Colors are "#RRGGBB".
type Look struct {
	Tint        string  `json:"tint,omitempty"`
	Color       string  `json:"color,omitempty"`
	Color2      string  `json:"color2,omitempty"`
	Opacity     float64 `json:"opacity,omitempty"`
	Rounded     bool    `json:"rounded,omitempty"`
	Border      bool    `json:"border,omitempty"`
	BorderColor string  `json:"borderColor,omitempty"`
}

// DefaultLook is untinted, with colors ready for when a tint is picked.
func DefaultLook() Look {
	return Look{Color: "#FF3366", Color2: "#3366FF", Opacity: 0.5, BorderColor: "#FFFFFF"}
}

// Filled returns l with any missing color or opacity taken from
// DefaultLook, as for settings saved before the look existed.
func (l Look) Filled() Look {
	d := DefaultLook()
	if l.Color == "" {
		l.Color = d.Color
	}
	if l.Color2 == "" {
		l.Color2 = d.Color2
	}
	if l.Opacity == 0 {
		l.Opacity = d.Opacity
	}
	if l.BorderColor == "" {
		l.BorderColor = d.BorderColor
	}
	return l
}

// ParseColor reads "#RRGGBB" as red, green and blue from 0 to 1.
func ParseColor(hex string) (r, g, b float64, err error) {
	s := strings.TrimPrefix(hex, "#")
	if len(s) != 6 {
		return 0, 0, 0, fmt.Errorf("color %q: want #RRGGBB", hex)
	}
	v, err := strconv.ParseUint(s, 16, 32)
	if err != nil {
		return 0, 0, 0, fmt.Errorf("color %q: %w", hex, err)
	}
	return float64(v>>16&0xff) / 255, float64(v>>8&0xff) / 255, float64(v&0xff) / 255, nil
}

// FormatColor writes red, green and blue from 0 to 1 as "#RRGGBB".
func FormatColor(r, g, b float64) string {
	c := func(x float64) int { return int(min(max(x, 0), 1)*255 + 0.5) }
	return fmt.Sprintf("#%02X%02X%02X", c(r), c(g), c(b))
}
