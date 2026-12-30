package main

import (
	"image/color"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/wolfgarnet/productmanager/part"
)

func TestEveryIconIsDrawn(t *testing.T) {
	names := append([]string{iconGoal, iconToday, iconAcross, iconDown}, part.Icons...)
	assert.Len(t, iconLines, len(names))
	for _, name := range names {
		made := drawLines(iconLines[name], 32, color.Black)
		covered := 0
		for index := 3; index < len(made.Pix); index += 4 {
			covered += int(made.Pix[index])
		}
		share := float64(covered) / 255 / (32 * 32)
		assert.Greater(t, share, 0.03, name)
		assert.Less(t, share, 0.6, name)
		for edge := range 32 {
			assert.Zero(t, made.NRGBAAt(edge, 0).A, "%s is cut", name)
			assert.Zero(t, made.NRGBAAt(31, edge).A, "%s is cut", name)
		}
	}
}
