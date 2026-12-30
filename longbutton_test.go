package main

import (
	"encoding/json"
	stdimage "image"
	"strings"
	"testing"

	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestALongQuickAnswerIsReadWhole(t *testing.T) {
	long := "Compare drawing every piece ahead of time with drawing it as it is shown, for a board with forty pieces on a phone that is three years old, and say what it would take to change from one to the other later"
	path := "internal/" + strings.Repeat("deeply/nested/", 12) + "file.go"
	reply, err := json.Marshal(map[string]any{"title": "Pieces", "sections": []any{map[string]any{"title": "Both work", "body": "Yes."}}, "follow_ups": []string{long, path}})
	require.NoError(t, err)
	app, _ := atHome(t, string(reply))
	writes(t, app, "How do we draw the pieces?")
	for _, size := range []stdimage.Point{{X: 1280, Y: 820}, {X: 560, Y: 700}, {X: 1900, Y: 1000}, {X: 700, Y: 700}} {
		for range 5 {
			tick(t, app, size.X, size.Y)
		}
		found := 0
		walk(app.session.foot, func(each widget.PreferredSizeLocateableWidget, within stdimage.Rectangle) {
			button, ok := each.(*widget.Button)
			if !ok {
				return
			}
			label := button.Text()
			rect := button.GetWidget().Rect
			assert.True(t, rect.In(within), "%v: %q at %v is outside %v", size, label.Label, rect, within)
			wide, high := button.PreferredSize()
			assert.True(t, wide <= rect.Dx() && high <= rect.Dy(), "%v: %q needs %d by %d and has %v", size, label.Label, wide, high, rect)
			switch strings.ReplaceAll(label.Label, "\n", "") {
			case long:
				found++
				assert.Greater(t, high, 40, "on more lines than one")
			case path:
				found++
			}
		})
		assert.Equal(t, 2, found, "%v: every word is kept", size)
	}
	button := app.button("Short", "", app.palette.Button, app.palette.Text, func() {})
	place := &slot{width: 60}
	row := app.flow(place, button)
	_, narrow := row.PreferredSize()
	row.SetLocation(stdimage.Rect(0, 0, 400, 100))
	row.Render(ebiten.NewImage(8, 8)) // which lays it out
	assert.Equal(t, "Short", button.Text().Label)
	assert.Zero(t, button.Text().MaxWidth)
	assert.Positive(t, narrow)
}
