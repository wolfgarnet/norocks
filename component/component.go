// Package component is what an application is made of, as the user is told of it: a few
// components, each with the files it is made of. It knows nothing of the UI.
package component

import (
	"path"
	"slices"
	"strings"
	"time"

	"github.com/wolfgarnet/norocks/guide"
	"github.com/wolfgarnet/norocks/part"
)

// File is one of the application's, and how large it is in bytes.
type File struct {
	Path string
	Size int64
}

// Component is a part of the application, named by what it does.
type Component struct {
	Name string `json:"name"`
	// Short says in a line what it does.
	Short string `json:"short"`
	// Places are where it is: files, and folders with a / after them for all in them.
	Places []string `json:"places"`
	// Flow is what happens in it, and Code the places one begins to read it at. Both come
	// the first time it is told.
	Flow *part.Figure `json:"flow,omitempty"`
	Code []part.Spot  `json:"code,omitempty"`
	guide.Explained
}

// Map is the whole of them.
type Map struct {
	// Folder is the application's, as it was when they were found.
	Folder string `json:"folder"`
	// About is what the application is, in Markdown, and Figure a picture of it.
	About      string       `json:"about"`
	Figure     *part.Figure `json:"figure,omitempty"`
	Components []*Component `json:"components"`
	// At is the one the user is at: 1 is the first, and 0 the whole.
	At   int       `json:"at,omitempty"`
	When time.Time `json:"when"`
}

// Component is the one the user is at; nil at the whole.
func (made *Map) Component() *Component {
	if made.At < 1 || made.At > len(made.Components) {
		return nil
	}
	return made.Components[made.At-1]
}

// Settle keeps of the places named those that are there, and each for one component only,
// the first that names it. What is left with none has nothing to show, and goes.
func (made *Map) Settle(files []File) {
	known := map[string]bool{}
	for _, each := range files {
		known[each.Path] = true
		for folder := path.Dir(each.Path); folder != "."; folder = path.Dir(folder) {
			known[folder+"/"] = true
		}
	}
	taken := map[string]bool{}
	for _, each := range made.Components {
		var places []string
		for _, place := range each.Places {
			place = path.Clean(strings.TrimSpace(place))
			if !known[place] {
				place += "/" // a folder, with its / or without
			}
			if known[place] && !taken[place] {
				taken[place] = true
				places = append(places, place)
			}
		}
		each.Places = places
	}
	// One whose folders hold only what others have is gone too.
	of, _ := made.Divide(files)
	made.Components = slices.DeleteFunc(made.Components, func(each *Component) bool { return len(of[each]) == 0 })
}

// Divide says which files each has, and which are in none. A file belongs to the one that
// names it, or else to the one that names the nearest folder it is in.
func (made *Map) Divide(files []File) (of map[*Component][]File, left []File) {
	homes := map[string]*Component{}
	for _, each := range made.Components {
		for _, place := range each.Places {
			homes[place] = each
		}
	}
	of = map[*Component][]File{}
	for _, each := range files {
		home := homes[each.Path]
		for folder := path.Dir(each.Path); home == nil && folder != "."; folder = path.Dir(folder) {
			home = homes[folder+"/"]
		}
		if home == nil {
			left = append(left, each)
			continue
		}
		of[home] = append(of[home], each)
	}
	return of, left
}

// Keep takes over from the map before it what was told of those that are as they were, and
// where the user was.
func (made *Map) Keep(before *Map) {
	if before == nil || before.Folder != made.Folder {
		return
	}
	at := before.Component()
	for index, each := range made.Components {
		place := slices.IndexFunc(before.Components, func(old *Component) bool {
			return old.Name == each.Name && slices.Equal(slices.Sorted(slices.Values(old.Places)), slices.Sorted(slices.Values(each.Places)))
		})
		if place < 0 {
			continue
		}
		old := before.Components[place]
		each.Flow, each.Code, each.Explained = old.Flow, old.Code, old.Explained
		if old == at {
			made.At = index + 1
		}
	}
}
