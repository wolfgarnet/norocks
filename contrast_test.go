package main

import (
	"image/color"
	"math"
)

// contrast is the WCAG contrast ratio of two colours.
func contrast(first color.Color, second color.Color) float64 {
	luminance := func(colour color.Color) float64 {
		red, green, blue, _ := colour.RGBA()
		linear := func(value uint32) float64 {
			part := float64(value) / 0xffff
			if part <= 0.04045 {
				return part / 12.92
			}
			return math.Pow((part+0.055)/1.055, 2.4)
		}
		return 0.2126*linear(red) + 0.7152*linear(green) + 0.0722*linear(blue)
	}
	light, dark := luminance(first), luminance(second)
	return (max(light, dark) + 0.05) / (min(light, dark) + 0.05)
}
