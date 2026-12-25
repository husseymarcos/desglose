// Package brandcolor picks a readable text color for a workspace's color.
package brandcolor

import (
	"math"
	"strconv"
)

const (
	white = "#ffffff"
	black = "#000000"
	// minContrast is what WCAG AA asks of normal text.
	minContrast = 4.5
)

// Text returns white when it reads well on a #rrggbb color, and black
// otherwise. One of the two always reaches the minimum contrast.
func Text(hex string) string {
	if 1.05/(luminance(hex)+0.05) >= minContrast {
		return white
	}
	return black
}

// luminance is WCAG's relative luminance, from 0 for black to 1 for white.
func luminance(hex string) float64 {
	if len(hex) != 7 {
		return 1
	}
	rgb, err := strconv.ParseUint(hex[1:], 16, 32)
	if err != nil {
		return 1
	}
	return 0.2126*linear(rgb>>16&0xff) + 0.7152*linear(rgb>>8&0xff) + 0.0722*linear(rgb&0xff)
}

func linear(channel uint64) float64 {
	c := float64(channel) / 255
	if c <= 0.04045 {
		return c / 12.92
	}
	return math.Pow((c+0.055)/1.055, 2.4)
}
