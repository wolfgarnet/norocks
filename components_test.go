package main

import (
	"fmt"
	stdimage "image"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/ebitenui/ebitenui/widget"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wolfgarnet/pixframe/menu"

	"github.com/wolfgarnet/norocks/build"
	"github.com/wolfgarnet/norocks/component"
	"github.com/wolfgarnet/norocks/guide"
	"github.com/wolfgarnet/norocks/part"
	"github.com/wolfgarnet/norocks/project"
	"github.com/wolfgarnet/norocks/question"
	"github.com/wolfgarnet/norocks/seek"
)

const (
	shopMade = `{"about":"A shop for tractors.","figure":{"shape":"flow","rows":[{"name":"Choose"},{"name":"Pay"}]},"components":[
		{"name":"Choosing a tractor","short":"One looks around.","places":["web/"]},
		{"name":"Paying","short":"The money comes in.","places":["pay.go","gone.go"]},
		{"name":"Made up","short":"It isn't there.","places":["nowhere/"]}]}`
	payTold = `{"text":"It takes the **money**.","figure":{"shape":"flowchart","title":"When one pays","rows":[{"name":"Is the card good?","next":[{"to":2,"when":"Yes"},{"to":3,"when":"No"}]},{"name":"It is paid"},{"name":"It says so"}]},
		"code":[{"file":"pay.go","first_line":3,"text":"func pay() {}","note":"It begins here."},{"file":"pay.go","first_line":9,"text":"func steal() {}","note":"Not there."}]}`
)

func foundAll(app *app) func() bool {
	return func() bool { return len(app.components.runs) == 0 && app.components.loading == nil }
}

// atComponents has the components of a small shop found.
func atComponents(t *testing.T) (*app, *component.Map) {
	t.Helper()
	app, folder := atHome(t, shopMade)
	connected := t.TempDir()
	require.NoError(t, os.Mkdir(filepath.Join(connected, "web"), 0o700))
	for path, text := range map[string]string{"README.md": "# Shop", "pay.go": "package shop\n\nfunc pay() {}\n", "web/page.go": "package web\n", ".env": "KEY=secret"} {
		require.NoError(t, os.WriteFile(filepath.Join(connected, filepath.FromSlash(path)), []byte(text), 0o600))
	}
	app.useFolder(connected)
	window := app.components
	window.open()
	until(t, app, "the files", foundAll(app))
	assert.Empty(t, window.runs, "nothing is asked before the user presses for it")
	press(t, app, window.body, "Find the components")
	until(t, app, "the components", foundAll(app))
	made := window.theMap()
	require.NotNil(t, made, window.failures)
	asked := contents(t, folder, "prompt")
	assert.Contains(t, asked, "web/page.go (12 bytes)")
	assert.NotContains(t, asked, ".env", "what is kept from the agent isn't named to it")
	made.Joins = &component.Joins{} // so that it isn't looked for by itself
	tick(t, app, 1280, 820)
	return app, made
}

func TestTheComponentsAreFound(t *testing.T) {
	app, made := atComponents(t)
	window := app.components
	require.Len(t, made.Components, 2, "one with no files that are there is left out")
	for _, words := range []string{"A shop for tractors.", "Choosing a tractor", "The money comes in"} {
		assert.True(t, shows(window.body, words), words)
	}
	require.NotNil(t, window.list)
	press(t, app, window.body, "In no component: 1 file")
	assert.True(t, shows(window.body, "README.md"))
	assert.Empty(t, window.runs, "none is told before one goes to it")
}

