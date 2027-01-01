# Components

Status: approved on 2027-01-01. All six phases are built, and are to be tried on real projects.

## Goal
One should understand how an application is made without reading its code: what it consists of, what each
part does, and how they work together. It begins with a few large components. The user goes down into the one
they want to know more of, and only then is it looked at closer and divided into its own parts.

## Non-goals
- No full account of the code, made at once. What nobody opens is not looked at closer.
- No judgement of the code, and no suggestions to change it. That can be asked for in a conversation.
- Nothing is written in the application's folder.

## What there is today
- **A spec, explained** (`guide/`, `guides.go`): a whole, a card for each thing in it, four levels from very simple
  to technical, questions, drawings, and a list that is searched. A card's words are cut from the spec by the app.
- **Code that is named** is found by its text (`part.Spot`), and shown on the Code page place by place.
- **Flow charts** of 3 to 12 steps are laid out and drawn (`chart.go`), and the paths of an idea as a map (`map.go`).
- The Code page lists files and answers questions about what is picked, but doesn't say what the application consists of.

## How it works

### The whole
```
 What it is made of                                      norocks

 A desktop app in which one steers an agent that builds.

   [Talking with the user] ──> [Asking Claude] ──> [Building]
             │                                         │
             └───────────> [Keeping projects] <────────┘

 Talking with the user     What is asked, answered and decided
 Asking Claude             Sends what is asked, and reads the reply
 Building                  The work, in a copy of its own
 Keeping projects          What is saved, and where

 In no component: 6 files
```
- **Three to eight components,** the largest there are, named by what they do and not by their folder.
- **Claude finds them** when the user presses for it: it reads in the connected folder, and only there.
- **Files in no component** are counted by the app, and can be listed.

### Going down
```
 The whole  ›  Building  ›  Keeping it

 Commits the work, merges it and pushes it, each when pressed for.
 [flow chart: accepted → commit → merge → push]

 Simpler   More technical   Show it ▼   Ask…   Its code
 Look inside                   Discuss or change this…
```
- **Look inside** divides the component on show into its parts, by looking at its files only. Each part is a component like any
  other, and can be looked inside in turn.
- **Only what is chosen** is divided, and one step at a time. What was found is kept, so going back and forth costs nothing.
- **It ends by itself:** Claude says when something has no parts worth telling apart, and why. Then its code is what is left to
  show. A component of one short file is never divided.
- **The way down** stands on top, and each place on it can be pressed.
- **More detail the further down:** the whole is told without a technical word. Each component can still be told at
  any of the four levels.

### Flow charts
Each component begins with a picture, before the words. There are two kinds:
- **What it consists of:** its parts, and which use which. Pressing a part goes to it. Drawn once it was looked inside.
- **What happens in it:** a flow chart from what sets it off to what comes of it, as when one presses Save. There from the start.

### What the user decides
- **Rename, join, split off or remove** a component, and move a file to another. It can be undone.
- **What the user changed stays** when Claude looks again. What it would rather have is suggested, and the user's to take.

### When the code changes
- A component knows its files as they were. When one of them changes it says "Changed since this was explained", and can be
  looked at again by itself. New files are shown as in no component until they are placed.
- Nothing is looked at again without being asked for.

## Design notes
- **A tree of its own,** in a package without UI as `guide/` is: a component has a name, a line, its files, its parts, what it uses, and what was
  told. What can be told of a card (levels, pictures, questions) is shared with `guide` and not copied.
- **Files are the ground.** A part has files of the component it is in, or named places in them where files are too
  large. The app checks that they exist and that the parts stay within; what doesn't is left out.
- **A use between two components** names a line of code, which the app finds. One that isn't found isn't drawn. That shows
  that the line is there, not that it was read right.
- **Claude gets the list of files** with their sizes, and reads what it needs, through `--restricted` as all else. Files in
  `agent.Unread` are neither read nor listed.
- **Shown as the explained specs are,** in a window over the window, if that can be shared without the one getting in the way
  of the other.

## Phases
- [x] **Phase 1: The whole.** Finding the large components, the overview, and a card for each: told at four levels, with a
  flow chart of what happens in it, asked about, and its code shown.
- [ ] **Tried** on norocks and on one other project.
- [x] **Phase 2: Going down.** Look inside, as far as there are parts, with the way down on top.
- [x] **Phase 3: The map.** What uses what, backed by code, drawn at each step down and pressed to go there.
- [x] **Phase 4: Yours to change.** Rename, join, split off, remove and move, kept when Claude looks again.
- [x] **Phase 5: As the code changes.** What changed since, looked at again by itself, and files that are new.
- [x] **Phase 6: Used elsewhere.** In the one search, as the subject of a session, and which components a build touched.

### Phase 1, as built
In `components.go`, `component/` and `prompt/components.go`. What it shares with the explained specs is in `errands.go` and
`guide/explained.go`.
- **Opened** from the Code page and under More on Start. Nothing is asked before "Find the components" is pressed.
- **A file has one home:** the component that names it, or else the one that names the nearest folder it is in. So a new file in such
  a folder belongs there by itself. One named for two stays with the first, and a component with no files that are there is left out.
- **Many files:** up to 2,500 are named to Claude with their sizes. Of more, it gets the folders and how much is in each.
- **Told once one stays at it,** as the cards of a spec are. The flow chart and the code to begin at come along the first time, and
  stay the same at each level. Code that isn't there word for word is left out.
