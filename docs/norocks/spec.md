# No Rocks: Living Spec

Status: **version 1 built; version 2 built, but for phases 22 (B and C), 30 and 32; the guard rails to be tried**. Phases
wait for confirmation.

## Goal
A calm, delightful desktop app on top of Claude Code, in which a product manager
steers an AI agent through building an application: by asking and asking for
things in their own words, and, for what is large, through a spec and its
implementation, one iteration at a time.

The agent's replies are never a wall of text. Each is cut into parts, and
each part can be answered, questioned, changed or dropped on its own.

**The rule everything follows: the agent proposes, the product manager
decides.** Nothing enters the spec, and no iteration starts, unless the
product manager accepted it. What the agent would otherwise have decided
silently is shown as a decision, with its alternatives.

## Non-goals
- A chat window, or an editor for code.
- Reviewing diffs line by line. The app says what changed and why, and shows the
  lines to who wants to read them; nothing is checked off there. That is a review
  tool's.
- Several people working on one project at once.
- Issue trackers, estimates and time plans.

## How it works

### The three screens
Asked for on 2026-12-29, as the window had too much on it to tell what one is
working on from what are only options.

1. **Start:** a few quick questions, one box, "What do you want to do?", and under
   it what can be continued, those that need the user first.
2. **Working:** what was asked, one line on what the agent is doing, and Stop.
3. **Response:** whatever it came to. An answer is text to read. What the agent
   must know is asked one thing at a time. What it will do is a short list to say
   yes to. What it did is a summary, to keep, change or look into.

Everything else is under "More". The sections below are about the spec, and
what lies behind these screens.

### 1. Describe
A large text field: what the app is, who it is for, what it must do. Send.

### 2. The reply, in parts
The agent answers with typed parts, each shown as a card in its kind's
colour, with the kind's name so colour is never the only sign:

| Kind | What it is | Settled by |
|---|---|---|
| Question | Something the agent needs to know, with suggested answers when it has any | An answer, or "you propose" (which returns a decision) |
| Decision | A choice the agent wants to make: what, why, the alternatives, what it affects | Accept, pick an alternative, or object |
| Requirement | A statement for the spec | Accept, edit, or drop |
| Risk | Something that may go wrong or contradicts another part | Accept as known, or ask for a change |
| Note | Context; needs nothing | Nothing |

### 3. Actions on a part
- **Built in:** accept, edit by hand, answer or object, drop, divide into
  smaller parts, and a prompt of one's own for that part alone.
- **Configurable:** named prompts, as "Explain in depth", "Explain in simple
  terms", "Give me alternatives", "What happens if we skip this?". Each has
  a name, a prompt, the kinds it applies to and optionally a key. They are
  edited in the app.
- **An explanation changes nothing:** it opens in a thread under its part.
  An action that would change a part shows the new version beside the old
  one, to accept or refuse.
- Actions can be gathered on several parts and sent as one round, so the
  agent sees the answers together.

### 4. The spec
Beside the parts, the spec grows from what was accepted, as a rendered
document. Each round adds to it; every part keeps its history. A dropped
part is remembered and sent as "ruled out", so it isn't proposed again.

The spec can be marked ready when no question or decision is open. Going
ahead anyway is possible, and records what was left open.

### 5. Iterations
The agent proposes the iterations as parts, with the same actions: divide,
drop, reorder, explain. Each iteration then goes through:

1. **Plan:** what will be done, and the decisions it needs. The agent can
   only read. It goes on when every decision is settled.
2. **Build:** the agent works. Meeting a choice the plan didn't settle, it
   stops and asks; the answer continues the run.
3. **Report:** as parts: what was built, what differs from the plan, the
   decisions taken, what to check. Accept, or object and send it back.
4. **Spec updated,** and the next iteration begins at its plan.

### 6. The decision log
Every decision in one table: what, who proposed it, the alternatives, what
was chosen, when, in which iteration. Reopening one shows the parts that
rest on it.

### 7. Quick questions
Asked for on 2026-12-28. A template is a question asked often, as
"Explain error":

- **What it has:** a title; what its input box asks for ("Paste the error");
  instructions for the agent, on what to look up (the code the error names,
  who calls it) and how to present the answer; follow-ups; whether it is
  starred; and whether it is about a part, and of which kinds, or stands alone.
- **Where it is:** all in a menu, the starred ones as small buttons at the
  top. Each opens an input box.
- **The answer** comes in parts, as every reply. Under it are the follow-ups,
  as "How severe is it?", "How is it solved?", "What does it affect?", "How
  hard is it to fix?": the template's own, and any the agent suggests.
- The Explain list on a part is the same thing: templates about a part.

### 8. Conversations
Asked for on 2026-12-28. Any part of any answer can be discussed on
its own, in a window over the page: the part on top, the messages under it as
bubbles, the user's at the right and the agent's at the left, and a box to
write in. The card shows the last thing said and how many messages there
are.

It can end with a conclusion, written by the agent from what was said and
edited by the user, which goes back in one of two ways:
- **into the part,** as a change proposed, old beside new;
- **under the part,** as an answer of its own.

Closed without one, the conversation is kept and changes nothing.

### 9. What next
Asked for on 2026-12-28. Whenever an answer is shown or changed,
the ways to go on are buttons at the bottom:

- **Accept what is presented:** says what it will accept before it does, and
  can be undone. It never answers an open question.
- **Recap:** what is agreed, and what is still needed.
- **Commit** and **Push,** once work has been done, so they come with phase
  10. The app runs git, not the
  agent. Commit shows the files and a message to edit; push is a step of its
  own and says where to.

### 10. The code
Asked for on 2026-12-28. A project is connected to the code of its
application: an existing one's folder, or for a new one an empty folder it
will be built in. The agent reads it for everything it is asked, so it doesn't
ask what the code answers, and says when what is wanted is there already or
goes against how the application is built. It changes nothing before a build.

### 11. The code browser
Asked for on 2026-12-28. A page with the project's files as a tree,
and the file picked beside it, coloured and to be searched. On a file, a type,
a function or marked lines:

- **Ask:** the user's own question, or a template about code. The answer comes
  in sections on the answers page, with a link back to the lines.
- **Refactor** and **optimize:** the agent proposes what to change and why, as
  decisions to settle. Accepted, they are built as an iteration: nothing is
  changed from the browser.
- **Make a spec from it:** what the code does today, as requirements to
  accept, so an application with no spec gets one.

The code also explains: a step, a decision or an answer can name places in it,
which are shown there one after another, each with what the agent says of it.

The code view, the colouring and finding the unit around a line are
pixframe's, as any app could use them.

### 12. What goes along
Asked for on 2026-12-28. Before a question is sent, the box shows what the
agent is given to go by, and the product manager changes it:

- **What it is told anyway,** the description, the spec and the code, each to
  be left out where the question can stand without it.
- **What is added:** a document, code picked in the browser, an earlier answer,
  the text on the clipboard.
- **The whole prompt** can be read before it is sent.
- **Documents of the project** go with everything asked, rounds and
  conversations too, and can be left out of a single question.
- **What the app picks** by itself, among the application's documents and the
  earlier answers: shown as picked, on, and left out with a click. Nothing
  picked is sent unseen.

## The limit of the rule
An instruction can't guarantee that an agent reports every choice it makes.
The app therefore does what can be enforced, and checks the rest:

- **Enforced:** planning and spec work run with reading tools only; a build
  can't start with open decisions; only accepted parts enter the spec.
- **Asked for:** stopping at an unsettled choice during a build.
- **Checked:** after a build, a second, separate run reads the diff against
  the spec and the log, and lists choices nobody approved as decisions to
  settle.

## Design notes

### Shape
```
main package   the window: a file a page, as the views below
agent/         running an agent's command line; its events; read-only and
               building profiles
part/          kinds, states, history, dividing: no UI
project/       a project: its parts, rounds, iterations, log; on disk
prompt/        what is sent: the spec, what is open, what is ruled out,
               the action; the configurable actions
```
Only the main package knows the UI, so the rest is tested without a display.

### Window
```
┌ Project  Part  Agent  View ─────────────────────────────────────────┐
│ ● Describe ── ◐ Specify ── ○ 1 Sign in ── ○ 2 Invoices ── ○ 3 …      │
├────────────────────────────────────┬────────────────────────────────┤
│ ▌QUESTION                    open  │ # Invoice app                  │
│ ▌Who may approve an invoice?       │ ## Users                       │
│ ▌( Owner ) ( Any admin ) ( … )     │ ## Requirements                │
│ ▌Answer  Explain ▾  Divide  Drop   │ - Invoices can be …            │
│ ▌DECISION                    open  │                                │
│ ▌Store amounts as integers         │                                │
│ ▌Accept  Alternatives  Object      │                                │
├────────────────────────────────────┴────────────────────────────────┤
│ 3 questions · 2 decisions open · 11 settled          [Send round]    │
└─────────────────────────────────────────────────────────────────────┘
```

### pixframe
- Has already: window, menus, command line, status, forms, cards, chips,
  Markdown documents, the text editor, tables (the log), history, themes,
  blocks that can be cancelled.
- Probably missing, to be asked for there: a card with a coloured edge and a
  row of actions, and a strip of steps. Each is worked around behind one
  function until the framework has it.
- One table per window takes the keys, so the log is a page of its own.

### The agent
- Runs through its command line, as the user is signed in to it: prompt on
  standard input, a stream of JSON back, one run at a time, cancellable.
  Claude first; the profile is an interface so others can follow.
- **Parts come as structured output:** the reply is asked for against a JSON
  schema (`--json-schema`). A reply that doesn't fit is split by its Markdown
  headings into notes, so no text is ever lost.
- **The project is the truth, not the agent's session:** each round sends the
  spec, what is open and what is ruled out. Edits by hand count at once, an
  old session can't bring back what was dropped, and the agent can be
  switched midway. The cost is longer prompts.
- Checked in phase 2 with Claude Code 2.1.358: structured output, streaming
  and a run with no session kept work together.

### Storage
- `docs/<topic>/spec.md` in the target repository: the readable result, for
  agents and people.
- The working state (parts, threads, rounds, log) as JSON in the user's data
  folder, written whole or not at all. Never lost by closing the app.

## Phases
- [x] **Phase 1: The window.** Module, theme, the describe page, cards of all
  kinds with their actions, the spec beside them, on a made-up reply. No
  agent. For judging look and feel before anything rests on it.
- [x] **Phase 2: The first round.** Projects on disk, the agent run, a real
  description turned into real parts; cancel; failures shown.
- [x] **Phase 3: Iterating.** All built-in actions, threads, old beside new,
  gathered rounds, ruled-out parts, undo.
- [x] **Phase 4: Quick questions.** Templates edited in the app, for a part or
  on their own; the starred ones as buttons; the input box; the answer in
  parts, with its follow-ups. The project's folder, which the agent may read.
- [x] **Phase 5: Conversations, and the code.** A part discussed in a window of
  its own, and its conclusion taken back. The project connected to its code,
  which the agent reads for everything it is asked.
- [x] **Phase 6: Code browser.** The code beside what can be asked about it, by
  file, type and function; what is wanted changed goes to the spec.
- [x] **Phase 7: What goes along, and what next.** Before a question goes, what
  goes with it is seen and chosen. The buttons under every answer: accept
  what is presented, recap, and the template's own.
- [x] **Phase 8: The spec ready.** Written to the repository, the check for
  open parts, the decision log.
- [x] **Phase 9: Iterations planned.** The agent proposes them; each is
  planned and its decisions settled. Still read-only.
- [x] **Phase 10: Iterations built.** A settled plan is built in the mode chosen,
  manual, accepting edits or auto, and stops to ask.
- [x] **Phase 11: The work reviewed.** The report, the changes in the code, the
  check for decisions no one approved; accepted or sent back.
- [x] **Phase 12: The work kept.** Commit, merge and push, each when asked; the
  spec updated, the next iteration begun.

Phases 1 to 8 are a complete tool for writing specs.

**Version 2** makes this a window on the agent for a product manager, not first
of all a tool for writing specs. One thing at a time is on the screen; what can
be done besides is out of sight until asked for. A spec is one of the things one
can work on.

- [x] **Phase 13: Links.** The agent says how cards relate, with a reason; cards
  show it both ways; the user follows, adds and removes. Projects there already
  get their links found.
- [x] **Phase 14: Three screens.** Start, working, response. Anything can be asked
  or asked for in the user's own words, and be planned, done, checked and kept
  without a spec.
- [x] **Phase 15: Several at once.** More than one piece of work under way in a
  project, each in its copy.
- [x] **Phase 16: The spec in the same way.** Its cards one at a time as the
  other questions are; the page with all of them for those who want it. What is
  asked for, and the app itself, is agreed on in a few words first.
- [x] **Phase 17: What Claude goes by.** A quiet list at the right of the calm
  screens: what it is given, and what it looked at by itself.
- [x] **Phase 18: The look.** Colour, type, spacing and icons, everywhere, and
  pages and dialogs that zoom.
