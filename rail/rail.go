// Package rail holds a project's guard rails: what the application is and isn't,
// what always holds and what isn't to be touched. They are the user's: the agent
// may suggest one, and changes none. It knows nothing of the UI or of any agent.
package rail

import (
	"errors"
	"fmt"
	"path"
	"slices"
	"strconv"
	"strings"
)

// Group is what a rail says something of.
type Group int

const (
	// Is is what the application is for, and for whom.
	Is Group = iota
	// Isnt is what is left out on purpose.
	Isnt
	// Always holds for all that is made.
	Always
	// HandsOff isn't to be touched.
	HandsOff
)

// Groups are all of them, in the order they are shown.
var Groups = []Group{Is, Isnt, Always, HandsOff}

var groupNames = []string{"What this is", "What it isn't", "Always", "Hands off"}

// String is the group's name, as shown.
func (group Group) String() string { return groupNames[group] }

// GroupNamed is the group shown with a name; Always for any other.
func GroupNamed(name string) Group {
	if index := slices.Index(groupNames, name); index >= 0 {
		return Group(index)
	}
	return Always
}

var groupWords = []string{"is", "is_not", "always", "hands_off"}

// MarshalText writes the group as a word, so files don't rest on the order here.
func (group Group) MarshalText() ([]byte, error) { return marshal(int(group), groupWords, "group") }

// UnmarshalText reads the word.
func (group *Group) UnmarshalText(text []byte) error {
	index, err := unmarshal(string(text), groupWords, "group")
	*group = Group(index)
	return err
}

// Firmness is what is done about something that crosses a rail.
type Firmness int

const (
	// Remind has it said to the agent.
	Remind Firmness = iota
	// Ask has the user asked first.
	Ask
	// Never has it not done at all.
	Never
)

// String is the firmness as shown.
func (firm Firmness) String() string { return [...]string{"Remind", "Ask me", "Never"}[firm] }

var firmWords = []string{"remind", "ask", "never"}

// MarshalText writes the firmness as a word.
func (firm Firmness) MarshalText() ([]byte, error) { return marshal(int(firm), firmWords, "firmness") }

// UnmarshalText reads the word.
func (firm *Firmness) UnmarshalText(text []byte) error {
	index, err := unmarshal(string(text), firmWords, "firmness")
	*firm = Firmness(index)
	return err
}

func marshal(index int, words []string, what string) ([]byte, error) {
	if index < 0 || index >= len(words) {
		return nil, fmt.Errorf("no such %s: %d", what, index)
	}
	return []byte(words[index]), nil
}

func unmarshal(text string, words []string, what string) (int, error) {
	index := slices.Index(words, text)
	if index < 0 {
		return 0, fmt.Errorf("no such %s: %q", what, text)
	}
	return index, nil
}

// Rail is one guard rail.
type Rail struct {
	ID    string `json:"id"`
	Group Group  `json:"group"`
	// Text is what it says, in the user's words, and Why the reason, if they gave
	// one.
	Text string `json:"text"`
	Why  string `json:"why,omitempty"`
	// Places are the files, folders and commands that hands are to be kept off.
	Places []string `json:"places,omitempty"`
	Firm   Firmness `json:"firmness"`
}

// Choices are how firm it can be. An idea can't be refused, only something that
// can be told from what is done: "Never" isn't promised for more.
func (rail Rail) Choices() []Firmness {
	if rail.Group == HandsOff && len(rail.Places) > 0 {
		return []Firmness{Remind, Ask, Never}
	}
	return []Firmness{Remind, Ask}
}

// usual is how firm a rail is to begin with.
func (group Group) usual() Firmness {
	if group == Isnt || group == HandsOff {
		return Ask
	}
	return Remind
}

