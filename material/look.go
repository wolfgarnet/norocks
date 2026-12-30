package material

import "slices"

// Look is something the agent looked at by itself: a file it opened or
// changed, or what it searched for.
type Look struct {
	// Path is the file, from the application's folder when it is in it.
	Path    string `json:"path,omitempty"`
	Search  string `json:"search,omitempty"`
	Changed bool   `json:"changed,omitempty"`
	// Skill is one of the user's that was used.
	Skill string `json:"skill,omitempty"`
}

// looksKept is how many are remembered; the oldest go first.
const looksKept = 200

// Looks are those of a piece of work, the latest first, each once.
type Looks []Look

// Add puts one first. A file changed once stays marked so.
func (looks Looks) Add(added Look) Looks {
	kept := Looks{added}
	for _, each := range looks {
		if each.Path == added.Path && each.Search == added.Search && each.Skill == added.Skill {
			kept[0].Changed = added.Changed || each.Changed
			continue
		}
		kept = append(kept, each)
	}
	return slices.Clip(kept[:min(len(kept), looksKept)])
}
