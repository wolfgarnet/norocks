package picture

import (
	"bytes"
	"encoding/binary"
	"hash/crc32"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var red = color.RGBA{R: 255, A: 255}

func encoded(t *testing.T, kind string, width int, height int) []byte {
	t.Helper()
	made := image.NewRGBA(image.Rect(0, 0, width, height))
	made.Set(1, 1, red)
	var out bytes.Buffer
	switch kind {
	case "png":
		require.NoError(t, png.Encode(&out, made))
	case "jpeg":
		require.NoError(t, jpeg.Encode(&out, made, nil))
	case "gif":
		// Two frames, the first of them smaller than the whole and in a corner of it.
		first := image.NewPaletted(image.Rect(1, 1, 3, 3), color.Palette{red})
		second := image.NewPaletted(image.Rect(0, 0, width, height), color.Palette{color.Black})
		require.NoError(t, gif.EncodeAll(&out, &gif.GIF{Image: []*image.Paletted{first, second}, Delay: []int{1, 1}, Config: image.Config{Width: width, Height: height}}))
	}
	return out.Bytes()
}

func TestImagesAreRead(t *testing.T) {
	for _, kind := range []string{"png", "jpeg", "gif"} {
		data := encoded(t, kind, 8, 6)
		pixels, about, err := Pixels(data)
		require.NoError(t, err, kind)
		assert.Equal(t, About{Kind: kind, Width: 8, Height: 6, Bytes: len(data)}, about)
		assert.Equal(t, image.Rect(0, 0, 8, 6), pixels.Bounds())
	}
	pixels, _, err := Pixels(encoded(t, "gif", 8, 6))
	require.NoError(t, err)
	assert.Equal(t, red, pixels.RGBAAt(1, 1))
	assert.Zero(t, pixels.RGBAAt(0, 0).A, "the first frame isn't there")
}

func TestWhatIsNoImageIsSaidToBeNone(t *testing.T) {
	whole := encoded(t, "png", 64, 64)
	for name, data := range map[string][]byte{"nothing": nil, "text": []byte("package main"), "cut short": whole[:len(whole)-30]} {
		_, _, err := Pixels(data)
		assert.ErrorIs(t, err, ErrKind, name)
	}
}

// A few bytes can claim any size: nothing is set aside for it.
func TestALargeImageIsNotOpened(t *testing.T) {
	for _, size := range [][2]uint32{{sideMost + 1, 1}, {8000, 8000}} {
		data := encoded(t, "png", 4, 4)
		binary.BigEndian.PutUint32(data[16:], size[0])
		binary.BigEndian.PutUint32(data[20:], size[1])
		binary.BigEndian.PutUint32(data[29:], crc32.ChecksumIEEE(data[12:29]))
		_, _, err := Pixels(data)
		assert.ErrorIs(t, err, ErrLarge)
	}
}

func TestImagesAreKnownByTheirNames(t *testing.T) {
	assert.True(t, Is("a/Zombie.PNG"))
	assert.True(t, Is("a.jpeg"))
	assert.False(t, Is("png"))
	assert.False(t, Is("a.png.txt"))
	assert.True(t, IsAseprite("zombie.aseprite"))
	assert.False(t, Is("zombie.aseprite"))
}

func TestALargeImageIsMadeSmall(t *testing.T) {
	whole := image.NewRGBA(image.Rect(0, 0, 100, 40))
	for column := range 100 {
		for row := range 40 {
			if column < 50 {
				whole.Set(column, row, color.RGBA{200, 0, 0, 255})
			} else if row%2 == 0 {
				whole.Set(column, row, color.RGBA{0, 100, 0, 255})
			}
		}
	}
	small := Small(whole, 10)
	assert.Equal(t, image.Rect(0, 0, 10, 4), small.Rect)
	assert.Equal(t, color.RGBA{200, 0, 0, 255}, small.RGBAAt(4, 3))
	assert.Equal(t, color.RGBA{0, 50, 0, 127}, small.RGBAAt(5, 0), "the mean, also of what is see-through")
	assert.Same(t, whole, Small(whole, 100))
	assert.Same(t, whole, Small(whole, 0))
	assert.Equal(t, image.Rect(0, 0, 10, 1), Small(image.NewRGBA(image.Rect(0, 0, 3000, 2)), 10).Rect)
}