- [x] **Phase 19: The cards in the conversation.** Where they came up, as they
  stand now, and listed at the right.
- [x] **Phase 20: Small movements.** What is new comes in, dots beat, and what was settled
  lights up.
- [x] **Phase 21: A plan as a picture.** The way to the goal, or a poster of it all.
- [ ] **Phase 22: Fewer questions, and told when needed.** Part A is built, with phase 27.
  B and C are proposed below.
- [x] **Phase 23: Figures.** Charts and pictograms with a choice, a risk or an
  explanation, where they say more than words. Built before phase 22.
- [x] **Phase 24: Your skills in answers too.** A setting, off from the start.
- [x] **Phase 25: Guard rails, said.** Built before phase 22. What the project
  is, isn't, always does and leaves alone, and what a session is about.
- [x] **Phase 26: Guard rails, noticed.** Plans and finished work compared with them.
- [x] **Phase 27: Guard rails, stopped.** Files and commands asked about or refused.
- [x] **Phase 28: Code in the explanation.** Snippets of the code there is, and examples of
  what would be, beside the words. Built before 26, as 29 and 31 were; 30 and 32 are proposed below.
- [x] **Phase 29: What happened, explained.** Notes on the changed lines in "What changed".
- [ ] **Phase 30: What would change.** A plan's suggestions as one change, over all files.
- [x] **Phase 31: Kept after the merge.** "What changed" for work whose copy is gone.
- [ ] **Phase 32: By step of the plan.** Changes sorted under the steps they belong to.
- [x] **Phase 33: Copy, select, discard.** Asked for on 2026-12-31.
- [x] **Phase 34: An idea, explored.** Below. 35 to 37 are proposed there. Before phase 22 B and C.
- [x] **Phase 35: What it becomes.** A spec, a piece of work or a document.
- [x] **Phase 36: Paths.** An idea that branches and joins, and its map.
- [x] **Phase 37: Seen another way.** Summaries, sketches and code of an idea.
- [x] **Phase 38: A partner to think with.** Claude talks an idea through, and argues; ideas have a place apart.
- [x] **Phase 39: The work as a picture.** Start shows what Claude does, a lane for each piece of work.
- [x] **Phase 40: A spec, explained.** A page over the window that takes one through a spec, a card at a time.
- [x] **Phase 41: What is really done.** A card checked against the code, and what changed in the spec since. Both before the rest of
  phase 22.
- [x] **Phase 42: Unfinished specs, found.** Which specs were begun and not finished, and where they stopped.
- [x] **Phase 43: Gone on with.** A step of such a spec as a piece of work, and ticked off once it is accepted.
- [ ] **After the guard rails:** a control center for a project, with its skills and what
  else belongs to it. Only noted.
- [ ] **Later, if missed:** work in several projects at once; sessions started in a terminal; what a change to a card
  would touch; the map of cards; a guided start.

### Phase 1, as built
- The made-up replies are in `sample/`: two rounds, one part that divides,
  proposals for the two questions, and a few explanations. Anything else asked
  says that there is no agent yet.
- Built ahead of its phase, as the cards needed it: the rules of settling a
  part (`part/`), threads, gathered rounds and reopening.
- Not in it: saving, undo, and old beside new. Dividing takes effect at once,
  and Reopen takes it back.
- Reopening an edited requirement keeps the edited words; the agent's own are
  gone until undo comes.
- Worked around, to ask pixframe for: a card with a coloured edge (`card.go`),
  text that wraps to its container, and a flow told its width before it is
  laid out (`pieces.go`).

### Phase 2, as built
- **A run stands alone:** no session is kept, the agent has no tools, and safe
  mode keeps the user's hooks, plugins and `CLAUDE.md` out of it. All it knows
  is in the prompt, given on standard input. Tools that read come with the
  target repository.
- **While it runs,** the page shows the parts' titles as they are written.
  Nothing enters the project before the whole reply is there, so cancelling
  or failing changes nothing.
- **On disk:** `$XDG_DATA_HOME/norocks/projects/<id>/project.json`,
  else under `~/.local/share`, the user's alone to read. Saved twice a second
  while something changes, on leaving a project and on closing. The project
  last changed opens at the start.
- **Settings:** `settings.json` in the user's config folder: the agent's
  command, model and environment, as `CLAUDE_CONFIG_DIR` for another account.
- **`-demo`** shows the made-up replies, asks no agent and saves nothing.
- **Waiting for phase 3,** and saying so when pressed: sending a round,
  explaining, prompting, dividing and "You propose".
- Not in it: deleting a project.

### Phase 3, as built
- **A round** sends the whole project: the description (and the one before,
  when it changed), every part with its state, what is ruled out, what was
  asked. What changed since the last round is marked. A round that fails or
  is cancelled leaves it all to be sent again.
- **Something asked about one part** runs beside the work, up to four parts at
  once. A round waits for these, and none starts during a round.
- **Explaining can't change anything:** its reply has no place for a change.
  The user's own prompt can bring one, shown old beside new.
- **A change is a proposal,** whether it answers an objection, divides a part
  or alters one already accepted. The part, and the spec, stay as they are
  until it is used; used, it is open, to be settled as any part. Refused, it
  is remembered and the agent is told.
- **"You propose"** gives a decision at once, as it settles nothing by itself.
- **Undo** (Ctrl+Z) covers what the user did since the last round. Replies in
  threads are not undone, and the steps are not kept when the app closes.
- A new version keeps the ones before it in the project's file; the card shows
  the last ("Before: …").
- The project's file is version 2: the app of phase 2 refuses it rather than
  lose what it doesn't know.

### Phase 4, as built
- **A template** has a title, what its box asks for, how the agent should
  answer, follow-ups, a star, and the kinds of part it is about, or none when
  it stands alone. They are the user's, for every project, in `questions.json`
  beside the settings. A file that can't be read is left alone, and changes
  are not saved over it.
- **Where:** a row under the steps has the starred ones (Alt+1 to 9) and the
  rest in a menu. The Explain list on a part is the templates about its kind.
- **The answer** has a page of its own (Ctrl+3) and is not in the spec. Each
  section can be sent there as a part of a chosen kind, open, to be settled as
  any other. This can be done before the first round, which is told of it.
- **Follow-ups** are the template's, then up to three of the agent's.
- **What the agent may read:** nothing, until a folder is chosen for the
  project. Then quick questions, and only those, may read and search in it:
  `--restricted` keeps the tools inside, links out of it included. `.env`
  files and common keys are refused; other secrets are not recognised, and the
  app says that what is read is sent on. The home folder can't be chosen.
- **Up to four things at once,** parts and questions together. What was
  written when there is no room, or with no reply, is kept to ask again.
- The project's file is version 3.

### Phase 5, as built
- **A conversation** is about one card (t, or Discuss…) or one section of an
  answer, and keeps going when its window is closed. The agent answers
  briefly and suggests what the user may want to say next.
- **What is asked on a card** (Explain, Prompt…) is in the same conversation.
- **Write a conclusion…** has the agent write only what the user said or agreed to, and
  what was left open. It is edited beside what the card says now, and then
  changes the card or section, goes under it, or answers the question.
  A changed card is open again. On cards all of it can be undone; a section
  has "Put it back" and "Take it away".
- **A conclusion under a card** follows it into the spec. One under a section
  can be discussed and concluded in its turn.
- **The code:** connected on the Describe page, or in the Project menu, which
  also makes the folder of a new application. This replaces phase 4's rule
  that only quick questions read it; the limits on what is read are the same.
  Everything asked takes longer with code to read: a first round on a very
  small one took 18 seconds.
- The project's file is version 4.

### Phase 6, as built
- **In pixframe:** `syntax` and `syntax/units`, brought from the review tool,
  and `code`, a small view written for this. The tool's own view is tied to
  changes and reviews, so it stayed. See pixframe's `docs/code-view/spec.md`.
- **What is asked about** is picked by clicking. A line stands for the function
  or type it is in; the line alone, the whole file and all of the code are a
  click away. Folders can be asked about too.
- **The questions are templates,** in a third group, "About code". Each says
  what comes of it: an answer, changes to settle, or requirements. So the
  user can change what Refactor asks for, and add their own. They are added
  once to a questions file saved before there were any.
- **What comes back as parts** goes to the board, open. The answers page keeps
  the question, with a section for each part and the way to it. Parts that
  arrive during a round wait for it to end. Follow-ups are answered in words.
- **The way back to the code** finds lines that have moved by their text, kept
  with the question (at most 24 KB). When they are not there as they were, it says so
  and picks none.
- **Files** are those git knows or would; without git, all but hidden folders
  and what others wrote. Links and the files kept from the agent are left
  out, as what is shown can be asked about. At most 20,000 are listed, and
  2 MB of one read.
- Functions and types are listed under Go, TypeScript, JavaScript and CSS
  files. In others a line stands for the indented block around it.
- Tried with the real agent on made-up code: 10 to 12 s each. Asked to refactor
  a function that needed none, it said so and proposed nothing.
- Not in it: searching all files at once, and seeing the code beside an answer.

### Phase 7, as built
- **The box always opens,** also for questions that were asked at once before,
  as Explain: Enter still asks with nothing written.
- **Materials go into the prompt whole,** as the agent reads no files outside
  the application's folder. Only text, so no PDF or Word yet; at most 200 KB
  each and 400 KB together. Files are read when they are sent; one that is
  gone stops the question, and says so. Files that tend to hold secrets are
  refused.
- **Follow-ups** take along what the first question did. "Ask something else"
  shows it again, to change.
- For a question about a part, or one that brings parts, the description and
  the parts always go: the agent would propose again what is there.
- The box for a card's own prompt, Divide, "You propose", conversations and
  rounds show no choice; the project's documents go with them.
- **Accept what is presented** lists the parts first and is one step to undo.
  Questions, changes proposed and what was objected to are left as they are.
  On the Specify page it is what the filter shows.
- **Recap** is worked out by the app, not asked of the agent, so it is at once
  and exact.
- Tried with the real agent: a document's rules were used, and named, in 11 s.
- The project's file is version 6.

### Phase 8, as built
- **A page of its own,** Ready (Ctrl+5), a step between Specify and the
  iterations: the check, the spec in the repository, the decision log.
- **The check** counts what is open of each kind, and changes not sent to the
  agent yet. Going ahead with parts open asks first and lists them; the file
  names them under "Left open".
- **The file** is `docs/<project>/spec.md` in the application's folder unless
  put elsewhere: Markdown, inside the folder only. A file the app didn't
  write, or that was changed since, is replaced only when the user says so.
  It is written when asked, never by itself, and not committed: that comes
  with phase 10.
- **The decision log** holds decisions accepted, changed and ruled out, and
  questions answered: when, instead of what, why, who proposed it. It is in
  the file too, as a table. The iteration comes with phase 9.
- **Reopening** shows the parts that came of a decision, by dividing it or by
  a proposal. Others may rest on it without the app knowing; the next round
  asks the agent what follows.
- **Picking documents** is the app's own work, by the words a question shares
  with them, rare words counting most: no agent, so it is at once and costs
  nothing. At most three, none over 40 KB, from `.md`, `.txt`, `.rst` and
  `.adoc` files. It goes on as the question is written, and can be turned
  off for the project. It picks by words, not meaning.
- **Code asked about brings its uses and its reasons,** asked for on
  2026-12-28, as an explanation is only good with them: the lines elsewhere
  that name it, and what the commits say that made it what it is (not who).
  Both show in the box, on, and can be left out. Uses are found by name, for
  a function or a type; a file or loose lines get the commits only. Documents
  are picked by the code's name and comments when nothing is written.
- **Explain** asks for the uses and the reasons, where each is found, and to
  say so when no reason is written down. A template the user changed is left
  as it is.
- Decisions settled before this phase have no time in the log.
- The project's file is version 7.

### Phase 9, as built
- **Iterations and their plans are parts,** each belonging to the spec, the
  list of iterations or one iteration's plan (`part.Part.Scope`). So they
  are settled, discussed, divided, undone and sent in rounds as the spec's
  parts are. Two kinds came: Iteration and Step.
- **The Iterations page** (Ctrl+6) is the Specify page on other parts, the
  plan as far as it is settled beside them. An iteration is moved earlier or
  later, and planned once it is accepted.
- **Rounds are apart:** what is settled in a plan waits for the plan's own
  round. A change to something elsewhere, as the spec, is proposed there.
  With nothing changed, a round asks whether it still fits the spec.
- **A plan is settled** when a step is accepted, nothing is open, and the
  agent has answered what was settled last.
- Going on with the spec partly open is possible, and said.
- **In the spec's file:** the accepted iterations with their steps, and in the
  decision log where each decision was made. What is open in a plan isn't
  counted against the spec.
- **A right click on a card,** in the spec, a plan or an answer, asked for on
  2026-12-28: messages to begin a conversation with, as "Explain it more
  simply", the user's own questions about a part, and what the card's buttons
  do. The messages it always has are fixed; the rest are the templates.