func TestAComponentIsTold(t *testing.T) {
	app, made := atComponents(t)
	window, one := app.components, made.Components[1]
	folder := next(t, app, payTold)
	window.goTo(2)
	assert.True(t, shows(window.body, "The money comes in"), "in short until it is told")
	until(t, app, "it is told", func() bool { return one.Telling() != nil })
	tick(t, app, 1280, 820)
	assert.Contains(t, contents(t, folder, "prompt"), `"pay.go"`)
	assert.NotContains(t, contents(t, folder, "arguments"), "Paying")
	for _, words := range []string{"When one pays", "It takes the", "Where to begin reading it"} {
		assert.True(t, shows(window.body, words), words)
	}
	require.NotNil(t, one.Flow)
	assert.Equal(t, part.Chart, one.Flow.Shape)
	assert.Nil(t, one.Telling().Figure, "it is shown once")
	require.Len(t, one.Code, 1, "only code that is there")
	assert.Nil(t, made.Components[0].Telling(), "only what one gets to is told")

	folder = next(t, app, `{"text":"Like a till."}`)
	press(t, app, window.body, "Simpler")
	until(t, app, "it is simpler", foundAll(app))
	tick(t, app, 1280, 820)
	assert.True(t, shows(window.body, "Like a till."))
	assert.True(t, shows(window.body, "When one pays"), "the flow chart stays")
	assert.Contains(t, contents(t, folder, "prompt"), "takes the **money**", "the same told anew")

	press(t, app, window.body, "Show it in the code")
	assert.False(t, window.isOpen())
	assert.Equal(t, onCode, app.page)
	assert.True(t, app.browser.stopExplaining())
	assert.True(t, window.isOpen(), "back to the component")
	assert.Equal(t, 2, made.At)
	tick(t, app, 1280, 820)
	press(t, app, window.body, "Its files · 1")
	assert.True(t, shows(window.body, "pay.go"))
}

func TestAComponentIsAskedAboutAndShown(t *testing.T) {
	app, made := atComponents(t)
	window, one := app.components, made.Components[1]
	one.Tell(guide.Plain, &guide.Telling{Text: "It takes money."})
	window.goTo(2)
	next(t, app, `{"text":"By card only.","code":[{"file":"pay.go","first_line":3,"text":"func pay() {}","note":"Here."}]}`)
	window.askAbout(made, one, "How?")
	until(t, app, "the answer", foundAll(app))
	tick(t, app, 1280, 820)
	assert.True(t, shows(window.body, "You asked: How?"))
	assert.True(t, shows(window.body, "By card only."))
	assert.Len(t, snippets(window.body), 1)

	assert.Equal(t, []string{"Step by step", "Side by side, or in numbers", "As a sketch of a screen", "As an everyday example"}, named(window.wayItems(made, one)))
	next(t, app, `{"text":"Like a market stall."}`)
	window.show(made, one, guide.Everyday)
	until(t, app, "the example", foundAll(app))
	tick(t, app, 1280, 820)
	assert.True(t, shows(window.body, "Like a market stall."))

	next(t, app, `{"text":"It takes money. What do you want to talk about?"}`)
	press(t, app, window.body, talkAboutIt)
	assert.False(t, window.isOpen())
	assert.Equal(t, onSession, app.page)
	until(t, app, "the reply", answered(app))
	answer := app.answer(app.session.current)
	assert.Equal(t, one.ID, answer.Component)
	wide(t, app)
	assert.True(t, shows(app.session.beside.content, "A component"))
	window.openAt(app.componentOf(answer))
	tick(t, app, 1280, 820)
	assert.Same(t, one, made.Component())
	assert.True(t, shows(window.body, "Talked about in"))
	press(t, app, window.body, answer.Title)
	assert.False(t, window.isOpen())
	assert.Equal(t, answer.ID, app.session.current)
	assert.Nil(t, app.componentOf(&question.Answer{Component: 99}), "one that is gone")
	asked := answer.Turns[0].Asked
	assert.Contains(t, asked, "- pay.go")
	assert.Contains(t, asked, "Don't plan or change anything")
}

func TestLookingAgainKeepsWhatIsTheSame(t *testing.T) {
	app, made := atComponents(t)
	window := app.components
	made.Components[1].Tell(guide.Plain, &guide.Telling{Text: "It takes money."})
	next(t, app, `{"about":"A shop.","components":[{"name":"Paying","short":"Money.","places":["pay.go"]},{"name":"Everything else","short":"The rest.","places":["web","README.md"]}]}`)
	press(t, app, window.panel, "Look again")
	until(t, app, "the components", foundAll(app))
	now := window.theMap()
	require.Len(t, now.Components, 2)
	assert.Nil(t, now.Joins, "they are others now")
	assert.Equal(t, "It takes money.", now.Components[0].Telling().Text)
	require.NoError(t, app.finish())
	loaded, err := project.Store{Folder: app.store.Folder}.Load(app.project.ID)
	require.NoError(t, err)
	assert.Equal(t, "It takes money.", loaded.Components.Components[0].Telling().Text)
	assert.Equal(t, app.project.Folder, loaded.Components.Folder)
}

