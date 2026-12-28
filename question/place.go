package question

import (
	"fmt"
	"strings"
)

// Place is code something is asked about: lines, a whole file, a folder or
// all there is.
type Place struct {
	// File is the path from the application's folder, with /; a folder's
	// ends with one. Empty is all of the code.
	File string `json:"file,omitempty"`
	// First and Last are lines, from 1; 0 for all of the file.
	First int `json:"first,omitempty"`
	Last  int `json:"last,omitempty"`
	// Name is the function's or type's the lines are, when they are one's.
	Name string `json:"name,omitempty"`
	// Text is the lines as they were when it was asked, to know them by
	// once the file has changed.
	Text string `json:"text,omitempty"`
}

// IsFolder says it is a folder, or all of the code.
func (place Place) IsFolder() bool { return place.File == "" || strings.HasSuffix(place.File, "/") }

// Label says which code it is, beside its file's name.
func (place Place) Label() string {
	lines := fmt.Sprintf("lines %d to %d", place.First, place.Last)
	if place.First == place.Last {
		lines = fmt.Sprintf("line %d", place.First)
	}
	switch {
	case place.File == "":
		return "All of the code"
	case place.IsFolder():
		return "The folder " + strings.TrimSuffix(place.File, "/")
	case place.First == 0:
		return "The whole file"
	case place.Name != "":
		return place.Name + " · " + lines
	}
	return strings.ToUpper(lines[:1]) + lines[1:]
}

// String is the place with its file.
func (place Place) String() string {
	switch {
	case place.IsFolder():
		return place.Label()
	case place.First == 0:
		return place.File
	}
	return place.File + " · " + place.Label()
}

// Find is where the lines are in a source now: their first, from 1. One
// that moved is found by its text, the nearest to where it was; false says
// it is not there as it was.
func (place Place) Find(source string) (int, bool) {
	if place.First == 0 {
		return 0, true
	}
	lines, wanted := strings.Split(source, "\n"), strings.Split(place.Text, "\n")
	best, found := place.First, false
	for at := 0; at+len(wanted) <= len(lines); at++ {
		same := true
		for index, line := range wanted {
			if lines[at+index] != line {
				same = false
				break
			}
		}
		if same && (!found || distance(at+1, place.First) < distance(best, place.First)) {
			best, found = at+1, true
		}
	}
	return best, found
}

func distance(first int, second int) int { return max(first-second, second-first) }
