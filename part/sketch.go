package part

import (
	"slices"
	"strings"
)

// ItemKind is what something on a sketched screen is.
type ItemKind string

// The things a sketch is made of. A row has what is in it beside each other, and a
// box sets it apart.
const (
	SketchTitle   ItemKind = "title"
	SketchText    ItemKind = "text"
	SketchButton  ItemKind = "button"
	SketchField   ItemKind = "field"
	SketchChoice  ItemKind = "choice"
	SketchList    ItemKind = "list"
	SketchPicture ItemKind = "picture"
	SketchTabs    ItemKind = "tabs"
	SketchLine    ItemKind = "line"
	SketchRow     ItemKind = "row"
	SketchBox     ItemKind = "box"
)

// ItemKinds are all there are.
var ItemKinds = []ItemKind{SketchTitle, SketchText, SketchButton, SketchField, SketchChoice, SketchList, SketchPicture, SketchTabs, SketchLine, SketchRow, SketchBox}

// The most a sketch can have, to be read at a glance.
const (
	screensMost = 3
	itemsMost   = 24
	linesMost   = 8
	besideMost  = 4
	insideMost  = 3
	wordsMost   = 140
)

// Sketch is one to three screens as boxes, words and buttons.
type Sketch struct {
	Title   string   `json:"title,omitempty"`
	Screens []Screen `json:"screens"`
}

// Screen is one of them.
type Screen struct {
	Name string `json:"name,omitempty"`
	// Wide is a computer's, else it is a phone's.
	Wide  bool         `json:"wide,omitempty"`
	Items []SketchItem `json:"items"`
}

// SketchItem is one thing on a screen.
type SketchItem struct {
	Kind ItemKind `json:"kind"`
	Text string   `json:"text,omitempty"`
	// Note is what stands in a field.
	Note string `json:"note,omitempty"`
	// Lines are those of a list, or the names of tabs, the first the open one.
	Lines []string `json:"lines,omitempty"`
	Icon  string   `json:"icon,omitempty"`
	// On is a choice that is made, or the button that matters most.
	On bool `json:"on,omitempty"`
	// In is the row or the box it is in, by its place: 1 is the first, 0 is none.
	In int `json:"in,omitempty"`
}

func (kind ItemKind) holds() bool { return kind == SketchRow || kind == SketchBox }

// Tidy is the sketch with only what can be drawn; nil when nothing is left.
func (sketch *Sketch) Tidy() *Sketch {
	if sketch == nil {
		return nil
	}
	made := &Sketch{Title: short(sketch.Title)}
	for _, each := range sketch.Screens {
		if screen := each.tidy(); screen.shows() && len(made.Screens) < screensMost {
			made.Screens = append(made.Screens, screen)
		}
	}
	if len(made.Screens) == 0 {
		return nil
	}
	return made
}

func (screen Screen) shows() bool {
	return slices.ContainsFunc(screen.Items, func(each SketchItem) bool { return !each.Kind.holds() && each.Kind != SketchLine })
}

func (screen Screen) tidy() Screen {
	made := Screen{Name: short(screen.Name), Wide: screen.Wide}
	places, depth := map[int]int{}, map[int]int{} // by the place it was given, and by the one it has
	for index, each := range screen.Items {
		each.Text, each.Note, each.Icon = short(each.Text), short(each.Note), IconNamed(each.Icon)
		var lines []string
		for _, line := range each.Lines {
			if line = short(line); line != "" && len(lines) < linesMost {
				lines = append(lines, line)
			}
		}
		each.Lines = lines
		if !each.drawable() || len(made.Items) == itemsMost {
			continue
		}
		each.In = places[each.In] // what is in something that isn't there is on the screen itself
		if each.In > 0 {
			holder := made.Items[each.In-1]
			beside := slices.DeleteFunc(slices.Clone(made.Items), func(other SketchItem) bool { return other.In != each.In })
			if holder.Kind == SketchRow && len(beside) >= besideMost {
				each.In = holder.In
			}
		}
		if each.Kind.holds() && depth[each.In] >= insideMost {
			places[index+1] = each.In // too deep: what is in it is where it would be
			continue
		}
		made.Items = append(made.Items, each)
		if each.Kind.holds() {
			places[index+1], depth[len(made.Items)] = len(made.Items), depth[each.In]+1
		}
	}
	return made
}

func (item *SketchItem) drawable() bool {
	switch item.Kind {
	case SketchTitle, SketchText, SketchButton, SketchChoice:
		return item.Text != ""
	case SketchField:
		return item.Text != "" || item.Note != ""
	case SketchList, SketchTabs:
		return len(item.Lines) > 0
	}
	return slices.Contains(ItemKinds, item.Kind)
}

// Inside are the places of what is in a row or a box, or for 0 on the screen itself.
func (screen *Screen) Inside(place int) []int {
	var made []int
	for index, each := range screen.Items {
		if each.In == place && index+1 != place {
			made = append(made, index+1)
		}
	}
	return made
}

// Words is all of it as a Markdown list, for those who can't see it.
func (sketch *Sketch) Words() string {
	var out strings.Builder
	for index := range sketch.Screens {
		screen := &sketch.Screens[index]
		name, on := screen.Name, "on a phone"
		if name == "" {
			name = "A screen"
		}
		if screen.Wide {
			on = "on a computer"
		}
		if index > 0 {
			out.WriteString("\n")
		}
		out.WriteString("**" + name + "**, " + on + "\n\n")
		var write func(place int, indent string)
		write = func(place int, indent string) {
			for _, each := range screen.Inside(place) {
				if says := screen.Items[each-1].says(); says != "" {
					out.WriteString(indent + "- " + says + "\n")
				}
				if screen.Items[each-1].Kind.holds() {
					write(each, indent+"  ")
				}
			}
		}
		write(0, "")
	}
	return strings.TrimSpace(out.String())
}

func (item *SketchItem) says() string {
	switch item.Kind {
	case SketchTitle:
		return "Title: " + item.Text
	case SketchButton:
		return "Button: " + item.Text
	case SketchField:
		switch {
		case item.Text == "":
			return "To fill in: " + item.Note
		case item.Note == "":
			return "To fill in: " + item.Text
		}
		return "To fill in: " + item.Text + " (" + item.Note + ")"
	case SketchChoice:
		if item.On {
			return "Ticked: " + item.Text
		}
		return "To tick: " + item.Text
	case SketchList:
		return "List: " + strings.Join(item.Lines, "; ")
	case SketchPicture:
		return strings.TrimSuffix("Picture: "+item.Text, ": ")
	case SketchTabs:
		return "Tabs: " + strings.Join(item.Lines, ", ")
	case SketchLine:
		return ""
	case SketchRow:
		return "Beside each other:"
	case SketchBox:
		return "In a box:"
	}
	return item.Text
}

func short(text string) string {
	text = strings.Join(strings.Fields(text), " ")
	if letters := []rune(text); len(letters) > wordsMost {
		return strings.TrimSpace(string(letters[:wordsMost-1])) + "…"
	}
	return text
}
