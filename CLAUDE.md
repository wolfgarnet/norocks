# norocks

A desktop app on top of Claude Code in which a product manager steers an AI
agent through building an application: by asking in their own words, or through
a spec and its iterations. The agent proposes,
the product manager decides. Built on pixframe (`../pixframe`). See
`docs/norocks/spec.md`, and `docs/` for the specs of later features.

## Commands

```bash
GOWORK=off go build ./...
GOWORK=off go test ./...
GOWORK=off go vet ./...
scripts/test.sh              # everything, in about a minute: before every commit
scripts/test.sh Kit          # the packages, and the window's tests with such a name
```

Use `GOWORK=off`: a local `go.work` may point at a sibling `../pixframe`.
The tests start ebiten and need a display.

## Layout

```
main.go      starts the window
app.go       the window: steps, pages, sending, the reply arriving
home.go      the Start screen, and the frame of the calm screens
lanes.go     the work on Start: where each piece is on its way, and what Claude does
session.go   the screen of something asked: the one thing it has come to
history.go   all that was said in a session, above that
deeds.go     what the agent did for each thing said to it, as a list
dividing.go  one session, one piece of work: asking whose something is, and the
             plan before another took its place
incards.go   the cards in the conversation, and what was decided at the right
specscreen.go the spec, the iterations and a plan on that screen, a card at a time
sessions.go  where a session stands, the list of them, its work and check
asking.go    the agent in the window: rounds, what is asked about a part,
             progress, cancel, failure; undo
saving.go    saving as the user works; new, open and rename a project
idea.go      an idea that is talked through: what Claude says and how it takes part, the
             ways on, what the user makes of them, and the idea so far
outcome.go   what an idea becomes: a spec, a piece of work, a document, which is saved
             where the user says
paths.go     the paths of an idea: exploring apart, comparing, bringing together
map.go       the map of them, laid out and drawn
views.go     an idea, or a way on, seen another way: in short, chart, sketch, code
sketch.go    a sketch of a screen, laid out and drawn; nothing in it works
questions.go questions: asking, follow-ups, the page with every answer
bubble.go    a message as a bubble, there and in a session
selecting.go text selected by the mouse, and what copies a message
talk.go      the conversation window, and taking a conclusion back
askbox.go    the box a question is written or pasted in
own.go       the user's CLAUDE.md and skills, for answers and plans when chosen
with.go      what goes along with what is written on Start, on its button
beside.go    the list at the right: what the agent goes by, and looked at
along.go     what goes along with a question, and the prompt to read
picking.go   the documents picked for a question by the app
ready.go     the Ready page: the check, the spec in the repository, the log
reader.go    something to read over the window
next.go      accepting what is presented, the recap
rails.go     the Guard rails page: what the agent stays within, suggested, in the
             repository
making.go    what can be made without new code: the kits, suggested, taken, changed
designing.go an idea for a kit: what each way on takes, and what is settled
walking.go   one example of an idea step by step, and what each step rests on
crossing.go  a guard rail that is crossed, in a plan or in work: asked about, and
             kept, allowed or changed; nothing is kept before
limits.go    what work is held back from by the guard rails, and the commands that
             only read, which it may run without asking
aim.go       what a session is about, at its top, and what is for later
templates.go the page where the questions are changed
browse.go    the Code page: pixframe's code browser, asking about what is
             picked
imageview.go an image on that page, in the place of the code: enlarged, dragged, sized
showing.go   the project's images beside what is said: found, drawn small, opened
gallery.go   all of the project's images by folder, over the window, and a component's in a row
playing.go   the animations in a sheet: played, stepped through, its frames under it
explain.go   code shown there to say what a part means, place by place
changed.go   what a build changed, over the window: its files and their lines
guides.go    a spec, explained: the page over the window with a card for each thing in it
components.go what the application is made of: its components over the window, each told,
             with a flow chart, its code and its files
joins.go     which of them uses which, drawn, and the code that shows it
changing.go  the components named, joined, taken apart and given files by the user, and what
             Claude would rather have
following.go what changed in the code since a component was told, and files that are new
touching.go  the components elsewhere: in the search, with the sessions about them, and where
             a build changed them
errands.go   what Claude does for those two windows, and what they both show
choosing.go  the list of specs to have explained: in groups, and searched
searching.go the one search for all there is in the project (Ctrl+P)
tapping.go   Shift pressed twice, which opens it too
finding.go   finding words in a session, or in a text over the window (Ctrl+F)
steps.go     a step of a spec as a piece of work, and its box ticked off
snippet.go   code beside what is said: from its file, suggested, or an example; asked for
findings.go  what the review says of places in it, as notes under its lines
describe.go  the Describe page: what the app is, in the user's words
specify.go   the Specify page: the parts beside the spec, what is written
iterate.go   the same page on the iterations and their plans
building.go  the work under way, several at once: starting, answering, stopping, going on
buildpage.go the Build page
keep.go      the Keep it page: commit, merge, push, and what comes next
settings.go  the Settings page: account, program and model of the project
review.go    the review of a build: the check, sending back, accepting
links.go     how cards relate: shown, followed, added, removed, found
card.go      a part's card, its actions, what can be asked about it
keys.go      keys, menus and the help page's text
pieces.go    wrapped text, flows, buttons, pills, editors
zoom.go      the sizes of text, the pages and the dialogs resized
prose.go     text to read, with bold and code within a line
table.go     a table in a text, its columns wrapped each by itself
marks.go     the icons beside text, drawn
picture.go   a plan as a picture: the journey, the poster, naming its steps
figure.go    charts and pictograms beside what is said, laid out and drawn
chart.go     a flow chart: its steps in rows, the ways between them, drawn
draw.go      having what is said shown as a chart, when the user asks
trail.go     the path of the journey, laid out and drawn
icons.go     the icons of steps, drawn
motion.go    what is new comes in, the dots beat, what was settled lights up
theme.go     the light and dark themes, a colour for each kind of part
icon.go      the app's icon, drawn
part/        parts, what can be done with them, the spec from them; no UI
kit/         what can be made in a project without new code, and by what; no UI
rail/        a project's guard rails, and those suggested; no UI
reads/       tells a command that only reads from any other; no UI
seek/        finds texts by the words in them; no UI
question/    question templates and their answers; no UI
agent/       runs the agent's command line: one request, events back;
             agenttest/, a stand-in for tests
build/       a build's record, its copy in git, what changed, and keeping
             it: commit, merge, push; no UI
picture/     reads a project's images, and the sheets that tell the frames in them; no UI
codebase/    lists and reads the application's files, writes the spec; no UI
guide/       a spec told as cards, at four levels; no UI
component/   what the application is made of, and which files each has; no UI
material/    documents and other texts for the agent to go by; no UI
prompt/      what the agent is asked, and its reply read into parts
project/     projects on disk
config/      the user's settings file, and the sizes they zoomed to
lettering/   the font, Inter, and its licence
sample/      an example description, and the made-up replies of -demo
scripts/     what runs all the tests
docs/        living specs
```

