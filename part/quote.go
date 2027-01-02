package part

import "strings"

// Quoted has a place that quotes a text, and not whole lines of it, take in the lines the
// words are in: a sentence of a paragraph, or one value of a long line. Blanks and line
// breaks may differ. Of several it is the nearest to where it was said to be; false when the
// words aren't there.
func (spot Spot) Quoted(source string) (Spot, bool) {
	sought := strings.Join(strings.Fields(spot.Text), " ")
	if sought == "" {
		return spot, false
	}
	lines := strings.Split(strings.ReplaceAll(source, "\r\n", "\n"), "\n")
	var flat strings.Builder
	var begins []int // where each line begins in flat
	for _, each := range lines {
		words := strings.Join(strings.Fields(each), " ")
		if flat.Len() > 0 && words != "" {
			flat.WriteString(" ")
		}
		begins = append(begins, flat.Len())
		flat.WriteString(words)
	}
	lineAt := func(place int) int {
		found := 0
		for index, begin := range begins {
			if begin > place {
				break
			}
			if strings.TrimSpace(lines[index]) != "" {
				found = index
			}
		}
		return found
	}
	all, best, last := flat.String(), -1, 0
	for from := 0; ; {
		at := strings.Index(all[from:], sought)
		if at < 0 {
			break
		}
		at += from
		first := lineAt(at)
		if best < 0 || distance(first, spot.First-1) < distance(best, spot.First-1) {
			best, last = first, lineAt(at+len(sought)-1)
		}
		from = at + len(sought)
	}
	if best < 0 {
		return spot, false
	}
	spot.First, spot.Text = best+1, strings.Join(lines[best:last+1], "\n")
	return spot, spot.Lines() <= spotLinesMost
}

func distance(one int, other int) int { return max(one-other, other-one) }
