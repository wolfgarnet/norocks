package question

import (
	"strings"
	"time"
)

// Paper says an answer is a document: its last turn is the document as it is now,
// whole.
type Paper struct {
	// Path is the file it was saved in, "" for none yet, Text what was written
	// there, and When.
	Path string    `json:"path,omitempty"`
	Text string    `json:"text,omitempty"`
	When time.Time `json:"when,omitzero"`
}

// Outline is what goes along when something is made of an idea, as text. began says
// that what the user first wrote does.
func (answer *Answer) Outline(began bool, agreed []Placed, open []Placed, left []Placed) string {
	var blocks []string
	if began {
		blocks = append(blocks, "It began with: "+answer.Turns[0].Asked)
	}
	list := func(name string, ways []Placed, whole bool) {
		if len(ways) == 0 {
			return
		}
		lines := []string{name}
		for _, each := range ways {
			lines = append(lines, "- "+each.Section.Says())
			if !whole {
				continue
			}
			if body := flat(each.Section.Body); body != "" {
				lines = append(lines, "  "+body)
			}
			for _, under := range each.Section.Under {
				lines = append(lines, "  - "+flat(under.Title+" "+under.Body))
			}
		}
		blocks = append(blocks, strings.Join(lines, "\n"))
	}
	list("Agreed on:", agreed, true)
	list("Still open:", open, false)
	list("Not part of it:", left, false)
	return strings.Join(blocks, "\n\n")
}

func flat(text string) string { return strings.Join(strings.Fields(text), " ") }

// PaperText is the document as it is now, as a file has it; "" before there is one.
func (answer *Answer) PaperText() string {
	for index := len(answer.Turns) - 1; index >= 0; index-- {
		sections := answer.Turns[index].Sections
		if len(sections) == 0 {
			continue
		}
		var out strings.Builder
		out.WriteString("# " + answer.Title + "\n")
		var write func(sections []Section, level string)
		write = func(sections []Section, level string) {
			for _, each := range sections {
				if each.Title != "" {
					out.WriteString("\n" + level + " " + each.Title + "\n")
				}
				if each.Body != "" {
					out.WriteString("\n" + each.Body + "\n")
				}
				write(each.Under, level+"#")
			}
		}
		write(sections, "##")
		return out.String()
	}
	return ""
}