func TestAFailureKeepsTheComponentsThereAre(t *testing.T) {
	app, made := atComponents(t)
	window := app.components
	next(t, app, `{"about":"A shop.","components":[{"name":"Gone","short":"x","places":["gone.go"]}]}`)
	window.find()
	until(t, app, "it failed", foundAll(app))
	tick(t, app, 1280, 820)
	assert.Same(t, made, window.theMap())
	assert.True(t, shows(window.panel, "It couldn't be looked at again"))

	app.useFolder(t.TempDir())
	window.open()
	until(t, app, "the files", foundAll(app))
	tick(t, app, 1280, 820)
	assert.Nil(t, window.theMap(), "they are of another application")
	assert.True(t, shows(window.body, "There are no files yet."))
	app.useFolder("")
	window.close()
	window.open()
	assert.False(t, window.isOpen(), "there is no code to look at")
}

func TestTheComponentsFitWhereTheyAre(t *testing.T) {
	app, made := atComponents(t)
	window := app.components
	for _, each := range made.Components {
		each.Tell(guide.Plain, &guide.Telling{Text: "It takes money, and gives back what is too much of it."})
		each.Flow = &part.Figure{Shape: part.Flow, Rows: []part.FigureRow{{Name: "It is chosen"}, {Name: "It is paid"}, {Name: "It is sent"}}}
	}
	made.Components[1].Parts = []*component.Component{{Name: "A part with a name that is long too, as they can be", Places: []string{"pay.go"}, Explained: made.Components[1].Explained}}
	made.Components[0].Name = "A name that goes on for longer than there is room for in the list"
	made.Joins = &component.Joins{Unshown: 2, Uses: []component.Use{{From: made.Components[0].Name, To: "Paying", Says: "pays for it there"}, {From: "Paying", To: made.Components[0].Name, Says: "goes back"}}}
	for _, width := range []int{560, 900, 1500} {
		for at, one := range []*component.Component{nil, made.Components[0], made.Components[1], made.Components[1].Parts[0]} {
			window.goOn(made, one)
			window.files = true
			window.build()
			for range 3 {
				tick(t, app, width, 800)
			}
			where := fmt.Sprintf("%d at %d", width, at)
			panel, scroll := window.panel.GetWidget().Rect, window.scroll.GetWidget().Rect
			assert.True(t, panel.In(stdimage.Rect(0, 0, width, 800)), where)
			assert.Greater(t, scroll.Dx(), 380, where)
			for label, each := range buttons(window.panel) {
				assert.LessOrEqual(t, each.GetWidget().Rect.Max.X, panel.Max.X, "%s: %s", where, label)
			}
			walk(window.body, func(each widget.PreferredSizeLocateableWidget, _ stdimage.Rectangle) {
				assert.LessOrEqual(t, each.GetWidget().Rect.Max.X, scroll.Max.X, where)
			})
			assert.Equal(t, width > 900, window.list != nil, where)
		}
	}
}

