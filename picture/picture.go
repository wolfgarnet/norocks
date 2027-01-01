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
