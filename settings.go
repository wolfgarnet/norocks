package main

import (
	"context"
	"image/color"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"

	"github.com/wolfgarnet/pixframe/files"
	"github.com/wolfgarnet/pixframe/form"
	"github.com/wolfgarnet/pixframe/widgets"

	"github.com/wolfgarnet/norocks/agent"
)

// agent is how the agent is run for the project: the app's settings, with
// the project's over them.
func (app *app) agent() agent.Settings {
	settings, chosen := app.settings.Agent.Run(), app.project.Agent
	if chosen.Program != "" {
		settings.Command = []string{chosen.Program}
	}
	if chosen.Model != "" {
		settings.Model = chosen.Model
	}
	if chosen.Effort != "" {
		settings.Effort = chosen.Effort
	}
	settings.Account = chosen.Account
	return settings
}

// told is what a program says of an account, once asked.
type told struct {
	key    string
	status agent.Status
	err    error
}

// settingsPage is what is chosen for the project on show.
type settingsPage struct {
	app       *app
	container *widget.Container
	cards     *widget.Container
	scroll    *widgets.Scroll
	modes     *widgets.Segmented
	// accounts are the folders to choose among; told what is known of each
	// by the program, and awaited those asked and not answered.
	accounts []string
	told     map[string]told
	awaited  map[string]bool
	answers  chan told
	width    slot
	inside   slot
}

func newSettingsPage(app *app) *settingsPage {
	page := &settingsPage{app: app, told: map[string]told{}, awaited: map[string]bool{}, answers: make(chan told, 64)}
	page.cards = app.column(12, app.kit.Insets(32, 32, 20, 20))
	page.scroll = app.kit.Scroll(page.cards)
	var modes []widgets.Choice
	for _, each := range agent.Modes {
		modes = append(modes, widgets.Choice{Label: each.Name, Value: each.ID})
	}
	page.modes = app.kit.Segmented(modes, agent.Manual, func(mode string) { app.setMode(nil, mode) })
	page.container = widget.NewContainer(widget.ContainerOpts.Layout(widget.NewGridLayout(
		widget.GridLayoutOpts.Columns(1), widget.GridLayoutOpts.Stretch([]bool{true}, []bool{true}),
	)))
	page.container.AddChild(page.scroll)
	return page
}

// with is the project's way to run the agent, with another account.
func (page *settingsPage) with(account string) agent.Settings {
	settings := page.app.agent()
	settings.Account = account
	return settings
}

// key tells what was asked: the same account may be told of by another
// program.
func key(settings agent.Settings) string {
	return strings.Join(append(slices.Clone(settings.Command), settings.Folder()), "\x00")
}

// look finds the accounts, and asks the program of each anew.
func (page *settingsPage) look() {
	clear(page.told)
	page.accounts = agent.Accounts()
	page.ask()
}

// ask has the program say who is signed in, where that isn't known.
func (page *settingsPage) ask() {
	for _, folder := range []string{page.with("").Folder(), page.app.agent().Folder()} {
		if !slices.Contains(page.accounts, folder) {
			page.accounts = append(page.accounts, folder)
		}
	}
	for _, folder := range page.accounts {
		settings := page.with(folder)
		key := key(settings)
		if _, known := page.told[key]; known || page.awaited[key] {
			continue
		}
		page.awaited[key] = true
		go func() {
			status, err := settings.Ask(context.Background())
			page.answers <- told{key: key, status: status, err: err}
		}()
	}
}

// poll takes what the programs said.
func (page *settingsPage) poll() {
	for {
		select {
		case said := <-page.answers:
			delete(page.awaited, said.key)
			page.told[said.key] = said
			page.rebuild()
			continue
		default:
		}
		return
	}
}

// changed shows the settings after one was chosen.
func (page *settingsPage) changed() {
	page.ask()
	page.app.refresh()
}

func (page *settingsPage) box(edge color.Color, title string) *widget.Container {
	app := page.app
	made := app.column(8, app.kit.Insets(20, 12, 12, 12))
	app.kit.Background(made, func(scale float64) *image.NineSlice {
		return widgets.RoundedImage(app.palette.Raised, edge, int(cardRadius*scale), int(5*scale))
	})
	made.AddChild(app.wrapped(app.strong, title, app.palette.Strong, &page.inside))
	page.cards.AddChild(made)
	return made
}

// choice is a button for one of several, the one chosen lit.
func (page *settingsPage) choice(label string, tip string, chosen bool, run func()) *widget.Button {
	theme := page.app.palette
	if chosen {
		return page.app.button("✓ "+label, tip, theme.Accent, theme.OnKind, run)
	}
	return page.app.button(label, tip, theme.Button, theme.Text, run)
}