## Dependencies

- pixframe, pinned by commit. Copy its ebitenui `replace` line from its
  `go.mod`, and again whenever it changes there. Keep ebiten at its version.
- A thing the UI needs that any app could use belongs in pixframe: see its
  `GUIDE.md`, "Asking the framework for something".

## Conventions

- Standard Go naming. Short lowercase file names.
- Use real words for names. No single letters.
- Receiver names are one word, not one letter.
- Repeat the type on every parameter: `f(a string, b string)`.
- Wrap errors with `fmt.Errorf("context: %w", err)`. Never format an error
  with `%v` or `%s`.
- Comments say why, briefly.
- Only what the user accepted, answered or wrote enters the spec. A change
  the agent wants to make is a `part.Proposal` until the user takes it.
- A link is on the part that follows from another, and leads to its cause.
  See both ways with `board.Relations`. The user's own stand, and one they
  removed is not brought back.
- A part belongs to a scope: the spec, the list of iterations, what was asked
  for outside the spec (`part.Jobs`), a plan or the review of a build
  (`part.Review`).
  Look at one with `board.In(scope)`; change through the whole board.
- One session is one piece of work. What may be another is the user's to say
  (`Answer.Held`), and a plan replaced is kept (`Turn.Before`).
- A guard rail is the user's: the agent's are `Set.Suggested` until taken. All that is
  asked passes `app.compose`, which adds them. One that is crossed is a part with a
  `Rail`, which the user settles; `app.railsSettled` holds back the work until then.
- norocks knows nothing of the kinds of things a project makes: what is special to one is in its `kit.Kit`, which is the
  user's as a rail is. What it names is looked for in the folder (`codebase.There`), and said to be gone when it is.
- Work begins with its rails as the agent's own rules (`agent.Limits`), and not without. A
  command is let through only by `reads.Only`: what it can't tell for certain is asked.
