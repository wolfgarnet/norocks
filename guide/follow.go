package guide

import (
	"regexp"
	"slices"
	"strings"

	"github.com/wolfgarnet/pixframe/diff"
)

// followMost is the most lines that may be others for the cards to be followed through a
// change. Past it the texts are too far apart to be matched up.
const followMost = 1500

// Follow has the cards go on in the spec as it is now: each has its words from where they
// are now. One whose words are others keeps what they were, for the user to see what is
// new, and what was told of it. False when it can't be done, and nothing is changed then.
func (guide *Guide) Follow(now string) bool {
	if Sum(now) == guide.Sum {
		guide.Text = now
		return true
	}
	if guide.Text == "" {
		return false // made before the text was kept
	}
	lines := diff.Between("spec", guide.Text, now).Lines
	others := 0
	for _, each := range lines {
		if each.Kind != diff.Context {
			others++
		}
	}
	if others > followMost {
		return false
	}
	carded, whole := map[int]bool{}, trimmed(now)
	for _, card := range guide.Cards {
		before := card.Words()
		var passages []Passage
		for _, each := range card.Passages {
			if moved, there := follow(lines, each); there {
				passages = append(passages, moved)
				for line := moved.From; line <= moved.To; line++ {
					carded[line] = true
				}
			}
		}
		card.Passages = passages
		card.status(whole)
		card.MadeOf(before)
	}
	var undecided []Passage
	for _, each := range guide.Undecided {
		if moved, there := follow(lines, each); there {
			undecided = append(undecided, moved)
		}
	}
	guide.Undecided = undecided
	var fresh []string
	last := 0
	for _, each := range lines {
		if each.Kind != diff.Added || carded[each.New] || strings.TrimSpace(each.Text) == "" {
			continue
		}
		if last != 0 && each.New > last+1 {
			fresh = append(fresh, "")
		}
		fresh, last = append(fresh, each.Text), each.New
	}
	if len(fresh) > 0 {
		guide.Fresh = strings.TrimSpace(guide.Fresh + "\n\n" + strings.Join(fresh, "\n"))
	}
	guide.Text, guide.Sum = now, Sum(now)
	return true
}

// follow finds where a passage is now. What came in between its lines, or in the place of
// one, is part of it. What came right before or after may be of something else, and isn't.
func follow(lines []diff.Line, passage Passage) (Passage, bool) {
	inside := func(line diff.Line) bool { return line.Old >= passage.From && line.Old <= passage.To }
	var kept []diff.Line
	for index := 0; index < len(lines); {
		if lines[index].Kind == diff.Context {
			if inside(lines[index]) {
				kept = append(kept, lines[index])
			}
			index++
			continue
		}
		first := index
		var gone, came []diff.Line
		for ; index < len(lines) && lines[index].Kind != diff.Context; index++ {
			if lines[index].Kind == diff.Removed {
				gone = append(gone, lines[index])
			} else {
				came = append(came, lines[index])
			}
		}
		if len(gone) == 0 {
			if first > 0 && index < len(lines) && inside(lines[first-1]) && inside(lines[index]) {
				kept = append(kept, came...)
			}
			continue
		}
		// Each is in the place of the one that is as far down, so that a change over two
		// passages isn't in both.
		for place, each := range came {
			if inside(gone[min(place, len(gone)-1)]) {
				kept = append(kept, each)
			}
		}
	}
	for len(kept) > 0 && strings.TrimSpace(kept[0].Text) == "" {
		kept = kept[1:]
	}
	for len(kept) > 0 && strings.TrimSpace(kept[len(kept)-1].Text) == "" {
		kept = kept[:len(kept)-1]
	}
	if len(kept) == 0 {
		return Passage{}, false
	}
	texts := make([]string, len(kept))
	for index, each := range kept {
		texts[index] = each.Text
	}
	return Passage{From: kept[0].New, To: kept[len(kept)-1].New, Text: strings.TrimSpace(strings.Join(texts, "\n"))}, true
}

// MadeOf notes the words that something that is kept on a card was made of, when they are
// others by now. The first there were stand: all that is new since is told.
func (card *Card) MadeOf(words string) {
	switch {
	case card.Was == "" && words != card.Words() && card.said():
		card.Was = words
	case card.Was != "" && card.Was == card.Words():
		card.Was = "" // it is as it was again
	}
}

// said says there is something on a card that was made of its words.
func (card *Card) said() bool {
	return len(card.Told) > 0 || len(card.Pictures) > 0 || len(card.Thread) > 0 || card.Check != nil
}

// Fits says the user finds that what was told holds still.
func (card *Card) Fits() { card.Was = "" }

// Anew forgets what was made of words that are others now. What was asked stays.
func (card *Card) Anew() { card.Was, card.Told, card.Pictures, card.Check = "", nil, nil, nil }

// Gone says the spec has nothing of a card any more.
func (card *Card) Gone() bool { return len(card.Passages) == 0 }

// ticked is a line with a box, as "- [x] Send", and named one that begins with a name set in
// bold. sameMost is how much tells one without.
var (
	ticked = regexp.MustCompile(`^\s*[-*+]\s+\[([ xX])\]\s+(.*)$`)
	named  = regexp.MustCompile(`^\*\*[^*]+\*\*`)
)

const sameMost = 24

// lineName is what tells a line with a box from others, whatever is said after it.
func lineName(says string) string {
	if name := named.FindString(says); name != "" {
		return name
	}
	letters := []rune(says)
	return string(letters[:min(len(letters), sameMost)])
}

// status goes by the spec as it is now: a box that was ticked since is seen, and a line
// that isn't there any more says nothing. The line may be outside the card's own words.
func (card *Card) status(now []string) {
	if card.Status == "" || slices.Contains(now, strings.TrimSpace(card.Says)) {
		return
	}
	said := ticked.FindStringSubmatch(card.Says)
	was := card.Status
	card.Status = ""
	if said != nil {
		begin := lineName(said[2])
		for _, line := range now {
			box := ticked.FindStringSubmatch(line)
			if box == nil || !strings.HasPrefix(box[2], begin) {
				continue
			}
			card.Says = line
			switch {
			case box[1] != " ":
				card.Status = Done
			case box[1] == said[1]:
				card.Status = was
			default:
				card.Status = NotBegun
			}
			return
		}
	}
	card.Says = ""
}

func trimmed(text string) []string {
	lines := strings.Split(text, "\n")
	for index := range lines {
		lines[index] = strings.TrimSpace(lines[index])
	}
	return lines
}

// Changed is how many cards the spec has changed for, or has nothing of any more.
func (guide *Guide) Changed() int {
	count := 0
	for _, each := range guide.Cards {
		if each.Was != "" || each.Gone() {
			count++
		}
	}
	return count
}
