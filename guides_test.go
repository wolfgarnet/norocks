package main

import (
	stdimage "image"
	"os"
	"path/filepath"
	"testing"

	"github.com/ebitenui/ebitenui/widget"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wolfgarnet/norocks/guide"
	"github.com/wolfgarnet/norocks/project"
	"github.com/wolfgarnet/norocks/sample"
)

const (
	farmSpec = "# Farm\n\n- [x] Harvest\nThe tractor drives.\n- [ ] Sell\nAt the market."
	farmWay  = `{"title":"The farm","about":"It grows and sells.","left_out":"Its history.","cards":[
		{"title":"Bringing it in","group":"Field","short":"The tractor does it.","status":"done","status_line":3,"passages":[{"from":3,"to":4}]},
		{"title":"Selling it","group":"Town","short":"It is sold.","status":"not_begun","status_line":5,"passages":[{"from":5,"to":6}]}]}`
	farmTold = `{"text":"A **tractor** goes over the field.","terms":[{"name":"Tractor","means":"It pulls."}],"figure":{"shape":"flow","rows":[{"name":"Drive"},{"name":"Unload"}]}}`
)

func guided(app *app) func() bool { return func() bool { return len(app.guides.runs) == 0 } }

// atGuide has a spec in the folder told as far as its cards.
func atGuide(t *testing.T) (*app, *guide.Guide, string) {
	t.Helper()
	app, folder := atHome(t, farmWay)
	connected := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(connected, "docs"), 0o700))
	require.NoError(t, os.WriteFile(filepath.Join(connected, "README.md"), []byte("# Farm"), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(connected, "docs", "spec.md"), []byte(farmSpec), 0o600))
	app.useFolder(connected)
	app.guides.open()
	until(t, app, "the files", func() bool { return app.guides.loading == nil })
	require.Len(t, app.guides.files, 2)
	assert.Equal(t, "docs/spec.md", app.guides.files[0].path, "a spec is first")
	tick(t, app, 1280, 820)
	assert.True(t, shows(app.guides.body, "docs/spec.md"))
	app.guides.pick("docs/spec.md")
	assert.True(t, shows(app.guides.body, "Claude is reading docs/spec.md"))
	until(t, app, "the cards", guided(app))
	require.NotNil(t, app.guides.guide(), app.guides.failures)
	assert.Contains(t, contents(t, folder, "prompt"), "4: The tractor drives.")
	assert.NotContains(t, contents(t, folder, "arguments"), "The tractor drives.")
	made := app.guides.guide()
	for _, card := range made.Cards { // so that nothing is looked for by itself
		card.Check = &guide.Check{Claims: []guide.Claim{{Says: "It is there", Found: guide.There}}}
	}
	return app, made, connected
}

func TestASpecIsExplainedACardAtATime(t *testing.T) {
	app, made, _ := atGuide(t)
	tick(t, app, 1280, 820)
	window := app.guides
	for _, words := range []string{"It grows and sells.", "How far it is", "Not in the cards: Its history."} {
		assert.True(t, shows(window.body, words), words)
	}
	require.NotNil(t, window.list)
	assert.True(t, shows(window.list, "Town"))

	next(t, app, farmTold)
	assert.NotNil(t, buttons(window.panel)["Begin →"])
	window.goTo(1)
	assert.True(t, shows(window.body, "Done, says the spec"))
	assert.True(t, shows(window.body, "“Harvest”"))
	assert.True(t, shows(window.body, "The tractor does it"), "in short until it is told")
	until(t, app, "it is told", func() bool { return made.Cards[0].Telling() != nil })
	tick(t, app, 1280, 820)
	assert.True(t, shows(window.body, "goes over the field"))
	assert.True(t, shows(window.body, "Words to know"))
	assert.Nil(t, made.Cards[1].Telling(), "only what one gets to is told")

	folder := next(t, app, `{"text":"Like a comb."}`)
	press(t, app, window.body, "Simpler")
	until(t, app, "it is simpler", guided(app))
	tick(t, app, 1280, 820)
	assert.True(t, shows(window.body, "Like a comb."))
	assert.Contains(t, contents(t, folder, "prompt"), "goes over the field", "the same told anew")
	assert.Nil(t, buttons(window.body)["Simpler"], "it can't be simpler")
	press(t, app, window.body, "More technical")
	assert.Empty(t, window.runs, "it was told already")
	assert.Equal(t, guide.Plain, made.Cards[0].Level)

	press(t, app, window.body, "The spec's words")
	assert.True(t, app.reader.isOpen())
	assert.Equal(t, "- [x] Harvest\nThe tractor drives.", app.reader.shown.text)
	app.reader.close()
	assert.True(t, window.isOpen(), "back to the card")
}

