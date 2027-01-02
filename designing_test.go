package main

import (
	stdimage "image"
	"os"
	"path/filepath"
	"testing"

	"github.com/ebitenui/ebitenui/widget"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wolfgarnet/norocks/agent/agenttest"
	"github.com/wolfgarnet/norocks/kit"
	"github.com/wolfgarnet/norocks/question"
)

const designed = `{"title":"Goats","reply":"Goats it is.","idea":"A game of goats.","ways":[
	{"kind":"shape","title":"Two dice say how far","body":"","takes":"guide","shown_in":{"file":"docs/games.md","first_line":1,"text":"A die can have any sides."},"settles":"A turn"},
	{"kind":"shape","title":"The herd is shared","body":"","takes":"example","shown_in":{"file":"games/pig/game.json","first_line":1,"text":"\"shared\": \"herd\""},"settles":"the aim"},
	{"kind":"shape","title":"The goats bluff","body":"","takes":"example","shown_in":{"file":"games/pig/game.json","first_line":1,"text":"bluffing goats"},"settles":"luck"},
	{"kind":"shape","title":"The board tilts","body":"It tips over.","takes":"new_code","settles":"the end"},
	{"kind":"shape","title":"Code shows it","body":"","takes":"guide","shown_in":{"file":"farm/harvest.go","first_line":9,"text":"total += each"},"settles":""}]}`

// atDesign is an idea for a kit, with its first ways on.
func atDesign(t *testing.T) (*app, *question.Answer, string) {
	t.Helper()
	app, _ := browsing(t, kitted)
	withGames(t, app)
	require.NoError(t, os.WriteFile(filepath.Join(app.project.Folder, "docs", "games.md"), []byte("A die can have any sides.\n"), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(app.project.Folder, "games", "pig", "game.json"), []byte("{ \"shared\": \"herd\" }\n"), 0o600))
	require.NoError(t, app.project.Kits.Add(kit.Kit{Name: "Board game", Guides: []string{"docs/games.md"}, Examples: []string{"games/pig/"}, Settles: []string{"the aim", "a turn", "the end"}}))
	fake, folder := agenttest.Replies(t, designed)
	app.settings = runs(fake)
	app.show(onMaking)
	press(t, app, app.making.cards, "Design one…")
	require.True(t, app.box.isOpen())
	app.box.editor.SetText("Goats")
	press(t, app, app.box.panel, "Ask")
	until(t, app, "the reply", answered(app))
	wide(t, app)
	return app, app.answer(app.session.current), folder
}

func TestAnIdeaIsDesignedWithAKit(t *testing.T) {
	app, answer, folder := atDesign(t)
	require.True(t, answer.Idea)
	assert.Equal(t, "kit-1", answer.Kit)
	assert.Contains(t, contents(t, folder, "prompt"), `"kind_of_thing": "Board game"`)
	var takes []question.Takes
	var about []string
	for _, each := range answer.Turns[0].Sections {
		takes, about = append(takes, each.Way.Takes), append(about, each.Way.About)
	}
	assert.Equal(t, []question.Takes{question.AsSaid, question.AsShown, question.Likely, question.NewCode, question.Likely}, takes, "only what the app finds, and in what the kit goes by, is shown")
	assert.Equal(t, []string{"a turn", "the aim", "", "the end", ""}, about)
	for _, words := range []string{"Said in the guide", "Shown in an example", "Likely", "Needs new code", "Settles: a turn"} {
		assert.True(t, shows(app.session.content, words), words)
	}
	beside := app.session.beside.content
	assert.True(t, shows(beside, "To settle · 0 of 3"))
	app.stand(answer, []int{0, 1}, question.Agreed)
	wide(t, app)
	assert.True(t, shows(beside, "To settle · 1 of 3"))
	app.steps.Undo()
	assert.Equal(t, question.Unsettled, answer.Facets([]string{"the aim"})[0].State)

	app.reword(answer, []int{0, 0}, "Three dice say how far", "")
	assert.Empty(t, answer.Turns[0].Sections[0].Way.Takes, "it was said of other words")
	app.steps.Undo()
	assert.Equal(t, question.AsSaid, answer.Turns[0].Sections[0].Way.Takes)

	app.showBasis("Dice", *answer.Turns[0].Sections[0].Way.Basis)
	assert.Equal(t, "docs/games.md", app.browser.path)
}

func TestWhatNeedsNewCode(t *testing.T) {
	app, answer, _ := atDesign(t)
	assert.Empty(t, app.takesItems(answer, []int{0, 0}))
	tilts := []int{0, 3}
	assert.Equal(t, []string{"Another way, without new code", "Have the new code made…"}, named(app.takesItems(answer, tilts)))
	pickItem(t, app.settleItems(answer, tilts), "It settles", "the aim")
	assert.Equal(t, "the aim", answer.Section(tilts...).Way.About)

	fake, folder := agenttest.Replies(t, designed)
	app.settings = runs(fake)
	pickItem(t, app.takesItems(answer, tilts), "Another way, without new code")
	until(t, app, "the reply", answered(app))
	assert.Contains(t, contents(t, folder, "prompt"), "one that needs no new code: The board tilts")

	pickItem(t, app.takesItems(answer, tilts), "Have the new code made…")
	require.True(t, app.forms.Submit())
	until(t, app, "the plan", answered(app))
	made := app.project.Answers[len(app.project.Answers)-1]
	assert.Equal(t, answer.ID, made.From)
	assert.Contains(t, made.Turns[0].Asked, "calls a Board game")
	assert.Contains(t, made.Turns[0].Asked, "The board tilts It tips over")
}

func TestAnIdeaCanGetAKitLater(t *testing.T) {
	app, answer, _ := ideaOn(t)
	assert.Empty(t, app.designItems(answer), "the project has none")
	folder := t.TempDir()
	app.useFolder(folder)
	require.NoError(t, os.WriteFile(filepath.Join(folder, "a.md"), []byte("x"), 0o600))
	require.NoError(t, app.project.Kits.Add(kit.Kit{Name: "List", Guides: []string{"a.md"}, Settles: []string{"who it is for"}}))
	app.stand(answer, []int{0, 0}, question.Agreed)
	pickItem(t, app.designItems(answer), "Design it with a kit", "List")
	title := answer.Turns[0].Sections[0].Title
	fake, _ := agenttest.Replies(t, `{"title":"T","reply":"Good.","idea":"I","ways":[],"sorted":[{"title":"`+title+`","settles":"who it is for"},{"title":"None","settles":"who it is for"}]}`)
	app.settings = runs(fake)
	app.explore(answer, "Go on")
	until(t, app, "the reply", answered(app))
	assert.Equal(t, question.Settled, answer.Facets([]string{"who it is for"})[0].State, "what was agreed on before counts")
	require.NoError(t, app.project.Kits.Remove("kit-1"))
	app.refresh()
	assert.Nil(t, app.kitOf(answer))
}

func TestADesignFitsItsScreen(t *testing.T) {
	app, answer, _ := atDesign(t)
	for _, width := range []int{1500, 1000, 640} {
		app.refresh()
		for range 3 {
			tick(t, app, width, 820)
		}
		for _, holder := range []*widget.Container{app.session.content, app.session.beside.content} {
			bounds := holder.GetWidget().Rect
			walk(holder, func(each widget.PreferredSizeLocateableWidget, _ stdimage.Rectangle) {
				assert.LessOrEqual(t, each.GetWidget().Rect.Max.X, bounds.Max.X, "%T at %d", each, width)
			})
		}
	}
	assert.NotEmpty(t, app.ideaItems(answer))
}
