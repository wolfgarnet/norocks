// Package kit tells what a project can make without new code, as a game or a report: what
// to go by, where it goes, and how it is tried. What is special to a kind of thing is in its
// kit, and nothing of it here. It knows nothing of the UI or of any agent.
package kit

import (
	"errors"
	"path"
	"slices"
	"strconv"
	"strings"
)

// Kit is what it takes to make one kind of thing. It points to what the project has: paths
// are from the application's folder, with /, and a folder's ends with one.
type Kit struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// About says in a sentence what is made with it.
	About string `json:"about,omitempty"`
	// Guides are what says how it is done, and Examples things that were made.
	Guides   []string `json:"guides,omitempty"`
	Examples []string `json:"examples,omitempty"`
	// Home is where a new one goes, with Named for its name, and Begins the file in it that
	// is read first.
	Home   string `json:"home,omitempty"`
	Begins string `json:"begins,omitempty"`
	// Starts are what a new one can begin as a copy of.
	Starts []string `json:"starts,omitempty"`
	// Check, Measure and Open are commands, with Named, File or Folder for what differs.
	Check   string `json:"check,omitempty"`
	Measure string `json:"measure,omitempty"`
	Open    string `json:"open,omitempty"`
	// Settles are what a thing of this kind has to decide, and Beyond what the kit can't do.
	Settles []string `json:"settles,omitempty"`
	Beyond  string   `json:"beyond,omitempty"`
}

const (
	// Named stands for the name of a thing, File for the file it begins with, and Folder
	// for the folder it is in.
	Named  = "<name>"
	File   = "<file>"
	Folder = "<folder>"
)

var (
	// ErrNameless is a kit without a name.
	ErrNameless = errors.New("a kit needs a name")
	// ErrNothing is one that says nothing of how it is done.
	ErrNothing = errors.New("a kit needs a guide or an example to go by")
	// ErrOutside is one that names something out of the folder.
	ErrOutside = errors.New("what a kit names has to be in the application's folder")
	// ErrTwice is one that is called as another.
	ErrTwice = errors.New("there is a kit of that name already")
	// ErrGone is one that isn't there.
	ErrGone = errors.New("this kit is gone")
)

// clean has every text on one line, and paths as they are kept.
func (kit Kit) clean() Kit {
	for _, each := range []*string{&kit.Name, &kit.About, &kit.Begins, &kit.Check, &kit.Measure, &kit.Open, &kit.Beyond} {
		*each = line(*each)
	}
	kit.Home = place(kit.Home)
	if kit.Home != "" {
		kit.Home = strings.TrimRight(kit.Home, "/") + "/"
	}
	kit.Guides, kit.Examples, kit.Starts = places(kit.Guides), places(kit.Examples), places(kit.Starts)
	var settles []string
	for _, each := range kit.Settles {
		if each = line(each); each != "" && !slices.Contains(settles, each) {
			settles = append(settles, each)
		}
	}
	kit.Settles = settles
	return kit
}

func line(text string) string { return strings.Join(strings.Fields(text), " ") }

// place is a path as it is kept; one that leads out of the folder keeps its ".." in front.
func place(text string) string {
	text = line(text)
	if text == "" {
		return ""
	}
	made := path.Clean(text)
	if strings.HasSuffix(text, "/") && made != "/" {
		made += "/"
	}
	return made
}

func places(list []string) []string {
	var made []string
	for _, each := range list {
		if each = place(each); each != "" && !slices.Contains(made, each) {
			made = append(made, each)
		}
	}
	return made
}