func TestGoingPastACardAsksForNothing(t *testing.T) {
	app, made, _ := atGuide(t)
	window := app.guides
	for range 5 {
		window.goTo(1)
		tick(t, app, 1280, 820)
		window.goTo(2)
		tick(t, app, 1280, 820)
	}
	assert.Empty(t, window.runs)
	window.goTo(9)
	assert.Equal(t, 2, made.At)
	window.close()
	for range 6 {
		tick(t, app, 1280, 820)
	}
	assert.Empty(t, window.runs, "nor while it is closed")
	window.open()
	assert.Equal(t, 2, window.guide().At, "where one was")
}

func TestACardIsShownAndAskedAbout(t *testing.T) {
	app, made, _ := atGuide(t)
	window, card := app.guides, made.Cards[0]
	card.Tell(guide.Plain, &guide.Telling{Text: "It drives."})
	window.goTo(1)
	assert.Equal(t, []string{"Step by step", "Side by side, or in numbers", "As a sketch of a screen", "As an everyday example", "In the code"}, named(window.wayItems(made, card)))
	next(t, app, `{"text":"Like mowing a lawn."}`)
	window.show(made, card, guide.Everyday)
	assert.NotContains(t, named(window.wayItems(made, card)), "As an everyday example", "it is under way")
	until(t, app, "the example", guided(app))
	tick(t, app, 1280, 820)
	assert.True(t, shows(window.body, "Like mowing a lawn."))
	assert.Contains(t, named(window.wayItems(made, card)), "As an everyday example, made again")

	next(t, app, `{"code":[],"why_not":"It isn't built."}`)
	window.show(made, card, guide.InCode)
	until(t, app, "no code", guided(app))
	tick(t, app, 1280, 820)
	assert.True(t, shows(window.body, "It isn't built."))

	next(t, app, `{"text":"The spec doesn't say."}`)
	window.askAbout(made, card, "In rain?")
	until(t, app, "the answer", guided(app))
	tick(t, app, 1280, 820)
	assert.True(t, shows(window.body, "You asked: In rain?"))
	assert.True(t, shows(window.body, "The spec doesn't say."))
	press(t, app, window.body, "Remove it")
	assert.Empty(t, card.Pictures)
}

// writesSpec changes the spec, and comes back to the page.
func writesSpec(t *testing.T, app *app, connected string, text string) {
	t.Helper()
	require.NoError(t, os.WriteFile(filepath.Join(connected, "docs", "spec.md"), []byte(text), 0o600))
	app.guides.close()
	app.guides.open()
	tick(t, app, 1280, 820)
}

