package main

import (
	"image/color"
	"strings"

	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2/text/v2"

	"github.com/wolfgarnet/pixframe/widgets"
)

// longWords is from where what the user wrote is long: so much in a strong
// colour is hard to read.
const longWords = 280

// yours is the colour of something the user said, and of its letters.
func (app *app) yours(value string) (color.Color, color.Color) {
	theme := app.palette
	if len([]rune(value)) >= longWords {
		return mix(theme.Accent, theme.Background, 0.16), theme.Text
	}
	return theme.Accent, theme.OnKind
}

// bubble is a message, only as wide as it needs: the user's at the right,
// the agent's at the left.
func (app *app) bubble(room float64, value string, fill color.Color, ink color.Color, mine bool) *widget.Container {
	factor := app.kit.Factor()
	widest := 0.0
	for line := range strings.SplitSeq(value, "\n") {
		length, _ := text.Measure(line, *app.kit.TextFace(), 0)
		widest = max(widest, length)
	}
	if !mine && hasTable(value) {
		widest = room
	}
	// A little over, as a text wraps when it just fits.
	width := min(widest+(bubbleRoom+10)*factor, room*bubbleShare)
	rest := max(0, (room-width)/factor)

	inside := &slot{width: int(width - bubbleRoom*factor)}
	box := app.column(8, app.kit.Insets(bubbleRoom/2, bubbleRoom/2, 8, 8))
	app.kit.Background(box, func(scale float64) *image.NineSlice {
		return widgets.RoundedImage(fill, nil, int(cardRadius*scale), 0)
	})
	if mine {
		box.AddChild(app.readable(app.kit, value, ink, inside))
	} else {
		box.AddChild(app.markdown(value, inside)...)
	}
	sides := app.kit.Insets(0, rest, 0, 0)
	if mine {
		sides = app.kit.Insets(rest, 0, 0, 0)
	}
	holder := app.column(0, sides)
	holder.AddChild(box)
	return holder
}
