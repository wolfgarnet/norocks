package main

import (
	"errors"
	"fmt"
	stdimage "image"
	"path"
	"slices"
	"time"

	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"

	"github.com/wolfgarnet/pixframe/widgets"

	"github.com/wolfgarnet/norocks/codebase"
	"github.com/wolfgarnet/norocks/part"
	"github.com/wolfgarnet/norocks/picture"
	"github.com/wolfgarnet/norocks/question"
)

const (
	// aloneHigh is how high one image beside words is, and rowHigh and rowWide one of
	// several, before scaling.
	aloneHigh = 240
	rowHigh   = 140
	rowWide   = 210
	// heldMost is how many pixels of images beside words are kept, and sightedKept how
	// many of what was found out about them.
	heldMost    = 48 << 20
	sightedKept = 300
	// listedFor is how long the list of a project's images is taken to hold.
	listedFor = time.Minute
)

// sighted is an image that is named, as it was found.
type sighted struct {
	folder string
	path   string
	about  picture.About
	// move is what of it is shown; nil for all of the image. sheet is what it is in.
	sheet *picture.Sheet
	move  *picture.Move
	// gone is why it can't be shown, "" when it can.
	gone string
	// why is the same without the name of the file, where that is beside it.
	why   string
	stamp string
	// most is how many pixels a side of it needs at most, when it is one of many; 0 for all.
	// One with frames is kept whole, as they are cut from it.
	most int
}

// extent is how large what is shown of it is.
func (seen sighted) extent() stdimage.Point {
	if seen.move != nil {
		return seen.sheet.Whole(*seen.move)
	}
	return stdimage.Pt(seen.about.Width, seen.about.Height)
}

// stampOf tells an image and its sheet from what they were.
func stampOf(folder string, path string) string {
	return codebase.Stamp(folder, path) + " " + codebase.Stamp(folder, picture.SheetOf(path))
}

// sight finds an image that is named. Only what is there is said to be: a name that isn't in
// its sheet shows nothing in its place.
func (app *app) sight(folder string, spot part.Spot) sighted {
	key, stamp := folder+"\n"+spotKey(spot), stampOf(folder, spot.File)
	if kept, ok := app.sightings[key]; ok && kept.stamp == stamp {
		return kept
	}
	seen := sightOf(folder, spot)
	seen.stamp = stamp
	if len(app.sightings) >= sightedKept {
		clear(app.sightings)
	}
	app.sightings[key] = seen
	return seen
}

func sightOf(folder string, spot part.Spot) sighted {
	seen := sighted{folder: folder, path: spot.File}
	data, err := codebase.Bytes(folder, spot.File, picture.FileMost)
	if err != nil {
		seen.gone, seen.why = spot.File+" isn't there, or can't be read", "It isn't there, or can't be read"
		return seen
	}
	if seen.about, err = picture.Look(data); err != nil {
		if picture.IsAseprite(spot.File) {
			err = picture.ErrAseprite
		}
		seen.gone, seen.why = codebase.Unshown(spot.File, err).Error(), sentence(err.Error())
		return seen
	}
	beside, err := codebase.Bytes(folder, picture.SheetOf(spot.File), picture.SheetMost)
	if err != nil {
		beside = nil
	}
	sheet, err := picture.Told(spot.File, data, beside, seen.about)
	if sheet == nil {
		if spot.Shows != "" {
			seen.gone = fmt.Sprintf("There is no “%s” in %s", spot.Shows, spot.File)
			if err != nil && !errors.Is(err, picture.ErrNoSheet) {
				seen.gone += ": " + err.Error()
			}
		}
		return seen
	}
	seen.sheet = sheet
	switch {
	case spot.Shows != "":
		if seen.move = sheet.Named(spot.Shows); seen.move == nil {
			seen.gone = fmt.Sprintf("There is no “%s” in %s", spot.Shows, spot.File)
		}
	case seen.about.Kind == "gif":
		seen.move = &sheet.Moves[0]
	}
	return seen
}

// heldImage is an image that is shown beside words, with its frames.
type heldImage struct {
	image   *ebiten.Image
	cuts    []*ebiten.Image
	loading chan picture.Opened
	pixels  int
	// used is when it was last drawn.
	used time.Time
}

