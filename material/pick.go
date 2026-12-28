package material

import (
	"cmp"
	"math"
	"path"
	"slices"
	"strings"
	"unicode"
)

// closeEnough is how near the best match the others must come, as a share of
// its score, and nameWeight how much a word in a name counts for over one in
// the text.
const (
	closeEnough = 0.45
	nameWeight  = 3
)

// common are words that say nothing of what a question is about.
var common = func() map[string]bool {
	words := map[string]bool{}
	for each := range strings.FieldsSeq(`about after also and any are because been before but can could does each for
		from func function get had has have how into its just line lines like make more most not now off one only other our out over
		same should some such than that the their them then there these they this those type use used user was way what when where
		which while who why will with would you your`) {
		words[each] = true
	}
	return words
}()

// Source is a material that can be picked, with what it says.
type Source struct {
	Material
	names map[string]int
	words map[string]int
}

// NewSource counts the words of a material's text, to find it by.
func NewSource(material Material, text string) Source {
	return Source{Material: material, names: count(strings.TrimSuffix(material.Name, path.Ext(material.Name))), words: count(text)}
}

// count is how often each word that says something is in a text. A name as
// SendAll is its words.
func count(text string) map[string]int {
	counted := map[string]int{}
	add := func(word []rune) {
		value := strings.ToLower(string(word))
		if len(word) > 4 && !strings.HasSuffix(value, "ss") {
			value = strings.TrimSuffix(value, "s")
		}
		if len(word) > 2 && !common[value] {
			counted[value]++
		}
	}
	var word []rune
	for _, letter := range text {
		switch {
		case !unicode.IsLetter(letter):
			add(word)
			word = word[:0]
			continue
		case unicode.IsUpper(letter) && len(word) > 0 && unicode.IsLower(word[len(word)-1]):
			add(word)
			word = word[:0]
		}
		word = append(word, letter)
	}
	add(word)
	return counted
}

// Pick finds the materials that share the words of a question, the likeliest
// first: words few of them have count for most.
func Pick(sources []Source, question string, most int) []Material {
	asked := count(question)
	having := map[string]int{}
	for word := range asked {
		for _, each := range sources {
			if each.names[word]+each.words[word] > 0 {
				having[word]++
			}
		}
	}
	type scored struct {
		material Material
		score    float64
	}
	var found []scored
	for _, each := range sources {
		score, shared, named := 0.0, 0, false
		for word := range asked {
			inName, inText := each.names[word], each.words[word]
			// What most of them say tells none of them apart.
			if inName+inText == 0 || len(sources) >= 4 && having[word]*2 > len(sources) {
				continue
			}
			shared++
			named = named || inName > 0
			rare := math.Log(1 + float64(len(sources))/float64(having[word]))
			score += rare * (nameWeight*float64(min(inName, 1)) + math.Log1p(float64(inText)))
		}
		// One word in passing is no match, unless it is all there is.
		if shared >= 2 || shared == 1 && (named || len(asked) == 1) {
			found = append(found, scored{each.Material, score})
		}
	}
	slices.SortStableFunc(found, func(first scored, second scored) int {
		return cmp.Or(cmp.Compare(second.score, first.score), cmp.Compare(first.material.Name, second.material.Name))
	})
	var picked []Material
	for _, each := range found {
		if len(picked) == most || each.score < found[0].score*closeEnough {
			break
		}
		picked = append(picked, each.material)
	}
	return picked
}