// problem says why it can't be a kit; nil when it can.
func (kit Kit) problem() error {
	switch {
	case kit.Name == "":
		return ErrNameless
	case len(kit.Guides)+len(kit.Examples) == 0:
		return ErrNothing
	}
	for _, each := range slices.Concat(kit.Guides, kit.Examples, kit.Starts, []string{kit.Home, kit.Begins}) {
		if strings.HasPrefix(each, "/") || strings.Contains(each, `\`) || slices.Contains(strings.Split(each, "/"), "..") {
			return ErrOutside
		}
	}
	return nil
}

// Within is the folder that new ones go in, as far as it is the same for all.
func (kit Kit) Within() string {
	before, _, named := strings.Cut(kit.Home, "<")
	if !named {
		return kit.Home
	}
	return before[:strings.LastIndex(before, "/")+1]
}

// Found is a kit with only those of its places that are there; false when nothing to go by
// is left.
func (kit Kit) Found(there func(place string) bool) (Kit, bool) {
	kit = kit.clean()
	gone := func(each string) bool { return !there(each) }
	kit.Guides = slices.DeleteFunc(kit.Guides, gone)
	kit.Examples = slices.DeleteFunc(kit.Examples, gone)
	kit.Starts = slices.DeleteFunc(kit.Starts, gone)
	if within := kit.Within(); kit.Home != "" && within != "" && gone(within) {
		kit.Home, kit.Begins = "", ""
	}
	return kit, kit.problem() == nil
}

// Set is the kits of a project.
type Set struct {
	Kits []Kit `json:"kits,omitempty"`
	// Suggested are the agent's, which are none until the user takes them, and Refused the
	// names of those turned down.
	Suggested []Kit    `json:"suggested,omitempty"`
	Refused   []string `json:"refused,omitempty"`
	// Last is the number of the last ID given.
	Last int `json:"last,omitempty"`
}

// IsZero says there is nothing in it.
func (set Set) IsZero() bool {
	return len(set.Kits) == 0 && len(set.Suggested) == 0 && len(set.Refused) == 0 && set.Last == 0
}

// Clone is a copy that changes to the set leave alone. A kit in it is replaced, and never
// changed.
func (set Set) Clone() Set {
	set.Kits, set.Suggested, set.Refused = slices.Clone(set.Kits), slices.Clone(set.Suggested), slices.Clone(set.Refused)
	return set
}

func (set *Set) next() string {
	set.Last++
	return "kit-" + strconv.Itoa(set.Last)
}

func at(kits []Kit, id string) int {
	return slices.IndexFunc(kits, func(each Kit) bool { return each.ID == id })
}

// called finds a kit by its name, but for the one with an ID.
func called(kits []Kit, name string, but string) bool {
	return slices.ContainsFunc(kits, func(each Kit) bool { return each.ID != but && strings.EqualFold(each.Name, name) })
}

// Add adds one of the user's.
func (set *Set) Add(made Kit) error {
	made = made.clean()
	if err := made.problem(); err != nil {
		return err
	}
	if called(set.Kits, made.Name, "") {
		return ErrTwice
	}
	made.ID = set.next()
	set.Kits = append(set.Kits, made)
	return nil
}

// Change puts another in the place of one. A suggestion the user changed is theirs.
func (set *Set) Change(id string, to Kit) error {
	to = to.clean()
	to.ID = id
	if err := to.problem(); err != nil {
		return err
	}
	if called(set.Kits, to.Name, id) {
		return ErrTwice
	}
	if index := at(set.Kits, id); index >= 0 {
		set.Kits[index] = to
		return nil
	}
	index := at(set.Suggested, id)
	if index < 0 {
		return ErrGone
	}
	set.Suggested = slices.Delete(set.Suggested, index, index+1)
	set.Kits = append(set.Kits, to)
	return nil
}

// Take makes a suggestion a kit.
func (set *Set) Take(id string) error {
	index := at(set.Suggested, id)
	if index < 0 {
		return ErrGone
	}
	return set.Change(id, set.Suggested[index])
}

// Refuse turns a suggestion down.
func (set *Set) Refuse(id string) error {
	index := at(set.Suggested, id)
	if index < 0 {
		return ErrGone
	}
	set.Refused = append(set.Refused, set.Suggested[index].Name)
	set.Suggested = slices.Delete(set.Suggested, index, index+1)
	return nil
}

// Remove takes a kit away.
func (set *Set) Remove(id string) error {
	index := at(set.Kits, id)
	if index < 0 {
		return ErrGone
	}
	set.Kits = slices.Delete(set.Kits, index, index+1)
	return nil
}

// Suggest keeps what the agent suggests, but for what is there or was turned down, and
// gives how many are new.
func (set *Set) Suggest(made []Kit) int {
	count := 0
	for _, each := range made {
		each = each.clean()
		refused := slices.ContainsFunc(set.Refused, func(name string) bool { return strings.EqualFold(name, each.Name) })
		if each.problem() != nil || refused || called(set.Kits, each.Name, "") || called(set.Suggested, each.Name, "") {
			continue
		}
		each.ID = set.next()
		set.Suggested = append(set.Suggested, each)
		count++
	}
	return count
}

// Find is a kit by its ID; nil for none.
func (set *Set) Find(id string) *Kit {
	if index := at(set.Kits, id); index >= 0 {
		return &set.Kits[index]
	}
	return nil
}

// Shows says what a file is to the kit: one of its guides, or of what was made with it.
func (kit Kit) Shows(file string) (guide bool, example bool) {
	in := func(places []string) bool {
		return slices.ContainsFunc(places, func(each string) bool {
			return each != "" && (each == file || strings.HasPrefix(file, strings.TrimRight(each, "/")+"/"))
		})
	}
	return in(kit.Guides), in(kit.Examples) || in(kit.Starts) || in([]string{kit.Within()})
}