- **Folders come first** in the code browser, asked for then too.
- Not in it: building, so a settled plan leads nowhere yet.
- The project's file is version 8.

### Phases 10 to 12, as agreed
The app is a window on Claude Code, or on the agent the user
has, and not a second set of rules beside it: what the agent may do in a build
is what its own modes and settings say.

**The modes are the agent's own**
- **Manual:** it asks before it changes a file or runs a command. The question
  shows as a card, with the change or the exact command: allow, always allow
  this, or say no and why.
- **Accept edits:** files are changed without asking, the rest is asked for.
- **Auto:** Claude Code judges each action itself, and asks or refuses where it
  sees a danger.
- The mode shows by the build at all times and is chosen there. A new project
  begins in manual. Skipping all checks isn't offered.
- The user's and the project's Claude Code settings apply as in a terminal:
  what is always allowed or refused, instructions, hooks. The runs that only
  answer and plan stay read-only as they are.
- Another agent brings its own modes: `agent/` says which there are, and the
  window shows those.

**A mode is about actions, not about the product**
- Auto lets the agent work without asking for each step. It doesn't let it
  choose for the product manager. In every mode it is told to ask when the plan
  doesn't settle something, and that question comes as a card and waits.
- Being told isn't being unable: that is what the check below is for, and it
  matters most in auto.

**Where it works**
- Chosen when a build begins: in a git worktree of its own, on a branch named
  by the iteration, or in the application's folder as Claude Code does.
- The worktree begins from the last commit, so what isn't committed is neither
  seen nor lost. The app says when there is such work.
- Stop is always there. What was done stays, to go on from.

**Tried on 2026-12-28,** with Claude Code 2.1.358 on made-up files, answered by
a script in the app's place:
- Its questions reach the app in manual and in auto, and the answer is used.
- In manual, each edit and command waited for a yes, and a no was respected
  with its reason.
- In auto, the same edits and commands ran unasked. One deleted a file that was
  never committed, as it was told to. That is why a worktree is proposed first.
- Not tried: changing mode in the middle of a build, going on with one after
  the app was closed, and what auto refuses.

**The review**
- **What the app knows by itself:** the files changed, the changes, new
  libraries, and how the checks went. The agent's word isn't taken for these.
- **What the agent says,** as parts: what was built, what differs from the plan,
  what to try.
- **The check for unapproved decisions:** another run, read-only and without the
  builder's account, compares the changes with the plan and the decision log.
  What it finds is a decision to accept, or object to and send back. It can miss
  some, so the changes are always there to read.
- Accepting the iteration takes every such decision being settled.

**Keeping it**
- **Commit** shows the message and the files first. **Merge** takes the branch
  into the one it began from, and stops at a conflict, changing nothing.
  **Push** names the remote and the branch, and is never part of another step.
- The spec's file is written anew and goes in the same commit.

### Phase 10, as built
- **The Build page** (Ctrl+7), reached from a settled plan: the mode, where it
  is built, what the agent says and does, and what it waits for. One build runs
  at a time in the app.
- **Manual, Accept edits and Auto** are Claude Code's own, passed to it. The
  mode can be changed while it works, and shows as the agent confirms it.
- **A permission** shows the command or the change: allow, allow from now on, or
  no, with a reason. "From now on" covers what Claude Code suggests, listed on
  the card, and lasts until the agent ends its turn. It writes nothing to any
  settings file.
- **The agent's questions** show as cards, and the answers become answered
  questions in the plan, so they are in the decision log.
- **A copy** is a git worktree on `iteration/<iteration>`. Since 2026-12-30 it is in
  `.claude/worktrees/<iteration>` of the repository, as Claude Code's own are, and git is
  told in `info/exclude` to leave them out. Only when something committed that says what
  the code is built from (`go.mod`, `package.json` and their like) names a thing next to
  the repository is it beside it, `<app>-<iteration>`. Those there already stay: the
  agent finds its conversation by the folder.
- **A question outlasts the agent.** What it waits for an answer to is kept with the
  build. After a crash or closing the app it is asked still, and answering goes on with
  the work in the same conversation. Stopping the work takes it away. A permission is not
  kept: the agent asks for it again.
- **Stopped, failed or closed,** a build is gone on with in the same session,
  and the plan is told again as it is then. Once it has ended, more can be said
  to it.
- **What changed** is told by git, not by the agent, as files and lines.
- **Throwing it away** removes the copy and its branch, once confirmed. A build
  in the application's own folder is left as it is.
- A folder with no git history can be given one, with an empty first commit.
- Claude Code keeps the sessions of builds on disk, among the user's others.
- Not in it: the review, the check for unapproved decisions, commit, merge and
  push. The agent is told not to commit; in auto, only that keeps it from it.
- **Not tried yet:** a whole build by the real agent from the app. Its questions,
  the change of mode, the lasting yes and going on in a session were, one by
  one, with a script.
- The project's file is version 9.

### Phase 11, as built
- **The review** (Ctrl+8) has the parts beside what the app knows, on the page
  the spec and the plans use, so a finding is accepted, objected to, discussed
  or explained like any part. It is apart from the plan, which stays settled.
- **The check** is another run of the agent, begun by the user. It can only
  read. It gets the changes, the spec, the plan and the decisions, and not what
  the builder says. What it finds comes as decisions and risks.
- **The builder's report** is cut into parts by its headings, without another
  run: what differs from the plan is a decision to settle, what it is unsure of
  a risk, the rest notes. The check may bring the same matter again.
- **New libraries** are found by the app in go.mod, package.json,
  requirements.txt, Cargo.toml and pyproject.toml. One that nothing settled
  names is a decision to settle. Other kinds of files aren't read for it.
- **The checks the agent ran** are told from its log, as each went the last
  time. Which commands are checks is a guess by their words, and the app runs
  none itself.
- **Sending back** tells the builder what is objected to, ruled out, chosen
  otherwise or concluded, in the same session. The next check says how each
  objection was met, as a change to use or refuse.
- **Accepting** takes all found being settled and carried out. When the work
  changed since the check, some of it wasn't shown to the check, a check failed
  or the build was stopped, that is said, and the user decides.
- A change to the files after the check, or after the yes, is seen and told.
- **Not given to the check:** the lines of files that tend to hold secrets, of
  those that are no text, and beyond 150 kB in all. They are named.
- The yes to the work goes when the build is gone on with. The review goes when
  the build is thrown away.
- **Tried with Claude Code** on made-up code with four planted faults: rounding
  up, a limit, a file kept in secret, a test left out. It found the four in 22
  seconds, and more. It is no proof that it finds all.
- The project's file is version 10.

### Phase 12, as built
- **The page Keep it** (Ctrl+9), once the work is accepted: commit, merge and
  push, each its own button, and what comes next.
- **Commit** shows the message, to change, and every file, to leave out or take
  in. The spec is written anew and goes along, unless left out. Only what is
  chosen is committed, whatever else is staged. The repository's hooks run, and
  when one refuses, all is as it was.
- Left out unless taken in: files that tend to hold secrets, and in the app's
  own folder those that had changes of the user's before the build.
- When the files aren't as they were accepted, that is said before the commit.
- **Merge** takes the copy's branch into the one the build began from, which the
  app's folder has to be on. It is tried first without touching a file: at a
  conflict the files are named and nothing is changed. Settling a conflict is
  left to the user, in a terminal.
- The spec as the app wrote it to the folder, not committed, gives way to the
  one that comes with the merge. Nothing else of the user's does.
- **Push** names the branch, the remote with its address and the commits, and
  asks first. It is never forced, and takes no tags along. Before a merge the
  iteration's own branch can be pushed, for a review elsewhere.
- What a remote has is as last heard: the app fetches nothing.
- **The copy** can be removed once merged. It stays if anything in it isn't
  committed. The log and the review are kept.
- **The next iteration** is offered, and the agent is told which are built.
- **A conclusion not used yet** is saved with the project, and its card or
  section says it is waiting. Under a question's conclusion it says which
  buttons leave the question open.
- The project's file is version 12.

### Phase 13, as built
- **Three kinds of link:** comes from, depends on, conflicts with. A link is on
  the part that follows and leads to its cause, with a reason in a sentence.
  Seen from the cause it reads "Shapes". An iteration or a step "Builds" what it
  comes from in the spec, which is "Built by" it.
- **One link at most** between the same two parts, and at most four on a part
  from one reply: with more, none says anything.
- **Where they come from:** every reply that brings parts gives their links, to
  parts there already and to each other. Parts divided or proposed from another
  are linked to it by that.
- **Find the links** asks for those of all the cards at once. It is offered while
  there are none, and is in the Project menu after that. It is one step to undo.
- **On a card** each link is a way to the other card. "Links ▼" (l) has all, with
  their reasons, and removes or adds one. A settled card only says how many.
- **The user's word stands:** their own links are not replaced by a reply, and one
  they removed is not brought back. The agent is told of both.
- A link settles nothing, so there is nothing to send because of one.
- A new version of a part brings its own links; when it says none, those there
  were stay.
- Tried with the real agent on the example: 8 links on 14 parts in a first
  reply, and 14 found on 14 cards in 22 seconds.
- The project's file is version 13.

### Phase 14, as built
- **The window opens on Start,** without menus, steps or status. Other pages have
  these as before, with "‹ Home" first, or the way back to the session they are
  about. Escape goes back; Ctrl+0 goes home.
- **A session** is something asked and all that came of it. Its title is the
  agent's, until the user gives one. The spec, with its iterations, is one line in
  the same list. At most five are listed; Show all has the rest. Work that
  is kept has a green check and "done", whatever was asked since; an answer that
  was read has a grey one.
- **The box** takes the user's own words, or a quick question's when one is
  picked. Beside Send it says what goes along, as "With: your code, 2 documents":
  a menu that turns each on or off, adds more, and shows the whole prompt. What
  is picked follows what is written. The larger box is only for questions
  asked where there is no box, as on the Code page or a card.
- **The agent sees whether something is asked or asked for** (`prompt.Respond`),
  only reading. The first question from a template is answered as before.
- **Work** is a part in a scope of its own, `part.Jobs`, with its plan in the scope
  of its ID, as an iteration's. So building, reviewing and keeping are the same.
  It is not among the iterations, and not in the spec.
- **Each reply gives the plan anew:** the steps and what was open are replaced, what
  the user settled stays. What they decided is shown before it is sent, unless
  they only said yes to what was proposed.
- **"Agree and start"** accepts the steps and begins, in a copy unless chosen otherwise under
  More. The mode is beside it. Work too large for one go offers a spec first.
- **Beside Stop** are the mode, the model and the effort of what is under way, each
  a menu to change it: the mode at once, the others from the next thing asked.
  They are what the agent says it runs with (`agent.Running`), not what the app
  believes. While it only reads, Claude Code doesn't say its effort: it shows when
  chosen in the app, else as its default. An agent that has no such thing shows
  nothing for it. Effort is a setting beside the model.
  On Start the same three are beside Send, for what is asked next. Until the
  agent has said which model its default is, it says "its default".
- **The check** for decisions made without the user runs by itself when work ends.
  It can be skipped, and what wasn't checked is said to be so. What it finds is
  asked one at a time; a "no" goes back to the agent, and is checked again.
- **"Keep it"** leads to the page of phase 12, without the spec.
- **After work is kept,** or while its result is shown, one can go on writing. Once
  kept, something more asked for is new work in the same session.
- A session with work not kept can't be removed before the work is.
- Tried with the real agent on the example, planning only: 10 to 13 seconds. A
  question was answered; a small wish came back as a choice, a step and a risk; a
  vague one as three questions and no steps.
- Not tried with the real agent: doing the work from these screens.
- The project's file is version 14.

### Phase 15, as built
- **Up to four pieces of work** go on at once in a project, each an agent of its
  own, in a copy of its own. A fifth waits with its plan.
- **In the app's own folder** only one goes on at a time, and nothing is committed
  there or merged into it meanwhile: two would write in each other's files.
- **What the user answers** goes to the one that asked. Stopping one leaves the
  others.
- **Seeing the others:** Start lists each with how it stands, those that need the
  user first. In a session, Back says how many of the others need them.
- **The check** after each is done one at a time, the rest waiting their turn. Work
  in others goes on meanwhile, and one can be kept while another is checked.
- **Each begins from the app as it is:** the plan names what isn't kept yet, as the
  new work is without it.
- **Kept one after the other.** Where two changed the same lines, the second merge
  is refused and nothing is changed, as in phase 12.
- **"Have Claude settle it"** then begins the merge the other way, in the work's own
  copy (`build.Take`). The agent brings both together and asks where both can't
  stand. The result is work anew: checked, accepted and committed, which ends the
  merge, before it is merged into the app. What is shown as changed is only this
  work's own. Marks left in a file refuse the commit. "Undo bringing them
  together…" gives the copy back as last committed.
- Another project can't be opened while work goes on in this one.
- Not tried with the real agent.

### Settings for a project, as built
Asked for before phase 12.

