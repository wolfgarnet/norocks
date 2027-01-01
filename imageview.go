package main

import (
	"fmt"
	stdimage "image"
	"image/color"
	"math"
	"slices"

	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"github.com/wolfgarnet/norocks/codebase"
	"github.com/wolfgarnet/norocks/picture"
)

const (
	// squareSize is a square of what is behind an image, before scaling, and squaresSide
	// how many there are along a side of what they are drawn with.
	squareSize  = 8
	squaresSide = 32
	// fitMost is how much an image is enlarged at most by itself.
	fitMost = 16
)

// zooms are the sizes an image is shown in, besides the one that fits. Over its own size it
// is by whole numbers, so that every pixel of it is as large.
var zooms = []float64{1.0 / 16, 1.0 / 8, 1.0 / 4, 1.0 / 2, 1, 2, 3, 4, 6, 8, 12, 16, 24, 32, 48}

// imageView shows an image in the place of something else, enlarged with sharp pixels. It is
// moved by dragging and sized by the wheel.
type imageView struct {
	app    *app
	widget *widget.Widget
	// over gives the place it is shown in.
	over func() stdimage.Rectangle

	path  string
	stamp string
	about picture.About
	image *ebiten.Image
	// loading gives the pixels once they are read.
	loading chan loadedImage
	// problem is why there are none.
	problem error

	// scale is how large it is shown, 0 for as it fits, and middle the place of the image
	// in the middle of the view.
	scale  float64
	middle [2]float64
	// dragged is where the mouse was, while it is.
	dragged  *stdimage.Point
	turned   float64
	squares  *ebiten.Image
	squareOf color.Color
}

// loadedImage is what came of reading an image.
type loadedImage struct {
	pixels *stdimage.RGBA
	about  picture.About
	err    error
}

func newImageView(app *app, over func() stdimage.Rectangle) *imageView {
	return &imageView{app: app, over: over, widget: widget.NewWidget()}
}

// open reads an image of a folder, unless it is the one on show and as it was. "" is none.
func (view *imageView) open(folder string, path string) {
	stamp := ""
	if path != "" {
		stamp = codebase.Stamp(folder, path)
	}
	if path == view.path && stamp == view.stamp {
		return
	}
	if path != view.path {
		view.fit()
	}
	if view.image != nil {
		view.image.Deallocate()
	}
	view.path, view.stamp, view.image, view.about, view.loading, view.problem, view.dragged = path, stamp, nil, picture.About{}, nil, nil, nil
	if path == "" {
		return
	}
	loading := make(chan loadedImage, 1)
	view.loading = loading
	go func() {
		data, err := codebase.Bytes(folder, path, picture.FileMost)
		if err != nil {
			loading <- loadedImage{err: err}
			return
		}
		pixels, about, err := picture.Pixels(data)
		loading <- loadedImage{pixels: pixels, about: about, err: err}
	}()
}

// poll takes the pixels once they are read, and says whether anything came.
func (view *imageView) poll() bool {
	select {
	case read := <-view.loading:
		view.loading, view.about, view.problem = nil, read.about, read.err
		if read.err == nil {
			view.image = ebiten.NewImageFromImage(read.pixels)
			if view.scale == 0 {
				view.fit()
			}
		}
		return true
	default:
		return false
	}
}

// fit shows all of it again.
func (view *imageView) fit() {
	view.scale, view.middle = 0, [2]float64{float64(view.about.Width) / 2, float64(view.about.Height) / 2}
}

// fits is the size all of the image is seen in.
func (view *imageView) fits() float64 {
	rect := view.over()
	if view.about.Width == 0 || rect.Empty() {
		return 1
	}
	room := 2 * 12 * view.app.kit.Factor()
	scale := min((float64(rect.Dx())-room)/float64(view.about.Width), (float64(rect.Dy())-room)/float64(view.about.Height))
	if scale >= 1 {
		return min(fitMost, math.Floor(scale))
	}
	return max(scale, zooms[0]/4)
}

// size is how large it is shown now.
func (view *imageView) size() float64 {
	if view.scale > 0 {
		return view.scale
	}
	return view.fits()
}

// sizeSays is that in words.
func (view *imageView) sizeSays() string {
	if size := view.size(); size < 1 {
		return fmt.Sprintf("%.0f%%", size*100)
	}
	return fmt.Sprintf("x%.0f", view.size())
}

// zoom shows it some sizes larger, or for less than 0 smaller. What is at a point of the
// window stays there.
func (view *imageView) zoom(steps int, at stdimage.Point) {
	if view.image == nil || steps == 0 {
		return
	}
	was := view.size()
	size := was
	for range max(steps, -steps) {
		if steps > 0 {
			if next := slices.IndexFunc(zooms, func(each float64) bool { return each > size+1e-9 }); next >= 0 {
				size = zooms[next]
			}
			continue
		}
		smaller := size
		for _, each := range zooms {
			if each < size-1e-9 {
				smaller = each
			}
		}
		size = smaller
	}
	rect := view.over()
	across, down := float64(at.X)-float64(rect.Min.X+rect.Max.X)/2, float64(at.Y)-float64(rect.Min.Y+rect.Max.Y)/2
	if view.scale == 0 {
		view.fit() // it stands in the middle then
	}
	view.scale = size
	view.move(across/was-across/size, down/was-down/size)
}