func TestOneLooksInsideAComponent(t *testing.T) {
	app, made := atComponents(t)
	window, one := app.components, made.Components[1]
	for _, each := range made.Components {
		each.Tell(guide.Plain, &guide.Telling{Text: "It takes money."})
	}
	window.goTo(2)
	tick(t, app, 1280, 820)
	assert.Nil(t, buttons(window.body)["Look inside"], "it is one short file")
	text := "package shop\n\nfunc pay() {}\n\nfunc giveBack() {}\n" + strings.Repeat("// More.\n", 900)
	require.NoError(t, os.WriteFile(filepath.Join(app.project.Folder, "pay.go"), []byte(text), 0o600))
	window.open()
	until(t, app, "the files", foundAll(app))

	folder := next(t, app, `{"parts":[{"name":"Taking money","short":"It takes.","places":["pay.go#pay"]},{"name":"Giving it back","short":"It gives.","places":["pay.go#giveBack"]},{"name":"Lending","short":"It isn't there.","places":["pay.go#lend"]}]}`)
	press(t, app, window.body, "Look inside")
	until(t, app, "its parts", foundAll(app))
	tick(t, app, 1280, 820)
	require.Len(t, one.Parts, 2, window.failures)
	one.Joins = &component.Joins{}
	assert.Contains(t, contents(t, folder, "prompt"), "It takes money.")
	assert.True(t, shows(window.body, "Inside it"))
	assert.True(t, shows(window.list, "Giving it back"))
	assert.Nil(t, one.Parts[0].Telling(), "only what one goes to is told")

	folder = next(t, app, payTold)
	window.goOn(made, one.Parts[0])
	until(t, app, "the part is told", func() bool { return one.Parts[0].Telling() != nil })
	assert.Contains(t, contents(t, folder, "prompt"), "pay.go#pay")
	assert.Contains(t, contents(t, folder, "prompt"), "it_is_part_of")
	assert.Equal(t, guide.Detailed, one.Parts[0].Level)
	tick(t, app, 1280, 820)
	assert.Nil(t, buttons(window.body)["Look inside"], "it is one thing")
	one.Parts[1].Tell(guide.Detailed, &guide.Telling{Text: "It gives."})
	press(t, app, window.panel, "Next →")
	assert.Same(t, one.Parts[1], made.Component())
	assert.Nil(t, buttons(window.panel)["Next →"])
	press(t, app, window.panel, "← Back")
	press(t, app, window.panel, "← Back")
	assert.Same(t, one, made.Component(), "before the first is what they are in")
	window.goOn(made, one.Parts[1])
	window.close()
	window.open()
	assert.Same(t, one.Parts[1], window.theMap().Component(), "where one was")
	press(t, app, window.body, "›  Paying")
	assert.Same(t, one, made.Component())
	window.goTo(0)
	assert.True(t, shows(window.body, "2 parts inside"))
	assert.False(t, shows(window.list, "Giving it back"), "only what one is in is unfolded")

	kept := one.Parts[0]
	window.goOn(made, one)
	next(t, app, `{"parts":[{"name":"Giving","short":"x","places":["pay.go#giveBack"]},{"name":"Taking money","short":"It takes.","places":["pay.go#pay"]}]}`)
	press(t, app, window.body, "Look inside again")
	until(t, app, "its parts", foundAll(app))
	assert.Same(t, kept, one.Parts[1])
}

func TestThereIsAnEndToLookingInside(t *testing.T) {
	app, made := atComponents(t)
	window, one := app.components, made.Components[1]
	one.Tell(guide.Plain, &guide.Telling{Text: "It takes money."})
	window.goTo(2)
	next(t, app, `{"parts":[],"why_whole":"It only takes money."}`)
	window.lookInside(made, one)
	until(t, app, "the reply", foundAll(app))
	tick(t, app, 1280, 820)
	assert.True(t, shows(window.body, "There are no parts in it worth telling apart. It only takes money."))
	assert.Nil(t, buttons(window.body)["Look inside"])
}

