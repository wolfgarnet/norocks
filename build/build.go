// Package build keeps what is done in building an iteration: where it is
// built, what was said and done, and what changed. It knows nothing of the UI.
package build

import (
	"slices"
	"strings"
	"time"

	"github.com/wolfgarnet/norocks/agent"
	"github.com/wolfgarnet/norocks/material"
)

// Kind is what an entry in a build's log is.
type Kind string

const (
	// Says is something the agent says, and Did something it does.
	Says Kind = "says"
	Did  Kind = "did"
	// You is something the product manager says, allows, refuses or answers.
	You Kind = "you"
	// Problem is something that went wrong.
	Problem Kind = "problem"
)

// Entry is a line of the log.
type Entry struct {
	Kind Kind   `json:"kind"`
	Text string `json:"text"`
	// Detail is all of what was done, and Result how it went.
	Detail string `json:"detail,omitempty"`
	Result string `json:"result,omitempty"`
	Failed bool   `json:"failed,omitempty"`
	// Passed says the app allowed it, as it only reads.
	Passed bool      `json:"passed,omitempty"`
	When   time.Time `json:"when"`
	// ID is the agent's, to know how it went by.
	ID string `json:"id,omitempty"`
	// Ran is the command, for one that was run.
	Ran string `json:"ran,omitempty"`
	// Skill is the skill that was taken up, for one that took one up.
	Skill string `json:"skill,omitempty"`
	// Within says the product manager said it while the agent was at it, as
	// an answer to what it asked, rather than to set it to work.
	Within bool `json:"within,omitempty"`
}

// Build is an iteration being built.
type Build struct {
	Iteration string `json:"iteration"`
	// Source is the application's folder, and Folder where the agent works:
	// the same, or a copy with a branch of its own.
	Source string `json:"source"`
	Folder string `json:"folder"`
	// Given are the documents the agent was given with the work, and Looked
	// what it looked at by itself.
	Given  []material.Material `json:"given,omitempty"`
	Looked material.Looks      `json:"looked,omitempty"`
	// Tree is the copy's top folder and Branch its branch; "" for none.
	Tree   string `json:"tree,omitempty"`
	Branch string `json:"branch,omitempty"`
	// Base is the commit it began from.
	Base string `json:"base"`
	// Before is the Base there was until another branch began to be taken
	// into the copy; "" when that isn't under way.
	Before string `json:"before,omitempty"`
	Mode   string `json:"mode"`
	// Session names the agent's conversation; Begun says it knows it.
	Session string `json:"session"`
	Begun   bool   `json:"begun,omitempty"`
	// Account is the folder of the account the conversation is kept in, ""
	// when it isn't known.
	Account string    `json:"account,omitempty"`
	Started time.Time `json:"started"`
	Log     []Entry   `json:"log,omitempty"`
	// Ended says the agent ended its last turn by itself, rather than being
	// stopped or failing.
	Ended bool `json:"ended,omitempty"`
	// Open are the questions the agent waits for answers to, the first first.
	// They outlast the agent, as when the computer stops.
	Open []*Open `json:"open,omitempty"`
	// Checked is the Print of the work when it was last checked, "" for
	// never, and Unseen the files whose changes the check wasn't given.
	Checked string   `json:"checked,omitempty"`
	Unseen  []string `json:"unseen,omitempty"`
	// Approved is when the product manager accepted the work, and Kept its
	// Print then.
	Approved time.Time `json:"approved,omitzero"`
	Kept     string    `json:"kept,omitempty"`
	// Into is the branch the application's folder was on when it began, and
	// Mine the files there that weren't committed then, for a build in it.
	Into string   `json:"into,omitempty"`
	Mine []string `json:"mine,omitempty"`
	// Committed and Merged are when that was last done, and Removed says the
	// copy is gone since. Spec is the sum of the spec that went along, and
	// SpecPath where it is.
	Committed time.Time `json:"committed,omitzero"`
	Merged    time.Time `json:"merged,omitzero"`
	Removed   bool      `json:"removed,omitempty"`
	// Last is the commit the work ended at, once the copy is removed; "" for
	// one removed before that was kept.
	Last     string `json:"last,omitempty"`
	Spec     string `json:"spec,omitempty"`
	SpecPath string `json:"spec_path,omitempty"`
}

// Open is something the agent asked and waits for: questions answered together,
// with the answers given so far.
type Open struct {
	ID      string           `json:"id"`
	List    []agent.Question `json:"list"`
	Answers []string         `json:"answers,omitempty"`
}

// Asked is something asked, by its ID; nil for none.
func (build *Build) Asked(id string) *Open {
	for _, each := range build.Open {
		if each.ID == id {
			return each
		}
	}
	return nil
}

// Settled takes something asked away, as it is answered or no longer waits.
func (build *Build) Settled(id string) {
	build.Open = slices.DeleteFunc(build.Open, func(each *Open) bool { return each.ID == id })
}

// Worked says the agent has done something in it.
func (build *Build) Worked() bool {
	return slices.ContainsFunc(build.Log, func(each Entry) bool { return each.Kind == Did })
}

// LastSaid is the last the agent said, "" for nothing since it was last
// spoken to.
func (build *Build) LastSaid() string {
	for index := len(build.Log) - 1; index >= 0; index-- {
		switch each := build.Log[index]; each.Kind {
		case Says:
			return each.Text
		case You:
			return ""
		}
	}
	return ""
}

// detailLimit is how much is kept of what was done, or came of it.
const detailLimit = 4000

// Add puts an entry in the log.
func (build *Build) Add(entry Entry) {
	entry.Detail, entry.Result, entry.Ran = clip(entry.Detail), clip(entry.Result), clip(entry.Ran)
	build.Log = append(build.Log, entry)
}

// End notes how something done went.
func (build *Build) End(id string, failed bool, result string) {
	for index := len(build.Log) - 1; index >= 0; index-- {
		if each := &build.Log[index]; each.ID == id && each.Kind == Did {
			each.Failed, each.Result = failed, clip(result)
			return
		}
	}
}

func clip(text string) string {
	text = strings.ToValidUTF8(text, "?")
	if letters := []rune(text); len(letters) > detailLimit {
		return string(letters[:detailLimit]) + "\n… the rest is left out here"
	}
	return text
}
