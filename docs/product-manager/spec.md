# Product manager: Living Spec

Status: **phase 2 built, waiting to be tried**. Phases wait for
confirmation.

## Goal
A colourful, delightful desktop app in which a product manager steers an AI
agent through building an application: first to a spec, then through its
implementation, one iteration at a time.

The agent's replies are never a wall of text. Each is cut into parts, and
each part can be answered, questioned, changed or dropped on its own.

**The rule everything follows: the agent proposes, the product manager
decides.** Nothing enters the spec, and no iteration starts, unless the
product manager accepted it. What the agent would otherwise have decided
silently is shown as a decision, with its alternatives.

## Non-goals
- A chat window, or an editor for code.
- Reviewing diffs line by line. The app says what changed and why; a review
  tool shows the code.
- Several people working on one project at once.
- Issue trackers, estimates and time plans.

## How it works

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
- [ ] **Phase 3: Iterating.** All built-in actions, threads, old beside new,
  gathered rounds, ruled-out parts, undo.
- [ ] **Phase 4: Configurable actions,** edited in the app.
- [ ] **Phase 5: The spec ready.** Written to the repository, the check for
  open parts, the decision log.
- [ ] **Phase 6: Iterations planned.** The agent proposes them; each is
  planned and its decisions settled. Still read-only.
- [ ] **Phase 7: Iterations built.** Building, stopping to ask, the report,
  the check for unapproved decisions.

Phases 1 to 5 are a complete tool for writing specs.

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
- **On disk:** `$XDG_DATA_HOME/productmanager/projects/<id>/project.json`,
  else under `~/.local/share`, the user's alone to read. Saved twice a second
  while something changes, on leaving a project and on closing. The project
  last changed opens at the start.
- **Settings:** `settings.json` in the user's config folder: the agent's
  command, model and environment, as `CLAUDE_CONFIG_DIR` for another account.
- **`-demo`** shows the made-up replies, asks no agent and saves nothing.
- **Waiting for phase 3,** and saying so when pressed: sending a round,
  explaining, prompting, dividing and "You propose".
- Not in it: deleting a project.

## Open questions
1. During a build, how far is the agent let loose: editing files and running
   the commands the project allows, on a branch of its own (proposed), or
   asking before each command?

Settled when phase 2 began, as proposed: the spec goes to the target
repository and the working state to the user's data folder; changes go in
rounds and explanations at once; Claude only to begin with.

## Revision history
- 2026-12-28: first draft.
- 2026-12-28: phase 1 built.
- 2026-12-28: phase 2 built; three open questions settled.