func (page *settingsPage) rebuild() {
	app, theme := page.app, page.app.palette
	if app.page != onSettings {
		return
	}
	offset := page.scroll.Offset()
	page.cards.RemoveChildren()
	page.cards.AddChild(
		app.wrapped(app.large, "Settings for "+app.project.Name(), theme.Strong, &page.width),
		app.wrapped(app.kit, "They count for this project only, from the next thing the agent is asked. What it is doing now goes on as it began.", theme.Dim, &page.width),
	)
	page.addAccount()
	page.addProgram()
	page.addModel()
	page.addEffort()
	page.addOwn()
	page.addReads()
	builds := page.box(theme.Iteration, "Builds begin in")
	page.modes.Show(app.mode())
	builds.AddChild(page.modes.Container())
	for _, each := range agent.Modes {
		if each.ID == app.mode() {
			builds.AddChild(app.wrapped(app.kit, each.Says, theme.Dim, &page.inside))
		}
	}
	about := page.box(theme.Note, "The project")
	about.AddChild(
		app.wrapped(app.kit, "Its name: "+app.project.Name(), theme.Text, &page.inside),
		app.wrapped(app.kit, app.readsText(), theme.Text, &page.inside),
		app.flow(&page.inside, append([]widget.PreferredSizeLocateableWidget{app.button("Rename…", "", theme.Button, theme.Text, app.rename)}, app.folderButtons()...)...),
	)
	moves := page.box(theme.Decision, "Small movements, in every project: what is new slides in, and what you just settled lights up")
	moves.AddChild(app.flow(&page.inside,
		page.choice("On", "", !app.still, func() { app.setStill(false) }),
		page.choice("Off", "Nothing moves by itself", app.still, func() { app.setStill(true) }),
	))
	page.scroll.ScrollBy(offset - page.scroll.Offset())
}

// who says who is signed in to an account, and whether someone is known to
// be, or not to be.
func (page *settingsPage) who(settings agent.Settings) (text string, ink color.Color) {
	theme := page.app.palette
	said, known := page.told[key(settings)]
	status := said.status
	switch {
	case !known:
		return "Asking who is signed in…", theme.Dim
	case said.err != nil:
		return "Can't tell who is signed in: " + sentence(said.err.Error()), theme.Risk
	case !status.SignedIn:
		return "Nobody is signed in", theme.Risk
	}
	var about []string
	for _, each := range []string{status.Email, status.Plan, status.Method} {
		if each != "" {
			about = append(about, each)
		}
	}
	if len(about) == 0 {
		return "Signed in", theme.Text
	}
	return strings.Join(about, " · "), theme.Text
}

func (page *settingsPage) addAccount() {
	app, theme := page.app, page.app.palette
	box := page.box(theme.Accent, "Claude account")
	say := func(text string, ink color.Color) { box.AddChild(app.wrapped(app.kit, text, ink, &page.inside)) }
	say("Claude Code keeps each account in a folder of its own, with its settings and conversations.", theme.Dim)
	chosen := app.project.Agent.Account
	pick := func(folder string) func() { return func() { page.useAccount(folder) } }
	box.AddChild(app.flow(&page.inside, page.choice("As the app has it", "The account of the app's settings, or of the terminal it was started from", chosen == "", pick(""))))
	say(shortPath(page.with("").Folder()), theme.Dim)
	for _, folder := range page.accounts {
		box.AddChild(app.flow(&page.inside, page.choice(shortPath(folder), "Use this account for the project", chosen == folder, pick(folder))))
		text, ink := page.who(page.with(folder))
		say(text, ink)
	}
	buttons := []widget.PreferredSizeLocateableWidget{
		app.button("Another folder…", "One where Claude Code keeps an account, or an empty one for a new account", theme.Button, theme.Text, page.pickAccount),
		app.kit.FlatButton("Ask again", "After signing in", func() {
			page.look()
			app.refresh()
		}),
	}
	if said, known := page.told[key(app.agent())]; known && said.err == nil && !said.status.SignedIn {
		command := app.agent().SignIn()
		say("To sign in to the account chosen, run this in a terminal, then ask again:", theme.Text)
		say(command, theme.Strong)
		buttons = append(buttons, app.button("Copy the command", "", theme.Button, theme.Text, func() { app.kit.Copy(command, &app.window.Notices) }))
	}
	box.AddChild(app.flow(&page.inside, buttons...))
}

func (page *settingsPage) pickAccount() {
	app := page.app
	app.leaveEditors()
	app.picker.Open(files.Request{Kind: files.PickFolder, Title: "The folder of a Claude Code account", Folder: app.agent().Folder()}, page.useAccount)
}

// useAccount has the project use the account in a folder, "" for the app's.
func (page *settingsPage) useAccount(folder string) {
	app := page.app
	for _, each := range app.project.Builds {
		if each.Account == "" {
			// Built before that was kept: it was with the account until now.
			each.Account = app.agent().Folder()
		}
	}
	app.project.Agent.Account = folder
	page.changed()
}

