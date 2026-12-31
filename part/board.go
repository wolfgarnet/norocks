package part

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
	"time"
)

var (
	// ErrNotFound is a part named that the board hasn't.
	ErrNotFound = errors.New("no such part")
	// ErrNotAllowed is an action the part's kind or state has no use for.
	ErrNotAllowed = errors.New("not possible for this part")
	// ErrEmpty is an answer, objection or edit with no text.
	ErrEmpty = errors.New("nothing was written")
)

// Action is something done to a part.
type Action int

const (
	Accept Action = iota
	Choose
	Answer
	Delegate
	Object
	Edit
	Divide
	Drop
	Reopen
	Ask
	Use
	Refuse
	Move
	ChangeRail
)

// Allows says whether an action applies to a part as it is now.
func (part *Part) Allows(action Action) bool {
	if part.Proposal != nil {
		// The change is settled first: the rest would act on words that
		// may be about to go.
		return action == Use || action == Refuse || action == Ask
	}
	waiting := part.State == Open || part.State == Objected
	if action == ChangeRail {
		return part.Rail != nil && part.Kind != Note && waiting
	}
	if part.Rail != nil && part.Kind == Note {
		return action == Ask // it is only told of
	}
	if part.Rail != nil && action != Ask && action != Reopen && action != Accept && action != Drop {
		return false // it is kept, allowed or changed, and nothing between
	}
	switch action {
	case Ask:
		return true
	case Reopen:
		return part.State != Open
	case Drop:
		return waiting
	case Divide:
		return waiting && part.Kind != Note
	case Accept:
		return waiting && (part.Kind == Decision || part.Kind == Risk || part.states())
	case Choose, Answer:
		if action == Choose && len(part.Choices) == 0 {
			return false
		}
		return waiting && (part.Kind == Question || action == Choose && part.Kind == Decision)
	case Delegate:
		return waiting && part.Kind == Question
	case Object:
		return waiting && (part.Kind == Decision || part.Kind == Risk || part.states())
	case Edit:
		return waiting && part.states()
	case Move:
		return part.Kind == Iteration && part.Stands()
	}
	return false
}

// states says it says what is to be, in the product manager's words if
// they like.
func (part *Part) states() bool {
	return part.Kind == Requirement || part.Kind == Iteration || part.Kind == Step
}

// Board is a project's parts, in the order they are shown.
type Board struct {
	Parts []*Part
	// unsent are the parts changed since the last round was sent, and
	// sending those in a round under way.
	unsent  map[string]bool
	sending map[string]bool
	// last is the number of the last ID given: one of a part gone isn't
	// given to another, which replies on their way would be put on.
	last int
	// Now is the clock; time.Now when nil.
	Now func() time.Time
}

func (board *Board) now() time.Time {
	if board.Now != nil {
		return board.Now()
	}
	return time.Now()
}

const idPrefix = "part-"

// Restore is a board of parts kept, and those of them not sent.
func Restore(parts []*Part, unsent []string) *Board {
	board := &Board{Parts: parts}
	board.tidy()
	for _, id := range unsent {
		if board.Find(id) != nil {
			board.mark(id)
		}
	}
	return board
}

// Changed are the parts changed since the last round answered, in order.
func (board *Board) Changed() []string {
	var changed []string
	for _, part := range board.Parts {
		if board.unsent[part.ID] || board.sending[part.ID] {
			changed = append(changed, part.ID)
		}
	}
	return changed
}

// Add puts an agent's parts at the end, giving those without one an ID.
// It says which ID each Ref became.
func (board *Board) Add(parts ...Part) map[string]string {
	var inserted []*Part
	named := map[string]string{}
	for _, added := range parts {
		made := board.insert(len(board.Parts), added)
		if inserted = append(inserted, made); made.Ref != "" {
			named[made.Ref] = made.ID
		}
	}
	board.connect(inserted)
	return named
}

// insert puts a part at a place, with an ID if it has none.
func (board *Board) insert(at int, added Part) *Part {
	if added.ID == "" {
		board.last = board.Last() + 1
		added.ID = idPrefix + strconv.Itoa(board.last)
	}
	board.Parts = slices.Insert(board.Parts, at, &added)
	return &added
}

// Last is the number of the last ID given. It is kept with the parts, as one of
// a part that is gone may still be named in what was said.
func (board *Board) Last() int {
	for _, each := range board.Parts {
		board.Used(each.ID)
	}
	return board.last
}

