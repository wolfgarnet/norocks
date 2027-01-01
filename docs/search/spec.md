# Search

Status: approved on 2026-12-31. All three phases are built.

## Goal
A project gathers much: hundreds of documents, sessions, ideas, cards and answers. One should find
any of it by typing what one remembers, a name or a few words that were in it, without knowing where
it is kept.

## Non-goals
- No search by meaning, and nothing asked of Claude: it is at once, and free. "Where did we decide on
  this?" can be asked of Claude as it is today.
- No search across projects, to begin with.
- No search in what is kept from the agent (`agent.Unread`), nor in what isn't in the project.

## What there is today
- The Code page filters its files by name (`/`), and finds text in the file shown (Ctrl+F).
- The specs to pick from are in groups, with the unfinished first. Long groups are folded, and
  one looks through them by eye.
- Sessions, ideas, answers and cards can't be searched at all.

## How it works

### In the list of specs
```
 Understand a spec
 [ maps wave                                            ]   6 of 224

   procedural-maps        3 of 6 done · docs/procedural-maps/spec.md
   map-level-model      10 of 11 done · docs/map-level-model/spec.md
 In the text
   td-balance-simulation  "…each wave is run on ten maps…"
```
- **A field on top** that has the keys at once. The list narrows as one types.
- **By name first,** then by what is in the text, with the line it was found in. All the words must
  be there, in any order; upper and lower case are the same.
- **While one searches** nothing is folded, and how far each spec is stays in its line.
- **Enter** opens the first. **Escape** empties the field, and then closes the page.

### One search for the whole project
```
 Ctrl+P    [ invoice pdf                                ]

 Sessions    Save an invoice as a PDF                 kept 12 Dec
 Ideas       Shopping together          "…a PDF for the shop…"
 Cards       Decision: one file for each invoice
 Documents   docs/invoices/spec.md      "…as a PDF, by post…"
 Files       pdf/invoice.go
 Do          Write a spec…
```
- **From anywhere** with Ctrl+P, or Shift twice while nothing is being written, and under More on Start as "Search…".
- **What is searched:** sessions and ideas, with what was said in them; the cards of the spec and of plans;
  specs that were explained, by their cards; documents, by name and text; code files, by name; and what can
  be done in the app.
- **A few of each kind,** the best first, with a way to see all of one kind.
- **Pressing one goes there:** the session, the card, the document's own page. What is discarded is found
  too, and says so.

### Within what is long
- **In a session:** Ctrl+F finds in all that was said, and goes from place to place.
- **In a spec that is explained:** the list of its cards is filtered, by their names and the spec's words.
- **In something to read over the window:** Ctrl+F too.

## Design notes
- `pixframe/command` is the box for the one search: sections, fuzzy names, the matched letters lit. It is
  opened with Ctrl+P there already. `pixframe/palette` matches names and paths.
- Text in documents is read in the background, once, and again only for a file that was changed
  (`codebase.Stamp`). What is typed is never held up by it: what is found later comes in below.
- Nothing is written to disk for it.

## Phases
- [x] **Phase 1: The list of specs.** A field that narrows it, by name and by text.
- [x] **Phase 2: One search.** Ctrl+P, over all there is in the project.
- [x] **Phase 3: Within what is long.** Finding in a session, an explained spec and a text over the window.

### Phase 1, as built
In `choosing.go`, which the list of specs moved to, and `seek/`, which the later phases are to use too.
- **Names first:** those with all the words in their name, then in their path or the title they were explained
  under, and then those with the words in their text. Within each the last changed is first.
- **The line shown** is the one with most of the words, cut around the first of them.
- **Parts of words count:** "proj" finds "projectile". It isn't fuzzy, as letters strewn over a long text are
  found nearly anywhere.
- **Also found:** the spec made here, and one that was explained and whose document is gone since.
- **Sorted** in groups as it comes, or by what was last changed, by how much is left to do, by what is nearly done,
  or by name, and each of them the other way round. What has nothing left stays last when it goes by what is left. What is
  found is sorted the same. The choice is remembered, for every project.
- **40 of each** are shown, and then how many more there are.
- **What is read:** up to 1000 documents and 32 MB of text, when the page opens, and let go of when it closes.
  Those beyond that are found by name, and it says how many. Nothing is read while one types.
- **Measured** on the 224 documents of pixelmaster: 0.1 s to read, and up to 0.07 s for a search.

### Phase 2, as built
In `searching.go`, in pixframe's command line box.
- **Ctrl+P** opens it while one writes too, and what was written stays. It doesn't open over a question, a form
  or a conversation.
- **Before anything is written** it offers the latest sessions and ideas, and what can be done.
- **Words, not letters strewn about:** the same matching as in the list of specs, also for names. So "invoice pdf"
  finds them in any order.
- **In sessions** it looks in what was asked and answered, in what was said about a part of an answer, in plans, and in
  what was said during the work; not in the commands that were run.
- **Found in a text,** a line shows it after the name.
- **A document** opens as text on the Code page, at the line found. Having it explained asks Claude, so that is the
  user's to press for. Specs that were explained are a kind of their own, and open at the card.
- **Up to eight of each kind,** and "… more" for the rest.
- **All is gathered when it opens,** the documents in the background, and let go of when it closes. Reading them anew is
  fast enough that nothing is kept for the next time.

### Phase 3, as built
In `finding.go`, and for the cards in `guides.go`.
- **Ctrl+F in a session** puts a field over what is read, also while one writes. All that was said is then shown, and long
  messages in full. Also under More.
- **Enter and Shift+Enter** go on and back, round at the ends, and it says "2 of 7". The place it is at is selected, so
  Ctrl+C copies it. Escape takes the field away.
- **As it was typed:** here the words must stand together, as one looks for a place and not for a thing. Small labels and
  what is drawn aren't looked in.
- **In a text over the window** it is the same.
- **In a spec that is explained** a field over the list of cards narrows it, by their names and the spec's words; Ctrl+F goes
  to it, and Enter opens the first. Where the window is too narrow for the list there is none.

## Open questions
- Should the one search look in the text of code files too, or is their name enough? Proposed: their name, as
  the code's text would drown the rest, and Claude is better at finding things there.

## Revision history
- 2026-12-31: first draft, approved.
- 2027-01-01: phase 1 built, and sorting added to it.
- 2027-01-01: phase 2 built.
- 2027-01-01: phase 3 built, and the other way round added to the sorting.
- 2027-01-01: Shift twice opens the one search too, as in pixframe's other apps.
