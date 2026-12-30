package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ebitenui/ebitenui/widget"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wolfgarnet/pixframe/code"

	"github.com/wolfgarnet/norocks/part"
)

// snippets are the texts of the code shown in a container, from the top.
func snippets(from *widget.Container) []string {
	var found []string
	var look func(holder *widget.Container)
	look = func(holder *widget.Container) {
		for _, child := range holder.Children() {
			switch child := child.(type) {
			case *code.Snippet:
				found = append(found, child.Excerpt().Text())
			case *widget.Container:
				look(child)
			}
		}
	}
	look(from)
	return found
}

func TestWhatIsShownOfAPlace(t *testing.T) {
	text := func(value string) *string { return &value }
	const add = "\t\ttotal += each"
	for name, test := range map[string]struct {
		spot part.Spot
		lead string
		code string
		gone bool
	}{
		"there":                      {part.Spot{File: "a.go", First: 1, Text: add}, "a.go · line 9", "total += each", false},
		"some lines":                 {part.Spot{File: "a.go", First: 8, Text: "\tfor _, each := range kilos {\n" + add}, "a.go · lines 8 to 9", "for _, each := range kilos {\n\ttotal += each", false},
		"gone":                       {part.Spot{File: "a.go", First: 9, Text: "\t\ttotal -= each"}, "These lines are not in a.go as it is now", "total -= each", true},
		"suggested":                  {part.Spot{File: "a.go", First: 9, Text: add, Instead: text("\t\ttotal += 2 * each")}, "A suggestion, nothing is changed · a.go · line 9", "", false},
		"suggested for what is gone": {part.Spot{File: "a.go", First: 9, Text: "gone", Instead: text("new")}, "A suggestion for lines that are not in a.go as it is now", "new", true},
		"suggested to go":            {part.Spot{File: "a.go", First: 9, Text: add, Instead: text("")}, "A suggestion, nothing is changed · a.go · line 9", "", false},
		"done since":                 {part.Spot{File: "a.go", First: 9, Text: "\t\ttotal = each", Instead: text(add)}, "As it was suggested, and is now · a.go · line 9", "total += each", false},
		"an example":                 {part.Spot{File: "b.go", Text: "\tone()", Example: true}, "An example, not in your code · b.go", "one()", false},
		"an example that is there":   {part.Spot{File: "a.go", Text: add, Example: true}, "An example, not in your code · a.go", "total += each", false},
	} {
		t.Run(name, func(t *testing.T) {
			made := excerptOf(test.spot, harvest)
			assert.Equal(t, test.lead, made.lead)
			assert.Equal(t, test.gone, made.gone)
			if test.code != "" {
				assert.Equal(t, test.code, made.code.Text())
			}
		})
	}
	made := excerptOf(part.Spot{File: "a.go", First: 9, Text: add, Instead: text("\t\ttotal += 2 * each")}, harvest)
	assert.Contains(t, made.code.Text(), "total += 2 * each")
	assert.Contains(t, made.code.Text(), "return total", "with what is around it")
	assert.Equal(t, 6, made.code.Lines(), "the line as it was is there too")
}

func TestCodeIsThereToReadWithACard(t *testing.T) {
	app, _ := browsing(t, cause)
	shown := append(spots(), part.Spot{File: "farm/crate.go", Text: "type Crate struct{}", Note: "It could be so.", Example: true})
	app.board.Add(part.Part{ID: "baskets", Kind: part.Decision, Title: "Let Total take baskets", Code: shown})
	app.show(onSpecify)
	tick(t, app, 1280, 820)
	cards := app.specify.cards
	assert.Len(t, snippets(cards), placesShown)
	for _, words := range []string{"farm/harvest.go · line 6", "It takes bare numbers.", "A suggestion, nothing is changed", "These lines are not in README.md as it is now"} {
		assert.True(t, shows(cards, words), words)
	}
	assert.False(t, shows(cards, "An example"))
	assert.NotNil(t, buttons(cards)["Show the change in the code · 3 places"], "an example has no place")
	press(t, app, cards, "Show 1 more place")
	assert.True(t, shows(cards, "An example, not in your code · farm/crate.go"))
	assert.Contains(t, snippets(cards), "type Crate struct{}")

	app.useFolder("")
	tick(t, app, 1280, 820)
	assert.Equal(t, []string{"type Crate struct{}"}, snippets(cards), "without the code there are only examples")
}