// Used says an ID was given once, so it isn't given again.
func (board *Board) Used(id string) {
	if number, err := strconv.Atoi(strings.TrimPrefix(id, idPrefix)); err == nil {
		board.last = max(board.last, number)
	}
}

// Find is the part with an ID; nil for none.
func (board *Board) Find(id string) *Part {
	if at := board.index(id); at >= 0 {
		return board.Parts[at]
	}
	return nil
}

func (board *Board) index(id string) int {
	return slices.IndexFunc(board.Parts, func(part *Part) bool { return part.ID == id })
}

// allowed finds a part and checks the action applies to it.
func (board *Board) allowed(id string, action Action) (*Part, error) {
	found := board.Find(id)
	if found == nil {
		return nil, fmt.Errorf("%w: %q", ErrNotFound, id)
	}
	if !found.Allows(action) {
		return nil, fmt.Errorf("%w: %q is %s", ErrNotAllowed, found.Title, found.State)
	}
	return found, nil
}

// settle gives a part its state and outcome, to be sent with the next round.
func (board *Board) settle(id string, action Action, state State, outcome string) error {
	found, err := board.allowed(id, action)
	if err != nil {
		return err
	}
	found.State, found.Outcome, found.When = state, outcome, board.now()
	if state == Open {
		found.When = time.Time{}
		if found.Rail != nil && found.Rail.Now != "" {
			asked := *found.Rail
			asked.Now = ""
			found.Rail = &asked
		}
	}
	board.mark(id)
	return nil
}

func (board *Board) mark(id string) {
	if board.unsent == nil {
		board.unsent = map[string]bool{}
	}
	board.unsent[id] = true
}

// Accept agrees to a part as it stands.
func (board *Board) Accept(id string) error {
	outcome := ""
	if found := board.Find(id); found != nil && found.Kind == Decision {
		outcome = found.Title
	}
	return board.settle(id, Accept, Accepted, outcome)
}

// Choose settles a question or a decision with one of its choices.
func (board *Board) Choose(id string, choice string) error {
	found, err := board.allowed(id, Choose)
	if err != nil {
		return err
	}
	if !slices.Contains(found.Choices, choice) {
		return fmt.Errorf("%w: %q is not among the choices", ErrNotAllowed, choice)
	}
	state := Accepted
	if found.Kind == Question {
		state = Answered
	}
	return board.settle(id, Choose, state, choice)
}

// Answer settles a question in the product manager's own words.
func (board *Board) Answer(id string, answer string) error {
	return board.write(id, Answer, Answered, answer)
}

// Object sends a part back to the agent, with the reason.
func (board *Board) Object(id string, reason string) error {
	return board.write(id, Object, Objected, reason)
}

func (board *Board) write(id string, action Action, state State, text string) error {
	text = strings.TrimSpace(text)
	if text == "" {
		return ErrEmpty
	}
	return board.settle(id, action, state, text)
}

// Draw has a part shown as a figure too. It says and settles nothing new.
func (board *Board) Draw(id string, figure *Figure) error {
	found, err := board.standing(id)
	if err != nil {
		return err
	}
	found.Figure = figure
	return nil
}

// ShowCode has a part name the code it is about. It says and settles nothing
// new.
func (board *Board) ShowCode(id string, spots []Spot) error {
	found, err := board.standing(id)
	if err != nil {
		return err
	}
	found.Code = spots
	return nil
}

// Edit rewrites a requirement, which accepts it: the words are now the
// product manager's own.
func (board *Board) Edit(id string, text string) error {
	found, err := board.allowed(id, Edit)
	if err != nil {
		return err
	}
	text = strings.TrimSpace(text)
	if text == "" {
		return ErrEmpty
	}
	if text != found.Title {
		version := found.Version()
		version.Title, version.Body = text, ""
		version.Name, version.Icon, version.Figure, version.Code = "", "", nil, nil // they were of what it said
		if found.Kind != Requirement {
			// Their titles name them elsewhere, so they are kept short.
			title, body, _ := strings.Cut(text, "\n")
			version.Title, version.Body = strings.TrimSpace(title), strings.TrimSpace(body)
		}
		found.become(version)
	}
	return board.settle(id, Edit, Accepted, "")
}

// Drop rules a part out.
func (board *Board) Drop(id string) error { return board.settle(id, Drop, Dropped, "") }

