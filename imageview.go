package main

import (
	"fmt"
	stdimage "image"
	"image/color"
	"math"
	"slices"
	"strings"

	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"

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
	// pressMost is how far the mouse moves at most in a press that isn't a drag.
	pressMost = 4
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
	// player shows the frames in it, where they are known, and wrong is why they aren't.
	player player
	wrong  error
	// loading gives the pixels once they are read.
	loading chan loadedImage
	// problem is why there are none.
	problem error

	// scale is how large it is shown, 0 for as it fits, and middle the place of the image
	// in the middle of the view.
	scale  float64
	middle [2]float64
	// dragged is where the mouse was, while it is.
	dragged *stdimage.Point
	// pressed is where the mouse went down; nil once it was dragged from there.
	pressed *stdimage.Point
	turned  float64
	// sought is what to show of it once it is read, "" for nothing in particular.
	sought string
}

// loadedImage is what came of reading an image.
type loadedImage struct {
	picture.Opened
	err error
}

func newImageView(app *app, over func() stdimage.Rectangle) *imageView {
	return &imageView{app: app, over: over, widget: widget.NewWidget(), player: player{app: app, move: -1}}
}

// open reads an image of a folder, unless it is the one on show and as it was. "" is none.
func (view *imageView) open(folder string, path string) {
	stamp := ""
	if path != "" {
		stamp = stampOf(folder, path)
	}
	if path == view.path && stamp == view.stamp {
		return
	}
	if path != view.path {
		view.sought, view.player.move = "", -1
		view.fit()
	}
	view.drop()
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
		beside, err := codebase.Bytes(folder, picture.SheetOf(path), picture.SheetMost)
		if err != nil {
			beside = nil // most images have none
		}
		opened, err := picture.Open(path, data, beside)
		loading <- loadedImage{Opened: opened, err: err}
	}()
}

// poll takes the pixels once they are read, and says whether anything came.
func (view *imageView) poll() bool {
	select {
	case read := <-view.loading:
		view.loading, view.about, view.problem, view.wrong = nil, read.About, read.err, read.Wrong
		if read.err == nil {
			view.image = ebiten.NewImageFromImage(read.Pixels)
			view.cut(read.Opened)
			view.fit()
		}
		return true
	default:
		return false
	}
}

// drop lets go of the pixels.
func (view *imageView) drop() {
	if view.image != nil {
		view.image.Deallocate()
	}
	for _, each := range view.player.cuts {
		each.Deallocate() // nothing, for one that is a part of the image
	}
	view.player.cuts, view.player.sheet, view.player.hidden = nil, nil, nil
	view.wrong, view.pressed = nil, nil
}

// cut takes the frames that are told of, and shows the first animation there is.
func (view *imageView) cut(opened picture.Opened) {
	player := &view.player
	player.sheet, player.hidden = opened.Sheet, map[int]bool{}
	if opened.Sheet == nil {
		player.pick(-1)
		return
	}
	player.cuts = cutsOf(view.image, opened)
	player.pick(slices.IndexFunc(opened.Sheet.Moves, func(each picture.Move) bool { return len(each.Steps) > 1 }))
	view.seek(view.sought)
}

// seek shows an animation or a frame by its name, at once or when the image is read.
func (view *imageView) seek(name string) {
	view.sought = name
	sheet := view.player.sheet
	if name == "" || sheet == nil {
		return
	}
	view.sought = ""
	if move := slices.IndexFunc(sheet.Moves, func(each picture.Move) bool { return strings.EqualFold(each.Name, name) }); move >= 0 {
		view.pick(move)
		return
	}
	if frame := slices.IndexFunc(sheet.Frames, func(each picture.Frame) bool { return strings.EqualFold(each.Name, name) }); frame >= 0 {
		view.pickFrame(frame)
	}
}

// pick shows a move of it, or for -1 the whole image.
func (view *imageView) pick(move int) {
	view.player.pick(move)
	view.fit()
}

