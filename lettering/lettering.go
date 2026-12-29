// Package lettering holds Inter, the font the app is read in. Its licence is
// beside it, in OFL.txt.
package lettering

import (
	"bytes"
	_ "embed"
	"fmt"
	"sync"

	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

// Inter is the font's file, every weight in one.
//
//go:embed Inter.ttf
var Inter []byte

// The weights the app uses.
const (
	Regular = 400
	Heavy   = 600
)

// source is the font read, once, the first time it is asked for.
var source = sync.OnceValues(func() (*text.GoTextFaceSource, error) {
	made, err := text.NewGoTextFaceSource(bytes.NewReader(Inter))
	if err != nil {
		return nil, fmt.Errorf("reading Inter: %w", err)
	}
	return made, nil
})

// Read says whether the font can be read, for Face not to fail.
func Read() error {
	_, err := source()
	return err
}

// Face is Inter in a weight, at a size in pixels. Read has to be asked first.
func Face(weight float32, size float64) text.Face {
	made, _ := source()
	face := &text.GoTextFace{Source: made, Size: size}
	face.SetVariation(text.MustParseTag("wght"), weight)
	return face
}
