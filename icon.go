package main

import (
	"image"
	"image/color"
	"math"
)

// iconSize is the icon's side in pixels; pixframe.SetIcon makes the sizes
// desktops ask for from it.
const iconSize = 256

// iconSamples is how many samples a pixel's side takes, for smooth edges.
const iconSamples = 4

// bar is a rounded bar of the icon, in units of its side.
type bar struct {
	left, top, right, bottom float64
	colour                   color.NRGBA
}

// iconBars are a reply cut into parts: a stack of cards in the kinds'
// colours.
var iconBars = []bar{
	{0.18, 0.20, 0.82, 0.34, hex(0x6cb6ff)},
	{0.18, 0.40, 0.68, 0.54, hex(0xc99bff)},
	{0.18, 0.60, 0.76, 0.74, hex(0x5fd6a2)},
}

// appIcon is the app's icon, drawn here so there is no image to keep.
func appIcon() image.Image {
	icon := image.NewNRGBA(image.Rect(0, 0, iconSize, iconSize))
	for y := range iconSize {
		for x := range iconSize {
			var red, green, blue, covered float64
			for sample := range iconSamples * iconSamples {
				across := (float64(x) + (float64(sample%iconSamples)+0.5)/iconSamples) / iconSize
				down := (float64(y) + (float64(sample/iconSamples)+0.5)/iconSamples) / iconSize
				colour, ok := iconAt(across, down)
				if !ok {
					continue
				}
				red += float64(colour.R)
				green += float64(colour.G)
				blue += float64(colour.B)
				covered++
			}
			if covered == 0 {
				continue
			}
			icon.SetNRGBA(x, y, color.NRGBA{
				R: uint8(red / covered), G: uint8(green / covered), B: uint8(blue / covered),
				A: uint8(255 * covered / (iconSamples * iconSamples)),
			})
		}
	}
	return icon
}

// iconAt is the icon's colour at a point in units of its side, and whether
// the icon covers it.
func iconAt(across float64, down float64) (color.NRGBA, bool) {
	if !insideRounded(across, down, bar{left: 0.04, top: 0.04, right: 0.96, bottom: 0.96}, 0.2) {
		return color.NRGBA{}, false
	}
	for _, card := range iconBars {
		if insideRounded(across, down, card, 0.05) {
			return card.colour, true
		}
	}
	return hex(0x2b2150), true
}

// insideRounded says whether a point is in a bar with rounded corners.
func insideRounded(across float64, down float64, box bar, radius float64) bool {
	nearestX := math.Max(box.left+radius, math.Min(across, box.right-radius))
	nearestY := math.Max(box.top+radius, math.Min(down, box.bottom-radius))
	return math.Hypot(across-nearestX, down-nearestY) <= radius
}
