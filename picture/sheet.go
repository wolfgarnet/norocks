package picture

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"path"
	"strconv"
	"strings"
	"time"
)

const (
	// SheetMost is the largest file of a sheet that is read, and framesMost how many
	// frames one has at most.
	SheetMost  = 8 << 20
	framesMost = 10000
	// usualTime is how long a frame shows that has no time, among those that have.
	usualTime = 100 * time.Millisecond
)

// ErrNoSheet says a file tells nothing of frames.
var ErrNoSheet = errors.New("it says nothing of frames")

// Frame is a picture in an image.
type Frame struct {
	Name string
	// At is where it is in the image.
	At image.Rectangle
	// Offset is where it goes in its picture, and Whole how large that is: what is
	// see-through around it may be left out of the image.
	Offset image.Point
	Whole  image.Point
	For    time.Duration
}

// Step is what is seen at once of a move: the frames of it, the lowest first. Where a sheet
// has layers there is one for each.
type Step struct {
	Frames []int
	For    time.Duration
}

// Move is an animation, or with one step a picture that stands still.
type Move struct {
	Name  string
	Steps []Step
}

// Sheet tells what is in an image.
type Sheet struct {
	Frames []Frame
	// Layers are what is drawn over each other, the lowest first; none when each frame is
	// all there is.
	Layers []string
	Moves  []Move
}

// Plays says something in it moves.
func (sheet *Sheet) Plays() bool {
	for _, each := range sheet.Moves {
		if len(each.Steps) > 1 {
			return true
		}
	}
	return false
}

// Of is the first move a frame is in, and the step there; -1 for none.
func (sheet *Sheet) Of(frame int) (move int, step int) {
	for move, each := range sheet.Moves {
		for step, one := range each.Steps {
			for _, part := range one.Frames {
				if part == frame {
					return move, step
				}
			}
		}
	}
	return -1, -1
}

// Named is a move, or a frame by itself, by its name; nil for none.
func (sheet *Sheet) Named(name string) *Move {
	for index := range sheet.Moves {
		if strings.EqualFold(sheet.Moves[index].Name, name) {
			return &sheet.Moves[index]
		}
	}
	for index, each := range sheet.Frames {
		if strings.EqualFold(each.Name, name) {
			return &Move{Name: each.Name, Steps: []Step{{Frames: []int{index}, For: usualTime}}}
		}
	}
	return nil
}

// Whole is how much room a move takes: what its largest frame does.
func (sheet *Sheet) Whole(move Move) image.Point {
	var whole image.Point
	for _, step := range move.Steps {
		for _, each := range step.Frames {
			whole.X, whole.Y = max(whole.X, sheet.Frames[each].Whole.X), max(whole.Y, sheet.Frames[each].Whole.Y)
		}
	}
	return whole
}

// SheetOf is the file that tells of the frames in an image, where there is one.
func SheetOf(name string) string { return strings.TrimSuffix(name, path.Ext(name)) + ".json" }

// The form Aseprite and other packers write, and share.
type (
	written struct {
		Frames json.RawMessage `json:"frames"`
		Meta   struct {
			Image string `json:"image"`
			Tags  []struct {
				Name      string `json:"name"`
				From      int    `json:"from"`
				To        int    `json:"to"`
				Direction string `json:"direction"`
			} `json:"frameTags"`
			Layers []struct {
				Name string `json:"name"`
			} `json:"layers"`
		} `json:"meta"`
	}
	writtenFrame struct {
		Name    string     `json:"filename"`
		At      *writtenAt `json:"frame"`
		Rotated bool       `json:"rotated"`
		Source  writtenAt  `json:"spriteSourceSize"`
		Whole   writtenAt  `json:"sourceSize"`
		For     float64    `json:"duration"`
	}
	writtenAt struct {
		Across int `json:"x"`
		Down   int `json:"y"`
		Wide   int `json:"w"`
		High   int `json:"h"`
	}
)

