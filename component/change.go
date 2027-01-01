package component

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

// Errors of changes that can't be made.
var (
	ErrNamed = errors.New("there is one of that name beside it")
	ErrGone  = errors.New("it isn't there any more")
)

// Shape remembers how all is divided and named, and where the user is. What it gives back
// puts that in place again, and leaves what was told since.
func (made *Map) Shape() func() {
	type held struct {
		one *Component
		was Component
	}
	var all []held
	var add func(within []*Component)
	add = func(within []*Component) {
		for _, each := range within {
			all = append(all, held{one: each, was: *each})
			add(each.Parts)
		}
	}
	add(made.Components)
	was := *made
	return func() {
		made.Components, made.Joins, made.Own, made.Suggested, made.Left, made.At = was.Components, was.Joins, was.Own, was.Suggested, was.Left, was.At
		for _, each := range all {
			one := each.one
			one.Name, one.Short, one.Renamed, one.Places = each.was.Name, each.was.Short, each.was.Renamed, each.was.Places
			one.Parts, one.Joins, one.Own, one.Suggested, one.At = each.was.Parts, each.was.Joins, each.was.Own, each.was.Suggested, each.was.At
		}
	}
}

// Put has others in a component, or for nil as the large ones. own says the user made them
// so, which Claude then only suggests to change.
func (made *Map) Put(holder *Component, all []*Component, own bool) {
	made.number(all)
	if holder == nil {
		made.Components, made.Own = all, own
		return
	}
	holder.Parts, holder.Own = all, own
}

// OwnIn says the user divided what is in a component, or for nil the whole, themselves.
func (made *Map) OwnIn(holder *Component) bool {
	if holder == nil {
		return made.Own
	}
	return holder.Own
}

// SuggestedIn is how Claude would rather divide it; nil for nothing else.
func (made *Map) SuggestedIn(holder *Component) []*Component {
	if holder == nil {
		return made.Suggested
	}
	return holder.Suggested
}

// Suggest keeps how Claude would divide it, nil for no more.
func (made *Map) Suggest(holder *Component, all []*Component) {
	if holder == nil {
		made.Suggested = all
		return
	}
	holder.Suggested = all
}

// Taken says a name is that of one in a component other than but.
func (made *Map) Taken(holder *Component, name string, but ...*Component) bool {
	return slices.ContainsFunc(made.In(holder), func(each *Component) bool {
		return strings.EqualFold(each.Name, strings.TrimSpace(name)) && !slices.Contains(but, each)
	})
}

// renamed are the joins with names changed: one that is "" goes, and so does what would
// join something with itself, or twice.
func (joins *Joins) renamed(name func(was string) string) *Joins {
	if joins == nil {
		return nil
	}
	made := &Joins{Unshown: joins.Unshown}
	for _, each := range joins.Uses {
		each.From, each.To = name(each.From), name(each.To)
		if each.From == "" || each.To == "" || each.From == each.To ||
			slices.ContainsFunc(made.Uses, func(other Use) bool { return other.From == each.From && other.To == each.To }) {
			continue
		}
		made.Uses = append(made.Uses, each)
	}
	return made
}

// Rename gives a component the user's own name, and line.
func (made *Map) Rename(one *Component, name string, short string) error {
	holder, beside := made.Beside(one)
	if !slices.Contains(beside, one) {
		return ErrGone
	}
	if made.Taken(holder, name, one) {
		return ErrNamed
	}
	made.Join(holder, made.JoinsOf(holder).renamed(func(was string) string {
		if was == one.Name {
			return name
		}
		return was
	}))
	one.Name, one.Short, one.Renamed = name, short, true
	return nil
}

// Merge makes one component of two beside each other. Both stay as its parts, with all that
// was told of them.
func (made *Map) Merge(one *Component, other *Component, name string, short string) (*Component, error) {
	holder, beside := made.Beside(one)
	if one == other || !slices.Contains(beside, one) || !slices.Contains(beside, other) {
		return nil, ErrGone
	}
	if made.Taken(holder, name, one, other) {
		return nil, ErrNamed
	}
	both := &Component{Name: name, Short: short, Renamed: true, Own: true, Parts: []*Component{one, other}}
	both.Level = one.Level
	for _, each := range slices.Concat(one.Places, other.Places) {
		if !slices.Contains(both.Places, each) {
			both.Places = append(both.Places, each)
		}
	}
	joins := made.JoinsOf(holder)
	if joins != nil {
		both.Joins = &Joins{}
		for _, each := range joins.Uses {
			if (each.From == one.Name || each.From == other.Name) && (each.To == one.Name || each.To == other.Name) {
				both.Joins.Uses = append(both.Joins.Uses, each)
			}
		}
	}
	made.Join(holder, joins.renamed(func(was string) string {
		if was == one.Name || was == other.Name {
			return name
		}
		return was
	}))
	var all []*Component
	for _, each := range beside {
		switch each {
		case one:
			all = append(all, both)
		case other:
		default:
			all = append(all, each)
		}
	}
	made.Put(holder, all, true)
	return both, nil
}

// Remove takes a component out. Its files are then in none, or in the one whose folder they
// lie in.
func (made *Map) Remove(one *Component) error {
	holder, beside := made.Beside(one)
	if !slices.Contains(beside, one) {
		return ErrGone
	}
	made.without(holder, one)
	return nil
}

func (made *Map) without(holder *Component, one *Component) {
	made.Join(holder, made.JoinsOf(holder).renamed(func(was string) string {
		if was == one.Name {
			return ""
		}
		return was
	}))
	made.Put(holder, slices.DeleteFunc(slices.Clone(made.In(holder)), func(each *Component) bool { return each == one }), true)
}