func TestCodeFollowsItsFile(t *testing.T) {
	app, _ := browsing(t, cause)
	app.board.Add(part.Part{ID: "adds", Kind: part.Note, Title: "It adds", Code: []part.Spot{{File: "farm/harvest.go", First: 9, Text: "\t\ttotal += each", Note: "Here."}}})
	app.show(onSpecify)
	tick(t, app, 1280, 820)
	assert.True(t, shows(app.specify.cards, "farm/harvest.go · line 9"))
	path := filepath.Join(app.project.Folder, "farm", "harvest.go")
	require.NoError(t, os.WriteFile(path, []byte("// New.\n"+harvest), 0o600))
	app.refresh()
	assert.True(t, shows(app.specify.cards, "farm/harvest.go · line 10"))
	require.NoError(t, os.Remove(path))
	app.refresh()
	assert.True(t, shows(app.specify.cards, "These lines are not in farm/harvest.go"))
}

func TestLongCodeIsCutUntilAskedFor(t *testing.T) {
	app, _ := browsing(t, cause)
	long := strings.TrimSuffix(strings.Repeat("step()\n", 20), "\n")
	app.board.Add(part.Part{ID: "long", Kind: part.Note, Title: "Long", Code: []part.Spot{{File: "a.go", Text: long, Note: "Steps.", Example: true}}})
	app.show(onSpecify)
	tick(t, app, 1280, 820)
	assert.Equal(t, linesShown, strings.Count(snippets(app.specify.cards)[0], "\n")+1)
	press(t, app, app.specify.cards, "Show all 20 lines")
	assert.Equal(t, long, snippets(app.specify.cards)[0])
	assert.Nil(t, buttons(app.specify.cards)["Show all 20 lines"])
}

const whereItAdds = `"code":[{"file":"farm/harvest.go","first_line":9,"text":"\t\ttotal += each","note":"Here it adds."},{"file":"farm/crate.go","first_line":0,"text":"type Crate struct{}","note":"So it could be.","example":true}]`

func TestShowMeInTheCode(t *testing.T) {
	app, _ := browsing(t, `{"title":"Why","sections":[{"title":"It adds","body":"Kilos."}]}`)
	app.askQuestion(app.questions.Starred()[0])
	app.box.editor.SetText("Why is it slow?")
	press(t, app, app.box.panel, "Ask")
	until(t, app, "the answer", answered(app))
	key := sectionTopic(app.session.current, []int{0, 0})
	named := func() bool {
		for _, each := range app.starters(key, part.Note) {
			if each.Name == "Show me in the code" {
				return true
			}
		}
		return false
	}
	require.True(t, named())
	for reply, says := range map[string]string{`{"code":[],"why_not":"It is only planned."}`: "It is only planned.", `{}`: "Claude found no code"} {
		next(t, app, reply)
		app.showCode(key)
		assert.False(t, app.canShowCode(key), "it is being looked for")
		until(t, app, "the end", func() bool { return len(app.draws) == 0 })
		tick(t, app, 1280, 820)
		assert.True(t, shows(app.session.content, says), says)
	}
	next(t, app, `{`+whereItAdds+`}`)
	app.showCode(key)
	until(t, app, "the code", func() bool { return len(app.draws) == 0 })
	tick(t, app, 1280, 820)
	assert.Equal(t, []string{"total += each", "type Crate struct{}"}, snippets(app.session.content))
	assert.False(t, named(), "it is there")
}

func TestCodeInAConversation(t *testing.T) {
	app, _ := browsing(t, cause)
	app.board.Add(part.Part{ID: "adds", Kind: part.Note, Title: "It adds"}, part.Part{ID: "found", Kind: part.Note, Title: "It adds", Scope: part.Review("one")})
	app.show(onSpecify)
	for id, count := range map[string]int{"adds": 2, "found": 0} {
		key := partTopic(id)
		next(t, app, `{"answer":"In a loop.",`+whereItAdds+`}`)
		app.talk.open(key)
		require.True(t, app.talk.start("How does it work?"))
		until(t, app, "the reply", func() bool { return len(app.talks) == 0 })
		tick(t, app, 1280, 820)
		assert.Len(t, snippets(app.talk.bubbles), count, id)
		app.talk.close()
	}
	app.talk.open(partTopic("adds"))
	tick(t, app, 1280, 820)
	press(t, app, app.talk.bubbles, "Show it in the code")
	assert.Equal(t, onCode, app.page)
	assert.False(t, app.talk.isOpen(), "it would be over the code")
	assert.True(t, app.escape())
	assert.Equal(t, onSpecify, app.page)
	assert.True(t, app.talk.isOpen(), "back in the conversation")
}