- **The Settings page** (Ctrl+,) is for the project on show: the Claude account,
  the agent's program, the model, the mode builds begin in, the name and the
  folder. What isn't chosen is as in the app's own settings file.
- **An account** is the folder Claude Code keeps it in (`CLAUDE_CONFIG_DIR`).
  Those in the home folder, `~/.claude` and `~/.claude-…`, are listed, and
  another can be picked. The program is asked who is signed in to each. The
  project keeps the folder, not who it is.
- `~/.claude` is chosen by leaving the variable out, as Claude Code keeps part
  of the usual account outside that folder.
- **Signing in** is done in a terminal: the page gives the command.
- **The program** is a file picked, or a name or path written. It has to be
  Claude Code, or take the same arguments.
- A change counts from the next thing asked. What runs goes on as it began.
- **A build moved to another account** begins a new conversation, as the old one
  is kept in the account it was with. The agent is told the plan and that it
  takes over, and what it needs of the rest it sees in the files.
- The project's file is version 11.

### Phase 16, as built
- **What is meant comes first.** With work, the agent says in 2 to 4 sentences what
  it takes it to mean (`part.Part.Meaning`). The user agrees, or writes what is
  wrong and gets it anew, before any question. A plan with nothing to ask shows it
  above its steps, and "Agree and start" agrees to both. The same words later need no new yes.
- **So for the app:** the first reply says what it takes the app to be
  (`project.Project.Meaning`). What the user puts right is added to the description.
- **The spec's screen** (`specscreen.go`) is the session's, for the spec, the
  iterations and a plan: a card at a time, "Later" to put one off, what was settled
  before it is sent, and what comes next. "All the cards" is under More.
- **An answer goes on:** "Have it done" asks for a plan, "Add to the spec" has the
  agent make cards of what matters in it, open.
- **Work that is kept goes into the spec:** the user picks which decisions, answers
  and steps. They are copied, settled as they were (`part.Board.TakeIn`), and go to
  the agent in the next round, which can say what they contradict.

### Phase 17, as built
- **At the right only,** and only where there is room for it beside the middle
  (`beside.go`), which moves over and narrows for it first (`app.places`). Elsewhere, or when hidden, Start has its "With: …" button and a
  session has the same under More.
- **"Claude goes by"** are the description, the spec, the code and the documents. A
  mark leaves one out or takes it along, from the next thing sent; the name shows
  what it says. On the spec's screens a document is one of the project's.
- **"It has looked at"** are the files it opened and what it searched for, once it
  got to see them (`agent.Look`), the latest first, kept with the session, the work
  or the spec. What it changed is marked. What a command reads isn't known.
- **Work is given the documents too,** which it wasn't before, and keeps to what was
  left out where it was asked for. An agent at work can't be made to forget one;
  a new one goes with the next thing said to it (`build.Build.Given`).

**The whole conversation** is above what a session has come to (`history.go`): what
the user wrote, the answers, the plans as they were said, and what was said during
the work. The screen opens on the latest, with a little of the rest over it, and
keeps its place for one who has scrolled up. The last 40 show at first. What the
user said is a filled bubble at the right with its time; what the agent said is on
a light card at the left, under its name in another colour.

**A plan is the whole agreement:** how the work is understood, what the user
decided, what the agent will do, and what to mind. "Agree and start" begins the
work at once. "Change" on a decision asks it again; the steps go with it, so
nothing starts before the agent has planned anew (`part.Board.Rethink`).

### Phase 18, as built
The aim: calm at first sight, and at a glance clear what is the user's, what is
the agent's and what waits.
- **Colour says who and what.** Purple is the user's, teal the agent's
  (`colours.Agent`), amber waits for the user, green is done, red may go wrong, each
  with a word or an icon. The kinds' colours stay on the page with every card. Long
  words of the user's are on a pale purple.
- **Type** is Inter (`lettering/`, its licence beside it): text, small and titles,
  names in a heavier weight. The agent's answers are set by the app itself
  (`prose.go`), as the framework's text can't have bold or code within a line. Code,
  and what is written in a box, stay in Go Mono: the framework's editor counts on
  letters of one width.
- **Gaps** are 0, 4, 8, 12, 20 or 32, kept by a test. Buttons have one roundness,
  cards and bubbles a larger one.
- **Icons** are twelve, drawn in `marks.go`: the agent, how a session stands, and
  what the agent goes by. Ticks and arrows are the font's own.
- **Start** says how much waits, when something does. Send is inside the box that is
  written in; mode, model and effort are small under it. A session has the same box.
- **Zoom** (`zoom.go`): the pages and the dialogs each have a size, 70% to 200%, set
  by Ctrl and the wheel, Ctrl++ and Ctrl+-, Ctrl+0, or More, Size. What is on top is
  what is resized. Kept in `sizes.json` beside the settings. Home moved to Ctrl+H.

### Phase 19, as built: the cards in the conversation
- **A card is where it came up** (`incards.go`): in what the agent said, small, with
  how it stands. It is the card itself (`question.Turn.Cards` has their IDs), so what
  is changed later shows there too. What the agent planned before this was kept as
  text: its cards are under the latest plan.
- **Pressed, it opens in place:** why, the choices, Change and Discuss. Pressed twice,
  its conversation opens. Change is there only while it changes something: work that
  has begun is told in words instead.
- **The one asked about** is the only one large. Settled, it is small right over the
  next question. What was found in the work becomes a card when it is settled.
- **The steps are one card,** "4 steps". What was planned again since is told in a line.
- **"Decided here"** at the right has the session's questions and choices, those that
  wait first, and goes to them in the conversation: the card opens, and is marked in
  both places until something else is clicked. One that waits is asked about now,
  whatever the session was showing, and before what it means is agreed on.
  Clicked again, it closes. "All cards" is at its end. Without
  room for the list, both are under More.
- **"Keep as a card"** shows on a part of an answer under the mouse. It goes to the
  spec, and is then a card there and in the answer, "in the spec".
- **The agent's notes** are read as text.
- The page with every card stays, for the whole spec at once and how cards relate.

### One session, one piece of work
Asked for after a suggestion for the next piece of work took the place of a plan
already accepted.
- **Whose it is, the user says** (`dividing.go`). When there is a plan and the agent
  takes what is asked for to be something else (`"separate"` in its reply), the
  session asks "Is this part of the same work?". Until then nothing in the plan
  changes, also over a restart.
- **Its own piece of work** gets a session of its own, with what the agent planned.
  The two lead to each other, and the agent is told of the first.
- **Part of this one** has the agent plan the two as one.
- **Work begun can't take in more,** so what is asked for after it gets a session of
  its own without asking.
- **A plan replaced is kept** where it was, when a step of it is gone or says
  something else. Brought back, it changes places with the newer one.
- **An ID is given once,** also after the app was closed: the conversation points to
  cards by them.

### Phase 20, as built: small movements
None of it is waited for (`motion.go`):
- **What is new comes in:** it slides up a little and fades in, in under a fifth of a
  second. That is a message, a card or what is asked next, in a session and in a
  conversation. It has its room from the start, so nothing around it moves, and it
  can be pressed at once.
- **New is what wasn't there** when the screen was last made (`news`). What was there
  when a session is opened, or older messages shown, is just there.
- **Three dots beat** while the agent is at it, beside what it is doing.
- **What was just settled is green** for a moment, on its card and in the list of what
  was decided, while the next question is there already.
- **Settings turns all of it off,** for every project. It is kept with the sizes.
- **From pixframe:** `widgets.Entering`, which draws one widget on its way in. It goes
  by the time it began rather than by ticks, as the app makes its widgets again
  meanwhile.

Left out: buttons that ease between their colours. Every button would have to be drawn
in another way, for little.

### What Claude did
Asked for after phase 20: the commands and files behind each piece of work
(`deeds.go`).
- **One list for a stint:** from what the user said until they could say more. What
  was allowed, refused or answered meanwhile is within it (`build.Entry.Within`).
- **Where:** a right click on what the agent said, "34 actions" beside its name on the
  last it said in the stint, at the foot while it works, and under More.
- **A line for each,** with when it was and whether it failed, without the folder every
  command begins with. Pressed, it shows all of the command and what came of it, and
  "Back" leads to the list. The latest 300 are listed.
- **For an answer or a plan** it is what the agent read and searched for
  (`question.Turn.Did`), kept from now on.

**A change to something settled** shows both sides: what the user decided, and what
it would be, or in finished work has become. Beside yes and no they can have the
difference explained, talk it over, or say what they want instead, in the box or as
the conclusion of a conversation. The agent is told of the change there
(`change_waiting_for_their_yes_or_no`). "Discuss…" is beside everything asked.
Its two buttons name what they do ("Accept change", "Go back to what I decided"),
never yes or no. They are in the conversation too, and what Claude suggests saying there is
never a decision, as saying it decides nothing.

**A table** in what Claude writes is drawn in columns, each cell wrapped in its own.
Letters the font lacks (bars, rules, ✅) are shown as others that say the same.

**A project's name** is the one the user gave it, or else its folder's. The title
the agent gives a spec names the spec, and the project only while it has no
folder. Of two projects on one folder, the list tells the specs' titles too.

**Changing project,** asked for after trying it: the project on show is named
at the top, on a button that lists the others and begins a new one. When a
project with something in it is given another folder, the user says whether it is
another app, which begins a new project, or the same one in a new place. The
steps at the top wrap in a narrow window.

### Phase 21: a plan as a picture
When a plan is ready to be agreed on, the user can see it instead of
reading it: what the goal is, which steps lead there, and what to know. Of four drawn
for them, the user chose the journey and the poster.

**Seeing it**
- The plan is text first, as now, with "Show as a picture" beside "Agree and start".
- The picture takes the place of the text, with three ways to see the plan on top:
  Journey, Poster, Text. The app remembers which was used last and opens the next plan
  that way.
- "Agree and start" and "Discuss…" are the same in all three, and so is what is agreed
  on. The picture leaves out no step, choice or remark: what it shows in short is whole
  when pressed.
- Once the work has begun, the picture is under More. It is of the plan, and does not
  say how far the work is.
- The same goes for the plan of an iteration.

**The journey**
- The goal in large letters, with one line about it. Under it a winding path from
  "Today" to a flag, with a stop for each step: its icon, number and short name.
- A stop with something to know has a mark that says so: "1 thing to know".
- Pressed, a stop shows its step under the path: all of its text, what the user chose
  for it, what to know, and "Discuss…". The first is shown at the start.
- Under that: "Goes for all of it", for what belongs to no single step, and "Not part of
  this".
- Up to 6 steps are on one path. With more, or in a narrower window, it goes on in rows
  below; in a very narrow one it runs straight down, with the names beside it.

**The poster**
- The goal on a banner in the accent colour, with the icons of the first steps on it.
- A tile for each step: icon, number and short name. Pressed, it shows the same as a stop.
- Three boxes: "You chose", "Good to know" and "Not part of this". An empty one is left
  out, and the others share the room.

**What Claude adds to a plan**

| New | For | When it is missing |
|---|---|---|
| Goal, at most 8 words | the title | the name of the work |
| Today, at most 8 words | where the path begins | "Today" alone |
| Not part of this, up to 5 short points | its box | no box |
| A short name for each step, 1 to 4 words | stops and tiles | the step's title, cut |
| An icon for each step, from the app's list | stops and tiles | its number |

- The words follow from the plan. Claude is told to add nothing there that the plan or
  its meaning doesn't say, and to write for someone who isn't technical.
- What is not part of the work is something the user agrees to. So it is in the text of
  the plan too, and goes to Claude with it when the work begins.
- Which step a choice or a remark belongs to follows from the links there already.
- **The icons** are drawn by the app in one hand, as its others: about 30, for things
  such as a picture, a person, moving, a list, a setting, saving, sending, checking,
  speed, a lock, a message, a screen, a tool and a document. Claude picks by name; one
  the app doesn't know is as none.
- **Plans from before** have none of this. They are shown with what is in the last
  column, and "Have Claude name the steps" asks for the rest. It changes no step.
- When a plan changes, all of it is written again with it.

**How it feels**
- The path is drawn once from today to the goal, about a second, and the stops come in
  along it. Then nothing moves. With movements turned off it is there at once.
- Light and dark, and zoomed as the other pages are.
- Left and right go between the steps, Enter agrees only when that button is chosen,
  and Escape goes back as elsewhere.
- Only colours, icons and words the app has already: no pictures made by an AI.

**Not in this phase:** the path filling in as Claude works, which needs Claude to say
when each step is done; saving or sharing the picture; the same for a whole spec.

**To verify when built**
- Tests: plans of 1, 5, 6, 7 and 15 steps, in a wide, a narrow and a very narrow window,
  with nothing cut or on top of anything else; long names; a plan with none of the new
  things; an icon that isn't known; every choice and remark there in all three ways.
- By the user: "Animation playback", when its choices are made, both ways, light and dark.

