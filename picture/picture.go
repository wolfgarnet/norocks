// Package picture reads a project's images.
package picture

import (
	"bytes"
	"errors"
	"image"
	"image/draw"
	_ "image/gif" // the kinds that are read
	_ "image/jpeg"
	_ "image/png"
	"path"
	"slices"
	"strings"
)

// The most of an image that is opened: what its file and its pixels take, as a small file
// can hold a very large image.
const (
	FileMost  = 32 << 20
	sideMost  = 8192
	pixelMost = 32 << 20
)

// Errors of images that can't be shown.
var (
	ErrLarge    = errors.New("the image is too large to show")
	ErrKind     = errors.New("it isn't an image that can be read")
	ErrAseprite = errors.New("Aseprite's own files aren't read; an image exported from it is")
)

// Is says a file is an image that is read, by its name.
func Is(name string) bool {
	return slices.Contains([]string{".png", ".jpg", ".jpeg", ".gif"}, ending(name))
}

// IsAseprite says a file is one of Aseprite's own, by its name.
func IsAseprite(name string) bool {
	return slices.Contains([]string{".aseprite", ".ase"}, ending(name))
}

func ending(name string) string { return strings.ToLower(path.Ext(name)) }

// About is what an image is, without its pixels.
type About struct {
	// Kind is "png", "jpeg" or "gif".
	Kind   string
	Width  int
	Height int
	// Bytes is how large its file is.
	Bytes int
}

// Look reads what an image is, and says why it can't be shown.
func Look(data []byte) (About, error) {
	config, kind, err := image.DecodeConfig(bytes.NewReader(data))
	about := About{Kind: kind, Width: config.Width, Height: config.Height, Bytes: len(data)}
	switch {
	case err != nil || config.Width <= 0 || config.Height <= 0:
		return About{}, ErrKind
	case config.Width > sideMost || config.Height > sideMost || config.Width*config.Height > pixelMost:
		return about, ErrLarge
	}
	return about, nil
}

// Opened is an image as it is shown.
type Opened struct {
	About About
	// Pixels are its own, of one that moves those of its first frame.
	Pixels *image.RGBA
	// Sheet tells the frames in it; nil for none that are known. For a GIF they are in
	// Frames, each a picture, and not in Pixels.
	Sheet  *Sheet
	Frames []*image.RGBA
	// Wrong is why what is told of its frames can't be used; nil when it can, or nothing is.
	Wrong error
}

// Told is what is known of the frames of an image, without its pixels; nil with ErrNoSheet
// when nothing is.
func Told(name string, data []byte, beside []byte, about About) (*Sheet, error) {
	if beside != nil {
		if sheet, err := ReadSheet(beside, name, about); sheet != nil || !errors.Is(err, ErrNoSheet) {
			return sheet, err
		}
	}
	if about.Kind == "gif" {
		if _, sheet := framesOf(data, about); sheet != nil {
			return sheet, nil
		}
	}
	return nil, ErrNoSheet
}

// Open reads an image, and what a file beside it tells of its frames, nil for none.
func Open(name string, data []byte, beside []byte) (Opened, error) {
	pixels, about, err := Pixels(data)
	made := Opened{About: about, Pixels: pixels}
	if err != nil {
		return made, err
	}
	if beside != nil {
		sheet, err := ReadSheet(beside, name, about)
		if sheet != nil {
			made.Sheet = sheet
			return made, nil
		}
		if !errors.Is(err, ErrNoSheet) {
			made.Wrong = err
		}
	}
	if about.Kind == "gif" {
		made.Frames, made.Sheet = framesOf(data, about)
	}
	return made, nil
}

// Small is an image with no side longer than most, each pixel the mean of those it stands for.
// One that is small enough is given as it is.
func Small(whole *image.RGBA, most int) *image.RGBA {
	width, height := whole.Rect.Dx(), whole.Rect.Dy()
	longest := max(width, height)
	if longest <= most || most <= 0 {
		return whole
	}
	made := image.NewRGBA(image.Rect(0, 0, max(1, width*most/longest), max(1, height*most/longest)))
	across, down := made.Rect.Dx(), made.Rect.Dy()
	for row := range down {
		top, bottom := row*height/down, (row+1)*height/down
		for column := range across {
			left, right := column*width/across, (column+1)*width/across
			var sums [4]int
			for line := top; line < bottom; line++ {
				at := line*whole.Stride + left*4
				for index, value := range whole.Pix[at : at+(right-left)*4] {
					sums[index%4] += int(value)
				}
			}
			count := (bottom - top) * (right - left)
			for index, sum := range sums {
				made.Pix[row*made.Stride+column*4+index] = uint8(sum / count)
			}
		}
	}
	return made
}

// Pixels are an image's, of one that moves those of its first frame.
func Pixels(data []byte) (*image.RGBA, About, error) {
	about, err := Look(data)
	if err != nil {
		return nil, about, err
	}
	read, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, about, ErrKind
	}
	// A frame can be smaller than the image, and somewhere in it.
	whole := image.NewRGBA(image.Rect(0, 0, about.Width, about.Height))
	draw.Draw(whole, read.Bounds(), read, read.Bounds().Min, draw.Src)
	return whole, about, nil
}