// Divide replaces a part with smaller ones, put after it.
func (board *Board) Divide(id string, pieces []Part) error {
	return board.replace(id, Divide, Divided, pieces)
}

// Delegate leaves a question to the agent, whose proposal is a decision to
// settle like any other.
func (board *Board) Delegate(id string, proposal Part) error {
	return board.replace(id, Delegate, Delegated, []Part{proposal})
}

func (board *Board) replace(id string, action Action, state State, pieces []Part) error {
	if len(pieces) == 0 {
		return ErrEmpty
	}
	if err := board.settle(id, action, state, ""); err != nil {
		return err
	}
	at, scope := board.index(id)+1, board.Find(id).Scope
	var inserted []*Part
	for offset, piece := range pieces {
		piece.Parent = id
		piece.fit(scope)
		inserted = append(inserted, board.insert(at+offset, piece))
	}
	board.connect(inserted)
	return nil
}

// Reopen takes back what was settled. Parts that came of it, by dividing
// or proposing, go with it.
func (board *Board) Reopen(id string) error {
	if err := board.settle(id, Reopen, Open, ""); err != nil {
		return err
	}
	board.removeUnder(id)
	return nil
}

func (board *Board) removeUnder(id string) {
	board.remove(func(each *Part) bool { return each.Parent == id })
}

// remove takes parts away with all that came of them, an iteration's plan
// too.
func (board *Board) remove(goes func(each *Part) bool) {
	for _, child := range slices.Clone(board.Parts) {
		at := board.index(child.ID)
		if at < 0 || !goes(child) {
			continue
		}
		board.Parts = slices.Delete(board.Parts, at, at+1)
		delete(board.unsent, child.ID)
		delete(board.sending, child.ID)
		board.remove(func(each *Part) bool {
			return each.Parent == child.ID || each.Scope == child.ID || each.Scope == Review(child.ID)
		})
	}
}

// Ask adds what was asked about a part and the reply to its thread; the
// part itself stays as it was.
func (board *Board) Ask(id string, asked string, reply string) error {
	found, err := board.allowed(id, Ask)
	if err != nil {
		return err
	}
	if strings.TrimSpace(asked) == "" {
		return ErrEmpty
	}
	found.Thread = append(slices.Clone(found.Thread), Exchange{Asked: strings.TrimSpace(asked), Reply: reply})
	return nil
}

// Propose puts a change to a part before the product manager. A part gone
// meanwhile is ErrNotFound.
func (board *Board) Propose(id string, proposal Proposal) error {
	found := board.Find(id)
	if found == nil {
		return fmt.Errorf("%w: %q", ErrNotFound, id)
	}
	if proposal.Version == nil && len(proposal.Pieces) == 0 {
		return ErrEmpty
	}
	found.Proposal = &proposal
	return nil
}

// Use takes the change proposed. A new version is open, to be settled as
// any part; pieces take the part's place.
func (board *Board) Use(id string) error {
	found, err := board.allowed(id, Use)
	if err != nil {
		return err
	}
	proposal := found.Proposal
	found.Proposal = nil
	found.State, found.Outcome, found.When = Open, "", time.Time{}
	board.removeUnder(id)
	board.mark(id)
	if proposal.Version != nil {
		before := found.Links
		found.become(*proposal.Version)
		found.Links = nil
		mine := slices.DeleteFunc(slices.Clone(before), func(link Link) bool { return !link.Mine })
		board.take(found, mine)
		if board.take(found, proposal.Version.Links); len(proposal.Version.Links) == 0 {
			// A version that says nothing of links relates as before.
			board.take(found, before)
		}
		return nil
	}
	return board.Divide(id, proposal.Pieces)
}

// Rewrite has the part say what the product manager concluded about it. It
// is open then, to be settled as any part.
func (board *Board) Rewrite(id string, title string, body string) error {
	found, err := board.standing(id)
	if err != nil {
		return err
	}
	if found.Proposal != nil {
		return fmt.Errorf("%w: a change to %q is to be settled first", ErrNotAllowed, found.Title)
	}
	if title = strings.TrimSpace(title); title == "" {
		return ErrEmpty
	}
	version := found.Version()
	version.Title, version.Body, version.Figure, version.Code = title, strings.TrimSpace(body), nil, nil
	if err := board.Propose(id, Proposal{Version: &version}); err != nil {
		return err
	}
	return board.Use(id)
}

