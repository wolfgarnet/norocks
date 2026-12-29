package part

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
)

// LinkKind is how a part relates to another.
type LinkKind int

const (
	// ComesFrom says the part is there because of the other.
	ComesFrom LinkKind = iota
	// DependsOn says it only makes sense as long as the other stands.
	DependsOn
	// Conflicts says both can't hold.
	Conflicts
)

// linkWords are the kinds as files and agents write them.
var linkWords = []string{"comes_from", "depends_on", "conflicts_with"}

// MarshalText writes the kind as a word.
func (kind LinkKind) MarshalText() ([]byte, error) { return marshal(int(kind), linkWords, "link") }

// UnmarshalText reads the word.
func (kind *LinkKind) UnmarshalText(text []byte) error {
	index, err := unmarshal(string(text), linkWords, "link")
	*kind = LinkKind(index)
	return err
}

// Link is how the part it is on relates to another: the cause is linked to
// from what it causes.
type Link struct {
	Kind LinkKind `json:"kind"`
	// To is the other's ID; in a reply not on the board yet, its Ref too.
	To  string `json:"to"`
	Why string `json:"why,omitempty"`
	// Mine says the product manager made it, so no reply takes it away.
	Mine bool `json:"by_the_product_manager,omitempty"`
}

// Relation is a link as seen from one of its two parts.
type Relation struct {
	Link
	Other *Part
	// Back says the link is on the other part, to this one.
	Back bool
	// Fixed is one that follows from how the part was made: it can't be
	// removed.
	Fixed bool
}

// Label says how a part relates to the other.
func (relation Relation) Label(shown *Part) string {
	builds := func(from *Part, to *Part) bool {
		return relation.Kind == ComesFrom && (from.Kind == Iteration || from.Kind == Step) && to.Scope == ""
	}
	switch {
	case relation.Kind == Conflicts:
		return "Conflicts with"
	case relation.Back && builds(relation.Other, shown):
		return "Built by"
	case relation.Back:
		return "Shapes"
	case builds(shown, relation.Other):
		return "Builds"
	case relation.Kind == DependsOn:
		return "Depends on"
	}
	return "Comes from"
}

// Relations are a part's links both ways: its causes, what it conflicts
// with, then what it shapes. What is ruled out is shaped by nothing.
func (board *Board) Relations(id string) []Relation {
	shown := board.Find(id)
	if shown == nil {
		return nil
	}
	var found []Relation
	if parent := board.Find(shown.Parent); parent != nil {
		found = append(found, Relation{Link: Link{To: parent.ID, Why: madeFrom(parent)}, Other: parent, Fixed: true})
	}
	for _, link := range shown.Links {
		if other := board.Find(link.To); other != nil {
			found = append(found, Relation{Link: link, Other: other})
		}
	}
	for _, each := range board.Parts {
		if each.State == Dropped {
			continue
		}
		if each.Parent == id {
			found = append(found, Relation{Link: Link{To: id, Why: madeFrom(shown)}, Other: each, Back: true, Fixed: true})
		}
		for _, link := range each.Links {
			if link.To == id {
				found = append(found, Relation{Link: link, Other: each, Back: true})
			}
		}
	}
	rank := func(relation Relation) int {
		switch {
		case relation.Kind == Conflicts:
			return int(Conflicts)
		case relation.Back:
			return int(Conflicts) + 1
		}
		return int(relation.Kind)
	}
	slices.SortStableFunc(found, func(first Relation, second Relation) int { return cmp.Compare(rank(first), rank(second)) })
	return found
}

// madeFrom says how other parts came of one.
func madeFrom(parent *Part) string {
	if parent.State == Delegated {
		return "It was proposed as the answer"
	}
	return "It was divided from it"
}

// linked says two parts have a link, or one came of the other: more than one
// between the same two says nothing more.
func linked(first *Part, second *Part) bool {
	to := func(from *Part, id string) bool {
		return from.Parent == id || slices.ContainsFunc(from.Links, func(link Link) bool { return link.To == id })
	}
	return to(first, second.ID) || to(second, first.ID)
}

// unlinked says the product manager removed a link between two parts.
func unlinked(first *Part, second *Part) bool {
	return slices.Contains(first.Unlinked, second.ID) || slices.Contains(second.Unlinked, first.ID)
}