**As built** (`picture.go`, `trail.go`, `icons.go`, `part.Aim`)
- As proposed, with the three questions settled so: words first and then as last seen; in
  place of the words; what isn't part of the work is agreed to with the plan.
- The picture takes the room of the list at the right, and is wider than other text:
  the names of the steps need it.
- A plan of 5 steps fits one row in a wide window, 6 too. Where a row ends, the path turns
  back in a margin of its own, so it is never on a name.
- 33 icons. What a step is called goes when the user changes its words.
- "Have Claude name the steps" is only there before the work begins: what isn't part of it
  must be agreed to first.
- Left and right work while nothing is being written.
- Added after the first look: the picture is also under More while things are left to
  decide, in a session and in an iteration's plan. What is open is marked on its step
  ("1 to decide") and can be decided from there. Nothing is agreed to from that view.

### Phase 22, proposed: fewer questions, and told when needed
Not approved yet. The rule stays: what Claude asks *the user* to decide always
reaches them. This is only about its asking to be let to look.

**A. What only reads is allowed by the app.** In the modes that ask, the app
answers yes itself when *every* part of a command is in this list, and all it names
is inside the folder the work is done in.

| Allowed | For | But not |
|---|---|---|
| `cd`, `pwd`, `ls`, `tree` | finding the way | outside the folder |
| `cat`, `head`, `tail`, `wc`, `cut`, `uniq`, `diff`, `file`, `stat` | reading files | |
| `grep`, `rg` | searching | `rg --pre`, which runs a program |
| `find` | finding files | `-exec`, `-ok`, `-delete`, `-fprint` and their like |
| `sort` | sorting | `-o`, which writes, and `--compress-program` |
| `sed -n` with only line numbers, patterns and `p` | showing some lines | anything else: `sed` can write and run |
| `git status`, `log`, `show`, `diff`, `blame`, `ls-files`, `rev-parse` | the history | `--output`, `--ext-diff`, `--textconv`, `-c` |
| `go version`, `go list`, `go env` | the Go project | `-w`, `-u`, `-toolexec`, `-mod=mod` |
| `gofmt -l`, `gofmt -d` | how code is laid out | `-w`, `-cpuprofile` |

- **Joined** with `&&`, `||`, `;` or `|`, all of them must be allowed.
- **Always asked about:** writing to a file with `>` (but `2>&1` and `/dev/null`),
  a command inside a command, variables, anything the app can't read for certain,
  and links that lead out of the folder.
- **Files that tend to hold secrets** (`agent.Unread`) are always asked about, also
  when a pattern such as `*` or a search of a whole folder would take them in.
- **Seen afterwards:** the list of what Claude did says "allowed by the app".
- **Can be turned off** for a project, in Settings. On from the start.
- A command is read with a library for that (`mvdan.cc/sh`), a new dependency:
  taking shell commands apart by hand is how such lists are got around.

**B. Tests, for the user to choose.** `go test`, `go vet` and `go build` run code
Claude just wrote, which can do anything the user can. Off from the start: a second
setting, "Run the tests without asking".

**C. A notification** on the desktop, when the window isn't in front:
- Claude asks something, or wants to be let to do something;
- work has ended, or stopped by a fault;
- an answer or a plan has come.

It says what it is and the session's name, nothing of what was written, as others may
see the screen. No sound. One at a time for each session, and it can be turned off in
Settings. It uses `notify-send` on Linux; other systems later. Showing it belongs in
pixframe, as any app could want it.

**What it would have done** in "More pictures per game": of 7 times something was
allowed by hand, the 3 that only read are those A is for. Whether each passes is to be
tried on the very commands: some use forms of `sed` and patterns that must be shown to
be safe. B would have taken one with the tests. Left are two files written and one
script run, which Auto mode or "Accept edits" are for.

**To verify when built:** each line of the table, allowed and refused, as tests; the
commands from that log; and that no mode asks less than before but by this list.

### Phase 23: figures
A chart can help someone decide, and it can also mislead them: it
looks surer than the words beside it. So the rules matter as much as the drawings.

| Figure | Says | Belongs with |
|---|---|---|
| **Bars**, with a limit if there is one | how much, next to each other | a risk, a choice, an answer |
| **Pictograms**: an icon for each of a few things, in rows | how many, and how choices differ in kind | a choice |
| **How it goes**: up to 6 icons with arrows | what happens, in order | an answer |
| **A flow chart**: up to 12 steps, with ways that part | what happens when it depends on something | an answer, a risk |
| **Little, some, much** | what can't be counted, for each choice | a choice |
| **Where the change is**: bars | how the work is spread, counted by the app | "What changed" |

- **Only where it adds something.** One at most with each choice, risk or section, and
  most have none. The words still say all of it, so nothing is lost without the figure.
- **Where the numbers are from** is always under it: "Counted", "Worked out from …",
  "An example" or "Claude's estimate". An estimate is never a number: only little, some
  or much, with the word beside the dots.
- **It doesn't push.** All choices are drawn the same way, on one scale from zero, in the
  order they are listed. What Claude suggests has no colour of its own in it.
- **The app draws it.** Claude gives a kind, names, values and where they are from; what
  the app can't draw is left out, and the words remain. No pictures from Claude.
- **As a table:** a right click shows the numbers. Colour is never the only difference.
- It fits a narrow window and both themes, and comes in as other new things do.
- An answer or plan from before has no figures; the user can ask for them.
- The icons are those of phase 21.
- Lines, for how something changes over a range, are left for later, if missed.

**As built** (`figure.go`, `part/figure.go`, `prompt/figure.go`, `build/lines.go`)
- The rules are the app's to keep, not only told to Claude: `Figure.Fits` leaves out a
  figure with no source, with an estimate as a number, that draws only some of the choices,
  or that has too much in it. The reply is good without it.
- A row names a choice by its number, so what is drawn is the choice's own words.
- Up to 8 bars, 8 rows of up to 12 icons, 6 things in order, and 4 things compared.
- They show where something is asked, in answers, on opened cards, on the cards of the
  spec, with risks and notes in the picture of a plan, and with the new version in a
  change. In the conversations about one card or section since 2026-12-30: a reply can have
  one, and "Show it as a chart" is under the last. A drawing made of characters has it too,
  and is not shown once there is a chart. A chart that can't be drawn is told of there.
- When the user changes the words, the figure goes: it was of what they said before.
- Added after the first try, where a question about two ways of doing something got no
  chart. The user can ask for one: "Show it as a chart" under an answer and in the menu of
  a right click, and "Compare in a chart" where there is a choice. When none is made, it
  says why. Asked for in words, Claude gives one too (`draw.go`, `prompt/draw.go`).
- An answer can compare ways of doing something, which it names itself. Before, only a
  question or a decision could be compared.
- **A flow chart** (`chart.go`, `part/flow.go`) shows what happens where it depends on
  something: a step that asks is pointed at its sides, says "Yes" and "No" on its ways,
  and a way can lead back. One with a way to nowhere, or a step nothing leads to, is left
  out. Where it is too narrow it is a list, saying where each step goes on. What only
  happens in order is still drawn with icons.
- **Skills** are listed in "What Claude did" by name, and those that went well are named
  at its top. They are used in the work only: what is asked, planned and talked over runs
  in safe mode, with none of the user's skills, plugins or `CLAUDE.md`.
- "What changed" begins with where the change is, by folder, when it is in more than one.

**To verify when built:** each kind with 1 and with the most values, long names, narrow
and wide; values that are zero, below zero or not numbers; a figure with no source is
left out; choices always on one scale; and what the user settles is the same with or
without it.

### Phase 24: your skills in answers and plans, as built
The work follows the user's `CLAUDE.md` and skills, but a plan was agreed to without
them, so it could go against their own rules. In Settings, for a project, answers and
plans can go by them too (`own.go`, `agent/own.go`, `prompt/own.go`).
- **Off from the start.** Off, nothing is different: safe mode, as before.
- **`CLAUDE.md`**: the account's, and those from the top of the application's repository
  down to its folder. The app reads them and sends them with what is asked, as Claude
  Code leaves them out when only reading is allowed. One that is too large, or can't be
  read, is told of and nothing is sent.
- **Skills**: the account's, those synced to it, and the application's. Not those of
  plugins, nor Claude Code's own. Where two have one name, the account's counts.
- **Still only reading.** `--restricted` stays, so the user's settings, hooks and commands
  are left out. The skills are handed over in a folder of links, made for the run and
  taken away after it. What a skill would run on being opened is not run, and it gets no
  tools beside those that read. Its own files can be read where the code can.
- **Seen:** both are in the list of what Claude goes by, to be read there, and a skill
  used is among the actions, for an answer as for the work.
- Checked with Claude Code 2.1.358 against a made-up server: it reads in the application's
  folder and the skills' only, not through a link out of them, and not files that tend to
  hold secrets; and no hook ran.
- The project's file is version 21.

### Code shown to explain, as built
The last phase of pixframe's `docs/code-view/spec.md`: code is shown with its parts, to
say what is to be done and what was done.
- **"What changed"** is a window with the files, marked by what became of each, and the
  lines of the one picked: coloured, what is unchanged folded, in one column or side by
  side. Where the change is stays above, and is hidden from the start in a low window.
  What is too large, no text or no plain file says so in its place (`changed.go`,
  `build/texts.go`). The check is still given git's short diff.
- **"Show it in the code"** is under a step, a decision, a risk, a note or a section of an
  answer that names code. The Code page then shows the first place with what Claude says
  of it under the lines, and Next goes on. Done, or Escape, goes back to where it was
  pressed. Nothing else is asked there meanwhile but by a right click (`explain.go`).
- **On the Code page,** not in a window over the plan: there it can be read around, asked
  about and searched.
- **A suggestion** can go with a place: what the lines would become. The file is then shown
  as a change, said to be one that isn't made.
- **Found by its text.** Claude gives a file, a line and the lines themselves. Those that
  differ only in blanks count as the same, as they aren't always copied exactly. Ones that
  are gone are said to be: no other lines are picked, and what was said is over the file.
- **What is left out:** places outside the folder, in files kept from the agent, or over
  60 lines, and more than 8. The words of a reply say all of it, so nothing is lost.
- **Not in a review.** The work is in a copy, and the Code page shows the application's
  folder: the lines would be looked for in the wrong place. "What changed" is there.
- When the user changes the words, the places go, as a figure does.
- The project's file is version 25: 24 is taken by the guard rails, begun beside this.
- Not tried with the real agent yet: how often its lines are found, and what they add to
  the time of a reply.

### Phases 25 to 27, proposed: guard rails
Agreed on 2026-12-30. The agent can wander from the topic, in one session and over a whole
project. What holds it now is mostly instructions: a session is one piece of work, a
card's conversation stays with its card, and work is given only the plan agreed to.
Nothing says what the project *isn't*, and nothing checks the work against that.

**The rule grows by one half: the agent proposes, the user decides, and the agent stays
where the user put it.** A rail is the user's: the agent may suggest one, and never adds,
changes or removes one by itself.

**A rail** is a card: a sentence in the user's words, why if they wish, and, for "Hands
off", the files, folders or commands meant.

| Group | Says | For example |
|---|---|---|
| What this is | the purpose, and who it is for | "A pixel art editor for children" |
| What it isn't | what is left out on purpose | "No accounts, nothing online" |
| Always | what must hold for all that is made | "Everything works without a mouse" |
| Hands off | what isn't to be touched | the save format; new dependencies |

**How firm each is** is one choice on the card:

| Choice | What it does |
|---|---|
| Remind | It goes along with what is asked |
| Ask me | That, and what crosses it is put to the user first |
| Never | That, and it is refused, where the app can do so |

Only files, folders and commands can be refused. A card whose rail is an idea has no
"Never", rather than one that promises too much. Whether an idea is crossed is the
agent's judgement: it will miss some, and nag about others.

#### Phase 25: said
- **The page "Guard rails"**, for the project, under More: the four groups, their cards,
  and a box to add one. Past about ten it says that many rails are followed less well.
- **Suggest guard rails** reads the spec, what was decided and the code, and proposes
  cards to accept, change or drop. This is the way in: nobody starts from an empty page.
- **Make this a guard rail** in the right-click menu of a card and of a part of an answer.
- **The rails go along** with all that is asked, plans and work included, and are in the
  list of what Claude goes by.
- **A session has a line at its top:** its goal, and what is not for now. Both come from
  the plan agreed to, and can be edited there.
- **For later:** what else comes up is put there by the agent, in a few words, and the
  topic goes on. One press makes a session of it; another drops it. When it is the user
  who changes the topic, they are asked whose it is, as now.
- **In the repository too, if wanted:** a button writes the rails to a file of their own
  there, so Claude Code goes by them in a terminal as well. Only when pressed. One line
  in `CLAUDE.md` is to point to it: the app shows it, and the user puts it in, so the app
  never rewrites their text. It is the second file the app writes in the application's
  folder.

#### Phase 25, as built
The rails are in `rail/`, the page in `rails.go`, a session's line in `aim.go`.
- **They go along** in `app.compose`, which all that is asked passes, the work too. What is
  only suggested doesn't.