// Conclude puts what the product manager concluded under the part, which
// says and is settled as before.
func (board *Board) Conclude(id string, text string) error {
	found, err := board.standing(id)
	if err != nil {
		return err
	}
	if text = strings.TrimSpace(text); text == "" {
		return ErrEmpty
	}
	found.Concluded = append(slices.Clone(found.Concluded), text)
	board.mark(id)
	return nil
}

// Unconclude takes a conclusion away from under a part.
func (board *Board) Unconclude(id string, place int) error {
	found, err := board.standing(id)
	if err != nil {
		return err
	}
	if place < 0 || place >= len(found.Concluded) {
		return ErrEmpty
	}
	found.Concluded = slices.Delete(slices.Clone(found.Concluded), place, place+1)
	board.mark(id)
	return nil
}

func (board *Board) standing(id string) (*Part, error) {
	found := board.Find(id)
	if found == nil {
		return nil, fmt.Errorf("%w: %q", ErrNotFound, id)
	}
	if !found.Stands() {
		return nil, fmt.Errorf("%w: %q is %s", ErrNotAllowed, found.Title, found.State)
	}
	return found, nil
}

// Refuse turns the change down: the part stays as it is, and the agent is
// told with the next round.
func (board *Board) Refuse(id string) error {
	found, err := board.allowed(id, Refuse)
	if err != nil {
		return err
	}
	if version := found.Proposal.Version; version != nil {
		refused := *version
		refused.Links = nil
		found.Refused = append(slices.Clone(found.Refused), refused)
	}
	for _, piece := range found.Proposal.Pieces {
		found.Refused = append(slices.Clone(found.Refused), piece.worded())
	}
	found.Proposal = nil
	if found.State == Objected {
		// The objection was answered, and the answer turned down.
		found.State, found.Outcome, found.When = Open, "", time.Time{}
	}
	board.mark(id)
	return nil
}

// Unsent is how many parts changed since the last round answered.
func (board *Board) Unsent() int { return len(board.Changed()) }

// Send begins a round of a scope: what changed in it so far goes with it,
// and what changes from now goes with the next.
func (board *Board) Send(scope string) {
	board.unsend()
	board.sending = map[string]bool{}
	for id := range board.unsent {
		if found := board.Find(id); found != nil && found.Scope == scope {
			board.sending[id] = true
			delete(board.unsent, id)
		}
	}
}

// Sent ends the round: answered, or not, when what went with it waits again.
func (board *Board) Sent(answered bool) {
	if !answered {
		board.unsend()
	}
	board.sending = nil
}

func (board *Board) unsend() {
	for id := range board.sending {
		board.mark(id)
	}
	board.sending = nil
}

// Snapshot is the board as it is, for undoing: changes to either leave the
// other alone.
type Snapshot struct {
	parts  []Part
	unsent map[string]bool
}

// Snapshot copies the board.
func (board *Board) Snapshot() Snapshot {
	copied := Snapshot{unsent: maps.Clone(board.unsent)}
	for _, each := range board.Parts {
		copied.parts = append(copied.parts, *each)
	}
	return copied
}

// Return puts the board back to a snapshot. What was asked and replied
// since stays: it changed nothing, and is not to be asked again.
func (board *Board) Return(snapshot Snapshot) {
	threads := map[string][]Exchange{}
	for _, each := range board.Parts {
		threads[each.ID] = each.Thread
	}
	board.Parts = nil
	for _, each := range snapshot.parts {
		if thread, ok := threads[each.ID]; ok {
			each.Thread = thread
		}
		board.Parts = append(board.Parts, &each)
	}
	board.unsent = maps.Clone(snapshot.unsent)
}

// Waiting is how many parts of a kind aren't settled.
func (board *Board) Waiting(kind Kind) int {
	count := 0
	for _, part := range board.Parts {
		if part.Kind == kind && !part.Settled() {
			count++
		}
	}
	return count
}

// Progress is how many of the parts that ask something are settled. One
// replaced by others counts through them.
func (board *Board) Progress() (settled int, total int) {
	for _, part := range board.Parts {
		if part.Kind == Note || part.State == Divided || part.State == Delegated {
			continue
		}
		total++
		if part.Settled() {
			settled++
		}
	}
	return settled, total
}

// Ready says whether there is a spec with no question or decision open.
func (board *Board) Ready() bool {
	return len(board.Parts) > 0 && board.Waiting(Question) == 0 && board.Waiting(Decision) == 0
}
