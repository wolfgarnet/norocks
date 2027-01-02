package main

import (
	stdimage "image"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"github.com/wolfgarnet/pixframe"
	"github.com/wolfgarnet/pixframe/help"
	"github.com/wolfgarnet/pixframe/keys"
	"github.com/wolfgarnet/pixframe/menu"

	"github.com/wolfgarnet/norocks/part"
)

// keySections are the keys on the help page.
var keySections = []help.Section{
	{Name: "Parts", Keys: []help.Key{
		{Key: "↑ ↓", Does: "pick the part before or after"},
		{Key: "Enter", Does: "accept it, or write an answer"},
		{Key: "x", Does: "explain it: a list of what to ask"},
		{Key: "Right click", Does: "begin talking about it with a message, or act on it"},
		{Key: "l", Does: "its links to other parts: follow, remove or add one"},
		{Key: "t", Does: "talk about it, in a window of its own"},
		{Key: "p", Does: "write a prompt about this part only"},
		{Key: "o", Does: "object, with a reason"},
		{Key: "e", Does: "edit a requirement, an iteration or a step"},
		{Key: "y", Does: "let the agent propose an answer to a question"},
		{Key: "d", Does: "divide it into smaller parts"},
		{Key: "Delete", Does: "drop it"},
		{Key: "r", Does: "reopen it"},
		{Key: "Enter, k", Does: "on a change proposed: use it, or keep the part as it is"},
		{Key: "Ctrl+Z, Ctrl+Y", Does: "undo and redo, back to the last reply"},
	}},
	{Name: "Mouse", Keys: []help.Key{
		{Key: "Double click", Does: "on a card, or a part of an answer: talk about it"},
		{Key: "Right click", Does: "what else can be done with it; on a message, copy it; on a session on Start, discard it"},
		{Key: "Drag", Does: "select text, across messages too; Ctrl+C copies it"},
	}},
	{Name: "Code", Keys: []help.Key{
		{Key: "Click, drag", Does: "pick lines to ask about; Shift goes on from where they began"},
		{Key: "Right click", Does: "what can be asked about them"},
		{Key: "Ctrl+F", Does: "find in the file; Enter and Shift+Enter go on and back"},
		{Key: "/", Does: "filter the files"},
		{Key: "Ctrl+C", Does: "copy the lines picked"},
	}},
	{Name: "A spec, explained", Keys: []help.Key{
		{Key: "← →", Does: "the card before or after"},
		{Key: "Ctrl+F", Does: "find a card"},
		{Key: "Escape", Does: "back to where you were"},
	}},
	{Name: "Writing", Keys: []help.Key{
		{Key: "Enter", Does: "take what was written on a part"},
		{Key: "Shift+Enter", Does: "a new line"},
		{Key: "Escape", Does: "cancel, then back to where you came from"},
	}},
	{Name: "Window", Keys: []help.Key{
		{Key: "Ctrl+F", Does: "find in a session, or in what is read over the window"},
		{Key: "Ctrl+Enter", Does: "send the description, or the round"},
		{Key: "Ctrl+P", Does: "search in all of the project, and what can be done"},
		{Key: "Shift, Shift", Does: "the same, while nothing is being written"},
		{Key: "Ctrl+H", Does: "home: ask something, or go on with something"},
		{Key: "Ctrl+1 to 9", Does: "Describe, Specify, the answers to your questions, the code, Ready, the iterations, the build, its review, keeping it"},
		{Key: "Ctrl+R", Does: "recap: what is agreed, and what is still needed"},
		{Key: "Alt+1 to Alt+9", Does: "the starred questions, in order"},
		{Key: "Ctrl+N", Does: "new project; the one on show is kept"},
		{Key: "Ctrl+wheel", Does: "make the pages, or the dialog on top, larger and smaller"},
		{Key: "Ctrl++, Ctrl+-", Does: "the same; Ctrl+0 as it was"},
		{Key: "Ctrl+T", Does: "switch between light and dark"},
		{Key: "? or F1", Does: "this page"},
		{Key: "Ctrl+Q", Does: "quit"},
	}},
}

