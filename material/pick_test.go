package material

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPickingByWhatIsAsked(t *testing.T) {
	var sources []Source
	for name, text := range map[string]string{
		"docs/sending.md":  "# Sending invoices\n\nAn email that fails is tried again. Signal may be missing.",
		"docs/printing.md": "# Printing\n\nPaper sizes, and the printer's margins for an invoice.",
		"README.md":        "The app sends and prints invoices for workshops.",
		"docs/colours.md":  "Blue and green, for an invoice too.",
	} {
		sources = append(sources, NewSource(Material{Name: name}, text))
	}
	names := func(question string) []string {
		var found []string
		for _, each := range Pick(sources, question, 3) {
			found = append(found, each.Name)
		}
		return found
	}
	assert.Equal(t, "docs/sending.md", names("send.go func SendAll · why does an email fail without signal?")[0])
	assert.Equal(t, []string{"docs/printing.md"}, names("Printer margins"))
	assert.Empty(t, names("What about the invoice?"), "all of them say invoice")
	assert.Empty(t, names("How does it work?"))
	assert.Empty(t, names(""))
	assert.Empty(t, Pick(nil, "margins", 3))
}

func TestCountingWords(t *testing.T) {
	assert.Equal(t, map[string]int{"send": 1, "invoice": 2, "progress": 1}, count("SendInvoices the invoice, progress is"))
}