// extent is how large what is on show is: the image, or a picture in it.
func (view *imageView) extent() stdimage.Point {
	if move := view.player.now(); move != nil {
		return view.player.sheet.Whole(*move)
	}
	return stdimage.Pt(view.about.Width, view.about.Height)
}

// area is where that is shown: over the frames under it.
func (view *imageView) area() stdimage.Rectangle {
	rect := view.over()
	if strip := view.player.strip(rect); !strip.Empty() {
		rect.Max.Y = strip.Min.Y
	}
	return rect
}

// fit shows all of it again.
func (view *imageView) fit() {
	extent := view.extent()
	view.scale, view.middle = 0, [2]float64{float64(extent.X) / 2, float64(extent.Y) / 2}
}

// fits is the size all of the image is seen in.
func (view *imageView) fits() float64 {
	rect, extent := view.area(), view.extent()
	if extent.X == 0 || rect.Empty() {
		return 1
	}
	room := 2 * 12 * view.app.kit.Factor()
	scale := min((float64(rect.Dx())-room)/float64(extent.X), (float64(rect.Dy())-room)/float64(extent.Y))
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
	rect := view.area()
	across, down := float64(at.X)-float64(rect.Min.X+rect.Max.X)/2, float64(at.Y)-float64(rect.Min.Y+rect.Max.Y)/2
	if view.scale == 0 {
		view.fit() // it stands in the middle then
	}
	view.scale = size
	view.move(across/was-across/size, down/was-down/size)
}

// move has another place of the image in the middle, and never leaves it.
func (view *imageView) move(across float64, down float64) {
	extent := view.extent()
	view.middle[0] = max(0, min(float64(extent.X), view.middle[0]+across))
	view.middle[1] = max(0, min(float64(extent.Y), view.middle[1]+down))
}

// centre is the middle of the place it is shown in.
func (view *imageView) centre() stdimage.Point {
	rect := view.area()
	return rect.Min.Add(rect.Size().Div(2))
}