// keys runs the window's keys while nothing is open over it.
func (app *app) keys(typing bool) {
	if typing {
		return
	}
	for index, template := range app.questions.Starred() {
		if index < 9 && keys.AltPressed(ebiten.KeyDigit1+ebiten.Key(index)) {
			app.askQuestion(template)
			return
		}
	}
	switch {
	case keys.ControlPressed(ebiten.KeyEnter):
		app.send()
	case keys.ControlPressed(ebiten.KeyH):
		app.show(onHome)
	case keys.ControlPressed(ebiten.KeyDigit1):
		app.show(onDescribe)
	case keys.ControlPressed(ebiten.KeyDigit2):
		app.showScope("")
	case keys.ControlPressed(ebiten.KeyDigit3):
		app.show(onQuestions)
	case keys.ControlPressed(ebiten.KeyDigit4):
		app.show(onCode)
	case keys.ControlPressed(ebiten.KeyDigit5):
		app.show(onReady)
	case keys.ControlPressed(ebiten.KeyDigit6):
		app.showScope(part.Listed)
	case keys.ControlPressed(ebiten.KeyDigit7):
		app.showBuild("")
	case keys.ControlPressed(ebiten.KeyDigit8):
		app.showReview("")
	case keys.ControlPressed(ebiten.KeyDigit9):
		app.showKeep("")
	case keys.ControlPressed(ebiten.KeyComma) && !app.demo:
		app.show(onSettings)
	case keys.ControlPressed(ebiten.KeyF) && app.page == onCode && !app.browser.onImage():
		app.focusSoon(app.browser.find)
	case keys.ControlPressed(ebiten.KeyR):
		app.recap()
	case keys.ControlPressed(ebiten.KeyT):
		app.switchTheme()
	case keys.ControlPressed(ebiten.KeyN) && !app.demo:
		app.newProject()
	case app.showsPicture() && !controlHeld() && (inpututil.IsKeyJustPressed(ebiten.KeyArrowLeft) || inpututil.IsKeyJustPressed(ebiten.KeyArrowRight)):
		by := 1
		if inpututil.IsKeyJustPressed(ebiten.KeyArrowLeft) {
			by = -1
		}
		app.session.step(by)
	case controlHeld() || app.page != onSpecify:
	default:
		for _, key := range partKeys() {
			if inpututil.IsKeyJustPressed(key) {
				app.partKey(key)
				return
			}
		}
	}
}

// partKeys are the keys that act on the picked part.
func partKeys() []ebiten.Key {
	used := []ebiten.Key{ebiten.KeyArrowUp, ebiten.KeyArrowDown, ebiten.KeyX, ebiten.KeyL, ebiten.KeyT, ebiten.KeyEnter}
	for _, each := range slices.Concat(otherCommands, railCommands[1:]) {
		used = append(used, each.key)
	}
	return used
}

// partKey acts on a key pressed on the Specify page.
func (app *app) partKey(key ebiten.Key) {
	page := app.specify
	switch key {
	case ebiten.KeyArrowUp:
		page.step(-1)
		return
	case ebiten.KeyArrowDown:
		page.step(1)
		return
	}
	picked, shown := app.board.Find(page.picked), page.shown[page.picked]
	if picked == nil || shown == nil {
		return
	}
	if key == ebiten.KeyX {
		rect := shown.container.GetWidget().Rect
		page.openPrompts(picked.ID, stdimage.Pt(rect.Min.X+rect.Dx()/3, max(rect.Min.Y, 0)), true)
		return
	}
	if key == ebiten.KeyL {
		rect := shown.container.GetWidget().Rect
		page.openLinks(picked.ID, stdimage.Pt(rect.Min.X+rect.Dx()/3, max(rect.Min.Y, 0)), true)
		return
	}
	if key == ebiten.KeyT {
		if picked.Allows(part.Ask) {
			app.talk.open(partTopic(picked.ID))
		}
		return
	}
	for _, each := range commandsOf(picked) {
		if each.key == key {
			page.act(picked.ID, each.action)
			return
		}
	}
}