// TakeOut puts a part beside what it is in, with its files. files are all there are.
func (made *Map) TakeOut(one *Component, files []File) error {
	way := made.Way(one)
	if len(way) < 2 {
		return ErrGone
	}
	holder := way[len(way)-2]
	above, beside := made.Beside(holder)
	if made.Taken(above, one.Name) {
		return ErrNamed
	}
	back, its := made.Shape(), made.Files(one, files)
	made.without(holder, one)
	all := slices.Insert(slices.Clone(beside), slices.Index(beside, holder)+1, one)
	made.Put(above, all, true)
	holder.Places = slices.DeleteFunc(slices.Clone(holder.Places), func(place string) bool { return slices.Contains(one.Places, place) })
	shared := map[string]bool{}
	for _, each := range one.Places {
		if file, _, inFile := strings.Cut(each, "#"); inFile {
			shared[file] = true
		}
	}
	for _, each := range its {
		if !shared[each.Path] {
			give(all, one, each)
		}
	}
	if len(made.Files(holder, files)) == 0 {
		back()
		return nothingLeft(holder)
	}
	made.Join(above, nil) // what it uses of these wasn't looked at
	return nil
}

func nothingLeft(one *Component) error {
	return fmt.Errorf("there would be nothing left in %q. Remove it, or join it with another", one.Name)
}

// give has a file belong to one of some components, and to none of the others by its name.
func give(among []*Component, to *Component, file File) {
	for _, each := range among {
		if each != to {
			each.Places = slices.DeleteFunc(slices.Clone(each.Places), func(place string) bool { return place == file.Path })
		}
	}
	if of, _ := divide(among, []File{file}); len(of[to]) == 0 || len(of) > 1 {
		to.Places = append(slices.Clone(to.Places), file.Path)
	}
}

// Move has a file belong to another component in a holder, nil for the whole. to may be a
// new one, which is then put with the others.
func (made *Map) Move(holder *Component, file File, to *Component, files []File) error {
	all, back := made.In(holder), made.Shape()
	if !slices.Contains(all, to) {
		if made.Taken(holder, to.Name) {
			return ErrNamed
		}
		all = append(slices.Clone(all), to)
	}
	before := made.In(holder)
	within := files
	if holder != nil {
		within = made.Files(holder, files)
	}
	of, _ := divide(before, within)
	made.Put(holder, all, true)
	give(all, to, file)
	now, _ := divide(all, within)
	for _, each := range before {
		if len(of[each]) > 0 && len(now[each]) == 0 {
			back()
			return nothingLeft(each)
		}
	}
	// A use that was shown by that file is one of another now.
	if joins := made.JoinsOf(holder); joins != nil {
		made.Join(holder, &Joins{Unshown: joins.Unshown, Uses: slices.DeleteFunc(slices.Clone(joins.Uses), func(each Use) bool {
			return each.Code.File == file.Path && each.From != to.Name
		})})
	}
	return nil
}

// Split is which files each of some components has, of those of a holder, nil for the whole.
func (made *Map) Split(holder *Component, among []*Component, files []File) map[*Component][]File {
	if holder != nil {
		files = made.Files(holder, files)
	}
	of, _ := divide(among, files)
	return of
}

// Among is which of some files each of the components beside each other has.
func Among(beside []*Component, files []File) map[*Component][]File {
	of, _ := divide(beside, files)
	return of
}

// matched is the component before that each of those found is, nil for a new one. One the
// user named goes by its places alone.
func matched(found []*Component, before []*Component) []*Component {
	same := func(one *Component, other *Component) bool {
		return slices.Equal(slices.Sorted(slices.Values(one.Places)), slices.Sorted(slices.Values(other.Places)))
	}
	made := make([]*Component, len(found))
	for index, each := range found {
		at := slices.IndexFunc(before, func(old *Component) bool { return (old.Renamed || old.Name == each.Name) && same(old, each) })
		if at >= 0 {
			made[index] = before[at]
		}
	}
	return made
}

// Found takes what Claude found in a component, or for nil in the whole. What the user
// divided or named themselves isn't replaced by something else: that is then suggested. It
// says which came of it.
func (made *Map) Found(holder *Component, found []*Component) Outcome {
	before := made.In(holder)
	same := matched(found, before)
	if len(before) > 0 && len(found) == len(before) && !slices.Contains(same, nil) {
		made.Suggest(holder, nil)
		return AsItWas
	}
	lost := slices.ContainsFunc(before, func(each *Component) bool { return each.Renamed && !slices.Contains(same, each) })
	if len(before) > 0 && (made.OwnIn(holder) || lost) {
		made.Suggest(holder, found)
		return OnlySuggested
	}
	made.Take(holder, found)
	return Replaced
}

// Outcome is what came of finding components where there were some.
type Outcome int

// What can come of it.
const (
	Replaced Outcome = iota
	AsItWas
	OnlySuggested
)

// Take puts what was found in the place of what there was. Those that are the same are kept.
func (made *Map) Take(holder *Component, found []*Component) {
	before, at := made.In(holder), made.At
	if holder != nil {
		at = holder.At
	}
	found = slices.Clone(found)
	at = Kept(found, before, at)
	if !Same(found, before) {
		made.Join(holder, nil)
	}
	made.Put(holder, found, false)
	made.Suggest(holder, nil)
	if holder == nil {
		made.At = at
	} else {
		holder.At = at
	}
}

// Matched are, for each of those found in a holder, the one there is that it is; nil for a
// new one.
func (made *Map) Matched(holder *Component, found []*Component) []*Component {
	return matched(found, made.In(holder))
}