func TestWhatUsesWhatIsDrawn(t *testing.T) {
	app, made := atComponents(t)
	window := app.components
	made.Joins = nil
	require.NoError(t, os.WriteFile(filepath.Join(app.project.Folder, "web", "page.go"), []byte("package web\n\nfunc press() { pay() }\n"), 0o600))
	folder := next(t, app, `{"uses":[
		{"from":"Choosing a tractor","to":"Paying","says":"pays for it there","code":[{"file":"web/page.go","first_line":3,"text":"func press() { pay() }","note":"Here."}]},
		{"from":"Paying","to":"Choosing a tractor","says":"goes back","code":[{"file":"pay.go","first_line":3,"text":"func back() {}","note":"Not there."}]}]}`)
	window.goTo(0)
	until(t, app, "what uses what", func() bool { return made.Joins != nil })
	tick(t, app, 1280, 820)
	tick(t, app, 1280, 820)
	assert.Contains(t, contents(t, folder, "prompt"), `"web/page.go"`)
	require.Len(t, made.Joins.Uses, 1)
	assert.True(t, shows(window.body, "What uses what"))
	assert.True(t, shows(window.body, "1 more use named by Claude, but not drawn"))
	var drawn *chart
	for _, each := range window.body.Children() {
		if found, ok := each.(*chart); ok {
			drawn = found
		}
	}
	require.NotNil(t, drawn)
	corner := drawn.GetWidget().Rect.Min
	for index, each := range drawn.layout.steps {
		assert.Equal(t, index, drawn.stepAt(corner.Add(stdimage.Pt(int(each.middle), each.top+each.high/2))))
	}
	assert.Equal(t, -1, drawn.stepAt(corner.Sub(stdimage.Pt(5, 5))))

	for _, each := range made.Components {
		each.Tell(guide.Plain, &guide.Telling{Text: "It is told."})
	}
	window.goTo(2)
	tick(t, app, 1280, 820)
	assert.True(t, shows(window.body, "Used by"))
	press(t, app, window.body, "Choosing a tractor")
	assert.Same(t, made.Components[0], made.Component())
	assert.True(t, shows(window.body, "Uses"))
	window.goTo(0)
	press(t, app, window.body, "Show it in the code · 1 place")
	assert.Equal(t, onCode, app.page)
	assert.Equal(t, "Choosing a tractor uses Paying: pays for it there", app.browser.explained.spot().Note)
	assert.True(t, app.browser.stopExplaining())
	assert.True(t, window.isOpen())
}

func TestWhatUsesWhatIsOfThePartsThereAre(t *testing.T) {
	app, made := atComponents(t)
	window, one := app.components, made.Components[1]
	one.Parts = []*component.Component{{Name: "A", Places: []string{"pay.go"}}, {Name: "B", Places: []string{"pay.go#pay"}}}
	next(t, app, `{"uses":[]}`)
	window.join(made, one)
	one.Parts = one.Parts[:1]
	until(t, app, "the reply", foundAll(app))
	assert.Nil(t, one.Joins)
	assert.False(t, window.joinsDue(made, one), "one alone uses none")
}

// pickItem takes an item of a menu, and of the one under it.
func pickItem(t *testing.T, items []menu.Item, names ...string) {
	t.Helper()
	for _, name := range names {
		at := slices.IndexFunc(items, func(each menu.Item) bool { return each.Name == name })
		require.GreaterOrEqual(t, at, 0, "no %q among %v", name, named(items))
		if items[at].Run != nil {
			items[at].Run()
			return
		}
		items = items[at].Items
	}
}

