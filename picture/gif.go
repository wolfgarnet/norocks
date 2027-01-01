package picture

import (
	"bytes"
	"image"
	"image/draw"
	"image/gif"
	"strconv"
	"time"
)

// framesOf are the pictures of a GIF as they are seen, and how they follow each other. None
// for one with a single frame, or with more than there is room for.
func framesOf(data []byte, about About) ([]*image.RGBA, *Sheet) {
	// Counted before they are read: a small file can hold very many.
	count := countFrames(data)
	if count < 2 || count > framesMost || count > pixelMost/(about.Width*about.Height) {
		return nil, nil
	}
	read, err := gif.DecodeAll(bytes.NewReader(data))
	if err != nil {
		return nil, nil
	}
	whole := image.Rect(0, 0, about.Width, about.Height)
	canvas, move, sheet := image.NewRGBA(whole), Move{Name: "All frames"}, &Sheet{}
	var made []*image.RGBA
	for index, each := range read.Image {
		before := copied(canvas)
		draw.Draw(canvas, each.Bounds(), each, each.Bounds().Min, draw.Over)
		made = append(made, copied(canvas))
		lasts := time.Duration(read.Delay[index]) * 10 * time.Millisecond
		if lasts <= 10*time.Millisecond {
			lasts = usualTime // as browsers take it
		}
		sheet.Frames = append(sheet.Frames, Frame{Name: strconv.Itoa(index + 1), At: whole, Whole: whole.Max, For: lasts})
		move.Steps = append(move.Steps, Step{Frames: []int{index}, For: lasts})
		switch read.Disposal[index] {
		case gif.DisposalBackground:
			draw.Draw(canvas, each.Bounds(), image.Transparent, image.Point{}, draw.Src)
		case gif.DisposalPrevious:
			canvas = before
		}
	}
	sheet.Moves = []Move{move}
	return made, sheet
}

func copied(from *image.RGBA) *image.RGBA {
	made := image.NewRGBA(from.Rect)
	copy(made.Pix, from.Pix)
	return made
}

// countFrames goes through the blocks of a GIF without reading what is in them.
func countFrames(data []byte) int {
	const header = 13
	if len(data) < header {
		return 0
	}
	table := func(flags byte) int {
		if flags&0x80 == 0 {
			return 0
		}
		return 3 << (flags&7 + 1)
	}
	at, count := header+table(data[10]), 0
	skip := func() {
		for at < len(data) && data[at] != 0 {
			at += int(data[at]) + 1
		}
		at++
	}
	for at < len(data) {
		switch data[at] {
		case 0x21: // something beside the frames
			at += 2
		case 0x2c:
			if at+10 > len(data) {
				return count
			}
			count++
			at += 10 + table(data[at+9]) + 1
		default:
			return count
		}
		skip()
	}
	return count
}