- **"Never"** can be chosen for "Hands off" with files, folders or commands named, and the
  card says that the app can't stop the agent yet.
- **A rail is added in a form**, from its group's "Add…", in place of a box on the page.
- **Suggestions** turned down aren't made again. Taking, changing and removing can be undone.
- **A session's goal** shows once its work is begun, as the plan says it itself before
  that; or at once when the user writes it, under More. What the user wrote counts over
  the plan's, until the session gets another piece of work.
- **For later** is filled by answers, plans and the builder's report. A card's own
  conversation doesn't add to it yet: it says that something belongs elsewhere, as before.
  In the work on an iteration of the spec, which has no session, it is a note in the review.
- **The file** is `docs/guard-rails.md`, or where the user wants it, but never `CLAUDE.md`.
- The project's file is version 25: 24 is the one with places in the code, made at the same time.
- Not tried with the real Claude Code: how well it keeps to a rail is for the user to judge.

#### Phase 26: noticed
- **A plan** is compared with the rails before it is shown. A step that crosses one says
  which, and why the agent wants it.
- **When one is hit**, three choices: **Keep the rail**, **Allow it once**, **Change the
  rail**. What was allowed is in the decision log.
- **The review** lists the rails that may have been crossed. For files and folders this is
  told from what git says changed, so it holds however they were changed; for the rest
  it is the agent's reading, and says so.
- Work that touched what is "Never" can't be kept until the user has settled it.

#### Phase 26, as built
In `crossing.go`, `part/crossing.go` and `rail/` (`Rail.Touched`).
- **What crosses a rail is a card of its own** (`Part.Rail`), settled in place of accepted: Keep the
  rail, Allow it once, or Change the rail. Written words keep the rail, and say what to do instead.
  A step names the rails it crosses (`Part.Crosses`), and says so in the plan.
- **How firm the rail is counts.** "Ask me" and "Never" are asked about. "Remind" is told of, on the
  step and as a note in the review, and asks nothing.
- **Kept in a plan,** it goes back for a plan that does without. **Kept in a review,** the work is
  sent back. What still crosses it after that is asked about again.
- **Allowed is for that piece of work.** In its review it is then only told of.
- **Files and folders:** a name without a slash is one of that name anywhere, one with a slash a path
  from the application's folder, and `*` any letters. The review says that the app found it, or that
  it is Claude's reading and may be wrong.
- **Accepting, committing and merging look at the files again,** checked or not, for "Ask me" as for "Never".
  So another file touched after the review is asked about too.
- **Not seen:** files git ignores, and those outside the application's folder. A command named in a
  rail is only told by the agent's reading.
- **Only plans and work** are compared. In the spec and the list of iterations a rail in the way is a
  question, as in phase 25.
- What the user says yes to while the work goes on doesn't count as allowed: the review asks once more.
- The project's file is version 28.
- Not tried with the real Claude Code: whether it names the rails it crosses is for the user to judge.

#### Phase 27: stopped
- **Ask me** and **Never** for files, folders and commands are given to Claude Code as
  its own rules for permissions, for that run alone. The user's settings aren't changed.
- **What it can't do:** a command allowed for something else can still change a file. That
  is caught by phase 26, before the work is kept, not prevented.
- **Built with part A of phase 22:** one list of what may be done without asking, and one of what
  may not be done. A rail always counts over the first.

**Skills aren't used for rails:** the agent chooses when to use a skill, and a rail isn't
to be optional.

**To verify when built:** with a made-up agent, that every request carries the rails, and
that the agent can't change one; for phase 27, with the real Claude Code and in every
mode, Auto too, that "Ask me" asks and "Never" refuses.

#### Phase 27 and part A of phase 22, as built
In `agent/limits.go`, `reads/` and `limits.go`. Tried with Claude Code 2.1.358 itself, with a made-up
model behind it, in Manual, Accept edits and Auto.
- **"Ask me" asks and "Never" refuses** in all three, over anything the user's own settings allow.
  The question says which guard rail it is about.
- **The rules go to Claude Code on its standard input**, for that turn alone: not in its arguments,
  nor in a file the agent could change. It is told what to do only once it says that it has them. If it
  can't be given them, nothing is begun.
- **A place** is a file or a folder as in phase 26. It is a command too, unless it is there as a file or
  folder, ends with a slash or begins with a star. `git push` is also `git push origin` and `cd x && git push`.
- **What the user allowed** with a plan isn't held back in that work. What came up in its review is asked
  about, also for "Never", as it may have to be put back.
- **Not stopped:** a script or program that changes a file. For "Ask me" also `>` and `sed -i`, where the mode
  accepts edits: Claude Code doesn't ask then. The review finds these, as before.
- **Commands that only read** are allowed by the app in Manual and Accept edits, by the list in phase 22:
  each has the flags it may be given, and any other is asked about. In the log it says "allowed by the app".
  It never answers where a rule or a hook asks, the user's own or a guard rail.
- **Secrets:** what the app allows never takes them in, but Claude Code itself lets `cat .env` through in the
  folder of the work without asking anyone. That was so before.
- Each command in the work begins in its folder, so that what it names is known.
- `echo` isn't in the list, so a command with it in is asked about, unless Claude Code lets it through itself.
- The commands of the log in phase 22 were not tried one by one.
- The project's file is version 30.

### Phases 28 to 32, proposed: code that explains
Asked for on 2026-12-30: code is to be used to explain how something works, how it is or
will be implemented, and what a change does. Today an answer has a button that leads to
the Code page, one place at a time, and "What changed" shows lines without saying why.

pixframe has the code view, changes, notes on lines and the files beside them. Nothing is
taken over from codegrasp but an idea, in phase 32: what else it has is for checking off.

#### Phase 28: code in the explanation
**Under a section, a step, a decision or a risk,** a few lines of code are there to read,
coloured, without leaving what is said. Three kinds, each saying which it is:

| Kind | Says | Where the lines come from |
|---|---|---|
| The code now | its file and lines | the file, found by its text |
| As it would be | "A suggestion: nothing is changed" | the file, with the suggestion as a change |
| An example | "An example: not in your code" | the agent; for new files, or how a thing is used |

- **Never mixed up.** What is said to be the code now is read from the file, not from the
  reply. When its lines are gone it says so, and shows those it was about as they were.
- **Short:** about 12 lines, then "Show all". "Show it in the code" stays, to read around it.
- **The words still say all of it.** Code is given when it is asked for or shows something
  better than words. Whoever doesn't read code loses nothing by passing it over.
- **Asked for:** "Show me in the code" in the menu of a part and of a section, as a chart
  can be asked for.
- **`part.Spot`** gets its third kind, with no place to look for. The rules in
  `prompt/spots.go` say when each is used. Files kept from the agent stay left out.
- **Needed in pixframe:** a few lines of code as a part of a page. `code.View` asks for
  little height, takes the wheel from the page, and numbers its lines from 1.

#### Phase 28, as built
In `snippet.go`; the snippet is pixframe's `code.Snippet`.
- **Under a card, a step and a section,** and in conversations too: there it is asked how
  something works. Each place has a line saying what it is, its code, and Claude's note.
- **Read from the file,** again when it has changed. Lines that are gone say so in red. A
  suggestion that has been carried out since says that it is so now.
- **No line numbers** on what is in no file: an example, or lines that are gone.
- **At most** 12 lines and 3 places at first; the rest is one press away.
- **"Show me in the code"** is in the right-click menu of a step, a decision, a risk, a note and a
  section that names no code. It is stopped and fails as the making of a chart does.
- **From a conversation,** "Show it in the code" closes it, and Done opens it again.
- **Not in reviews,** nor in conversations about what one found, until phase 29.
- **Long lines** end in "…", as a page doesn't scroll across.
- The project's file is version 26.
- Not tried with the real agent yet.

#### Phase 29: what happened, explained
- What the check finds can name places in the work, and "What changed" has them as notes
  under the lines, gone through one after another.
- A finding has "Show it in what changed". This is why reviews had no places until now:
  the Code page shows the application's folder, and this window shows the copy.

#### Phase 29, as built
In `findings.go`, `changed.go` and `snippet.go`.
- **The check names places** in the work, one to three for a decision or a risk, and its cards
  show the lines as any others do. They are read from the copy the work is in.
- **"What changed"** has a note under the lines for each: decisions, risks, and those settled
  dimmed. "Next finding" and "Previous finding" go through them, from file to file.
- **"Show it in what changed"** is under a finding, where others have "Show it in the code".
- **Lines taken away** are said to be, and the note is on them as they were.
- **Lines that are neither** there nor were are said over the file. No others are pointed at.
- **Conversations about a finding** show code too, and "Show me in the code" is there for what the
  builder reported, which names no places itself. Both were left out in phase 28.
- Not tried with the real agent yet.

#### Phase 30: what would change
- **"What would change"** beside a plan: the same window, with every suggestion of the plan
  made in memory, by file, each with its step as a note. No file is written.
- It is called a sketch, and lists the steps that have no code to show. What is built can differ.
- Two suggestions for the same lines, or one whose lines are gone, are said, not guessed at.

#### Phase 31: kept after the merge
- The commit the work ended at is kept with the build, and both sides are then read from git.
- Work merged before this has no such commit: "What changed" isn't offered for it.

#### Phase 31, as built
In `build/`, `keep.go` and `findings.go`.
- **The commit is noted when the copy is removed,** just before its branch goes (`Build.Last`). It
  is in the branch the work was merged into, so git keeps it for as long as that has it.
- **"What changed"** is then on the Build page, the review, the page to keep it on and under More, and says
  that it is the work as it was then. What came after isn't in it.
- **Findings** show their lines as the work had them. What is said in a conversation since goes by
  the application as it is.
- **What was never committed** went with the copy, and isn't shown.
- **Work built in the application's own folder** has no copy to lose: it is still read from the
  folder, so later changes there are among it, as before.
- Work whose copy was removed before this isn't offered.
- The project's file is version 27.

#### Phase 32: by step of the plan
- Each change gets an ID, and the agent says which step it belongs to. Those it leaves out,
  or puts nowhere, are under "In no step of the plan", first.
- It is the agent's reading, and says so. Nothing is checked off.

**To verify when built:** with a made-up agent, that lines that aren't in the file are never
shown as the code now. With the real one, how often its lines are found, how much longer a
reply takes, and whether it gives code where words would do.

#### Phase 33, as built: copy, select, discard
In `selecting.go`, `prose.go`, `sessions.go` and `home.go`.
- **Right click, Copy** on what the user said and on what the agent said: in a session, in a
  conversation about a card, among the answers and in a build's log. All of it is copied, as it was
  written, also when it is shown shorter. A part of an answer copies itself, or the whole answer.
- **Text is selected** by dragging, across messages and past the edge, and Ctrl+C or the right click copies it.
  Escape or a press elsewhere lets go. It stays while the screen is made again. A table is copied with
  tabs between its cells, code without the room before it. Lines on cards and buttons can't be selected.
- **Discard** is under More in a session, and in the right click menu of its line on Start. The session
  is kept with its work, but not listed or offered to go along with questions. "Discarded" at the end of
  the list shows them, to bring back or remove. Going on with one brings it back.
- What the agent is at work on has to be stopped first.
- The project's file is version 29.

### Phases 34 to 37, proposed: exploring an idea
Asked for on 2026-12-31. Not approved yet. A place for an idea with few or no details, which may
become a spec or a piece of work, or nothing. A session is about getting something done; this is
about finding out what it is. So nothing here is a plan, and "maybe" is a good answer.

**It begins** on Start, with "Explore an idea" beside the quick questions, and a sentence or half of one.

**A round.** Claude says in a line or two what it takes the idea to be now, and gives 3 to 5
ways on, of at least two kinds. It picks those that help most where the idea is:

| Way on | What it does |
|---|---|
| **Shape** | makes one part of it concrete: "It could work like this" |
| **Question** | asks what much depends on, with answers to pick from |
| **Fork** | shows two or three really different ways it could go |
| **Scene** | tells of someone using it, from beginning to end |
| **Turn it around** | what if the opposite were true, or the main limit were gone |
| **Weak spot** | what would make it fail, or what it takes for granted |
| **Smallest version** | what is left when all but the heart of it is cut |
| **Like something else** | what is known from elsewhere; from memory, and said to be |
| **In your app** | what is there in the code already that it could build on |
| **Join** | how two things agreed on, or two paths, fit together |

**What the user does with each:** **Keep** it, **Go deeper** into it, **Maybe**, or **No**. Several can be
marked before the next round. The box is always there for their own words, and "Surprise me" asks for ways on
that are further off. Nothing has to be answered to go on.

**The idea so far** is at the right the whole time: what is agreed on, what is maybe, what is open and what is
ruled out. Only what the user kept or wrote is agreed on. Each is a card: open it, change it, take it
back, or talk about it on the side as with any other card, which changes nothing until they take a
conclusion back. Claude gets all four lists with each round, so it doesn't bring up again what is ruled out, and says when
something new goes against what is agreed on.