- A change to the board goes through `app.change`, so it can be undone. One to the components goes
  through `componentsWindow.change`: how the user divided or named them is only replaced when they say so.

## Data

- Projects are in `$XDG_DATA_HOME/norocks/projects/` (else
  `~/.local/share/`), the user's alone (`0600`): they say what is planned.
- Settings are in `os.UserConfigDir()/norocks/settings.json`.
  A project's own (account, program, model, effort) are in its file, over those:
  run the agent with `app.agent()`.
- The app was called productmanager: what it kept under that name is copied once
  (`config.Adopt`), and stays there.
- Question templates are in `questions.json` beside the settings.
- Code a reply names (`part.Spot`) is found by its text. When it is gone, say so: never
  show other lines in its place. What is in no file is an `Example`, and said to be one.
  What is found in a review is looked for in the build's folder (`app.inReview`),
  and once the copy is gone in git, up to the commit it ended at (`Build.Last`).
- An image a reply names is a `part.Spot` too (`IsImage`): `app.addShown` shows those, and gives the code that is left.
- Outside a build, the agent reads files only in the application's folder,
  connected by the user, and only through `--restricted`. Every request goes
  with it.
- The user's skills and `CLAUDE.md` count in the work, and elsewhere only when
  chosen for the project (`Agent.Own`): then without hooks, or running anything.
- Files that tend to hold secrets (`agent.Unread`) are kept from the agent
  and from the Code page alike.
- Apart from a build, which runs with the agent's own modes and the user's
  Claude Code settings (`agent.Begin`), the agent only reads.
- Git is written to only when the user presses for it: a copy to build in, a
  commit, a merge, a push. A failed one leaves all as it was.
- A copy to build in is in `.claude/worktrees/` of the repository, kept from git in
  its `info/exclude`; beside the repository only when committed files build from what
  lies there (`build.placeFor`).
- The app writes two files in the application's folder by itself, the spec and the guard rails,
  and only when the user asks (`codebase.WriteFile`). In a spec that isn't its own it ticks one box, when they
  press for it and have seen the line (`codebase.Tick`). A document made of an idea goes where
  they pick (`codebase.WriteDocument`). Never the user's `CLAUDE.md`.
- What the user wrote goes to the agent on standard input, never in its
  arguments, which others on the computer can read.

## Testing

- Use testify: `assert`, and `require` when a test cannot go on.
- Never call a real AI agent in a test. Use `agent/agenttest`.
- Tests of the app give it a project store of their own (`opened`).

## UI

- Never launch the window or touch the clipboard. The user checks visuals.
- Read pixframe's `GUIDE.md` (its "Pitfalls" too) before UI work.
- Start and a session (`app.calm`) show one thing at a time. Anything else that
  can be done goes under More, not on the screen.
- Several pieces of work go on at once (`app.working`): find one with `app.at(id)`,
  or by what it asked with `app.askedBy`. Only one may be in the app's own folder.
- What a session shows follows from `app.stage`, and the spec there from
  `app.specStage`; keep no other state of them.
- What is new on a screen is told by its name (`news.came`): give anything new
  that is shown one. Tests run with `app.still`, but for those of movement.
- Tests of the window keep all they draw in memory: run the whole suite in small
  groups, a few at a time, as `scripts/test.sh` does.
- Text to read is `app.readable` or `app.markdown`, which can be selected where the
  scroll was given to `app.selects`. `app.wrapped` is for labels.
- A dialog is made in `app.inDialog`, for its own size. `app.kit` is then the
  dialogs'; keep the kit in a closure that outlives that.
- Names are in `app.strong`, titles in `app.large`, details in `app.small`.
- Gaps are 0, 4, 8, 12, 20 or 32 (a test keeps them).
- What a guide says of a spec is Claude's; the words it is from (`guide.Passage`) are cut from the spec by the app.
  What a check found counts only when the app finds the lines (`Check.Prove`).
- Theme colours in rounded images are read when made: a theme switch makes
  the cards, strip and buttons again.

## Git

- The main branch is `master`.
- Commit only when the user asks. Push only when asked.
- One-line summary, short body.

## Living specs

- Every new feature gets a spec of its own in `docs/<topic>/spec.md`, with its own
  phases, open questions and revision history. `docs/norocks/spec.md` keeps the app as a
  whole and its phases up to 43: nothing new is added there. Confirm each phase
  before starting it. After a phase: update the spec, report, and wait for
  the user to confirm. Then commit. One phase is one commit.
- Reports use short labelled bullets: what changed, what differed from the
  plan, what to verify.
