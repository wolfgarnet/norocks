# Kits

Status: approved on 2027-01-02. Phases 1 to 3 are built.

## Goal
Some projects can make new things without new code: a board game, a level, a tower, a report. One should be able to
design such a thing here, knowing what the project can already do, have it made, and find out whether it became what
was meant. norocks is to know nothing of games or reports: the project says what it can make, and by what.

**A kit** is what it takes to make one kind of thing in this project: what to go by, where it goes, and how it is
tried. It points to what the project has, and holds no copy of it.

## Non-goals
- No knowledge of board games, or any other kind of thing, in norocks. What is special is in the kit.
- No editor for what is made, and no play in norocks. The project has its own programs for that.
- No judging of whether something is fun or good. That is the user's, after trying it.
- No changes to the application's code through a kit. That is a piece of work of its own, as today.
- No sharing of kits between projects.

## What there is today
- **An idea** (`idea.go`, `question/idea.go`) has ways on, what is agreed on, open and ruled out, and paths that are compared. It can
  become a spec, a piece of work or a document (`outcome.go`).
- **Guard rails** (`rail/`) are suggested by Claude and taken by the user. Files that are "Hands off" are held back in the work.
- **Places in files** (`part.Spot`) are found by the app, and said to be gone when they are. Images too.
- **Flow charts, figures and sketches** are drawn beside what is said.
- **Outside a build Claude only reads,** and norocks itself runs no command of the project's.

## What projects have
Looked at in pixelmaster, the first project this is for:

| | Board game | Tower defence |
|---|---|---|
| Guide | `docs/configuring-board-games.md`, 1786 lines | `docs/configuring-tower-defence.md`, over 3400 |
| One thing is | one folder, with `game.json` and what it names | several files, each pointing at the next |
| Examples | five games | the levels that ship |
| To begin from | five templates of the editor | none known yet |
| Check | `boardgame check` | `validate`, which checks all assets |
| Measure | `boardgame simulate` | not looked into |
| Open | `tabletop`, `boardeditor` | the game and its editor |

- **`simulate`** plays games with computer players and says how long they took, who won, and what went wrong: rules that
  failed, dead ends and games that were given up. It says so as text, and fails when a rule did or there was a dead end.
- **Its own guide warns** that what random players win says little about how hard a game is. Whether one seat wins more than
  another says more, from a few hundred games on.
- **Tower defence** is the second kit, to see that nothing here is made for board games only.

## How it works

### The kit
```
 Board game                          made without new code

 Go by      docs/configuring-board-games.md
 Examples   pig · lastcard · salvage · longhaul · monastery
 Lives in   assets/boardgames/<name>/, beginning with game.json
 Begin from cards · dice · board · dungeon

 Check      go run ./cmd/boardgame check <file>          Allowed
 Measure    go run ./cmd/boardgame simulate <file>       Allow…
 Open       go run ./cmd/tabletop <file>                 Allow…

 Settle     aim · a turn · what is scarce · how players meet · the end
 Beyond it  new kinds of rules need work on the engine
```
- **"What can be made here?"** has Claude look for guides, folders with files alike, and commands that try them. It suggests kits, and
  says which files each is from. The user takes, changes or drops them, as with guard rails.
- **Only a name and a guide or one example** are needed. All else can be left out, and a kit without commands helps with the design still.
- **What it names is checked by the app:** a guide or an example that is gone is said to be.
- **Settle** is what a thing of this kind must decide. They are reminders, and never fields that must be filled in.

### Designing with it
- **An idea can be for a kit,** chosen when it begins or later. Claude then reads the guide and the examples nearest to it.
- **Each way on says what it takes:**

| It says | When |
|---|---|
| Shown in an example | an example does it, and the place is shown |
| Said in the guide | the guide says so, and the place is shown |
| Likely | Claude thinks so, and nothing shows it |
| Needs new code | the kit can't do it, as far as Claude can tell |

  The first two count only when the app finds the place. Otherwise it says "Likely". A place shows where Claude has it from, and not that it is right.
- **What needs new code** can be made a piece of work of its own, put aside, or done another way.
- **What is settled** of the kit's reminders is shown beside the idea so far: settled, open, or two things that go against each other.
- **"Walk me through it"** tells one example from begin to end, such as one turn with three players, step by step with a drawing. Where
  the design doesn't say what happens, it stops and asks. Nothing is run: it is Claude's reading of the design, and says so.

### Making it
- **"Make it"** is one more thing an idea can become. The work is as any other: a plan, a copy to build in, a review.
- **It stays in its place:** what it changes outside where the kit says is shown in the review, told from git, and must be
  settled by the user before it is kept.
- **A thing** keeps together the idea, the work, what it promises and what came of trying it. It is listed under its kit, and so are
  those that were there before.

### Trying it
- **Check, Measure and Open** are buttons on a thing. norocks runs the command, and Claude doesn't.
- **A promise** is something the user wants to hold, in their words: "about 12 rounds", "going first is no advantage", "tense at the end".

```
 About 12 rounds                    Holds        median 11, of 200 games
 Going first is no advantage        Doesn't      seat 1 won 61 of 100
 Tense at the end                   Yours to say after playing
```
- **Whether it holds** is Claude's reading of what the command said. The line it is from is shown, and counts only when the
  app finds it there. What no command tells is a question to the user.
- **When the files have changed since,** the result says that it is from before.
- **Notes from playing** are written on the thing. Claude says which rules are likely behind one, and suggests one change at a time.
- **Variants** are two versions tried with the same promises, side by side. One is kept.