func TestACardSaysWhatIsNewInTheSpec(t *testing.T) {
	app, made, connected := atGuide(t)
	window := app.guides
	made.Cards[0].Tell(guide.Plain, &guide.Telling{Text: "It drives."})
	made.Cards[1].Tell(guide.Plain, &guide.Telling{Text: "It is sold."})
	writesSpec(t, app, connected, "# Farm\n\nAn old farm.\n\n- [x] Harvest\nThe tractor drives.\n- [x] Sell\nAt the market, on Sundays.")
	assert.Empty(t, window.lost)
	assert.Empty(t, window.runs, "Claude isn't asked for it")
	assert.True(t, shows(window.panel, "The spec has changed: 1 card, and there is something new"))
	press(t, app, window.panel, "What is in no card")
	assert.Equal(t, "An old farm.", app.reader.shown.text)
	app.reader.close()
	assert.Equal(t, 5, made.Cards[0].Passages[0].From, "it has moved")

	window.goTo(1)
	assert.False(t, shows(window.body, "The spec has changed here since"))
	window.goTo(2)
	tick(t, app, 1280, 820)
	assert.True(t, shows(window.body, "The spec has changed here since"))
	assert.True(t, shows(window.body, "Done, says the spec"), "its box was ticked")
	require.Len(t, snippets(window.body), 1)
	assert.Contains(t, snippets(window.body)[0], "on Sundays")
	folder := next(t, app, `{"text":"Sold on Sundays."}`)
	press(t, app, window.body, "Explain it anew")
	until(t, app, "it is told", guided(app))
	assert.Contains(t, contents(t, folder, "prompt"), "on Sundays")
	assert.Equal(t, "Sold on Sundays.", made.Cards[1].Telling().Text)
	assert.Zero(t, made.Changed())

	writesSpec(t, app, connected, "# Farm\n\nAn old farm.\n\n- [x] Harvest\nThe tractor drives fast.\n")
	assert.True(t, made.Cards[1].Gone())
	assert.True(t, shows(window.body, "This isn't in the spec any more"))
	assert.Nil(t, buttons(window.body)["Simpler"])
	window.goTo(1)
	press(t, app, window.body, "What is here still fits")
	assert.Equal(t, "It drives.", made.Cards[0].Telling().Text)
	assert.Empty(t, made.Cards[0].Was)

	next(t, app, `{"title":"The farm","about":"It grows.","cards":[{"title":"Bringing it in","short":"By tractor.","passages":[{"from":5,"to":6}]}]}`)
	window.goTo(0)
	press(t, app, window.panel, "Read it anew")
	until(t, app, "the cards", guided(app))
	now := window.guide()
	require.Len(t, now.Cards, 1)
	assert.Len(t, app.project.Guides, 1)
	assert.Empty(t, now.Fresh)
	assert.Equal(t, "It drives.", now.Cards[0].Telling().Text, "kept, as its words are the same")
}

func TestASpecThatIsGoneSaysSo(t *testing.T) {
	app, _, connected := atGuide(t)
	require.NoError(t, os.Remove(filepath.Join(connected, "docs", "spec.md")))
	app.guides.close()
	app.guides.open()
	tick(t, app, 1280, 820)
	assert.Contains(t, app.guides.lost, "of the spec as it was")
	assert.NotNil(t, buttons(app.guides.panel)["Read it anew"])
}

func TestWhatWasChangedWhileItWasToldIsSeen(t *testing.T) {
	app, made, connected := atGuide(t)
	made.Cards[1].Check = nil
	next(t, app, `{"text":"At the market."}`)
	app.guides.goTo(2)
	app.guides.tell(made, made.Cards[1])
	require.NoError(t, os.WriteFile(filepath.Join(connected, "docs", "spec.md"), []byte(farmSpec+" On Sundays."), 0o600))
	app.guides.look()
	assert.Empty(t, made.Cards[1].Was, "nothing is told yet")
	until(t, app, "it is told", guided(app))
	assert.Equal(t, "- [ ] Sell\nAt the market.", made.Cards[1].Was, "it was told of the words before")
}

func TestACardIsCheckedInTheCode(t *testing.T) {
	app, made, connected := atGuide(t)
	window, card := app.guides, made.Cards[0]
	card.Check, made.Cards[1].Check = nil, nil
	require.NoError(t, os.WriteFile(filepath.Join(connected, "farm.go"), []byte("package farm\n\nfunc drive() {}\n"), 0o600))
	card.Tell(guide.Plain, &guide.Telling{Text: "It drives."})
	window.goTo(1)
	folder := next(t, app, `{"claims":[
		{"says":"It drives","found":"found","note":"Here it does.","code":[{"file":"farm.go","first_line":3,"text":"func drive() {}","note":"It drives."}]},
		{"says":"It brakes","found":"found","note":"Said to be there.","code":[{"file":"farm.go","first_line":9,"text":"func brake() {}","note":"It brakes."}]},
		{"says":"It is told of","found":"found","note":"In the spec.","code":[{"file":"docs/spec.md","first_line":4,"text":"The tractor drives.","note":"So it says."}]},
		{"says":"It unloads","found":"missing","note":"Looked for unload.","code":[]}]}`)
	press(t, app, window.body, "Check it in the code")
	until(t, app, "the check", guided(app))
	tick(t, app, 1280, 820)
	assert.Contains(t, contents(t, folder, "prompt"), "The tractor drives.")
	require.NotNil(t, card.Check, window.failures)
	var came []guide.Found
	for _, each := range card.Check.Claims {
		came = append(came, each.Found)
	}
	assert.Equal(t, []guide.Found{guide.There, guide.Unsure, guide.Unsure, guide.Missing}, came, "only what is there word for word is found, and not in the spec itself")
	assert.True(t, shows(window.body, "Done, says the spec"), "both stand beside each other")
	assert.True(t, shows(window.body, "1 of 4 things found in the code, 1 not found, 2 not certain"))
	assert.Len(t, snippets(window.body), 1)
	assert.NotNil(t, buttons(window.body)["Check it again"])
	mark, _ := app.cardMark(card)
	assert.Equal(t, markWarning, mark)
	window.goTo(0)
	assert.True(t, shows(window.body, "1 of 2 cards looked for in the code. In 1 of them something isn't there, or only partly."))
	assert.Equal(t, guide.Done, card.Status, "the spec's word isn't changed by it")
}