// take puts links on a part, those that can be: to a part there is, one
// between the same two, and none the product manager removed. It says how
// many.
func (board *Board) take(owner *Part, links []Link) int {
	count := 0
	for _, link := range links {
		other := board.Find(link.To)
		if other == nil || other == owner || linked(owner, other) || !link.Mine && unlinked(owner, other) {
			continue
		}
		owner.Links = append(slices.Clone(owner.Links), link)
		count++
	}
	return count
}

// connect gives parts just added their links, now that all have an ID: in a
// reply they name each other by Ref.
func (board *Board) connect(added []*Part) {
	named := map[string]string{}
	for _, each := range added {
		if each.Ref != "" {
			named[each.Ref] = each.ID
		}
	}
	for _, each := range added {
		links := Named(each.Links, named)
		each.Ref, each.Links = "", nil
		board.take(each, links)
	}
}

// Named is links with the Refs known turned into IDs.
func Named(links []Link, named map[string]string) []Link {
	links = slices.Clone(links)
	for index := range links {
		if id, ok := named[links[index].To]; ok {
			links[index].To = id
		}
	}
	return links
}

// Name has the links of a proposal lead to the parts that came in the same
// reply, by the Refs they had.
func (proposal *Proposal) Name(named map[string]string) {
	if proposal.Version != nil {
		proposal.Version.Links = Named(proposal.Version.Links, named)
	}
	for index := range proposal.Pieces {
		proposal.Pieces[index].Links = Named(proposal.Pieces[index].Links, named)
	}
}

// Link has a part relate to another as the product manager says, in place of
// any link between the two.
func (board *Board) Link(id string, link Link) error {
	owner, other := board.Find(id), board.Find(link.To)
	switch {
	case owner == nil:
		return fmt.Errorf("%w: %q", ErrNotFound, id)
	case other == nil:
		return fmt.Errorf("%w: %q", ErrNotFound, link.To)
	case owner == other:
		return fmt.Errorf("%w: a card can't be linked to itself", ErrNotAllowed)
	case owner.Parent == other.ID || other.Parent == owner.ID:
		return fmt.Errorf("%w: one came of the other, so they are linked", ErrNotAllowed)
	}
	board.cut(owner, other)
	forget := func(from *Part, id string) {
		from.Unlinked = slices.DeleteFunc(slices.Clone(from.Unlinked), func(each string) bool { return each == id })
	}
	forget(owner, other.ID)
	forget(other, owner.ID)
	link.Why, link.Mine = strings.TrimSpace(link.Why), true
	board.take(owner, []Link{link})
	return nil
}

// Unlink removes the link between two parts, whichever it is on. The agent
// doesn't get to bring it back.
func (board *Board) Unlink(id string, to string) error {
	owner, other := board.Find(id), board.Find(to)
	if owner == nil || other == nil || !board.cut(owner, other) {
		return fmt.Errorf("%w: %q", ErrNotFound, to)
	}
	owner.Unlinked = append(slices.Clone(owner.Unlinked), other.ID)
	return nil
}

func (board *Board) cut(first *Part, second *Part) bool {
	before := len(first.Links) + len(second.Links)
	remove := func(from *Part, id string) {
		from.Links = slices.DeleteFunc(slices.Clone(from.Links), func(link Link) bool { return link.To == id })
	}
	remove(first, second.ID)
	remove(second, first.ID)
	return len(first.Links)+len(second.Links) < before
}

// LinkAll adds the links the agent found, by the part each is on, and says
// how many were new. What is linked already stays as it is.
func (board *Board) LinkAll(found map[string][]Link) int {
	count := 0
	for _, each := range board.Parts {
		count += board.take(each, found[each.ID])
	}
	return count
}

// Linked says there is a link anywhere, beside those of parts that came of
// each other.
func (board *Board) Linked() bool {
	return slices.ContainsFunc(board.Parts, func(each *Part) bool { return len(each.Links) > 0 })
}

// tidy drops links to parts that are gone, whose IDs may be given again once
// the board is read anew.
func (board *Board) tidy() {
	gone := func(id string) bool { return board.Find(id) == nil }
	for _, each := range board.Parts {
		each.Links = slices.DeleteFunc(each.Links, func(link Link) bool { return gone(link.To) })
		each.Unlinked = slices.DeleteFunc(each.Unlinked, gone)
	}
}
