package guide

import "slices"

// Explained is what the user was told of something, as a card of a spec or a component of
// the application: at each level, drawn, and asked about.
type Explained struct {
	// Level is the one it is told at, and Told what was told, by level.
	Level    Level              `json:"level"`
	Told     map[Level]*Telling `json:"told,omitempty"`
	Pictures []*Picture         `json:"pictures,omitempty"`
	Thread   []Exchange         `json:"thread,omitempty"`
}

// Telling is what is told at its level; nil for nothing yet.
func (said *Explained) Telling() *Telling { return said.Told[said.Level] }

// Tell keeps what was told at a level.
func (said *Explained) Tell(level Level, told *Telling) {
	if said.Told == nil {
		said.Told = map[Level]*Telling{}
	}
	said.Told[level] = told
}

// Known is what was told that is nearest to a level, to tell the same anew; nil for nothing.
func (said *Explained) Known(level Level) *Telling {
	for away := range Technical + 1 {
		for _, each := range []Level{level - away, level + away} {
			if told := said.Told[each]; told != nil {
				return told
			}
		}
	}
	return nil
}

// Show keeps a picture, in the place of one made in the same way.
func (said *Explained) Show(picture *Picture) {
	said.Hide(picture.Way)
	said.Pictures = append(said.Pictures, picture)
}

// Hide removes the picture made in a way.
func (said *Explained) Hide(way Way) {
	said.Pictures = slices.DeleteFunc(said.Pictures, func(each *Picture) bool { return each.Way == way })
}