// held is an image with its frames; nil until they are read. It is asked for each time it is
// drawn, so those no one sees can be let go of.
func (app *app) held(seen sighted) *heldImage {
	if seen.sheet != nil {
		seen.most = 0
	}
	key := fmt.Sprint(seen.folder, "\n", seen.path, "\n", seen.stamp, "\n", seen.most)
	one := app.images[key]
	if one == nil {
		one = &heldImage{loading: make(chan picture.Opened, 1), pixels: seen.about.Width * seen.about.Height}
		if seen.about.Kind == "gif" && seen.sheet != nil {
			one.pixels *= 1 + len(seen.sheet.Frames)
		}
		if longest := max(seen.about.Width, seen.about.Height); seen.most > 0 && longest > seen.most {
			one.pixels = one.pixels / longest * seen.most / longest * seen.most
		}
		app.makeRoom(one.pixels)
		app.images[key] = one
		go func(loading chan picture.Opened) {
			app.reading <- struct{}{} // a large one takes much memory while it is read
			defer func() { <-app.reading }()
			data, err := codebase.Bytes(seen.folder, seen.path, picture.FileMost)
			if err != nil {
				loading <- picture.Opened{}
				return
			}
			beside, err := codebase.Bytes(seen.folder, picture.SheetOf(seen.path), picture.SheetMost)
			if err != nil {
				beside = nil
			}
			opened, _ := picture.Open(seen.path, data, beside) // nothing is drawn of one that fails
			if seen.most > 0 && opened.Pixels != nil {
				opened.Pixels, opened.Sheet = picture.Small(opened.Pixels, seen.most), nil
			}
			loading <- opened
		}(one.loading)
	}
	one.used = time.Now()
	select {
	case opened := <-one.loading:
		if one.loading = nil; opened.Pixels != nil {
			one.image = ebiten.NewImageFromImage(opened.Pixels)
			one.cuts = cutsOf(one.image, opened)
		}
	default:
	}
	if one.image == nil {
		return nil
	}
	return one
}

// makeRoom lets go of the images that were drawn the longest ago, until another fits. Those
// on show stay, whatever they take.
func (app *app) makeRoom(pixels int) {
	for _, each := range app.images {
		pixels += each.pixels
	}
	for pixels > heldMost {
		oldest := ""
		for key, each := range app.images {
			if time.Since(each.used) > time.Second && (oldest == "" || each.used.Before(app.images[oldest].used)) {
				oldest = key
			}
		}
		if oldest == "" {
			return
		}
		one := app.images[oldest]
		for _, each := range one.cuts {
			each.Deallocate()
		}
		if one.image != nil {
			one.image.Deallocate()
		}
		pixels -= one.pixels
		delete(app.images, oldest)
	}
}

// cutsOf are the frames of an image.
func cutsOf(whole *ebiten.Image, opened picture.Opened) []*ebiten.Image {
	if opened.Sheet == nil {
		return nil
	}
	var cuts []*ebiten.Image
	for index, each := range opened.Sheet.Frames {
		if opened.Frames != nil {
			cuts = append(cuts, ebiten.NewImageFromImage(opened.Frames[index]))
			continue
		}
		cuts = append(cuts, whole.SubImage(each.At).(*ebiten.Image))
	}
	return cuts
}

// shownImage is an image beside words, as large as there is room for. An animation plays
// while the mouse is over it, and else stands at its first frame.
type shownImage struct {
	*widget.Container
	app    *app
	seen   sighted
	player player
}

func (app *app) newShownImage(seen sighted, width int, high int) *shownImage {
	made := &shownImage{app: app, seen: seen, player: player{app: app, sheet: seen.sheet, move: 0}}
	if seen.move != nil {
		made.player.only = seen.move
	}
	made.Container = widget.NewContainer(widget.ContainerOpts.WidgetOpts(
		widget.WidgetOpts.MinSize(width, high), widget.WidgetOpts.LayoutData(widget.RowLayoutData{Stretch: true})))
	return made
}

// Render draws it, over squares where it is see-through.
func (shown *shownImage) Render(screen *ebiten.Image) {
	shown.Container.Render(screen)
	rect := shown.GetWidget().Rect
	within, extent := rect.Intersect(screen.Bounds()), shown.seen.extent()
	if within.Empty() || extent.X <= 0 || extent.Y <= 0 {
		return
	}
	size := min(float64(rect.Dx())/float64(extent.X), float64(rect.Dy())/float64(extent.Y))
	if size >= 1 {
		size = min(fitMost, float64(int(size)))
	}
	wide, high := int(float64(extent.X)*size), int(float64(extent.Y)*size)
	corner := rect.Min.Add(stdimage.Pt((rect.Dx()-wide)/2, (rect.Dy()-high)/2))
	on := screen.SubImage(within).(*ebiten.Image)
	shown.app.squares.draw(shown.app, on, stdimage.Rectangle{Min: corner, Max: corner.Add(stdimage.Pt(wide, high))}.Intersect(within), corner)
	held := shown.app.held(shown.seen)
	if held == nil {
		return
	}
	if shown.seen.move == nil {
		options := &ebiten.DrawImageOptions{}
		drawn := held.image.Bounds() // it may be kept smaller than it is
		options.GeoM.Scale(float64(wide)/float64(drawn.Dx()), float64(high)/float64(drawn.Dy()))
		options.GeoM.Translate(float64(corner.X), float64(corner.Y))
		if size < 1 {
			options.Filter = ebiten.FilterLinear
		}
		on.DrawImage(held.image, options)
		return
	}
	shown.follow(stdimage.Pt(ebiten.CursorPosition()).In(within), time.Now())
	shown.player.cuts = held.cuts
	if len(held.cuts) == len(shown.seen.sheet.Frames) {
		shown.player.draw(on, shown.seen.move.Steps[shown.player.step], float64(corner.X), float64(corner.Y), size)
	}
}

