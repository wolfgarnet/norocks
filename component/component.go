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
	// ID is a number of its own, whatever it is called; 0 for one that isn't in a map.
	ID   int    `json:"id,omitempty"`
	Name string `json:"name"`
	// Short says in a line what it does.
	Short string `json:"short"`
	// Places are where it is: files, and folders with a / after them for all in them. A part
	// of a large file is the file and the name of something in it, with # between.
	Places []string `json:"places"`
	// Flow is what happens in it, and Code the places one begins to read it at. Both come
	// the first time it is told.
	Flow *part.Figure `json:"flow,omitempty"`
	Code []part.Spot  `json:"code,omitempty"`
	guide.Explained
	// Seen are its files as they were when it was told, each with what tells its text from
	// others; nil when that isn't known.
	Seen map[string]string `json:"seen,omitempty"`
	// Parts are what was found inside it, and At the one the user is at, as in a Map. Whole
	// says why there are none worth telling apart; "" while it wasn't looked inside.
	Parts []*Component `json:"parts,omitempty"`
	At    int          `json:"at,omitempty"`
	Whole string       `json:"whole,omitempty"`
	// Joins are how its parts are joined; nil while that wasn't looked at.
	Joins *Joins `json:"joins,omitempty"`
	// Renamed says its name is the user's, and Own that its parts are divided as the user
	// wants them. Suggested is how Claude would divide them then.
	Renamed   bool         `json:"renamed,omitempty"`
	Own       bool         `json:"own,omitempty"`
	Suggested []*Component `json:"suggested,omitempty"`
}

// Map is the whole of them.
type Map struct {
	// Folder is the application's, as it was when they were found.
	Folder string `json:"folder"`
	// About is what the application is, in Markdown, and Figure a picture of it.
	About      string       `json:"about"`
	Figure     *part.Figure `json:"figure,omitempty"`
	Components []*Component `json:"components"`
	// LastID is the last that one was given.
	LastID int `json:"last_id,omitempty"`
	// Joins are how those are joined; nil while that wasn't looked at.
	Joins *Joins `json:"joins,omitempty"`
	// Own says they are divided as the user wants them, and Suggested is how Claude would.
	Own       bool         `json:"own,omitempty"`
	Suggested []*Component `json:"suggested,omitempty"`
	// Left are the files that are in none, as known to the user; nil when that wasn't kept.
	Left []string `json:"left"`
	// At is the one the user is at: 1 is the first, and 0 the whole.
	At   int       `json:"at,omitempty"`
	When time.Time `json:"when"`
}

// Component is the one the user is at, however far down; nil at the whole.
func (made *Map) Component() *Component {
	var found *Component
	for at, within := made.At, made.Components; at >= 1 && at <= len(within); {
		found = within[at-1]
		at, within = found.At, found.Parts
	}
	return found
}

// Number gives each a number that has none.
func (made *Map) Number() { made.number(made.Components) }

func (made *Map) number(within []*Component) {
	for _, each := range within {
		if each.ID == 0 {
			made.LastID++
			each.ID = made.LastID
		}
		made.number(each.Parts)
	}
}

// Find is the component with a number, however far down; nil for none.
func (made *Map) Find(id int) *Component { return findIn(made.Components, id) }

func findIn(within []*Component, id int) *Component {
	for _, each := range within {
		if each.ID == id {
			return each
		}
		if found := findIn(each.Parts, id); found != nil {
			return found
		}
	}
	return nil
}

// Way is how one gets to a component: what it is in, the largest first, and itself. None
// for one that isn't there any more.
func (made *Map) Way(one *Component) []*Component { return wayTo(made.Components, one) }

func wayTo(within []*Component, one *Component) []*Component {
	for _, each := range within {
		if each == one {
			return []*Component{each}
		}
		if further := wayTo(each.Parts, one); further != nil {
			return append([]*Component{each}, further...)
		}
	}
	return nil
}

// Beside are what a component is in, nil for the whole, and all that is in that.
func (made *Map) Beside(one *Component) (*Component, []*Component) {
	if way := made.Way(one); len(way) > 1 {
		return way[len(way)-2], way[len(way)-2].Parts
	}
	return nil, made.Components
}