- **Show it** has no "In the code", as its code is there already. From the code one goes back to the component.
- **Discuss or change this…** begins a session with the component's files named. Nothing is planned or changed unless asked for.
- **Look again** finds them anew. What was told is kept for those that come back with the same name and the same places.
- **Of another folder:** when the project is connected to other code, what was found before isn't shown.
- **Not in the demo,** which has no code.
- The project's file is version 40.

### Phase 2, as built
- **Look inside** is on a component of more than 6 kB of code that is more than one thing in a file. It asks for 2 to 8 parts out of
  the component's own files. What was found is kept in the project.
- **Within a file:** where a file holds several parts, each names the functions or types it has (`store/disk.go#Load`). The app looks for the
  name in the file, and leaves out what isn't there. Such a file counts for each of its parts.
- **It ends** where Claude finds one thing only, and says what it is, or with what is too small to divide.
- **A part is a component** in all: told, drawn, asked about, talked about, and looked inside in turn.
- **Told closer further down:** a part begins one level more technical than what it is in, up to "With more detail". Where the user is at
  "Technical", so are the parts.
- **The way down** is over the name. The list at the left unfolds only what one is in. Next and Back go among the parts beside each other, and
  Back from the first goes up.
- **Files of it in no part** are named under the parts.
- **Look inside again** finds the parts anew and keeps those that come back the same, as Look again does for the whole with all that is inside.
- The project's file is version 41.

### Phase 3, as built
In `joins.go` and `component/uses.go`.
- **Looked at by itself** once one stays at the whole, or at a component that was looked inside, and kept until its parts are others.
- **An arrow** leads from the one that uses to the one that is used. Only those that matter for understanding are asked for, 12 at most.
  Pressing a component goes to it.
- **Backed by code:** each has a line in a file of the one that uses, which the app finds. One without isn't drawn, and it says how many
  there were. "Show it in the code" goes through the lines behind the arrows, with what each is for.
- **On a component** it says what it uses and what uses it, of those beside it.
- **Joined with none** are named under the map, and not drawn.
- **Where there is no room** for the map it is a list that says where each leads, as with the other charts.
- The project's file is version 42.

### Phase 4, as built
In `changing.go` and `component/change.go`.
- **Change,** on each component and part: rename it, join it with one beside it, take it out of what it is in, or remove it.
- **Joining** makes a new component with the two as its parts, so that nothing told of them is lost.
- **Files:** pressing one in a list opens it, moves it to another component or part, or makes a component of it. A component keeps at
  least one file: the last is not moved away.
- **Undo** is at the foot, and Ctrl+Z; Ctrl+Y does it again. It is of this window alone, and is gone once another project is opened.
  What was told since stays.
- **When Claude looks again** it is told how the user has it. Where they only named things, the names stay as long as the files are the
  same. Otherwise what differs is suggested, as a whole, with what is new in it: "Take this" or "Keep mine".
- **The map** follows a new name, and two that were joined. What was taken out has its uses looked at anew. A use that was shown by a file that
  moved is gone.
- The project's file is version 43.

### Phase 5, as built
In `following.go` and `component/follow.go`.
- **Looked for when the window opens,** in the background: each file of a component that was told is compared with what it was, by its text.
  Writing it again with the same text, or changing branches and back, is no change. Claude is asked nothing for it.
- **A component says** which files changed, are new or are gone, and the list marks it. "Look at it again" tells this one anew, with its flow chart
  and its code. What was told stays until that has come, and what was asked stays after. "What is here still fits" takes it as it is.
- **The whole says** how many were explained before the code changed, and lists files that are new and in no component, to be placed
  or left out. A new file in a folder that belongs to a component counts as new in that.
- **Arrows** whose line is gone are counted, and can be looked at again.
- **A part of a large file** is told of a change anywhere in that file, also when it is in another part.
- **What was told before this phase** isn't followed until it is told anew: "Explain it anew", under Change.
- The project's file is version 44.

### Phase 6, as built
In `touching.go`.
- **In the one search** components and their parts are a kind of their own, found by their names, by what was told and by what was asked.
- **A session about a component** is one begun with "Discuss or change this…". The list at its right leads to the component, and the component
  names the latest four sessions about it. Each component has a number of its own for that, so a new name or a move doesn't part them.
- **What a build changed** is told by its components, in the window of what changed and where the session shows what came of the work: the most
  first, with the parts inside on hovering. Files that are new go by the folder they are in. Nothing is asked of Claude for it.
- **Sessions from before this phase** aren't tied to their component.
- The project's file is version 45.

## Settled
As proposed, on 2027-01-01: it is opened from the Code page and under More; a file has one home; and a flow chart is made when its
component is opened.

## Open questions
- **Is the division good enough on large projects?** Not known. Phase 1 is to show it.

## Revision history
- 2027-01-01: first draft, approved.
- 2027-01-01: phase 1 built.
- 2027-01-01: phase 2 built, before the trial.
- 2027-01-01: phase 3 built, before the trial.
- 2027-01-01: the map seen by the user, and stays where it is. Phase 4 built.
- 2027-01-01: phase 5 built.
- 2027-01-01: phase 6 built.