func (page *settingsPage) addProgram() {
	app, theme := page.app, page.app.palette
	box := page.box(theme.Requirement, "Program")
	say := func(text string, ink color.Color) { box.AddChild(app.wrapped(app.kit, text, ink, &page.inside)) }
	usual := app.settings.Agent.Run().Command
	chosen := app.project.Agent.Program
	say(strings.Join(app.agent().Command, " "), theme.Text)
	switch said, known := page.told[key(app.agent())]; {
	case !known:
		say("Asking for its version…", theme.Dim)
	case said.status.Version == "" && said.err != nil:
		say("It can't be used: "+sentence(said.err.Error()), theme.Risk)
	default:
		say(said.status.Version, theme.Dim)
	}
	box.AddChild(app.flow(&page.inside,
		page.choice("As the app has it", strings.Join(usual, " "), chosen == "", func() { page.useProgram("") }),
		app.button("Choose a file…", "Claude Code's program, as another version of it", theme.Button, theme.Text, page.pickProgram),
		app.button("Write it…", "A name, or a path", theme.Button, theme.Text, page.writeProgram),
	))
	say("It has to be Claude Code, or take the same arguments: a program that wraps it, for one.", theme.Dim)
}

func (page *settingsPage) useProgram(program string) {
	page.app.project.Agent.Program = program
	page.changed()
}

func (page *settingsPage) pickProgram() {
	app := page.app
	app.leaveEditors()
	app.picker.Open(files.Request{Kind: files.PickFile, Title: "The agent's program"}, page.useProgram)
}

func (page *settingsPage) writeProgram() {
	page.app.forms.Open(form.Form{
		Title: "The agent's program", Submit: "Use it",
		Fields: []form.Field{{Name: "program", Label: "Name or path", Value: page.app.project.Agent.Program, Hint: "claude", Required: true, Check: programProblem}},
	}, func(values form.Values) { page.useProgram(expandHome(strings.TrimSpace(values["program"]))) })
}

func (page *settingsPage) addModel() {
	app, theme := page.app, page.app.palette
	box := page.box(theme.Decision, "Model")
	usual := app.settings.Agent.Model
	if usual == "" {
		usual = "the account's own choice"
	}
	chosen := app.project.Agent.Model
	use := func(model string) func() {
		return func() {
			app.project.Agent.Model = model
			page.changed()
		}
	}
	buttons := []widget.PreferredSizeLocateableWidget{page.choice("As the app has it", sentence(usual), chosen == "", use(""))}
	for _, each := range agent.Models {
		name := agent.ModelName(each)
		buttons = append(buttons, page.choice(name, "The latest "+name, chosen == each, use(each)))
	}
	other, isOther := "Another…", chosen != "" && !slices.Contains(agent.Models, chosen)
	if isOther {
		other = chosen
	}
	buttons = append(buttons, page.choice(other, "A model by its full name", isOther, func() {
		app.forms.Open(form.Form{
			Title: "The model", Submit: "Use it",
			Fields: []form.Field{{Name: "model", Label: "Its name, as Claude Code takes it", Value: chosen, Required: true}},
		}, func(values form.Values) { use(strings.TrimSpace(values["model"]))() })
	}))
	box.AddChild(app.flow(&page.inside, buttons...))
}

func (page *settingsPage) addEffort() {
	app := page.app
	box := page.box(app.palette.Decision, "Effort: how much it thinks before it answers or acts. More takes longer and uses more")
	usual := app.settings.Agent.Effort
	if usual == "" {
		usual = "the agent's own choice"
	}
	chosen := app.project.Agent.Effort
	use := func(effort string) func() {
		return func() {
			app.project.Agent.Effort = effort
			page.changed()
		}
	}
	buttons := []widget.PreferredSizeLocateableWidget{page.choice("As the app has it", sentence(usual), chosen == "", use(""))}
	for _, each := range agent.Efforts {
		buttons = append(buttons, page.choice(sentence(each), "", chosen == each, use(each)))
	}
	box.AddChild(app.flow(&page.inside, buttons...))
}

// programProblem says why a program can't be one, or "".
func programProblem(program string) string {
	program = expandHome(strings.TrimSpace(program))
	if !strings.ContainsRune(program, filepath.Separator) {
		if _, err := exec.LookPath(program); err != nil {
			return "No program of that name is found"
		}
		return ""
	}
	if !filepath.IsAbs(program) {
		return "Write the whole path, from / or ~/"
	}
	if _, err := exec.LookPath(program); err != nil {
		return "There is no program there that can be run"
	}
	return ""
}

// expandHome writes out the ~ a path begins with.
func expandHome(path string) string {
	if home, err := os.UserHomeDir(); err == nil && strings.HasPrefix(path, "~/") {
		return filepath.Join(home, path[2:])
	}
	return path
}
