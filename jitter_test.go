package main

import (
	stdimage "image"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wolfgarnet/norocks/seek"
)

// TestAnImageStandsStill looks at it in every height: how much room there is for it must not
// follow from how large it is shown.
func TestAnImageStandsStill(t *testing.T) {
	app, _ := browsing(t, cause)
	page := app.browser
	drawnImage(t, app, "high.png", 32, 200)
	drawnImage(t, app, "wide.png", 432, 256)
	for _, path := range []string{"high.png", "wide.png"} {
		app.openFile(path, seek.Found{})
		until(t, app, "the image", func() bool { return page.image.image != nil })
		for _, width := range []int{820, 1280} {
			for height := 500; height < 900; height += 7 {
				screen := ebiten.NewImage(width, height)
				var places []stdimage.Rectangle
				for tick := range 24 {
					if tick == 16 {
						page.rebuild() // as for another reason
					}
					app.window.Layout(width, height)
					require.NoError(t, app.window.Update())
					app.window.Draw(screen)
					if tick >= 8 {
						places = append(places, page.image.place())
						assert.False(t, page.changed, "%s in %d x %d is made again", path, width, height)
					}
				}
				for _, each := range places {
					if each != places[0] {
						assert.Fail(t, "it moves", "%s in %d x %d: %v", path, width, height, places)
						break
					}
				}
				screen.Deallocate()
			}
		}
	}
}