func TestWhatFailsCanBeTriedAgain(t *testing.T) {
	app, made, _ := atGuide(t)
	window := app.guides
	next(t, app, `{"text":""}`)
	window.goTo(1)
	until(t, app, "it failed", func() bool { return len(window.failures) > 0 })
	for range 6 {
		tick(t, app, 1280, 820)
	}
	assert.Empty(t, window.runs, "not over and over by itself")
	next(t, app, farmTold)
	press(t, app, window.body, "Try again")
	until(t, app, "it is told", guided(app))
	assert.NotNil(t, made.Cards[0].Telling())
	assert.Empty(t, window.failures)
	window.reset()
	assert.False(t, window.isOpen())
}

func TestAGuideIsKeptInTheProject(t *testing.T) {
	app, made, _ := atGuide(t)
	made.Cards[0].Tell(guide.Simplest, &guide.Telling{Text: "Like a comb."})
	require.NoError(t, app.finish())
	data, err := os.ReadFile(filepath.Join(app.store.Path(app.project.ID), "project.json"))
	require.NoError(t, err)
	assert.Contains(t, string(data), "Like a comb.")
	loaded, err := project.Store{Folder: app.store.Folder}.Load(app.project.ID)
	require.NoError(t, err)
	assert.Equal(t, "Like a comb.", loaded.Guides[0].Cards[0].Told[guide.Simplest].Text)
}

func TestTheGuideFitsWhereItIs(t *testing.T) {
	app := newTestApp(t)
	app.guides.open()
	window := app.guides
	made := window.guide()
	for _, figure := range []bool{made.Figure.Fits(0), made.Progress().Fits(0), sample.Guide().Cards[1].Pictures[0].Figure.Fits(0)} {
		assert.True(t, figure, "the made-up ones can be drawn")
	}
	made.Cards[0].Was = "- [x] Write an invoice: one customer, kept on the phone."
	made.Cards[0].Check = &guide.Check{Claims: []guide.Claim{{Says: "An invoice can be written without the internet, by whoever did the work", Found: guide.Partly, Note: "It is kept, but there is a limit of ten lines."}, {Says: "It is quick", Found: guide.Unsure}}}
	made.Cards[0].Title = "A title that goes on for longer than there is room for in the list at the left"
	for _, width := range []int{560, 900, 1500} {
		for at := range len(made.Cards) + 1 {
			window.goTo(at)
			for range 3 {
				tick(t, app, width, 800)
			}
			panel := window.panel.GetWidget().Rect
			assert.True(t, panel.In(stdimage.Rect(0, 0, width, 800)), "%d: %v", width, panel)
			assert.Equal(t, width > 900, window.list != nil, "%d: the list is there where there is room", width)
			assert.Greater(t, window.scroll.GetWidget().Rect.Dx(), 380, "%d: room to read", width)
			if at > 0 {
				assert.NotNil(t, buttons(window.body)["The spec's words"], "%d", width)
			}
			for label, each := range buttons(window.panel) {
				assert.LessOrEqual(t, each.GetWidget().Rect.Max.X, panel.Max.X, "%d: %s", width, label)
			}
			walk(window.body, func(each widget.PreferredSizeLocateableWidget, _ stdimage.Rectangle) {
				assert.LessOrEqual(t, each.GetWidget().Rect.Max.X, window.scroll.GetWidget().Rect.Max.X, "%d at %d", width, at)
			})
			if window.list != nil {
				assert.LessOrEqual(t, window.list.GetWidget().Rect.Max.X, window.scroll.GetWidget().Rect.Min.X, "%d", width)
			}
		}
	}
}