func TestTheComponentsAreTheUsersToChange(t *testing.T) {
	app, made := atComponents(t)
	window, web, pay := app.components, made.Components[0], made.Components[1]
	for _, each := range made.Components {
		each.Tell(guide.Plain, &guide.Telling{Text: "It is told."})
	}
	window.goOn(made, pay)
	tick(t, app, 1280, 820)
	assert.Nil(t, buttons(window.panel)["Undo"], "nothing is changed")
	assert.NotNil(t, buttons(window.body)["Change ▼"])
	pickItem(t, window.changeItems(made, pay), "Rename it…")
	assert.True(t, app.forms.IsOpen())
	app.forms.Close()
	window.change("Rename it", func(made *component.Map) error { return made.Rename(pay, "Money", "It comes in.") })
	tick(t, app, 1280, 820)
	assert.True(t, shows(window.body, "Money"))
	press(t, app, window.panel, "Undo")
	assert.Equal(t, "Paying", pay.Name)
	window.steps.Redo()
	assert.Equal(t, "Money", pay.Name)

	readme := component.File{Path: "README.md"}
	pickItem(t, window.fileItems(made, nil, readme), "Put it in", "Money")
	assert.Len(t, window.filesOf(made, pay), 2)
	pickItem(t, window.fileItems(made, pay, component.File{Path: "pay.go"}), "Move it to", "Choosing a tractor")
	assert.Len(t, window.filesOf(made, web), 2)
	pickItem(t, window.fileItems(made, pay, readme), "Move it to", "Choosing a tractor")
	assert.Len(t, window.filesOf(made, pay), 1, "it would have none left")

	pickItem(t, window.changeItems(made, pay), "Remove it")
	assert.Len(t, made.Components, 1)
	assert.Nil(t, made.Component(), "back at the whole")
	window.steps.Undo()
	assert.Len(t, made.Components, 2)
	assert.Same(t, pay, made.Component())

	pickItem(t, window.changeItems(made, pay), "Join it with", "Choosing a tractor")
	assert.True(t, app.forms.IsOpen())
	app.forms.Close()
	window.change("Join them", func(made *component.Map) error {
		both, err := made.Merge(pay, web, "All", "")
		made.Show(both)
		return err
	})
	both := made.Component()
	assert.Equal(t, "All", both.Name)
	window.goOn(made, web)
	pickItem(t, window.changeItems(made, web), "Take it out of All")
	assert.Equal(t, []*component.Component{both, web}, made.Components)
	assert.Same(t, web, made.Component())
}

func TestClaudeSuggestsWhereTheUserDivided(t *testing.T) {
	app, made := atComponents(t)
	window, pay := app.components, made.Components[1]
	window.change("Remove it", func(made *component.Map) error { return made.Remove(made.Components[0]) })
	made.Joins = &component.Joins{}
	folder := next(t, app, shopMade)
	press(t, app, window.panel, "Look again")
	until(t, app, "the components", foundAll(app))
	tick(t, app, 1280, 820)
	assert.Contains(t, contents(t, folder, "prompt"), "divided_by_the_user")
	assert.Len(t, made.Components, 1, "it is as the user made it")
	assert.True(t, shows(window.body, "Claude would divide it otherwise"))
	assert.True(t, shows(window.body, "Choosing a tractor · 1 file, new"))
	assert.True(t, shows(window.body, "Paying · 1 file, as it is"))
	press(t, app, window.body, "Keep mine")
	assert.False(t, shows(window.body, "Claude would divide it otherwise"))
	press(t, app, window.panel, "Undo")
	press(t, app, window.body, "Take this")
	require.Len(t, window.theMap().Components, 2)
	assert.Same(t, pay, made.Components[1])
	press(t, app, window.panel, "Undo")
	assert.Len(t, made.Components, 1)
	assert.NotEmpty(t, made.Suggested)
}