**Phase 34** is this, on one path. **To verify when built:** nothing is agreed on that the user didn't take; what is
ruled out isn't suggested again; an idea is as it was after a restart.

#### Phase 34, as built
In `idea.go`, `question/idea.go` and `prompt/idea.go`.
- **An idea is a session of its own kind** (`Answer.Idea`), so it is on Start, and can be renamed, discarded and
  brought back as others. "Explore an idea" is the first button on Start, and in the menu of quick questions.
- **A way on is a section of the reply with a mark** (`question.Way`), not a card on the board, as was
  proposed. So nothing in an idea can get into the spec, and conversations, code and copying work as in answers.
- **Marks count at once** and can be undone. Claude is told of them with "Go on", or with what is written.
  "Go on" is called "More ways on" while there is nothing to tell.
- **A question or a fork** is agreed on by picking one of its answers, or by an answer of the user's own.
- **"Say it your way"** changes the words of a way on, which are then agreed on. "Write something down" adds one.
- **Earlier rounds** stay above, where what was passed over can still be taken up.
- **The idea so far** is at the right, the latest first, and under a button where the window is too narrow for it.
  "Read all of it" shows it as text. It can go along with a question elsewhere, as an earlier answer can.
- **What is ruled out, agreed on or maybe** is left out by the app when it comes back in the same words.
  In other words, it is Claude's to keep to.
- **What goes against** something agreed on or a guard rail is said on the way on. It is Claude's reading.
- The project's file is version 31.
- Not tried with the real Claude: how good its ways on are is for the user to judge.

#### Phase 35: what it becomes
"Make something of it" is there from the start, not only when all is settled:
- **A spec:** what is agreed on becomes requirements and decisions, and what is open its questions.
- **A piece of work:** a session, which begins where Claude says what it takes the work to mean.
- **A document:** to read or send, saved where the user says.

First it shows what goes along, to change: the agreed on is in, the maybes are out, and what is still open
is listed. "What is missing?" has Claude look for holes, as ways on. The idea stays, leads to what came of it,
and can become more than one thing.

#### Phase 35, as built
In `outcome.go`, `question/outcome.go` and `prompt/paper.go`.
- **What goes along** is a form with lists to tick: what the idea began with and what is agreed on are in, the
  maybes are out, what is open and what is ruled out are told as that. So something can be made of an idea with nothing agreed on.
- **A spec:** before there is one, the idea is put in the description, after what is there, to be read and sent by the
  user. Once there is one, Claude makes cards of the idea in it, open, to settle, and they say where they are from.
- **A piece of work** is a session as any other. A plan that asks nothing says its meaning itself, as elsewhere.
- **A document** is a session too: its sections can be talked about, and what is written changes it. Each reply is the
  whole document. It is saved as Markdown where the user says, and tells when it has changed since.
  It can't be saved as `CLAUDE.md`, in `.git`, or under a name that tends to hold secrets.
- **What came of it** is under the idea so far, and in More. What was made leads back to the idea.
- **"What is missing?"** is a round of ways on, in the same menu.
- An idea that changes later doesn't change what was made of it. It can be made again.
- The project's file is version 32.
- Not tried with the real Claude.

#### Phase 36: paths
- **A path** is a direction or a side of the idea, with a name, ways on and an "agreed on" of its own. What
  was agreed on before the fork counts in all of them. "Fork" begins some, and so does "Explore apart" on any card.
- **Either or, or both:** paths that rule each other out are compared side by side, and one is chosen, the others rest.
  Sides of the same thing go on beside each other.
- **Joining** two paths has Claude suggest what they come to together. Where they disagree, the user is
  asked, one thing at a time. Neither path is lost.
- **The map** shows the paths from left to right, where they part and meet, and what each came to in a few
  words. The app draws it from what there is, so it is always right. Pressing a path goes there.

#### Phase 36, as built
In `paths.go`, `map.go` and `question/path.go`.
- **A path** keeps where it left off (`question.Path`), and each round says which it is on. So what was agreed on before the
  fork counts on both sides, and what comes after only where it was said. A mark changed on something
  from before the fork changes it on all the paths that share it.
- **"Explore apart"** is on every way on. On a fork it is "Explore each apart": the first path is begun at once, and
  the others when the user goes there and presses for it, so nothing is asked that nobody reads.
- **The path on show** is named at the top, with a menu for the rest, and the paths are over the idea so far at the right.
- **Comparing** shows what came of each by itself, side by side. It is drawn from what there is, not asked for. "Go on with"
  one lets the others rest, and answers the fork they are from. It can be undone.
- **Which rule each other out:** those from the same fork are offered to be compared. Others can be, from the menu.
- **Joining** is a path of its own, from both. Claude is told which side each thing is from, and to ask about
  what disagrees first, one thing at a time. That is its to keep to.
- **The map** is laid out from the paths, and is a list where there is too little room. A path pressed is shown.
- **One round at a time** in an idea: while Claude is at one path, another can't be shown.
- **What is made of an idea** is made of the path on show, and the form says which.
- "Read all of it" has every path. The project's file is version 33.
- Not tried with the real Claude.

#### Phase 37: seen another way
Of the whole idea, a path or a card, when asked for:
- **In short:** a summary in a few lines, or a page for someone who hasn't seen it. It says when the idea
  has changed since.
- **As a chart** or a flow chart, as in phase 23.
- **As a sketch of a screen:** boxes, words and buttons, which Claude describes and the app draws. New.
- **As code:** what is there now, or an example of what would be, as in phase 28.
- **Not photos or drawn pictures:** Claude Code writes text and can't make images.

#### Phase 37, as built
In `views.go`, `sketch.go`, `part/sketch.go`, `question/view.go` and `prompt/view.go`.
- **"Show it"** is under the ways on, for the path on show: in a few lines, for someone new to it, as a chart, as a
  sketch of a screen, or as code. It is shown under what the idea is taken to be, until the user goes on or puts it away.
- **A view** (`question.View`) is of the idea as it was, and says when something was settled since. What is
  only suggested doesn't count, as that changes with every round. All are kept, at the right and in the menu.
- **"Say what should be different"** makes one again from the one before, which is kept too.
- **On a card,** "Show it" has a chart, a sketch or the code of that way on, which are then on its card.
  Saying it another way takes them off, and undoing brings them back.
- **A sketch** is a list of plain things, which Claude names and the app lays out: up to three screens, a phone's or a
  computer's. What can't be drawn is left out. It can be read as words. Nothing in it can be pressed.
- **Nothing is agreed on by a view.** Claude isn't told of them in the next round. A sketch can go along with what is made of the
  idea, as words, and is out until it is ticked.
- **As code** without the application's folder has only examples.
- **A chart asked for on a way on** was made and not shown on its card since phase 34. It is now.
- The project's file is version 34.
- Not tried with the real Claude.

#### Phase 38: a partner to think with
Asked for on 2026-12-31: Start is to be a visual abstraction of what Claude does, and exploring an idea a mode of its own
where Claude is a rubber duck and a devil's advocate, shows what an idea would imply, accepts what is good and can
show the concept.
- **A conversation first:** Claude answers what was said. The cards are what comes of the talk, and there may be none.
- **Honest:** it says when something is good and why, without objections for their own sake, and as plainly when it doubts.
- **Against it, what it would mean, only listening:** asked for of the whole or of one thing.
- **A place apart** from the work, on Start and in how it looks.

#### Phase 38, as built
In `idea.go`, `home.go`, `question/idea.go` and `prompt/idea.go`.
- **A reply** (`Turn.Reply`) is over the cards, and what was said before goes along, the last 12 turns.
- **New cards:** worth keeping, which is how Claude accepts what the user said; objection; and what it means. One can
  have a chart from the start.
- **"Think with me"** has Claude argue against it, say what it would mean, look for what is missing or surprise. "Only
  listen, and ask me" stays on until it is turned off; "More ways on" still asks for ways then.
- **On each card,** More has "Argue against this" and "What would this mean?", also for what is agreed on.
- **"Fair point"** is what keeping an objection, a weak spot or an implication is called. It is then told as "To reckon with", so
  that it isn't taken for something to build.
- **Nothing is agreed on by Claude,** whatever it says of it. How honest it is, is its to keep to.
- **Start** has the ideas behind a band of their own, which says when Claude has something for the user. They aren't among
  the work, and Back from an idea leads to them.
- The project's file is version 35.
- Not tried with the real Claude.

#### Phase 39: the work as a picture
- **Each piece of work** goes through understanding, planning, building, checking and keeping. Start shows where each
  is, what Claude does for it now and where it waits for the user. Pressing one opens it.
- **It is drawn from what is known,** as the map of an idea is, and asks Claude for nothing.
- The layout is proposed to the user before it is built.

Proposed and approved on 2026-12-31, with one lane large and questions answered in the session:
- **A lane for each piece of work,** a path with five stops: Understand, Plan, Build, Check, Keep. What is behind it is
  filled, where it is now is large, and what is ahead is an outline. A question has a lane with two stops, Asked and Answered.
- **Under the stop it is at,** what Claude does there now: the file it reads or changes, or the command it runs, as it happens.
  Where it waits for the user, the question itself and a button to it.
- **One lane is large,** the first that waits for the user or else the one last at work. The others are a line high, with the same
  path in small. Pressing a lane opens its session.
- **What is done** is a shelf under them: a line each, folded after a few.
- **The place to write** is at the foot, as in a session, with the quick questions over it. The band to the ideas is over the lanes.
- **Not shown:** how far Claude is within Build, in percent or by the plan's steps. It doesn't say, so it isn't guessed at.
- With nothing under way there are no lanes, and the place to write is in the middle.

#### Phase 39, as built
In `lanes.go` and `home.go`.
- **Where a lane is** follows from `app.stage`, and for something asked beside the work from the work itself.
- **A thing just asked** has the short path until Claude has replied, as it isn't known before whether it is work.
- **Only what Claude is at now is large,** or is held up at by a question: its path, the last three things done, what it does now
  and the question with a button to it. What a search was for isn't told, as it is a pattern.
- **All that can be gone on with is a line** under "Continue": work with its path in small and how it stands, ideas marked "Idea",
  and answers. At first what waited for the user was large too, as proposed, but the user found that it filled the view with details of
  something they may not go on with.
- **Never folded away:** what waits for the user or has something new, work that isn't kept yet, and the spec while something in it is open.
- **It is told anew** as it happens, looked at four times a second, and made again only when something changed.
- **An idea begins** in the same place to write, with "Think it through" beside Send. The band and the page of their own that ideas had
  from phase 38 are gone.
- **With nothing there yet** the place to write is somewhat down from the top, not in the exact middle.
- Nothing new is kept in the project's file.

#### For all of them
- **The rule stays:** the agent proposes, the user decides. An idea is kept apart from the board, so nothing in it
  is in the spec before phase 35 puts it there.
- **Claude only reads,** and the application's code only when it is connected and goes along.
- **Guard rails** go along, but don't stop an idea: a way on that crosses one says so.
- **Short:** a way on is a title and at most three lines. The rest is there when opened.

### Phases 40 and 41: a spec, explained
Asked for on 2026-12-31: specs are often written for the agent that builds from them, and there is much to digest. One should be able
to see what a spec is about and what is done of it, with what is hard told in plain words and shown, as a row of cards, each to be
made simpler or more technical. Approved the same day.

#### Phase 40: a spec, explained
- **A page over the window,** opened from More, and closed back to where one was. One picks a spec: the one made here, or a document of
  the application's folder.
- **The whole first:** what it is about in a few lines, a picture of it, and how much of it is done.
- **Then a card at a time,** one for each phase or idea in it, in the order that explains it best: what it is, why it is there, how it
  fits with the rest, and the words one needs to know.
- **Four levels** for each card: very simple, in plain words, with more detail, technical. It stays where it was left.
- **Show it:** step by step, side by side, as a sketch of a screen, as an everyday example, in the code. Claude can describe
  charts and screens, and the window draws them; it can't make photos.
- **Ask** about a card. What was asked and answered stays on it.
- **The spec's own words** are a press away, so that what is said of them can be checked.
- **Done, says the spec:** where a card has it from is told. Nothing is looked up in the code for it yet.
- **A card is told when one gets to it,** and kept in the project, so nothing is paid for that isn't read.

#### Phase 40, as built
In `guides.go`, `guide/` and `prompt/guide.go`.
- **Two kinds of request:** one finds the cards of the whole spec, given with its lines numbered; the others tell one card, given only
  what the spec says on it and the names of the other cards.
- **A card's words are cut from the spec by the app,** by the lines Claude names, so they are the spec's own. A card whose lines aren't
  there is left out, and so is a status without the line that says it.
- **How much is done** is counted by the app from the cards.
- **A card is told once one has stayed at it** for two thirds of a second, so going past one asks for nothing. Until then, and
  while Claude writes, its one line is there. When it fails it isn't tried again by itself.