## Design notes
- **A package without UI,** `kit/`: kits, suggested and taken, things and their promises. Kept in the project's file.
- **Running a command** is new, and runs the project's own code with all the user may do. So:
  - The user allows each as it is written, and again when it is changed. One that Claude suggested is never allowed by itself.
  - It is a program and its arguments, and not run through a shell. Only the path of the thing varies, and it must be in the folder.
  - It is run only when pressed for, in the connected folder or the copy the work was done in, and it says which.
  - It can be stopped with all it started, and has a limit of time and of how much it may say. What it says is kept on this computer,
    and goes to Claude only to be read against the promises.
  - After work that changed more than the thing, it says so before running: the command may then run code that nobody has read.
- **What a command says** isn't read by the app, as each project says it in its own way. It tells only whether it failed, and finds lines in it.
- **Long guides:** Claude is given the path and reads what it needs. The guide isn't sent along.
- **What Claude can't know:** guides say what is possible and seldom what isn't. So "Likely" is said often, and only a check that passes shows
  that something can be made.
- **Simulated players** aren't people, and a kit can have a note on what its numbers don't tell. Claude is given it with them.

## Phases
- [x] **Phase 1: The kit.** Suggested from the repository, taken, changed and dropped, on a page under More. Its places are checked.
- [x] **Phase 2: Designing with it.** An idea for a kit, with what each way on takes and what is settled.
- [x] **Phase 3: Walk me through it.** An example told step by step, and the gaps it finds as questions.
- [ ] **Phase 4: Making it.** From an idea to a thing in its place, and the list of things under a kit.
- [ ] **Phase 5: Trying it.** Commands allowed and run: Check, Measure and Open.
- [ ] **Phase 6: Promises.** What is to hold, read against what was measured, with the line that shows it.
- [ ] **Phase 7: Going on.** Notes from playing, and variants side by side.
- [ ] **Tried** by making one real board game, and on one kit that is no game.

### Phase 1, as built
In `kit/`, `making.go` and `prompt/kit.go`.
- **"What can be made here"** is a page under More, when the project has its code connected. "Find what can be made" has Claude look, and
  a kit can be written by hand too.
- **What isn't there isn't suggested:** the app looks for each guide, example and folder Claude names, and leaves out those it doesn't
  find. A kit with no guide and no example left isn't shown.
- **What is gone later** is said to be, on the kit. What is there opens on the Code page.
- **Changed in two forms:** what it is, and its places and commands. Taking, changing, turning down and removing can be undone.
- **Turned down** is remembered by its name, and Claude is told to leave it out under others too.
- **Commands** are only shown. They can be written with `<file>`, `<folder>` and `<name>` for what differs. Whether one works isn't known
  before phase 5, as nothing is run.
- The project's file is version 47.
- Not tried with the real Claude.

### Phase 2, as built
In `designing.go`, `question/facet.go`, `part/quote.go` and `prompt/kit.go`.
- **"Design one…"** on a kit begins an idea for it. An idea there is can get a kit, another one or none at any time, from the list beside it.
- **What it takes** is on each way on that says how the thing works. "Where…" shows the place on the Code page.
- **Shown and said are put to the test:** the words must be in the file, and the file must be the kit's. A guide counts as said, and an example
  or a template as shown, whatever Claude called it. All else is likely. That the place says what Claude takes it to say isn't tested.
- **To settle** is beside the idea, with how many are settled. It follows from what the user agreed on, and never from what Claude thinks.
  Claude says which of them a way on is about, and the user can put that right with "It settles".
- **Against each other:** marked when something agreed on was said to go against something else. This is Claude's reading.
- **Needs new code:** Claude can be asked for another way without it, or the code be asked for as work of its own. "No" puts it aside.
- **Changed words** lose what was said of what they take.
- The project's file is version 48. Not tried with the real Claude.

### Phase 3, as built
In `walking.go`, `question/walk.go` and `prompt/walk.go`.
- **"Walk me through it"** asks which example, which can be left empty. It is beside an idea that has a kit, and under "Think with me ▼" for every
  idea, as nothing in it is about kits.
- **Each step says what it rests on:** something agreed on, something the user wrote, the steps before, or nothing, as Claude filled it in. The first two
  are tested by the app: what isn't agreed on or written is said not to be. It follows what the user makes of things afterwards.
- **What was filled in** is told as a rule, and "Agree to this" makes it part of the idea.
- **Where it stops** is a question to answer. Claude gives answers to pick from, and the app puts the question when Claude didn't.
- **"Walk on"** tells the same example with what was answered since, and is "Walk again" when it got to its end.
- **A drawing** is a figure as elsewhere, when Claude finds that it shows more than the steps.
- **Not tested by the app:** whether a step that is to follow from those before does, and whether the sums are right.
- The project's file is version 49. Not tried with the real Claude.

After phase 3 it is worth stopping to see whether ideas are better with a kit than without. If not, the rest isn't worth building.

## Settled
1. **Where is a kit kept?** In norocks. Writing it to the repository, as guard rails can be, comes later if it proves useful.
2. **What is it called?** "Kit", and the page "What can be made here". Other words: workshop, recipe.
3. **Is a design an idea or something of its own?** An idea with a kit, so that paths, marks and what it becomes work as they do.
4. **Must the work stay in its place?** It is asked about in the review, and not refused during the work: a game may need a sound
   in a folder that is shared.
5. **Who runs the commands?** norocks, when pressed for. Claude can only suggest it.

## Revision history
- 2027-01-02: first draft, approved with what it proposed.
- 2027-01-02: phase 1 built.
- 2027-01-02: phase 2 built.
- 2027-01-02: phase 3 built.