func TestAComponentSaysItsCodeHasChanged(t *testing.T) {
	app, made := atComponents(t)
	window, web, pay := app.components, made.Components[0], made.Components[1]
	web.Tell(guide.Plain, &guide.Telling{Text: "It is told."})
	next(t, app, payTold)
	window.goTo(2)
	until(t, app, "it is told", func() bool { return pay.Telling() != nil })
	pay.Thread = []guide.Exchange{{Asked: "How?", Telling: guide.Telling{Text: "So."}}}
	again := func() {
		window.close()
		window.open()
		until(t, app, "the files", foundAll(app))
		tick(t, app, 1280, 820)
	}
	write := func(path string, text string) {
		require.NoError(t, os.WriteFile(filepath.Join(app.project.Folder, filepath.FromSlash(path)), []byte(text), 0o600))
	}
	again()
	assert.False(t, shows(window.body, "The code has changed"), "it is as it was")
	write("pay.go", "package shop\n\nfunc pay() {}\n\nfunc lend() {}\n")
	write("new.go", "package shop\n")
	again()
	assert.True(t, shows(window.body, "The code has changed since this was explained"))
	assert.True(t, shows(window.body, "1 file changed: pay.go"))
	assert.Empty(t, window.runs, "nothing is asked by itself")

	window.goTo(0)
	tick(t, app, 1280, 820)
	assert.True(t, shows(window.body, "Since then: 1 component explained before the code changed, 1 new file in no component"))
	assert.True(t, shows(window.body, "new.go"))
	assert.False(t, shows(window.body, "README.md"), "it was left out before")
	press(t, app, window.body, "They belong in none")
	assert.False(t, shows(window.body, "1 new file"))

	window.goTo(2)
	folder := next(t, app, `{"text":""}`)
	press(t, app, window.body, "Look at it again")
	until(t, app, "it failed", foundAll(app))
	tick(t, app, 1280, 820)
	assert.Contains(t, contents(t, folder, "prompt"), "changed_since")
	assert.Contains(t, pay.Telling().Text, "It takes the", "what was told stays until there is something else")
	next(t, app, `{"text":"It lends too.","figure":{"shape":"flow","rows":[{"name":"Lend"},{"name":"Wait"}]}}`)
	press(t, app, window.body, "Try again")
	until(t, app, "it is told anew", foundAll(app))
	tick(t, app, 1280, 820)
	assert.Equal(t, "It lends too.", pay.Telling().Text)
	assert.Equal(t, "Lend", pay.Flow.Rows[0].Name)
	assert.Len(t, pay.Thread, 1)
	assert.False(t, shows(window.body, "The code has changed"))

	write("pay.go", "package shop\n")
	again()
	press(t, app, window.body, "What is here still fits")
	assert.False(t, shows(window.body, "The code has changed"))
	again()
	assert.False(t, shows(window.body, "The code has changed"))
}

func TestArrowsSayTheirCodeHasChanged(t *testing.T) {
	app, made := atComponents(t)
	window := app.components
	made.Joins = &component.Joins{Uses: []component.Use{{From: "Paying", To: "Choosing a tractor", Says: "x", Code: part.Spot{File: "pay.go", First: 3, Text: "func pay() {}", Note: "x"}}}}
	window.goTo(0)
	tick(t, app, 1280, 820)
	assert.False(t, shows(window.body, "The code behind"))
	require.NoError(t, os.WriteFile(filepath.Join(app.project.Folder, "pay.go"), []byte("package shop\n"), 0o600))
	window.build()
	assert.True(t, shows(window.body, "The code behind 1 arrow has changed since."))
	next(t, app, `{"uses":[]}`)
	press(t, app, window.body, "Look at the arrows again")
	until(t, app, "the arrows", foundAll(app))
	assert.Empty(t, made.Joins.Uses)
}

func TestAComponentIsExplainedAnew(t *testing.T) {
	app, made := atComponents(t)
	window, pay := app.components, made.Components[1]
	assert.NotContains(t, named(window.changeItems(made, pay)), "Explain it anew", "it wasn't explained")
	pay.Tell(guide.Plain, &guide.Telling{Text: "From before its files were followed."})
	window.goTo(2)
	next(t, app, payTold)
	pickItem(t, window.changeItems(made, pay), "Explain it anew")
	until(t, app, "it is told", foundAll(app))
	assert.Contains(t, pay.Telling().Text, "It takes the")
	assert.Contains(t, pay.Seen, "pay.go", "it is followed now")
}

func TestComponentsAreFoundByTheSearch(t *testing.T) {
	app, made := atComponents(t)
	pay := made.Components[1]
	pay.Tell(guide.Plain, &guide.Telling{Text: "A till takes the money."})
	pay.Parts = []*component.Component{{Name: "Giving back", Short: "Coins.", Places: []string{"pay.go"}}}
	assert.Empty(t, foundIn(app, inComponents, "till"), "nothing is gathered before it opens")
	app.search.open()
	until(t, app, "the documents", func() bool { return app.search.loading == nil })
	assert.Equal(t, []string{"Paying  “A till takes the money.”"}, foundIn(app, inComponents, "till"))
	found := app.search.find(inComponents, seek.For("coins"))
	require.Len(t, found, 1)
	assert.Equal(t, "part of Paying", found[0].Hint)
	app.search.goTo(app.search.things[inComponents][2], seek.Found{})
	assert.True(t, app.components.isOpen())
	assert.Same(t, pay.Parts[0], made.Component())
}

