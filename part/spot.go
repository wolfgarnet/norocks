package part

import (
	"path/filepath"
	"strings"

	"github.com/wolfgarnet/norocks/picture"
)

// The most code something said can name, to be read one after another.
const (
	spotsMost     = 8
	spotLinesMost = 60
)

// Spot is code that something is said about, and what is said of it: lines
// there are, or an example.
type Spot struct {
	// File is the path from the application's folder, with /.
	File string `json:"file"`
	// First is its first line when it was read, from 1, and Text its lines
	// then: they are how it is found once the file has changed.
	First int    `json:"first_line"`
	Text  string `json:"text"`
	Note  string `json:"note"`
	// Instead is what the lines would be, as a suggestion; nil for none, ""
	// for lines that would go.
	Instead *string `json:"instead,omitempty"`
	// Example says the lines are in no file: File is then what one with them
	// could be called.
	Example bool `json:"example,omitempty"`
	// Shows is for a file that is an image, which has no lines: the animation or the frame
	// in it, by its name, and "" for all of it.
	Shows string `json:"shows,omitempty"`
}

// IsImage says it is an image that is shown, and not code.
func (spot Spot) IsImage() bool { return picture.Is(spot.File) }

// Imaged are those of some that are images, and Coded those that are code.
func Imaged(spots []Spot) []Spot { return ofKind(spots, true) }

// Coded are those of some that are code.
func Coded(spots []Spot) []Spot { return ofKind(spots, false) }

func ofKind(spots []Spot, images bool) []Spot {
	var made []Spot
	for _, each := range spots {
		if each.IsImage() == images {
			made = append(made, each)
		}
	}
	return made
}

// Lines is how many there are.
func (spot Spot) Lines() int { return strings.Count(spot.Text, "\n") + 1 }

// Fits says a spot can be looked for: a file inside the folder, lines short
// enough to read, and something said of them.
func (spot Spot) Fits() bool {
	if spot.IsImage() {
		return filepath.IsLocal(filepath.FromSlash(spot.File)) && spot.Note != ""
	}
	return filepath.IsLocal(filepath.FromSlash(spot.File)) && !strings.HasSuffix(spot.File, "/") && (spot.Example || spot.First > 0) &&
		strings.TrimSpace(spot.Text) != "" && spot.Lines() <= spotLinesMost && spot.Note != "" &&
		(spot.Instead == nil || !spot.Example && strings.Count(*spot.Instead, "\n") < spotLinesMost)
}

// Find is where the lines are in a source now, from 0: those that say the
// same nearest to where they were, and otherwise those that differ in blanks
// alone, which an agent doesn't always copy as they are. False says they are
// not there.
func (spot Spot) Find(source string) (int, bool) {
	lines, wanted := strings.Split(source, "\n"), strings.Split(spot.Text, "\n")
	for _, reads := range []func(line string) string{
		func(line string) string { return line },
		func(line string) string { return strings.Join(strings.Fields(line), " ") },
	} {
		best, found := 0, false
		for at := 0; at+len(wanted) <= len(lines); at++ {
			same := true
			for index, line := range wanted {
				if same = reads(lines[at+index]) == reads(line); !same {
					break
				}
			}
			if same && (!found || apart(at, spot.First-1) < apart(best, spot.First-1)) {
				best, found = at, true
			}
		}
		if found {
			return best, true
		}
	}
	return 0, false
}

func apart(one int, other int) int { return max(one-other, other-one) }

// Done is where in a source the lines are that were suggested, from 0; false
// when the suggestion isn't carried out there.
func (spot Spot) Done(source string) (int, bool) {
	if spot.Instead == nil || strings.TrimSpace(*spot.Instead) == "" {
		return 0, false
	}
	made := Spot{First: spot.First, Text: *spot.Instead}
	at, found := made.Find(source)
	if !found {
		return 0, false
	}
	// The lines as they were can be among those suggested, or the other way
	// around: only the first is it done.
	before, still := spot.Find(source)
	if _, among := spot.Find(*spot.Instead); still && !(among && at <= before && before < at+made.Lines()) {
		return 0, false
	}
	return at, true
}

// Change is a source with the lines at a place as they would be. False says
// there is no such suggestion, or that they are not there.
func (spot Spot) Change(source string) (string, bool) {
	at, found := spot.Find(source)
	if spot.Instead == nil || !found {
		return "", false
	}
	lines := strings.Split(source, "\n")
	made := append([]string{}, lines[:at]...)
	if *spot.Instead != "" {
		made = append(made, strings.Split(*spot.Instead, "\n")...)
	}
	return strings.Join(append(made, lines[at+spot.Lines():]...), "\n"), true
}

// Spots are those of some that fit, no more than can be read.
func Spots(given []Spot) []Spot {
	var kept []Spot
	for _, each := range given {
		if each.Fits() && len(kept) < spotsMost {
			kept = append(kept, each)
		}
	}
	return kept
}