// ReadSheet reads what a file tells of an image. ErrNoSheet is for one that is about
// something else; any other error says it doesn't fit the image.
func ReadSheet(data []byte, name string, about About) (*Sheet, error) {
	var read written
	if err := json.Unmarshal(data, &read); err != nil || len(read.Frames) == 0 {
		return nil, ErrNoSheet
	}
	if other := path.Base(strings.ReplaceAll(read.Meta.Image, `\`, "/")); read.Meta.Image != "" && !strings.EqualFold(other, path.Base(name)) {
		return nil, ErrNoSheet // it is another image's
	}
	frames, err := readFrames(read.Frames)
	if err != nil || len(frames) == 0 || frames[0].At == nil {
		return nil, ErrNoSheet
	}
	if len(frames) > framesMost {
		return nil, fmt.Errorf("it names %d frames, more than are read", len(frames))
	}
	sheet, timed := &Sheet{}, false
	for index, each := range frames {
		named := each.Name
		if named == "" {
			named = strconv.Itoa(index + 1)
		}
		if each.At == nil || each.At.Wide <= 0 || each.At.High <= 0 || each.At.Across < 0 || each.At.Down < 0 ||
			each.At.Wide > about.Width-each.At.Across || each.At.High > about.Height-each.At.Down {
			return nil, fmt.Errorf("the frame %q is outside the image", named)
		}
		if each.Rotated {
			return nil, fmt.Errorf("the frame %q lies on its side, which isn't read", named)
		}
		made := Frame{
			Name: named, At: image.Rect(each.At.Across, each.At.Down, each.At.Across+each.At.Wide, each.At.Down+each.At.High),
			Offset: image.Pt(each.Source.Across, each.Source.Down), Whole: image.Pt(each.Whole.Wide, each.Whole.High),
			For: time.Duration(each.For * float64(time.Millisecond)),
		}
		if !made.At.Sub(made.At.Min).Add(made.Offset).In(image.Rectangle{Max: made.Whole}) {
			made.Offset, made.Whole = image.Point{}, made.At.Size() // it says nothing that holds
		}
		timed = timed || made.For > 0
		sheet.Frames = append(sheet.Frames, made)
	}
	// Times are of the steps: with layers the frames of a layer come after each other.
	steps := len(frames)
	var layers []string
	for _, each := range read.Meta.Layers {
		layers = append(layers, each.Name)
	}
	if layered(sheet.Frames, layers) {
		sheet.Layers, steps = layers, len(frames)/len(layers)
	}
	step := func(index int) Step {
		made := Step{For: max(time.Millisecond, sheet.Frames[index].For)}
		if sheet.Frames[index].For <= 0 {
			made.For = usualTime
		}
		for frame := index; frame < len(frames); frame += steps {
			made.Frames = append(made.Frames, frame)
		}
		return made
	}
	for _, each := range read.Meta.Tags {
		if each.From < 0 || each.To < each.From || each.To >= steps {
			return nil, fmt.Errorf("the animation %q has frames that aren't there", each.Name)
		}
		move := Move{Name: each.Name}
		for _, index := range order(each.From, each.To, each.Direction) {
			move.Steps = append(move.Steps, step(index))
		}
		sheet.Moves = append(sheet.Moves, move)
	}
	switch {
	case len(sheet.Moves) > 0:
	case timed && steps > 1:
		move := Move{Name: "All frames"}
		for index := range steps {
			move.Steps = append(move.Steps, step(index))
		}
		sheet.Moves = []Move{move}
	default:
		for index := range steps {
			sheet.Moves = append(sheet.Moves, Move{Name: sheet.Frames[index].Name, Steps: []Step{step(index)}})
		}
	}
	return sheet, nil
}

// readFrames reads them as a list, or by name in the order they are written.
func readFrames(data []byte) ([]writtenFrame, error) {
	var frames []writtenFrame
	if data[0] == '[' {
		err := json.Unmarshal(data, &frames)
		return frames, err
	}
	reader := json.NewDecoder(bytes.NewReader(data))
	if token, err := reader.Token(); err != nil || token != json.Delim('{') {
		return nil, ErrNoSheet
	}
	for reader.More() {
		name, err := reader.Token()
		if err != nil {
			return nil, err
		}
		var frame writtenFrame
		if err := reader.Decode(&frame); err != nil {
			return nil, err
		}
		frame.Name, _ = name.(string)
		frames = append(frames, frame)
	}
	return frames, nil
}

// layered says the frames are given for each layer by itself, all of the first one before
// those of the next. Their names are to say so, as layers are named too where they aren't.
func layered(frames []Frame, layers []string) bool {
	if len(layers) < 2 || len(frames)%len(layers) != 0 {
		return false
	}
	each := len(frames) / len(layers)
	for index, frame := range frames {
		if layer := layers[index/each]; layer == "" || !strings.Contains(frame.Name, layer) {
			return false
		}
	}
	return true
}

// order is how the frames of an animation follow each other.
func order(from int, to int, direction string) []int {
	var made []int
	for index := from; index <= to; index++ {
		made = append(made, index)
	}
	back := strings.HasSuffix(direction, "reverse")
	if back {
		for index := range made {
			made[index] = to - index
		}
	}
	if strings.HasPrefix(direction, "pingpong") {
		for index := len(made) - 2; index > 0; index-- {
			made = append(made, made[index])
		}
	}
	return made
}