// Show goes to a component, or for nil to the whole.
func (made *Map) Show(one *Component) {
	if one == nil {
		made.At = 0
		return
	}
	at, within := &made.At, made.Components
	for _, each := range made.Way(one) {
		*at = slices.Index(within, each) + 1
		at, within = &each.At, each.Parts
	}
	one.At = 0
}

// Files are those of a component, of all there are.
func (made *Map) Files(one *Component, files []File) []File {
	within := made.Components
	way := made.Way(one)
	if len(way) == 0 {
		return nil
	}
	for _, each := range way {
		of, _ := divide(within, files)
		files, within = of[each], each.Parts
	}
	return files
}

// Outside are the files of a component that are in none of its parts.
func (made *Map) Outside(one *Component, files []File) []File {
	_, left := divide(one.Parts, made.Files(one, files))
	return left
}

// Settle keeps of the places named those that are there, and each for one component only,
// the first that names it. What is left with none has nothing to show, and goes. has says
// whether a file has something of a name in it; nil takes no parts of files.
func Settle(found []*Component, files []File, has func(file string, name string) bool) []*Component {
	known := map[string]bool{}
	for _, each := range files {
		known[each.Path] = true
		for folder := path.Dir(each.Path); folder != "."; folder = path.Dir(folder) {
			known[folder+"/"] = true
		}
	}
	taken := map[string]bool{}
	for _, each := range found {
		var places []string
		for _, place := range each.Places {
			file, name, inFile := strings.Cut(strings.TrimSpace(place), "#")
			file = path.Clean(file)
			if !known[file] {
				file += "/" // a folder, with its / or without
			}
			place = file
			if inFile {
				if name = strings.TrimSpace(name); has == nil || name == "" || strings.HasSuffix(file, "/") || !known[file] || !has(file, name) {
					continue
				}
				place += "#" + name
			}
			if known[file] && !taken[place] {
				taken[place] = true
				places = append(places, place)
			}
		}
		each.Places = places
	}
	// One whose folders hold only what others have is gone too.
	of, _ := divide(found, files)
	return slices.DeleteFunc(found, func(each *Component) bool { return len(of[each]) == 0 })
}

// Divide says which files each of the large components has, and which are in none.
func (made *Map) Divide(files []File) (of map[*Component][]File, left []File) {
	return divide(made.Components, files)
}

// divide gives each file to the component that names it, or else to the one that names the
// nearest folder it is in, and a file named in parts to each that has one.
func divide(among []*Component, files []File) (of map[*Component][]File, left []File) {
	homes, shared := map[string]*Component{}, map[string][]*Component{}
	for _, each := range among {
		for _, place := range each.Places {
			if file, _, inFile := strings.Cut(place, "#"); inFile {
				if !slices.Contains(shared[file], each) {
					shared[file] = append(shared[file], each)
				}
				continue
			}
			homes[place] = each
		}
	}
	of = map[*Component][]File{}
	for _, each := range files {
		home := homes[each.Path]
		for folder := path.Dir(each.Path); home == nil && folder != "."; folder = path.Dir(folder) {
			home = homes[folder+"/"]
		}
		if home != nil {
			of[home] = append(of[home], each)
		}
		for _, other := range shared[each.Path] {
			if other != home {
				of[other] = append(of[other], each)
			}
		}
		if home == nil && len(shared[each.Path]) == 0 {
			left = append(left, each)
		}
	}
	return of, left
}

// smallest is how many bytes a component must have to be looked inside.
const smallest = 6 << 10

// Divisible says a component may have parts worth telling apart: it is more than one short
// file, or one thing in a file.
func (one *Component) Divisible(files []File) bool {
	if len(one.Places) == 1 && strings.Contains(one.Places[0], "#") {
		return false
	}
	size := int64(0)
	for _, each := range files {
		size += each.Size
	}
	return size >= smallest
}

// Kept puts those of before that have the same name and places in the place of the new, so
// that what is under way for them still counts. It gives where the one at that place is now,
// 0 for nowhere.
func Kept(found []*Component, before []*Component, at int) int {
	now := 0
	for index, old := range matched(found, before) {
		if old == nil {
			continue
		}
		if !old.Renamed {
			old.Short = found[index].Short
		}
		found[index] = old
		if slices.Index(before, old)+1 == at {
			now = index + 1
		}
	}
	return now
}
