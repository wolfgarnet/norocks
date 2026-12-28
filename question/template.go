// Package question is what is asked often: templates the user edits, and
// the answers they brought. It knows nothing of the UI or of any agent.
package question

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/wolfgarnet/pixframe/atomicfile"

	"github.com/wolfgarnet/productmanager/part"
)

// Template is a question asked often.
type Template struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	// Input is what its box asks for; one about a part with none is asked
	// at once.
	Input string `json:"input,omitempty"`
	// Instructions are for the agent: what to look up, how to present it.
	Instructions string `json:"instructions,omitempty"`
	// FollowUps are what is natural to ask next.
	FollowUps []string `json:"follow_ups,omitempty"`
	// Starred ones are buttons at the top.
	Starred bool `json:"starred,omitempty"`
	// AboutPart says it is asked about a part of a reply, of Kinds, or of
	// any when there are none. The others stand alone.
	AboutPart bool        `json:"about_part,omitempty"`
	Kinds     []part.Kind `json:"kinds,omitempty"`
}

// Name is the title, or a stand-in while it has none.
func (template *Template) Name() string {
	if title := strings.TrimSpace(template.Title); title != "" {
		return title
	}
	return "Untitled question"
}

// Fits says whether it can be asked about a part of a kind.
func (template *Template) Fits(kind part.Kind) bool {
	return template.AboutPart && (len(template.Kinds) == 0 || slices.Contains(template.Kinds, kind))
}

// Defaults are the templates there are before the user has any.
func Defaults() []*Template {
	return []*Template{
		{
			ID: "explain-error", Title: "Explain error", Starred: true,
			Input: "Paste the error, with the lines around it if you have them",
			Instructions: `Find where the error comes from: look up the files, functions and messages it names, and read the code that leads there. Follow it back to the cause, not only to where it surfaced.
Present it as: what happened, in one or two plain sentences; the cause, naming the file and line; and when it happens. Say what you are sure of and what you are guessing.`,
			FollowUps: []string{"How severe is it?", "How do we solve it?", "What does it affect?", "How hard is it to fix?"},
		},
		{
			ID: "how-it-works", Title: "How does this work?", Starred: true,
			Input:        "What do you want to understand? Name a feature, a screen or a file",
			Instructions: "Read the code it is about. Begin with what it does for the user, then how it goes step by step. Name the files that matter most, and leave out the rest.",
			FollowUps:    []string{"Explain it more simply", "What depends on it?", "What is risky to change?"},
		},
		{
			ID: "what-it-takes", Title: "What would it take?",
			Input:        "Describe the change you have in mind",
			Instructions: "Find what in the code the change would touch. Present what has to change, what makes it easy or hard, and what must be decided first. Propose nothing beyond the change described.",
			FollowUps:    []string{"What could go wrong?", "What is the smallest first step?", "What are the alternatives?"},
		},
		{ID: "explain-in-depth", Title: "Explain in depth", AboutPart: true, Instructions: "Explain it thoroughly: what it means in practice, how it would work, and what follows from it."},
		{ID: "explain-simply", Title: "Explain simply", AboutPart: true, Instructions: "Explain it in simple terms, briefly, to someone who isn't technical. An everyday comparison helps."},
		{ID: "alternatives", Title: "What are the alternatives?", AboutPart: true, Instructions: "Give the real alternatives, with what speaks for and against each, briefly."},
		{ID: "skip", Title: "What if we skip this?", AboutPart: true, Instructions: "Say what would be lost, what would be gained, and whether it can be added later without much rework."},
	}
}

// List is the user's templates, in order.
type List struct {
	Templates []*Template
}

// Find is the template with an ID; nil for none.
func (list *List) Find(id string) *Template {
	for _, each := range list.Templates {
		if each.ID == id {
			return each
		}
	}
	return nil
}

// Alone are the templates that stand alone.
func (list *List) Alone() []*Template {
	return list.which(func(each *Template) bool { return !each.AboutPart })
}

// Starred are those with a button at the top.
func (list *List) Starred() []*Template {
	return list.which(func(each *Template) bool { return each.Starred && !each.AboutPart })
}

// For are the templates to ask about a part of a kind.
func (list *List) For(kind part.Kind) []*Template {
	return list.which(func(each *Template) bool { return each.Fits(kind) })
}

func (list *List) which(fits func(each *Template) bool) []*Template {
	var found []*Template
	for _, each := range list.Templates {
		if fits(each) {
			found = append(found, each)
		}
	}
	return found
}

// Add makes an empty template at the end.
func (list *List) Add(aboutPart bool) *Template {
	added := &Template{AboutPart: aboutPart}
	for number := len(list.Templates) + 1; added.ID == ""; number++ {
		if id := "question-" + strconv.Itoa(number); list.Find(id) == nil {
			added.ID = id
		}
	}
	list.Templates = append(list.Templates, added)
	return added
}

// Remove takes a template away.
func (list *List) Remove(id string) {
	list.Templates = slices.DeleteFunc(list.Templates, func(each *Template) bool { return each.ID == id })
}

// Restore adds the default templates that are gone; those there stay as
// the user has them. It says how many came back.
func (list *List) Restore() int {
	count := 0
	for _, each := range Defaults() {
		if list.Find(each.ID) == nil {
			list.Templates = append(list.Templates, each)
			count++
		}
	}
	return count
}

// version is the file's format.
const version = 1

// ErrNewer is a file written by a later version of the app.
var ErrNewer = errors.New("saved by a newer version of the app")

type file struct {
	Version   int         `json:"version"`
	Questions []*Template `json:"questions"`
}

// Encode is the list as its file has it.
func (list *List) Encode() ([]byte, error) {
	var out bytes.Buffer
	encoder := json.NewEncoder(&out)
	encoder.SetIndent("", "  ")
	encoder.SetEscapeHTML(false) // read and edited by people too
	if err := encoder.Encode(file{Version: version, Questions: list.Templates}); err != nil {
		return nil, fmt.Errorf("writing the questions: %w", err)
	}
	return out.Bytes(), nil
}

// Write puts an encoded list at path.
func Write(path string, data []byte) error {
	if err := atomicfile.Write(path, data, 0o600); err != nil {
		return fmt.Errorf("saving the questions: %w", err)
	}
	return nil
}

// Load reads the list; the defaults when there is no file, and, with the
// error, when it can't be read.
func Load(path string) (*List, error) {
	defaults := &List{Templates: Defaults()}
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return defaults, nil
	}
	if err != nil {
		return defaults, fmt.Errorf("reading the questions: %w", err)
	}
	var read file
	if err := json.Unmarshal(data, &read); err != nil {
		return defaults, fmt.Errorf("reading %s: %w", path, err)
	}
	if read.Version > version {
		return defaults, fmt.Errorf("%s: %w", path, ErrNewer)
	}
	list := &List{}
	for _, each := range read.Questions {
		if each == nil {
			continue
		}
		if each.ID == "" || list.Find(each.ID) != nil {
			// Written by hand: the ID is the app's matter.
			fresh := list.Add(false)
			id := fresh.ID
			*fresh = *each
			fresh.ID = id
			continue
		}
		list.Templates = append(list.Templates, each)
	}
	return list, nil
}