func TestUnfinishedSpecsComeFirst(t *testing.T) {
	app, _ := atHome(t, farmWay)
	connected := t.TempDir()
	write := func(path string, text string) {
		require.NoError(t, os.MkdirAll(filepath.Dir(filepath.Join(connected, path)), 0o700))
		require.NoError(t, os.WriteFile(filepath.Join(connected, path), []byte(text), 0o600))
	}
	write("docs/shop/spec.md", "- [x] **Write.** So.\n- [ ] **Send.** By post.")
	write("docs/done/spec.md", "- [x] All")
	write("docs/words/spec.md", "Only words.")
	write("README.md", "- [ ] Not a spec")
	for _, name := range []string{"a", "b", "c", "d", "e", "f"} {
		write("docs/later/spec-"+name+".md", "- [ ] Later")
	}
	app.useFolder(connected)
	app.guides.open()
	until(t, app, "the files", func() bool { return app.guides.loading == nil })
	tick(t, app, 1280, 820)
	window := app.guides
	for _, words := range []string{"shop", "1 of 2 done · next: Send. By post", "Finished", "Without boxes to tick"} {
		assert.True(t, shows(window.body, words), words)
	}
	assert.NotNil(t, buttons(window.body)["Unfinished · 1"])
	assert.False(t, shows(window.body, "spec-a"), "many are folded")
	press(t, app, window.body, "Not begun · 6")
	assert.True(t, shows(window.body, "spec-a"))
	press(t, app, window.body, "Not begun · 6")
	assert.False(t, shows(window.body, "spec-a"))
	assert.Empty(t, window.runs, "Claude is asked nothing for it")
}

func TestOnePicksUpWhereASpecStopped(t *testing.T) {
	app, made, connected := atGuide(t)
	window := app.guides
	made.Cards[0].Check, made.Cards[1].Check = nil, nil
	made.Undecided = []guide.Passage{{From: 6, To: 6, Text: "- Which market?"}}
	require.NoError(t, os.WriteFile(filepath.Join(connected, "sell.go"), []byte("func sell() {}\n"), 0o600))
	next(t, app, `{"claims":[{"says":"It is sold","found":"found","note":"Here.","code":[{"file":"sell.go","first_line":1,"text":"func sell() {}","note":"It sells."}]}]}`)
	window.goTo(0)
	for _, words := range []string{"Pick up here", "Comes next", "Finished last, says the spec", "“Which market?”"} {
		assert.True(t, shows(window.body, words), words)
	}
	until(t, app, "both are looked for", func() bool { return made.Cards[0].Check != nil && made.Cards[1].Check != nil })
	tick(t, app, 1280, 820)
	assert.True(t, shows(window.body, "it may be done, and only not ticked off"))
	assert.True(t, shows(window.body, "All of it was found in the code."))
	assert.Empty(t, window.runs)

	made.Cards[1].Status = guide.Done
	window.build()
	assert.False(t, shows(window.body, "Pick up here"), "nothing is left")
}

func TestWhatTheCodeSaysOfIt(t *testing.T) {
	check := func(found ...guide.Found) *guide.Check {
		made := &guide.Check{}
		for _, each := range found {
			made.Claims = append(made.Claims, guide.Claim{Says: "x", Found: each})
		}
		return made
	}
	assert.Empty(t, nextSays(nil))
	assert.Contains(t, nextSays(check(guide.There, guide.Missing)), "It is begun in the code")
	assert.Contains(t, nextSays(check(guide.Unsure, guide.Missing)), "Nothing of it is certain")
	assert.Contains(t, nextSays(check(guide.Missing)), "it isn't begun")
	assert.Contains(t, lastSays(check(guide.There, guide.Missing)), "Not all of it was found in the code: 1 of 2 things")
	assert.Equal(t, "shop", specTitle("docs/shop/spec.md"))
	assert.Equal(t, "spec", specTitle("spec.md"))
	assert.Equal(t, "farm-plan", specTitle("docs/farm-plan.md"))
}