// move has another place of the image in the middle, and never leaves it.
func (view *imageView) move(across float64, down float64) {
	view.middle[0] = max(0, min(float64(view.about.Width), view.middle[0]+across))
	view.middle[1] = max(0, min(float64(view.about.Height), view.middle[1]+down))
}

// centre is the middle of the place it is shown in.
func (view *imageView) centre() stdimage.Point {
	rect := view.over()
	return rect.Min.Add(rect.Size().Div(2))
}

// follow has the mouse drag it and the wheel size it.
func (view *imageView) follow() {
	point := stdimage.Pt(ebiten.CursorPosition())
	if view.image == nil || !ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
		view.dragged = nil
	}
	if view.image == nil {
		return
	}
	over := point.In(view.over())
	if over && inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		view.dragged = &point
	}
	if view.dragged != nil && *view.dragged != point {
		moved, size := point.Sub(*view.dragged), view.size()
		if view.scale == 0 {
			view.fit()
			view.scale = size
		}
		view.move(-float64(moved.X)/size, -float64(moved.Y)/size)
		view.dragged = &point
	}
	if !over || ebiten.IsKeyPressed(ebiten.KeyControl) || ebiten.IsKeyPressed(ebiten.KeyMeta) {
		view.turned = 0 // with Ctrl it is the page that is sized
		return
	}
	_, wheel := ebiten.Wheel()
	view.turned += wheel
	steps := int(view.turned)
	view.turned -= float64(steps)
	view.zoom(steps, point)
}

// place is where all of the image is on the window.
func (view *imageView) place() stdimage.Rectangle {
	size, middle := view.size(), view.centre()
	if view.scale == 0 {
		view.fit()
	}
	corner := stdimage.Pt(middle.X-int(math.Round(view.middle[0]*size)), middle.Y-int(math.Round(view.middle[1]*size)))
	return stdimage.Rectangle{Min: corner, Max: corner.Add(stdimage.Pt(max(1, int(math.Round(float64(view.about.Width)*size))), max(1, int(math.Round(float64(view.about.Height)*size)))))}
}

func (view *imageView) GetWidget() *widget.Widget { return view.widget }

func (view *imageView) PreferredSize() (int, int) { return 0, 0 }

func (view *imageView) SetLocation(rect stdimage.Rectangle) { view.widget.Rect = rect }

func (view *imageView) Validate() {}

func (view *imageView) Update(update *widget.UpdateObject) { view.widget.Update(update) }

// Render draws the image over squares that tell what is see-through.
func (view *imageView) Render(screen *ebiten.Image) {
	view.widget.Render(screen)
	rect := view.over().Intersect(screen.Bounds())
	if view.image == nil || rect.Empty() {
		return
	}
	on := screen.SubImage(rect).(*ebiten.Image)
	on.Fill(view.app.palette.Background)
	place := view.place()
	view.drawSquares(on, place.Intersect(rect), place.Min)
	options := &ebiten.DrawImageOptions{}
	options.GeoM.Scale(view.size(), view.size())
	options.GeoM.Translate(float64(place.Min.X), float64(place.Min.Y))
	if view.size() < 1 {
		options.Filter = ebiten.FilterLinear
	}
	on.DrawImage(view.image, options)
}

func (view *imageView) drawSquares(screen *ebiten.Image, within stdimage.Rectangle, corner stdimage.Point) {
	if within.Empty() {
		return
	}
	theme, side := view.app.palette, max(1, int(squareSize*view.app.kit.Factor()))
	whole := side * squaresSide
	if view.squares == nil || view.squares.Bounds().Dx() != whole || view.squareOf != theme.Raised {
		view.squareOf = theme.Raised
		pixels := stdimage.NewRGBA(stdimage.Rect(0, 0, whole, whole))
		inks := [2]color.Color{theme.Raised, mix(theme.Text, theme.Raised, 0.12)}
		for down := range whole {
			for across := range whole {
				pixels.Set(across, down, inks[(across/side+down/side)%2])
			}
		}
		view.squares = ebiten.NewImageFromImage(pixels)
	}
	onto := screen.SubImage(within).(*ebiten.Image)
	// Only those in sight: an image can be many times as large as the window.
	first := stdimage.Pt(corner.X+(within.Min.X-corner.X)/whole*whole, corner.Y+(within.Min.Y-corner.Y)/whole*whole)
	for down := first.Y; down < within.Max.Y; down += whole {
		for across := first.X; across < within.Max.X; across += whole {
			options := &ebiten.DrawImageOptions{}
			options.GeoM.Translate(float64(across), float64(down))
			onto.DrawImage(view.squares, options)
		}
	}
}

// bytesSay is how large a file is, in words.
func bytesSay(count int) string {
	switch {
	case count < 1000:
		return fmt.Sprintf("%d bytes", count)
	case count < 1000*1000:
		return fmt.Sprintf("%.0f kB", float64(count)/1000)
	}
	return fmt.Sprintf("%.1f MB", float64(count)/1000/1000)
}
