package codebase

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/wolfgarnet/norocks/agent"
)

// ErrOthers is a file there that this app didn't write, or that was changed
// since it did.
var ErrOthers = errors.New("the file there isn't as this app left it")

// Sum tells a text from others.
func Sum(text string) string {
	sum := sha256.Sum256([]byte(text))
	return hex.EncodeToString(sum[:])
}

// SpecProblem says why a spec, or another file of this app's, can't be written
// to a path in the folder, or "".
func SpecProblem(path string) string {
	switch {
	case !strings.EqualFold(filepath.Ext(path), ".md"):
		return "a Markdown file, ending in .md"
	case !filepath.IsLocal(filepath.FromSlash(path)):
		return "a path inside the application's folder"
	case slices.Contains(strings.Split(filepath.ToSlash(path), "/"), ".git"), agent.Unread(path):
		return "not a place for it"
	}
	return ""
}

// SumOf is the sum of the file at a path in the folder; "" when there is
// none.
func SumOf(folder string, path string) (string, error) {
	root, err := os.OpenRoot(folder)
	if err != nil {
		return "", fmt.Errorf("reading the application's folder: %w", err)
	}
	defer root.Close()
	return sumIn(root, path)
}

func sumIn(root *os.Root, path string) (string, error) {
	info, err := root.Lstat(filepath.FromSlash(path))
	if errors.Is(err, fs.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("reading %s: %w", path, err)
	}
	if !info.Mode().IsRegular() {
		return "", fmt.Errorf("%s is no plain file", path)
	}
	data, err := root.ReadFile(filepath.FromSlash(path))
	if err != nil {
		return "", fmt.Errorf("reading %s: %w", path, err)
	}
	return Sum(string(data)), nil
}

// WriteFile writes a text, as a spec, to a path in the folder, whole or not at
// all, and never outside it. left is the sum of the file as this app last wrote it,
// "" for never: one that is otherwise is ErrOthers, unless replace says to
// write over it.
func WriteFile(folder string, path string, text string, left string, replace bool) error {
	if problem := SpecProblem(path); problem != "" {
		return fmt.Errorf("its place must be %s", problem)
	}
	root, err := os.OpenRoot(folder)
	if err != nil {
		return fmt.Errorf("opening the application's folder: %w", err)
	}
	defer root.Close()
	there, err := sumIn(root, path)
	if err != nil {
		return err
	}
	if there != "" && there != left && there != Sum(text) && !replace {
		return ErrOthers
	}
	local := filepath.FromSlash(path)
	mode := fs.FileMode(0o644)
	if info, err := root.Lstat(local); err == nil {
		mode = info.Mode().Perm()
	}
	if err := root.MkdirAll(filepath.Dir(local), 0o755); err != nil {
		return fmt.Errorf("making its folder: %w", err)
	}
	beside := local + "." + rand.Text()[:8]
	file, err := root.OpenFile(beside, os.O_WRONLY|os.O_CREATE|os.O_EXCL, mode)
	if err != nil {
		return fmt.Errorf("writing %s: %w", path, err)
	}
	_, err = file.WriteString(text)
	err = errors.Join(err, file.Sync(), file.Close())
	if err == nil {
		err = root.Rename(beside, local)
	}
	if err != nil {
		return fmt.Errorf("writing %s: %w", path, errors.Join(err, root.Remove(beside)))
	}
	return nil
}

// Tick ticks the box of one line of a document in the folder, and changes nothing else in
// it. number is the line's, from 1, and line what it says: when it isn't so any more nothing
// is written.
func Tick(folder string, path string, number int, line string) error {
	if problem := SpecProblem(path); problem != "" {
		return fmt.Errorf("its place must be %s", problem)
	}
	root, err := os.OpenRoot(folder)
	if err != nil {
		return fmt.Errorf("opening the application's folder: %w", err)
	}
	defer root.Close()
	left, err := sumIn(root, path)
	if err != nil {
		return err
	}
	data, err := root.ReadFile(filepath.FromSlash(path))
	if err != nil {
		return fmt.Errorf("reading %s: %w", path, err)
	}
	lines := strings.Split(string(data), "\n") // the ends of the others stay as they are
	if Sum(string(data)) != left || number < 1 || number > len(lines) || strings.TrimSuffix(lines[number-1], "\r") != line || !strings.HasPrefix(line[max(0, strings.IndexByte(line, '[')):], "[ ]") {
		return fmt.Errorf("%s was changed meanwhile: nothing was written", path)
	}
	// The first is the line's own box, as was seen to.
	lines[number-1] = strings.Replace(lines[number-1], "[ ]", "[x]", 1)
	return WriteFile(folder, path, strings.Join(lines, "\n"), left, false)
}

// WriteDocument writes a text to a Markdown file anywhere the user picked, over the
// one that is there: they were asked. It is never the user's own rules for the agent.
func WriteDocument(path string, text string) error {
	name := filepath.Base(path)
	if strings.EqualFold(name, "CLAUDE.md") || strings.EqualFold(name, "CLAUDE.local.md") {
		return errors.New("CLAUDE.md is yours: give the document a name of its own")
	}
	if slices.Contains(strings.Split(filepath.ToSlash(filepath.Clean(path)), "/"), ".git") || agent.Unread(path) {
		return errors.New("that is not a place for a document")
	}
	return WriteFile(filepath.Dir(path), name, text, "", true)
}

// Documents are those of the files that are written to be read.
func Documents(files []string) []string {
	var found []string
	for _, each := range files {
		switch strings.ToLower(filepath.Ext(each)) {
		case ".md", ".markdown", ".txt", ".adoc", ".rst":
			found = append(found, each)
		}
	}
	return found
}