// menuList is the menu bar's menus, the Part menu for the part picked.
func (app *app) menuList() []menu.Menu {
	action := func(name string, key string, run func()) menu.Item {
		return menu.Action(pixframe.Action{Name: name, Key: key, Run: run})
	}
	list := []menu.Menu{
		{Name: "&Project", Items: []menu.Item{
			action("Send", "Ctrl+Enter", app.send),
			action("Recap", "Ctrl+R", app.recap),
			action("Find the links", "", app.findLinks),
			menu.Separator,
			action("New project", "Ctrl+N", func() { app.newProject() }),
			{Name: "Open", Items: app.openItems()},
			action("Rename…", "", app.rename),
			action("Settings…", "Ctrl+,", func() { app.show(onSettings) }),
			menu.Separator,
			action("The app's code…", "", app.chooseFolder),
			action("A folder for a new app…", "", app.newFolder),
			menu.Separator,
			action("Quit", "Ctrl+Q", app.window.Quit),
		}},
		{Name: "&Edit", Items: app.steps.Items()},
		{Name: "P&art", Items: app.partItems()},
		{Name: "&Questions", Items: app.questionItems()},
		{Name: "&View", Items: []menu.Item{
			action("Home", "Ctrl+H", func() { app.show(onHome) }),
			action(searchName, "Ctrl+P", app.search.open),
			menu.Separator,
			action("Describe", "Ctrl+1", func() { app.show(onDescribe) }),
			action("Specify", "Ctrl+2", func() { app.showScope("") }),
			action("Answers", "Ctrl+3", func() { app.show(onQuestions) }),
			action("Code", "Ctrl+4", func() { app.show(onCode) }),
			action("Ready", "Ctrl+5", func() { app.show(onReady) }),
			action("Iterations", "Ctrl+6", func() { app.showScope(part.Listed) }),
			action("Build", "Ctrl+7", func() { app.showBuild("") }),
			action("Review", "Ctrl+8", func() { app.showReview("") }),
			action("Keep it", "Ctrl+9", func() { app.showKeep("") }),
			action("Guard rails", "", func() { app.show(onRails) }),
			action(makingName, "", func() { app.show(onMaking) }),
			menu.Separator,
			action("Switch theme", "Ctrl+T", app.switchTheme),
		}},
		{Name: "&Help", Items: []menu.Item{action("Keys", "?", app.help.Open)}},
	}
	if app.demo {
		list[0].Items = []menu.Item{action("Send", "Ctrl+Enter", app.send), action("Quit", "Ctrl+Q", app.window.Quit)}
	}
	return list
}

func (app *app) partItems() []menu.Item {
	picked := app.board.Find(app.specify.picked)
	if picked == nil || app.page != onSpecify {
		return []menu.Item{{Name: "No part is picked", Off: true}}
	}
	var items []menu.Item
	for _, each := range commandsOf(picked) {
		items = append(items, menu.Action(pixframe.Action{Name: each.label, Key: each.keyName, Run: func() { app.specify.act(picked.ID, each.action) }}))
	}
	if picked.Kind == part.Iteration {
		items = append(items, menu.Separator)
		items = append(items, app.specify.iterationItems(picked.ID)...)
	}
	items = append(items, menu.Separator, menu.Action(pixframe.Action{Name: "Discuss…", Key: "t", Run: func() { app.talk.open(partTopic(picked.ID)) }}))
	items = append(items, menu.Item{Name: "Links", Items: app.specify.linkItems(picked.ID)})
	return append(items, menu.Item{Name: "Explain", Items: app.specify.promptItems(picked.ID)})
}
