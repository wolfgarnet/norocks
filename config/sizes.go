package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"

	"github.com/wolfgarnet/pixframe/atomicfile"
)

// Sizes are how the user has the window: how large the pages and the dialogs
// are, 1 being as they come, whether it keeps still, and how plans show. The app
// writes them; the settings are the user's to write.
type Sizes struct {
	Pages   float64 `json:"pages"`
	Dialogs float64 `json:"dialogs"`
	Still   bool    `json:"still,omitempty"`
	// Drawn has plans shown as a picture, and Poster is which of the two.
	Drawn  bool `json:"drawn,omitempty"`
	Poster bool `json:"poster,omitempty"`
	// Sort is how documents are sorted, "" in groups.
	Sort string `json:"sort,omitempty"`
	// Reversed has them the other way round.
	Reversed bool `json:"reversed,omitempty"`
	// Dark is the dark theme.
	Dark bool `json:"dark,omitempty"`
}

// LoadSizes reads them; 1 for each when there are none, or none that can be
// used.
func LoadSizes(path string) (Sizes, error) {
	usual := Sizes{Pages: 1, Dialogs: 1}
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return usual, nil
	}
	if err != nil {
		return usual, fmt.Errorf("reading the sizes: %w", err)
	}
	sizes := usual
	if err := json.Unmarshal(data, &sizes); err != nil {
		return usual, fmt.Errorf("reading %s: %w", path, err)
	}
	if sizes.Pages <= 0 {
		sizes.Pages = 1
	}
	if sizes.Dialogs <= 0 {
		sizes.Dialogs = 1
	}
	return sizes, nil
}

// Save writes them.
func (sizes Sizes) Save(path string) error {
	data, err := json.Marshal(sizes)
	if err != nil {
		return fmt.Errorf("writing the sizes: %w", err)
	}
	if err := atomicfile.Write(path, data, 0o600); err != nil {
		return fmt.Errorf("writing the sizes: %w", err)
	}
	return nil
}
