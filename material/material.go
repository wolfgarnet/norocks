// Package material is what the product manager gives the agent to go by
// besides what it is told anyway: documents, code picked, earlier answers.
// It knows nothing of the UI.
package material

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/wolfgarnet/productmanager/agent"
)

// The most one material and all of a question's can hold, in bytes: they go
// into the prompt whole.
const (
	oneLimit = 200 << 10
	allLimit = 400 << 10
)

// Errors of materials that can't go along.
var (
	ErrBinary = errors.New("it isn't text; only text can go along so far")
	ErrLarge  = fmt.Errorf("it is over %d KB", oneLimit>>10)
	ErrSecret = errors.New("such files tend to hold secrets, so they are kept from the agent")
	ErrTotal  = fmt.Errorf("together the materials are over %d KB: leave one out", allLimit>>10)
)

// Material is one of them: a file, read when it is sent, or a text.
type Material struct {
	Name string `json:"name"`
	Path string `json:"path,omitempty"`
	Text string `json:"text,omitempty"`
}

// OfFile is a file's, named by its last part.
func OfFile(path string) Material { return Material{Name: filepath.Base(path), Path: path} }

// Same says two are the same thing.
func (material Material) Same(other Material) bool {
	if material.Path != "" || other.Path != "" {
		return material.Path == other.Path
	}
	return material == other
}

// Read is the text as it is now.
func (material Material) Read() (string, error) {
	fail := func(err error) (string, error) { return "", fmt.Errorf("%s can't go along: %w", material.Name, err) }
	if material.Path == "" {
		if len(material.Text) > oneLimit {
			return fail(ErrLarge)
		}
		return material.Text, nil
	}
	// A link is judged by what it leads to as well.
	real, err := filepath.EvalSymlinks(material.Path)
	if err != nil {
		return fail(err)
	}
	if agent.Unread(material.Path) || agent.Unread(real) {
		return fail(ErrSecret)
	}
	info, err := os.Stat(real)
	if err != nil {
		return fail(err)
	}
	if !info.Mode().IsRegular() {
		return fail(errors.New("it is no plain file"))
	}
	file, err := os.Open(real)
	if err != nil {
		return fail(err)
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, oneLimit+1))
	switch {
	case err != nil:
		return fail(err)
	case len(data) > oneLimit:
		return fail(ErrLarge)
	case bytes.IndexByte(data, 0) >= 0 || bytes.HasPrefix(data, []byte("%PDF-")):
		return fail(ErrBinary)
	}
	return strings.ToValidUTF8(string(data), "?"), nil
}

// Given is a material as it is sent.
type Given struct {
	Name string `json:"name"`
	Path string `json:"path,omitempty"`
	Text string `json:"text"`
}

// Gather reads them all, or says which can't be.
func Gather(materials []Material) ([]Given, error) {
	var given []Given
	total := 0
	for _, each := range materials {
		text, err := each.Read()
		if err != nil {
			return nil, err
		}
		if total += len(text); total > allLimit {
			return nil, ErrTotal
		}
		given = append(given, Given{Name: each.Name, Path: each.Path, Text: text})
	}
	return given, nil
}

// Choice is what the product manager lets go with a question.
type Choice struct {
	Materials []Material `json:"materials,omitempty"`
	// What the agent is told unless it is left out.
	NoDescription bool `json:"no_description,omitempty"`
	NoSpec        bool `json:"no_spec,omitempty"`
	NoFolder      bool `json:"no_folder,omitempty"`
}