// clean is a rail without what says nothing, and no firmer than it can be.
func (rail Rail) clean() Rail {
	rail.Text, rail.Why = strings.TrimSpace(rail.Text), strings.TrimSpace(rail.Why)
	var places []string
	for _, each := range rail.Places {
		if each = strings.TrimSpace(each); each != "" && !slices.Contains(places, each) {
			places = append(places, each)
		}
	}
	if rail.Places = places; rail.Group != HandsOff {
		rail.Places = nil
	}
	if choices := rail.Choices(); !slices.Contains(choices, rail.Firm) {
		rail.Firm = choices[len(choices)-1]
	}
	return rail
}

// Touched are those of some files that hands are to be kept off. A place with no
// slash in it is a file or a folder of that name anywhere, one with a slash is a
// path from the application's folder, and * stands for any letters. A command is
// no file, so it touches none.
func (rail Rail) Touched(files []string) []string {
	var touched []string
	for _, file := range files {
		if slices.ContainsFunc(rail.Places, func(place string) bool { return covers(place, file) }) {
			touched = append(touched, file)
		}
	}
	return touched
}

// Named says a command has one of the places in it, up to a star.
func (rail Rail) Named(command string) bool {
	return slices.ContainsFunc(rail.Places, func(place string) bool {
		begins, _, _ := strings.Cut(place, "*")
		begins = strings.TrimSpace(begins)
		return begins != "" && strings.Contains(command, begins)
	})
}

