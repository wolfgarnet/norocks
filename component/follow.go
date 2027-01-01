package component

import (
	"slices"
)

// Change is what is otherwise in a component's files since it was told.
type Change struct {
	Changed []string
	New     []string
	Gone    []string
}

// Count is how many files it is about.
func (change Change) Count() int { return len(change.Changed) + len(change.New) + len(change.Gone) }

// Paths are all of them.
func (change Change) Paths() []string {
	return slices.Concat(change.Changed, change.New, change.Gone)
}

// Since says what changed since a component was told. files are its own now, sums tells
// each text from others as far as known, and all says no file is missing in the list. One
// that wasn't told, or of which that isn't known, has no change.
func (one *Component) Since(files []File, sums map[string]string, all bool) Change {
	var made Change
	if one.Seen == nil || len(one.Told) == 0 {
		return made
	}
	here := map[string]bool{}
	for _, each := range files {
		here[each.Path] = true
		was, known := one.Seen[each.Path]
		switch now := sums[each.Path]; {
		case !known:
			made.New = append(made.New, each.Path)
		case now != "" && now != was:
			made.Changed = append(made.Changed, each.Path)
		}
	}
	for path := range one.Seen {
		if all && !here[path] {
			made.Gone = append(made.Gone, path)
		}
	}
	slices.Sort(made.Gone)
	return made
}

// Anew forgets what was told of code that is otherwise now. What was asked stays.
func (one *Component) Anew() {
	one.Told, one.Pictures, one.Flow, one.Code, one.Seen = nil, nil, nil, nil, nil
}

// SeenPaths are the files of all that was told, each once.
func (made *Map) SeenPaths() []string {
	seen := map[string]bool{}
	var add func(within []*Component)
	add = func(within []*Component) {
		for _, each := range within {
			for path := range each.Seen {
				seen[path] = true
			}
			add(each.Parts)
		}
	}
	add(made.Components)
	var paths []string
	for each := range seen {
		paths = append(paths, each)
	}
	slices.Sort(paths)
	return paths
}

// leftMost is how many files in no component are remembered.
const leftMost = 3000

// Settled remembers which files are in no component, so that those that come later are told
// from them.
func (made *Map) Settled(files []File) {
	_, left := made.Divide(files)
	made.Left = []string{}
	for _, each := range left[:min(len(left), leftMost)] {
		made.Left = append(made.Left, each.Path)
	}
}

// LeaveOut remembers of files that are in no component now those that were in one before:
// the user took them out, so they are no news. before are those that were in none.
func (made *Map) LeaveOut(before []File, files []File) {
	if made.Left == nil {
		return
	}
	known := map[string]bool{}
	for _, each := range before {
		known[each.Path] = true
	}
	_, left := made.Divide(files)
	all := slices.Clone(made.Left)
	for _, each := range left {
		if !known[each.Path] && !slices.Contains(all, each.Path) && len(all) < leftMost {
			all = append(all, each.Path)
		}
	}
	made.Left = all
}

// News are, of files in no component, those that weren't there when it was last settled.
// None when there were too many to remember.
func (made *Map) News(left []File) []File {
	if made.Left == nil || len(made.Left) >= leftMost {
		return nil
	}
	known := map[string]bool{}
	for _, each := range made.Left {
		known[each] = true
	}
	var news []File
	for _, each := range left {
		if !known[each.Path] {
			news = append(news, each)
		}
	}
	return news
}
