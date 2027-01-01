// Package seek finds texts by the words someone remembers of them: all of them, in any
// order, whatever their case. It goes by letters, not by meaning.
package seek

import (
	"slices"
	"strings"
	"unicode"
)

// Query is what is looked for, a word each.
type Query []string

// For reads what was typed.
func For(typed string) Query { return strings.Fields(lower(typed)) }

// lower changes letters one for one, so that places in it are those in the text.
func lower(text string) string { return strings.Map(unicode.ToLower, text) }

// In says all the words are in some texts taken together, as a name and a path.
func (query Query) In(texts ...string) bool {
	whole := lower(strings.Join(texts, "\n"))
	for _, word := range query {
		if !strings.Contains(whole, word) {
			return false
		}
	}
	return true
}

// Text is a longer text, made ready to be looked in more than once.
type Text struct {
	lines []string
	lower string
}

// Of makes a text ready.
func Of(text string) Text {
	return Text{lines: strings.Split(text, "\n"), lower: lower(text)}
}

// Empty says there is nothing in it.
func (text Text) Empty() bool { return text.lower == "" }

// Found is a line that words were found in.
type Found struct {
	// Number is the line's, from 1.
	Number int
	Line   string
}

// Within finds the line that has most of the words, the first of them. All must be in the
// text or in its name, and one at least in the text. False when that isn't so.
func (query Query) Within(name string, text Text) (Found, bool) {
	if len(query) == 0 {
		return Found{}, false
	}
	named := lower(name)
	var here []string
	for _, word := range query {
		switch {
		case strings.Contains(text.lower, word):
			here = append(here, word)
		case !strings.Contains(named, word):
			return Found{}, false
		}
	}
	if len(here) == 0 {
		return Found{}, false
	}
	best, most, number := 0, 0, 0
	for line := range strings.SplitSeq(text.lower, "\n") {
		number++
		count := 0
		for _, word := range here {
			if strings.Contains(line, word) {
				count++
			}
		}
		if count > most {
			best, most = number, count
		}
		if most == len(here) {
			break
		}
	}
	return Found{Number: best, Line: text.lines[best-1]}, true
}

// Around cuts a line to so many letters, around the first of the words in it.
func (query Query) Around(line string, letters int) string {
	runes := []rune(line)
	if len(runes) <= letters {
		return line
	}
	low, first := lower(line), -1
	for _, word := range query {
		if at := strings.Index(low, word); at >= 0 && (first < 0 || at < first) {
			first = at
		}
	}
	start := 0
	if first > 0 {
		start = max(0, min(len([]rune(low[:first]))-letters/3, len(runes)-letters))
	}
	cut := strings.TrimSpace(string(runes[start : start+letters]))
	if start > 0 {
		cut = "…" + cut
	}
	if start+letters < len(runes) {
		cut += "…"
	}
	return cut
}

// Places are where the words are in a text, by its letters, to show them.
func (query Query) Places(text string) []int {
	low := []rune(lower(text))
	lit := make([]bool, len(low))
	for _, word := range query {
		letters := []rune(word)
		for at := 0; at+len(letters) <= len(low); at++ {
			if slices.Equal(low[at:at+len(letters)], letters) {
				for index := range letters {
					lit[at+index] = true
				}
			}
		}
	}
	var places []int
	for at, shown := range lit {
		if shown {
			places = append(places, at)
		}
	}
	return places
}

// Phrase is where some words stand together in a text as they were typed, whatever their
// case: from and up to a byte of it, for each.
func Phrase(typed string, text string) [][2]int {
	wanted := []rune(lower(strings.TrimSpace(typed)))
	if len(wanted) == 0 {
		return nil
	}
	var letters []rune
	var begins []int
	for at, letter := range text {
		letters, begins = append(letters, unicode.ToLower(letter)), append(begins, at)
	}
	begins = append(begins, len(text))
	var found [][2]int
	for at := 0; at+len(wanted) <= len(letters); at++ {
		if slices.Equal(letters[at:at+len(wanted)], wanted) {
			found = append(found, [2]int{begins[at], begins[at+len(wanted)]})
			at += len(wanted) - 1
		}
	}
	return found
}
