# productmanager

A desktop app in which a product manager steers an AI agent through building
an application: to a spec, then through its iterations. The agent proposes,
the product manager decides. Built on pixframe (`../pixframe`). See
`docs/product-manager/spec.md`.

## Commands

```bash
GOWORK=off go build ./...
GOWORK=off go test ./...
GOWORK=off go vet ./...
```

Use `GOWORK=off`: a local `go.work` may point at a sibling `../pixframe`.
The tests start ebiten and need a display.

## Layout

```
main.go      starts the window
app.go       the window: steps, pages, sending, the reply arriving
describe.go  the Describe page: what the app is, in the user's words
specify.go   the Specify page: the parts beside the spec, what is written
card.go      a part's card, its actions, what can be asked about it
keys.go      keys, menus and the help page's text
pieces.go    wrapped text, flows, buttons, pills, editors
theme.go     the light and dark themes, a colour for each kind of part
icon.go      the app's icon, drawn
part/        parts, what can be done with them, the spec from them; no UI
sample/      made-up replies, until an agent is behind the window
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
- Only what the user accepted, answered or wrote enters the spec.

## Testing

- Use testify: `assert`, and `require` when a test cannot go on.
- Never call a real AI agent in a test. Use a fake one.

## UI

- Never launch the window or touch the clipboard. The user checks visuals.
- Read pixframe's `GUIDE.md` (its "Pitfalls" too) before UI work.
- Theme colours in rounded images are read when made: a theme switch makes
  the cards, strip and buttons again.

## Git

- The main branch is `master`.
- Commit only when the user asks. Push only when asked.
- One-line summary, short body.

## Living specs

- Large work gets a spec in `docs/<topic>/spec.md`. Confirm each phase
  before starting it. After a phase: update the spec, report, and wait for
  the user to confirm. Then commit. One phase is one commit.
- Reports use short labelled bullets: what changed, what differed from the
  plan, what to verify.
