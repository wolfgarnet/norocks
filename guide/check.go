package guide

import (
	"time"

	"github.com/wolfgarnet/norocks/part"
)

// Found is what came of looking for something in the code.
type Found string

// What can come of it.
const (
	There   Found = "found"
	Partly  Found = "partly"
	Missing Found = "missing"
	Unsure  Found = "unsure"
)

// String is it in words.
func (found Found) String() string {
	return map[Found]string{There: "Found", Partly: "Partly there", Missing: "Not found", Unsure: "Couldn't tell"}[found]
}

// Claim is something the spec says there is, and what was found of it.
type Claim struct {
	Says  string      `json:"says"`
	Found Found       `json:"found"`
	Note  string      `json:"note,omitempty"`
	Code  []part.Spot `json:"code,omitempty"`
}

// Check is a card looked for in the code.
type Check struct {
	Claims []Claim   `json:"claims"`
	When   time.Time `json:"when"`
}

// Count is how many came out so.
func (check *Check) Count(found Found) int {
	count := 0
	for _, each := range check.Claims {
		if each.Found == found {
			count++
		}
	}
	return count
}

// Prove keeps of the code named only what there says there is. What was said to be found
// and has none left isn't known to be there.
func (check *Check) Prove(there func(spot part.Spot) bool) {
	for index := range check.Claims {
		claim := &check.Claims[index]
		var proven []part.Spot
		for _, each := range claim.Code {
			if !each.Example && there(each) {
				each.Instead = nil
				proven = append(proven, each)
			}
		}
		claim.Code = proven
		if len(proven) == 0 && (claim.Found == There || claim.Found == Partly) {
			claim.Found = Unsure
		}
	}
}