// follow has the mouse drag it and the wheel size it.
func (view *imageView) follow() {
	point := stdimage.Pt(ebiten.CursorPosition())
	if view.pressed != nil && !ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
		view.press(*view.pressed)
		view.pressed = nil
	}
	if view.image == nil || !ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
		view.dragged = nil
	}
	if view.image == nil {
		return
	}
	over := point.In(view.area())
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		if over {
			view.dragged, view.pressed = &point, &point
		} else {
			view.player.pressStrip(view.player.strip(view.over()), point)
		}
	}
	if view.pressed != nil && !point.In(stdimage.Rect(-pressMost, -pressMost, pressMost+1, pressMost+1).Add(*view.pressed)) {
		view.pressed = nil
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

// frameAt is the frame at a point of the whole image, where it is shown; -1 for none.
func (view *imageView) frameAt(point stdimage.Point) int {
	if view.player.sheet == nil || view.player.now() != nil || !point.In(view.area()) || len(view.player.cuts) == 0 || view.about.Kind == "gif" {
		return -1
	}
	from, size := point.Sub(view.place().Min), view.size()
	at := stdimage.Pt(int(math.Floor(float64(from.X)/size)), int(math.Floor(float64(from.Y)/size)))
	return slices.IndexFunc(view.player.sheet.Frames, func(each picture.Frame) bool { return at.In(each.At) })
}

// press shows the animation a frame of the sheet is in, standing still at that frame.
func (view *imageView) press(point stdimage.Point) bool {
	frame := view.frameAt(point)
	return frame >= 0 && view.pickFrame(frame)
}

// pickFrame shows the animation a frame is in, at that frame; false when it is in none.
func (view *imageView) pickFrame(frame int) bool {
	move, step := view.player.sheet.Of(frame)
	if move < 0 {
		return false
	}
	view.pick(move)
	view.player.stopAt(step)
	return true
}

// place is where all of what is on show is on the window.
func (view *imageView) place() stdimage.Rectangle {
	size, middle, extent := view.size(), view.centre(), view.extent()
	if view.scale == 0 {
		view.fit()
	}
	corner := stdimage.Pt(middle.X-int(math.Round(view.middle[0]*size)), middle.Y-int(math.Round(view.middle[1]*size)))
	return stdimage.Rectangle{Min: corner, Max: corner.Add(stdimage.Pt(max(1, int(math.Round(float64(extent.X)*size))), max(1, int(math.Round(float64(extent.Y)*size)))))}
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
	whole := screen.SubImage(rect).(*ebiten.Image)
	whole.Fill(view.app.palette.Background)
	area := view.area().Intersect(rect)
	if area.Empty() {
		return
	}
	on, place := screen.SubImage(area).(*ebiten.Image), view.place()
	view.app.squares.draw(view.app, on, place.Intersect(area), place.Min)
	if move := view.player.now(); move != nil {
		view.player.draw(on, move.Steps[view.player.step], float64(place.Min.X), float64(place.Min.Y), view.size())
		view.player.drawStrip(whole, view.player.strip(view.over()))
		return
	}
	options := &ebiten.DrawImageOptions{}
	options.GeoM.Scale(view.size(), view.size())
	options.GeoM.Translate(float64(place.Min.X), float64(place.Min.Y))
	if view.size() < 1 {
		options.Filter = ebiten.FilterLinear
	}
	on.DrawImage(view.image, options)
	if frame := view.frameAt(stdimage.Pt(ebiten.CursorPosition())); frame >= 0 {
		at, size := view.player.sheet.Frames[frame].At, float32(view.size())
		vector.StrokeRect(on, float32(place.Min.X)+float32(at.Min.X)*size, float32(place.Min.Y)+float32(at.Min.Y)*size, float32(at.Dx())*size, float32(at.Dy())*size,
			float32(max(1, 2*view.app.kit.Factor())), view.app.palette.Accent, false)
	}
}

// says is how what is on show is shown, and where in it one is.
func (view *imageView) says() string {
	says := "Shown " + view.sizeSays()
	if step := view.player.says(); step != "" {
		return says + ". " + step
	}
	if frame := view.frameAt(stdimage.Pt(ebiten.CursorPosition())); frame >= 0 {
		return says + ". Press to see: " + brief(view.player.sheet.Frames[frame].Name, 60)
	}
	return says + ". Drag it to move it"
}

// squares are what is drawn behind what is see-through.
type squares struct {
	image *ebiten.Image
	// ink is what they were made with.
	ink color.Color
}

// draw draws them within a place, from a corner.
func (squares *squares) draw(app *app, screen *ebiten.Image, within stdimage.Rectangle, corner stdimage.Point) {
	if within.Empty() {
		return
	}
	theme, side := app.palette, max(1, int(squareSize*app.kit.Factor()))
	whole := side * squaresSide
	if squares.image == nil || squares.image.Bounds().Dx() != whole || squares.ink != theme.Raised {
		squares.ink = theme.Raised
		pixels := stdimage.NewRGBA(stdimage.Rect(0, 0, whole, whole))
		inks := [2]color.Color{theme.Raised, mix(theme.Text, theme.Raised, 0.12)}
		for down := range whole {
			for across := range whole {
				pixels.Set(across, down, inks[(across/side+down/side)%2])
			}
		}
		squares.image = ebiten.NewImageFromImage(pixels)
	}
	onto := screen.SubImage(within).(*ebiten.Image)
	// Only those in sight: an image can be many times as large as the window.
	first := stdimage.Pt(corner.X+(within.Min.X-corner.X)/whole*whole, corner.Y+(within.Min.Y-corner.Y)/whole*whole)
	for down := first.Y; down < within.Max.Y; down += whole {
		for across := first.X; across < within.Max.X; across += whole {
			options := &ebiten.DrawImageOptions{}
			options.GeoM.Translate(float64(across), float64(down))
			onto.DrawImage(squares.image, options)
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