// follow plays it while the mouse is over it.
func (shown *shownImage) follow(over bool, now time.Time) {
	player := &shown.player
	if !over || shown.app.still {
		player.stopAt(0)
		player.last = time.Time{}
		return
	}
	player.playing = true
	player.tick(now)
}

// addShown has the images named with something beside each other, and gives what is left:
// the code. scope is where what is said belongs.
func (app *app) addShown(onto *widget.Container, scope string, spots []part.Spot, within *slot) []part.Spot {
	images, rest := part.Imaged(spots), part.Coded(spots)
	folder := app.codeFolder(scope)
	if len(images) == 0 || folder == "" {
		return rest
	}
	factor := app.kit.Factor()
	wide, high := within.width, int(aloneHigh*factor)
	if len(images) > 1 {
		wide, high = min(within.width, int(rowWide*factor)), int(rowHigh*factor)
	}
	var row []widget.PreferredSizeLocateableWidget
	for _, each := range images {
		row = append(row, app.imageBox(folder, each, wide, high))
	}
	if len(row) == 1 {
		onto.AddChild(row[0])
	} else {
		onto.AddChild(app.flow(within, row...))
	}
	return rest
}

// imageBox is an image with what is said of it under it.
func (app *app) imageBox(folder string, spot part.Spot, wide int, high int) *widget.Container {
	theme, seen := app.palette, app.sight(folder, spot)
	box := app.column(4, app.kit.InsetsSimple(12))
	app.kit.Background(box, func(scale float64) *image.NineSlice {
		return widgets.EdgedImage(theme.Background, theme.Border, int(pieceRadius*scale), max(1, int(scale)))
	})
	inside := &slot{width: max(1, wide-int(24*app.kit.Factor()))}
	if seen.gone != "" {
		box.AddChild(app.wrapped(app.small, seen.gone, theme.Risk, inside))
	} else {
		box.AddChild(app.newShownImage(seen, inside.width, high))
	}
	// It is as wide as it is to be, also with no image in it.
	box.AddChild(widget.NewContainer(widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.MinSize(inside.width, 0))))
	box.AddChild(app.wrapped(app.kit, spot.Note, theme.Text, inside))
	if seen.gone == "" {
		lead := path.Base(spot.File)
		if seen.move != nil && spot.Shows != "" {
			lead = seen.move.Name + " · " + lead
		}
		tip := spot.File
		if seen.move != nil && len(seen.move.Steps) > 1 {
			tip += "\n" + counted(len(seen.move.Steps), "frame") + ". It plays with the mouse over it"
		}
		if folder == app.project.Folder {
			box.AddChild(app.flow(inside, app.small.FlatButton(lead, tip+"\nPress to open it on the Code page", func() { app.openImage(spot) })))
		} else {
			box.AddChild(app.wrapped(app.small, lead, theme.Dim, inside)) // in the folder of a build
		}
	}
	return box
}

// openImage shows an image that is named on the Code page, at what was shown of it.
func (app *app) openImage(spot part.Spot) {
	if app.talk.isOpen() {
		app.talk.close()
	}
	app.guides.close()
	app.components.close()
	app.gallery.close()
	app.lookInto(func() {
		app.browser.open(question.Place{File: spot.File})
		app.browser.image.seek(spot.Shows)
	})
}

// imageList is the images there are in the application's folder.
type imageList struct {
	folder  string
	paths   []string
	when    time.Time
	loading chan []string
}

// imagesThere are the images of the project, as last listed; they are listed in the
// background, and again when that is a while ago.
func (app *app) imagesThere() []string {
	list := &app.imageFiles
	if folder := app.project.Folder; list.folder != folder {
		*list = imageList{folder: folder}
	}
	select {
	case list.paths = <-list.loading:
		list.loading, list.when = nil, time.Now()
	default:
	}
	if list.folder != "" && list.loading == nil && time.Since(list.when) > listedFor {
		folder, loading := list.folder, make(chan []string, 1)
		list.loading = loading
		go func() {
			files, _, err := codebase.Files(folder)
			if err != nil {
				files = nil // none to offer then
			}
			loading <- slices.DeleteFunc(files, func(each string) bool { return !picture.Is(each) })
		}()
	}
	return list.paths
}
