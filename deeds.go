package main

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/ebitenui/ebitenui/widget"

	"github.com/wolfgarnet/pixframe/menu"

	"github.com/wolfgarnet/norocks/build"
	"github.com/wolfgarnet/norocks/part"
	"github.com/wolfgarnet/norocks/question"
)

// deedsShown is how much of what was done in a stint is listed: the latest.
const deedsShown = 300

// stint is what the agent did from what the user said until it was done, and
// they could say more. What it asked meanwhile, and was allowed, is within it.
type stint struct {
	asked string
	began time.Time
	deeds []deed
}

// deed is one thing done: a command, a file read or written, a search.
type deed struct {
	text   string
	when   time.Time
	failed bool
	// skill is the skill used; "" for none.
	skill string
	// entry is where all of it is kept; nil where only this is known.
	entry *build.Entry
}

// some says there is anything to tell of; a nil stint has nothing.
func (stint *stint) some() bool { return stint != nil && len(stint.deeds) > 0 }

// stints are those of a session's work, in order.
func (app *app) stints(answer *question.Answer) []*stint {
	var made []*stint
	for _, job := range answer.Jobs {
		built := app.build(job)
		if built == nil {
			continue
		}
		now := &stint{asked: "You agreed to the plan", began: built.Started}
		made = append(made, now)
		for index := range built.Log {
			each := &built.Log[index]
			switch {
			case each.Kind == build.You && !app.within(job, each):
				now = &stint{asked: "You: " + each.Text, began: each.When}
				made = append(made, now)
			case each.Kind == build.Did:
				text := shortDeed(each.Text, built.Folder)
				if each.Passed {
					text += passedSays
				}
				now.deeds = append(now.deeds, deed{text: text, when: each.When, failed: each.Failed, skill: each.Skill, entry: each})
			}
		}
	}
	return made
}

// within says the user said it to an agent at work. Before that was kept, it is
// told by its words, and by the questions asked in the work.
func (app *app) within(job string, entry *build.Entry) bool {
	if entry.Within {
		return true
	}
	for _, begins := range []string{"Allowed: ", "Allowed from now on in this turn: ", "Refused: "} {
		if strings.HasPrefix(entry.Text, begins) {
			return true
		}
	}
	return slices.ContainsFunc(app.board.In(job).Parts, func(each *part.Part) bool {
		return each.Source == askedInWork && strings.HasPrefix(entry.Text, each.Title+"\n")
	})
}

// skills are those taken up in it, each once.
func (stint *stint) skills() []string {
	var used []string
	for _, each := range stint.deeds {
		if each.skill != "" && !each.failed && !slices.Contains(used, each.skill) {
			used = append(used, each.skill)
		}
	}
	return used
}

// shortDeed leaves out the folder it works in, which every command begins with.
func shortDeed(text string, folder string) string {
	if folder != "" {
		text = strings.ReplaceAll(text, "cd "+folder+" && ", "")
		text = strings.ReplaceAll(text, folder+"/", "")
	}
	return strings.Join(strings.Fields(text), " ")
}

// stintAt is the one under way at a time.
func stintAt(stints []*stint, when time.Time) *stint {
	var found *stint
	for _, each := range stints {
		if !each.began.After(when) {
			found = each
		}
	}
	return found
}

// ofTurn is what the agent looked at to answer or to plan.
func ofTurn(turn *question.Turn) *stint {
	made := &stint{asked: "You: " + turn.Asked, began: turn.When}
	for _, each := range turn.Did {
		text := "Read " + each.Path
		if each.Skill != "" {
			text = "Use the skill " + each.Skill
		} else if each.Path == "" {
			text = "Searched for " + each.Search
		} else if each.Search != "" {
			text = "Searched " + each.Path + " for " + each.Search
		}
		made.deeds = append(made.deeds, deed{text: text, skill: each.Skill})
	}
	return made
}

// lastStint is what the agent did last in a session, or is doing.
func (app *app) lastStint(answer *question.Answer) *stint {
	stints := app.stints(answer)
	if len(stints) > 0 && !answer.Last().When.After(stints[len(stints)-1].began) {
		return stints[len(stints)-1]
	}
	if last := ofTurn(answer.Last()); last.some() || len(stints) == 0 {
		return last
	}
	return stints[len(stints)-1]
}

// lastSaid is where each stint is told of: at the last said in it. The one under
// way is told of at the foot.
func lastSaid(all []said, stands stage) map[*stint]*said {
	told := map[*stint]*said{}
	var last *stint
	for index := range all {
		if each := &all[index]; each.stint != nil {
			last = each.stint
			if each.you == "" {
				told[each.stint] = each
			}
		}
	}
	if stands == atWork {
		delete(told, last)
	}
	return told
}

// deedsButton leads to what was done; nothing where it isn't to show.
func (app *app) deedsButton(done *stint, shows bool) widget.PreferredSizeLocateableWidget {
	if !shows || !done.some() {
		return app.column(0, app.kit.InsetsSimple(0))
	}
	return app.small.FlatButton(counted(len(done.deeds), "action"), "The commands Claude ran and the files it read", func() { app.showDeeds(done) })
}

// deedsNow is the same for the work under way.
func (page *sessionPage) deedsNow(answer *question.Answer) widget.PreferredSizeLocateableWidget {
	return page.app.deedsButton(page.app.lastStint(answer), true)
}

func (app *app) deedItems(done *stint) []menu.Item {
	return []menu.Item{{Name: "What Claude did · " + counted(len(done.deeds), "action"), Run: func() { app.showDeeds(done) }}}
}

// showDeeds lists what was done, each to be read in full.
func (app *app) showDeeds(done *stint) {
	shown := done.deeds
	lead := brief(done.asked, 120) + " · " + counted(len(shown), "action")
	if failed := len(slices.DeleteFunc(slices.Clone(shown), func(each deed) bool { return !each.failed })); failed > 0 {
		lead += fmt.Sprintf(", %d of them failed", failed)
	}
	if over := len(shown) - deedsShown; over > 0 {
		shown = shown[over:]
		lead += fmt.Sprintf(". The last %d are shown", deedsShown)
	}
	if used := done.skills(); len(used) > 0 {
		lead += ". Skills used: " + strings.Join(used, ", ")
	}
	list := read{title: "What Claude did", lead: lead}
	var text strings.Builder
	for _, each := range shown {
		row := line{text: each.text}
		if !each.when.IsZero() {
			row.when = each.when.Local().Format("15:04:05")
		}
		if each.failed {
			row.warn = "failed"
		}
		if each.entry != nil {
			row.open = func() {
				more := app.entryText(*each.entry)
				more.back = &list
				app.reader.open(more)
			}
		}
		list.lines = append(list.lines, row)
		text.WriteString(strings.TrimSpace(row.when+"  "+each.text) + "\n")
	}
	list.text = text.String()
	app.reader.open(list)
}