- **A level told before** is there at once. Another is told from the one nearest to it, so that it is the same told anew.
- **One picture for each way:** made again, it takes the place of the one before.
- **Documents to pick from** are those in the connected folder, with those named as specs first. Files that tend to hold secrets
  are not among them.
- **When the spec was changed** the page says so, and it can be read anew: cards whose words and title are as they were keep all that was
  told, shown and asked. This much of phase 41 came along, as the page would else tell of a spec that isn't there.
- **In a narrow window** the list of cards is a menu.
- **Not done:** a spec over 600 thousand letters is refused.
- Kept in the project's file, which is version 36.

#### Phase 41: what is really done
- **Check it in the code:** for a card, Claude looks for what the spec says is there, and shows where it found it, what is missing
  and what it couldn't tell. What the spec says and what was found stand beside each other.
- **Changed since:** a card whose part of the spec was changed says so, and shows what is new in it.

#### Phase 41, as built
In `guide/check.go`, `guide/follow.go` and `guides.go`.
- **A check is asked for,** a card at a time. Claude names up to eight things the spec says there are, and for each: found, partly there,
  not found, or that it couldn't tell, with what it saw.
- **Found needs proof:** the app looks up the lines Claude names. With none of them there word for word it isn't certain, whatever
  Claude says. The spec itself doesn't count.
- **What the spec says stays** beside what was found, and isn't changed by it. Claude reads the code; it doesn't run it.
- **In the list,** a card the spec calls done where something is missing has a warning. The whole says how many cards were checked.
- **What is new in the spec** the app finds itself, each time the page is opened, and asks Claude nothing: every card is followed to where its
  words are now. One whose words are others says so and shows the lines, and is explained anew when the user asks, or left as it is.
- **A box that was ticked** since changes how far a card is.
- **What is new in no card** can be read by itself, until the spec is read anew. A card with nothing left in the spec says that.
- **Not done:** a spec with more than 1500 lines changed at once isn't followed, but read anew. A guide made in phase 40 is followed only
  once it was opened with its spec unchanged, as the text wasn't kept before.
- Kept in the project's file, which is version 37.

### Phases 42 and 43: specs that aren't finished
Asked for on 2026-12-31, and approved the same day. A project gathers specs that were begun and left: which are they, where did each
really stop, and what is next? Many specs have a box to tick for each phase, but not all, so the app says when it can't tell.

#### Phase 42: found, and where they stopped
- **The list of specs** has those first that were begun and aren't finished, with how much is done, what is next and when they were
  changed. It is read from their boxes, and Claude is asked nothing. Then those not begun, those without boxes and the finished.
- **Pick up here,** at the whole of such a spec: what comes next, what was finished last, and what isn't decided yet.
- **Those two are looked for in the code** by themselves, as that is where a spec and what is there differ most: something half
  built, or built and never ticked off.

#### Phase 42, as built
In `guide/boxes.go` and `guides.go`.
- **Unfinished** is a spec with boxes ticked and boxes open. Boxes in a block of code don't count, and neither do those of documents that
  aren't named or put as specs are, as a README. The latest changed is first. A group of more than five is folded, but for this one.
- **What is next in the list** is the first open box. In the guide it is what the spec itself names as next, when Claude finds that it does;
  else what is under way, else the first in the spec that isn't begun.
- **Looked for by itself** once one stays at the whole for two thirds of a second, and only once for each card. Without a connected folder
  nothing is.
- **What it comes to is said in words:** begun in the code or not, all there and perhaps only not ticked off, or called done with
  something missing. Where the spec and the code don't say the same it stands out.
- **Not decided** are lines of the spec itself. A guide from before this phase has none until it is read anew.
- **When it was changed** is when the file was last written to, not when it was last committed.
- **Tried on the specs of a real project:** 224 documents were looked at in a tenth of a second.
- The project's file is version 38.

#### Phase 43: gone on with
- **Continue with this,** on a card: a piece of work as any other. Claude says what it understood, and there is a plan before anything
  is built. The spec's own words go along, and what was found in the code, so that nothing is built twice.
- **One step at a time,** never the whole spec.
- **Ticked off:** once the work is accepted the app offers to tick the box in the spec. It shows the line, and writes nothing else. It is a
  third thing the app writes in the application's folder, and only when the user presses for it.
- **Not on Start,** but for work that was begun on.

#### Phase 43, as built
In `steps.go`, `guide/boxes.go` and `codebase.Tick`.
- **Continue with this** is on every card that isn't done, on one that is called done where something wasn't found, and at "Pick up here". Its
  session begins with the spec's own words on that step, what was found in the code and what the spec leaves open.
- **Start a conversation about this** is there instead on a card that is done: the spec says so and nothing was found missing, or all of it
  was found in the code. Nothing is planned unless the user asks for it, and it doesn't count as work on the card.
- **Not twice:** a card with work on it leads to that. Once the work is kept and something is left, one can continue again.
- **Not for the spec made here,** which has its iterations.
- **From the session** the list at the right leads back to the card.
- **The box is ticked in the work's own copy** until that is committed, so that it goes along with the work, and is offered where the work
  is kept. Once the work is merged it is ticked in the application's folder, and is a change of its own there. Between the two nothing is
  offered, as a change then would hold up the merge.
- **The line is found anew** each time, by the name of the step. If it is ticked, gone, or could be another, nothing is offered. Only its box
  is written, and nothing at all when the file was changed meanwhile.
- **A step with no box** of its own in the spec can be continued with, but not ticked off.
- The project's file is version 39.

### Noted for after the guard rails: a control center
Asked for on 2026-12-30, and not designed yet: one place for a whole project, for its
skills and the other things that belong to the project.

## Open questions
Phases 34 to 37: is Keep, Go deeper, Maybe and No the right four? Is landing before paths the right order?

Phase 22: is the list in A right? Should B be there at all, and off from the start?
Is what C tells of right?

Settled when phase 10 began, as proposed: a new project builds in manual mode;
a build works in a worktree unless the application's folder is chosen; and
building, reviewing and keeping are three phases.

Settled when phase 2 began, as proposed: the spec goes to the target
repository and the working state to the user's data folder; changes go in
rounds and explanations at once; Claude only to begin with.

Settled when phase 28 began, as proposed: 28 and 29 come before 26 and 27, and code is
there to read at once, not folded.

Settled when phase 25 began, as proposed: the four groups of rails; a file of their own
in the repository; the list of what only reads, from phase 22, built with phase 27, and
its notifications whenever wanted.

## Revision history
- 2026-12-28: first draft.
- 2026-12-28: phase 1 built.
- 2026-12-28: phase 2 built; three open questions settled.
- 2026-12-28: phase 3 built.
- 2026-12-28: quick questions, conversations and what next added as phases 4
  to 6, the first taking in the configurable actions; the later phases moved.
- 2026-12-28: phase 4 built. The agent may read a folder chosen per project,
  and answers live on a page apart from the spec, both as proposed.
- 2026-12-28: phase 5 built, with the code read for everything. The code
  browser added as phase 6, and the later phases moved.
- 2026-12-28: tried by the user up to phase 5: good for a first version. The
  design is left for version 2.
- 2026-12-28: phase 6 built.
- 2026-12-28: phase 7 built, what goes along with a question added to it.
- 2026-12-28: phase 8 built; documents picked for a question, asked for then, added to it.
- 2026-12-28: phase 9 built; the right-click menu and folders first added.
- 2026-12-28: phase 10 proposed as three, building, reviewing and keeping.
- 2026-12-28: the proposal changed: the agent's own modes, as Claude Code has
  them, in place of limits of the app's.
- 2026-12-28: phase 10 built.
- 2026-12-28: phase 11 built.
- 2026-12-28: settings for a project: account, program and model.
- 2026-12-28: the project named at the top, and asked about when its folder changes.
- 2026-12-28: phase 12 built, and waiting conclusions shown and saved.
- 2026-12-29: version 2 planned as phases 13 to 18, the links before the design.
- 2026-12-29: phase 13 built.
- 2026-12-29: version 2 planned again around three screens, as the window was
  cluttered and too much about specs. Impact, the map and clearer cards wait.
- 2026-12-29: phase 14 built.
- 2026-12-29: phase 15 built, within one project; several projects left for later.
- 2026-12-29: a project named by its folder; the agent settles merges that conflict.
- 2026-12-29: phase 16 built, with three things asked for: agreeing on what is meant,
  an answer going on to work or the spec, and decided work taken into the spec.
- 2026-12-29: phase 17 built, asked for before the look, which is phase 18 now.
- 2026-12-29: a session shows all that was said in it.
- 2026-12-29: a plan lists what was decided, and "Do it" became "Agree and start".
- 2026-12-29: the look proposed, with its movements as a phase of their own.
- 2026-12-29: a conversation says how it ends: what becomes of a conclusion is asked
  over the choices, and closing is "Close, change nothing" or "Decide later".
- 2026-12-29: a double click on a card, or a part of an answer, opens its
  conversation.
- 2026-12-29: phase 18 built, with zooming, which was asked for with it.
- 2026-12-29: the cards in the conversation proposed, before the movements, which
  will move them.
- 2026-12-29: phase 19 built. What waits is reached from every screen of a session,
  and what one was led to stands out.
- 2026-12-29: one session is one piece of work, and a plan replaced is kept.
- 2026-12-29: while the agent works, what it says is added at the end and followed,
  and how it goes is one line at the foot, so nothing jumps.
- 2026-12-29: a session opens at its work when that is what came last, also after
  the app was closed.
- 2026-12-29: phase 20 built.
- 2026-12-29: what the agent did is listed for each thing it was asked.
- 2026-12-29: a change is shown beside what was decided, and can be talked over
  and settled there. Tables are drawn as tables.
- 2026-12-29: work that is kept is told from an answer that was read.
- 2026-12-29: fewer questions and notifications proposed, as phase 22.
- 2026-12-29: a plan as a picture proposed, as phase 21.
- 2026-12-29: phase 21 built.
- 2026-12-29: the picture of a plan is also there while deciding. Figures proposed, as phase 23.
- 2026-12-29: phase 23 built, without lines.
- 2026-12-29: a chart can be asked for, and an answer can compare what it names.
- 2026-12-30: flow charts, and the skills used listed with what the agent did.
- 2026-12-30: phase 24 built: the user's skills and `CLAUDE.md` in answers and plans, when chosen.
- 2026-12-30: a button with more words than fit has them on more lines.
- 2026-12-30: charts in the conversations too, where one asked for was drawn with characters.
- 2026-12-30: copies are in the repository, out of the way, and a question outlasts the
  agent that asked it.
- 2026-12-30: the app is called No Rocks, `norocks`; it was productmanager. What it kept
  under that name is copied the first time it starts.
- 2026-12-30: guard rails proposed, as phases 25 to 27, begun before phase 22. A control center
  noted for after them.
- 2026-12-30: "What changed" shows files and coloured lines, and steps, decisions and answers
  can be shown in the code.
- 2026-12-30: phase 25 built: guard rails go along with all that is asked, and a session
  has its goal and what is for later at its top.
- 2026-12-30: phases 28 to 32 proposed: snippets and examples in explanations, and code to say what
  happened and what would.
- 2026-12-30: phase 28 built: code beside what is said, from the file, suggested or an example.
- 2026-12-30: phase 29 built: what the review finds is explained under the lines that changed.
- 2026-12-31: phase 31 built: what changed can be read after the copy is removed.
- 2026-12-31: phase 26 built: plans and work are compared with the guard rails, and the user settles what crosses one.
- 2026-12-31: phase 33 built: messages copied, text selected, sessions discarded.
- 2026-12-31: phase 27 and part A of phase 22 built: guard rails that stop, and commands that only read let through.
- 2026-12-31: exploring an idea proposed, as phases 34 to 37, before phase 22 B and C.
- 2026-12-31: phase 34 built: an idea, explored in rounds.
- 2026-12-31: phase 35 built: what an idea becomes.
- 2026-12-31: phase 36 built: an idea that branches and joins, and its map.
- 2026-12-31: phase 37 built: an idea seen another way, with sketches of screens.
- 2026-12-31: Start for the work and ideas as thinking together, as phases 38 and 39, before the rest of phase 22.
- 2026-12-31: phase 38 built: Claude talks an idea through, argues, says what it would mean, or only listens.
- 2026-12-31: phase 39 built: the work on Start as lanes, from understanding to keeping. Ideas are listed under it.
- 2026-12-31: phases 40 and 41 added, a spec explained and checked against the code, before the rest of phase 22.
- 2026-12-31: phase 40 built: a spec, explained a card at a time.
- 2026-12-31: phase 41 built: a card checked in the code, and what is new in the spec since.
- 2026-12-31: phases 42 and 43 added, unfinished specs found and gone on with, before the rest of phase 22.
- 2026-12-31: phase 42 built: unfinished specs first in the list, and where each stopped.
- 2026-12-31: phase 43 built: a step of a spec gone on with as work, and ticked off once it is accepted.