func TestWhatChangedNamesItsComponents(t *testing.T) {
	app, source, _ := buildable(t, works)
	work := &build.Build{Source: source, Folder: source, Base: "HEAD"}
	for path, text := range map[string]string{"main.go": "package main // more\n", "web/new.go": "package web\n", "notes.md": "x"} {
		require.NoError(t, os.MkdirAll(filepath.Dir(filepath.Join(source, path)), 0o700))
		require.NoError(t, os.WriteFile(filepath.Join(source, path), []byte(text), 0o600))
	}
	app.showChanges(work)
	assert.False(t, shows(app.changesShown.panel, "In the components"), "they weren't looked for")
	app.changesShown.close()
	web := &component.Component{Name: "Showing", Places: []string{"web/"}, Parts: []*component.Component{{Name: "Pages", Places: []string{"web/"}}}}
	app.project.Components = &component.Map{Folder: source, Joins: &component.Joins{}, Components: []*component.Component{{Name: "Beginning", Places: []string{"main.go"}}, web, {Name: "Other", Places: []string{"other.go"}}}}
	all, left := app.touches([]build.Change{{Path: "web/new.go"}, {Path: "web/old.go"}, {Path: "main.go"}, {Path: "notes.md"}})
	require.Len(t, all, 2)
	assert.Same(t, web, all[0].one, "the most first")
	assert.Equal(t, []string{"Pages"}, all[0].parts)
	assert.Equal(t, 1, left)
	app.showChanges(work)
	tick(t, app, 1280, 820)
	assert.True(t, shows(app.changesShown.panel, "and 1 file in none"))
	press(t, app, app.changesShown.panel, "Showing · 1 file")
	assert.False(t, app.changesShown.isOpen())
	assert.True(t, app.components.isOpen())
	assert.Same(t, web, app.components.theMap().Component())
}

// apart says no text lies over another or over a button, and that there is some.
func apart(t *testing.T, under *widget.Container) {
	t.Helper()
	var all []stdimage.Rectangle
	var names []string
	walk(under, func(child widget.PreferredSizeLocateableWidget, _ stdimage.Rectangle) {
		rect, name := child.GetWidget().Rect, ""
		switch each := child.(type) {
		case *widget.Text:
			name = each.Label
			wide, high := each.PreferredSize()
			rect.Max = rect.Min.Add(stdimage.Pt(wide, high)) // as it is drawn, whatever room it was given
		case *widget.Button:
			if each.Text() == nil {
				return
			}
			name = each.Text().Label
		default:
			return
		}
		for index, other := range all {
			assert.False(t, rect.Overlaps(other), "%q is over %q", name, names[index])
		}
		all, names = append(all, rect), append(names, name)
	})
	assert.NotEmpty(t, all)
}

func TestLabelsBesideButtonsHaveRoom(t *testing.T) {
	app, made := atComponents(t)
	window, web, pay := app.components, made.Components[0], made.Components[1]
	made.Number()
	pay.Tell(guide.Plain, &guide.Telling{Text: "It is told."})
	made.Joins = &component.Joins{Uses: []component.Use{{From: pay.Name, To: web.Name, Says: "x"}, {From: web.Name, To: pay.Name, Says: "y"}}}
	app.project.Answers = append(app.project.Answers, &question.Answer{ID: "said", Title: "Pay later", Component: pay.ID, Asked: app.now(), Turns: []question.Turn{{Asked: "Later"}}})
	window.goTo(2)
	for _, size := range [][2]int{{1280, 820}, {820, 600}} {
		tick(t, app, size[0], size[1])
		tick(t, app, size[0], size[1])
		for _, label := range []string{"Uses", "Used by", "Talked about in"} {
			assert.True(t, shows(window.body, label), label)
		}
		apart(t, window.body)
	}
	app.addTouched(window.body, []build.Change{{Path: "web/page.go"}, {Path: "pay.go"}, {Path: "nowhere.md"}}, &window.inside, func() {})
	tick(t, app, 820, 600)
	assert.True(t, shows(window.body, "and 1 file in none"))
	apart(t, window.body)
}