func covers(place string, file string) bool {
	place = path.Clean(strings.ReplaceAll(place, `\`, "/"))
	place = strings.TrimSuffix(strings.TrimSuffix(place, "/**"), "/*")
	switch place {
	case ".", "/", "*", "**":
		return true
	}
	if !strings.Contains(place, "/") {
		return slices.ContainsFunc(strings.Split(file, "/"), func(name string) bool { return fits(place, name) })
	}
	place = strings.TrimPrefix(place, "/")
	for at := file; at != "."; at = path.Dir(at) {
		if fits(place, at) {
			return true
		}
	}
	return false
}

func fits(pattern string, name string) bool {
	matched, err := path.Match(pattern, name)
	return pattern == name || err == nil && matched
}

// Set is a project's rails, and what the agent suggests as such.
type Set struct {
	Rails []Rail `json:"rails,omitempty"`
	// Suggested are the agent's, which count for nothing until the user takes
	// them, and Refused what those said that they turned down.
	Suggested []Rail   `json:"suggested,omitempty"`
	Refused   []string `json:"refused,omitempty"`
	// Last is the number of the last ID given.
	Last int `json:"last,omitempty"`
}

// Many is how many rails there can be before they are followed less well.
const Many = 10

var (
	// ErrEmpty is a rail that says nothing.
	ErrEmpty = errors.New("a guard rail has to say something")
	// ErrGone is one that isn't there.
	ErrGone = errors.New("this guard rail is gone")
)

// IsZero says there is nothing in it.
func (set Set) IsZero() bool {
	return len(set.Rails) == 0 && len(set.Suggested) == 0 && len(set.Refused) == 0 && set.Last == 0
}

// Clone is a copy that changes to the set leave alone.
func (set Set) Clone() Set {
	set.Rails, set.Suggested, set.Refused = slices.Clone(set.Rails), slices.Clone(set.Suggested), slices.Clone(set.Refused)
	return set
}

// In are the rails of a group.
func (set Set) In(group Group) []Rail { return ofGroup(set.Rails, group) }

// SuggestedIn are the suggestions for a group.
func (set Set) SuggestedIn(group Group) []Rail { return ofGroup(set.Suggested, group) }

func ofGroup(rails []Rail, group Group) []Rail {
	var made []Rail
	for _, each := range rails {
		if each.Group == group {
			made = append(made, each)
		}
	}
	return made
}

func (set *Set) next() string {
	set.Last++
	return "rail-" + strconv.Itoa(set.Last)
}

// Add adds a rail of the user's, as firm as is usual for its group.
func (set *Set) Add(made Rail) error {
	made.Firm = made.Group.usual()
	if made = made.clean(); made.Text == "" {
		return ErrEmpty
	}
	made.ID = set.next()
	set.Rails = append(set.Rails, made)
	return nil
}

// Find is a rail by its ID, or by what it says; false for none.
func (set Set) Find(said string) (Rail, bool) {
	at := place(set.Rails, strings.TrimSpace(said))
	if at < 0 {
		at = slices.IndexFunc(set.Rails, func(each Rail) bool { return plain(each.Text) == plain(said) })
	}
	if at < 0 {
		return Rail{}, false
	}
	return set.Rails[at], true
}

// Change has a rail say something else, and be as firm as given. A suggestion
// the user changed is theirs.
func (set *Set) Change(id string, to Rail) error {
	to.ID = id
	if to = to.clean(); to.Text == "" {
		return ErrEmpty
	}
	if at := place(set.Rails, id); at >= 0 {
		set.Rails[at] = to
		return nil
	}
	if at := place(set.Suggested, id); at >= 0 {
		set.Suggested = slices.Delete(set.Suggested, at, at+1)
		set.Rails = append(set.Rails, to)
		return nil
	}
	return ErrGone
}

// Remove takes a rail away.
func (set *Set) Remove(id string) error {
	at := place(set.Rails, id)
	if at < 0 {
		return ErrGone
	}
	set.Rails = slices.Delete(set.Rails, at, at+1)
	return nil
}

// Suggest keeps what the agent suggests, but for what is there or was turned
// down, and gives how many are new.
func (set *Set) Suggest(made []Rail) int {
	known := map[string]bool{}
	for _, each := range slices.Concat(set.Rails, set.Suggested) {
		known[plain(each.Text)] = true
	}
	for _, each := range set.Refused {
		known[plain(each)] = true
	}
	count := 0
	for _, each := range made {
		each.Firm = each.Group.usual()
		if each = each.clean(); each.Text == "" || known[plain(each.Text)] {
			continue
		}
		known[plain(each.Text)] = true
		each.ID = set.next()
		set.Suggested = append(set.Suggested, each)
		count++
	}
	return count
}

// Take makes a suggestion a rail.
func (set *Set) Take(id string) error {
	at := place(set.Suggested, id)
	if at < 0 {
		return ErrGone
	}
	return set.Change(id, set.Suggested[at])
}

// Refuse turns a suggestion down.
func (set *Set) Refuse(id string) error {
	at := place(set.Suggested, id)
	if at < 0 {
		return ErrGone
	}
	set.Refused = append(set.Refused, set.Suggested[at].Text)
	set.Suggested = slices.Delete(set.Suggested, at, at+1)
	return nil
}

func place(rails []Rail, id string) int {
	return slices.IndexFunc(rails, func(each Rail) bool { return each.ID == id })
}

func plain(text string) string {
	return strings.TrimRight(strings.ToLower(strings.TrimSpace(text)), ".")
}

// says is a firmness as the file has it, for an agent that reads it there.
func (firm Firmness) says() string {
	return [...]string{"", "Ask before crossing this.", "Never cross this."}[firm]
}

// Markdown is the rails as a file, for people and agents to read.
func (set Set) Markdown(name string) string {
	var out strings.Builder
	out.WriteString("# Guard rails: " + name + "\n\nWhat the work on this is to stay within. The product manager sets them: suggest a change, and make none.\n")
	for _, group := range Groups {
		rails := set.In(group)
		if len(rails) == 0 {
			continue
		}
		out.WriteString("\n## " + group.String() + "\n\n")
		for _, each := range rails {
			out.WriteString("- " + line(each.Text))
			for _, more := range []string{line(each.Why), each.Firm.says()} {
				if more != "" {
					out.WriteString("\n  " + more)
				}
			}
			if len(each.Places) > 0 {
				out.WriteString("\n  This is about: `" + strings.Join(each.Places, "`, `") + "`")
			}
			out.WriteString("\n")
		}
	}
	return out.String()
}

// line is a text on one line.
func line(text string) string { return strings.Join(strings.Fields(text), " ") }
