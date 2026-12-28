package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/wolfgarnet/productmanager/agent"
	"github.com/wolfgarnet/productmanager/prompt"
)

// closeWait is how long closing waits for a stopped agent to be gone.
const closeWait = 2 * time.Second

// asking is a run of the agent under way.
type asking struct {
	events  <-chan agent.Event
	cancel  context.CancelFunc
	started time.Time
	// partial is the reply so far, and titles its parts' as read from it.
	partial strings.Builder
	titles  []string
}

// ask starts the agent on a request, in the project's own folder.
func (app *app) ask(request agent.Request) {
	app.failure = ""
	folder := app.store.Path(app.project.ID)
	if err := os.MkdirAll(folder, 0o700); err != nil {
		app.failure = sentence(err.Error())
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	app.asking = &asking{
		events: agent.Run(ctx, app.settings.Agent.Run(), folder, request), cancel: cancel, started: app.now(),
	}
}

// pollAgent takes what the agent has reported.
func (app *app) pollAgent() {
	for app.asking != nil {
		select {
		case event, open := <-app.asking.events:
			switch {
			case !open:
				app.finish(agent.Event{Err: errors.New("the agent stopped without a reply")})
			case event.Done || event.Err != nil:
				app.finish(event)
			default:
				app.asking.partial.WriteString(event.Partial)
				app.asking.titles = prompt.Titles(app.asking.partial.String())
			}
		default:
			app.specify.showProgress(app.progress())
			return
		}
	}
}

// progress says how the run goes: how long, and what has been written.
func (app *app) progress() string {
	seconds := int(app.now().Sub(app.asking.started).Seconds())
	lines := []string{fmt.Sprintf("Reading your description… %d s", seconds)}
	if len(app.asking.titles) > 0 {
		lines = []string{fmt.Sprintf("Writing the parts… %d s", seconds), ""}
		for _, title := range app.asking.titles {
			lines = append(lines, "·  "+title)
		}
	}
	return strings.Join(lines, "\n")
}

// finish takes the end of a run: the parts, or what went wrong. A failure
// leaves the project as it was.
func (app *app) finish(event agent.Event) {
	app.asking.cancel()
	app.asking = nil
	reply, err := prompt.Reply{}, event.Err
	if err == nil {
		reply, err = prompt.Read(event)
	}
	if err != nil {
		app.failure = app.explain(err)
		app.refresh()
		return
	}
	app.receive(reply)
}

// explain is an agent's failure as the user can act on it.
func (app *app) explain(err error) string {
	text := sentence(err.Error())
	if errors.Is(err, agent.ErrNotFound) {
		text += ". Install Claude Code, or name the program in " + app.settingsPath
	}
	return text
}

// receive puts a reply in the project; its parts then show one by one.
func (app *app) receive(reply prompt.Reply) {
	if reply.Title != "" && !app.project.Named {
		app.project.Title = reply.Title
	}
	app.board.Add(reply.Parts...)
	app.hidden, app.wait = len(reply.Parts), 0
	app.refresh()
}

// cancelAsking stops the agent; nothing it wrote is kept.
func (app *app) cancelAsking() {
	if app.asking == nil {
		return
	}
	app.asking.cancel()
	app.asking = nil
	app.window.Notices.Notify("Cancelled: nothing was changed")
	app.show(len(app.board.Parts) > 0)
}

// close stops the agent and saves, when the window has closed.
func (app *app) close() error {
	if app.asking != nil {
		app.asking.cancel()
		// The channel closes once the agent is stopped; left early, it
		// would live on.
		timeout := time.After(closeWait)
		for open := true; open; {
			select {
			case _, open = <-app.asking.events:
			case <-timeout:
				open = false
			}
		}
		app.asking = nil
	}
	return app.flush()
}
