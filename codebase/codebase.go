// Package codebase reads the application's folder to show it: which files
// there are, and what is in one. What is kept from the agent is left out,
// as what is shown can be asked about. It knows nothing of the UI.
package codebase

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/wolfgarnet/norocks/agent"
)

const (
	// fileLimit is the most files listed, and sizeLimit the largest file
	// read.
	fileLimit = 20000
	sizeLimit = 2 << 20
	// listWait is how long git gets.
	listWait = 20 * time.Second
)

// Errors of files that can't be shown.
var (
	ErrBinary = errors.New("it isn't text")
	ErrLarge  = errors.New("it is too large to show")
	ErrUnread = errors.New("it is left out, as such files tend to hold secrets")
)

// skipped are folders of what others wrote or a build made.
var skipped = []string{"node_modules", "vendor", "dist", "build", "target", "__pycache__"}

// Files are the folder's files, sorted, with / between folders: those git
// knows or would, or without git all but hidden folders and what others
// wrote. more says there are more than are listed.
func Files(folder string) (files []string, more bool, err error) {
	listed, known := fromGit(folder)
	if !known {
		if listed, err = walk(folder); err != nil {
			return nil, false, err
		}
	}
	for _, each := range listed {
		if agent.Unread(each) {
			continue
		}
		// Links are left out: they may lead out of the folder, or to what
		// is kept from the agent.
		if info, err := os.Lstat(filepath.Join(folder, filepath.FromSlash(each))); err != nil || !info.Mode().IsRegular() {
			continue
		}
		files = append(files, each)
	}
	slices.Sort(files)
	files = slices.Compact(files) // one in a merge conflict is listed more than once
	if len(files) > fileLimit {
		return files[:fileLimit], true, nil
	}
	return files, false, nil
}

// fromGit asks git; false when the folder isn't in a repository, or is one
// it ignores.
func fromGit(folder string) ([]string, bool) {
	ctx, cancel := context.WithTimeout(context.Background(), listWait)
	defer cancel()
	// A repository's own settings can name a program to run for this.
	command := exec.CommandContext(ctx, "git", "-c", "core.fsmonitor=false", "ls-files", "-z", "--cached", "--others", "--exclude-standard")
	command.Dir = folder
	output, err := command.Output()
	if err != nil || len(output) == 0 {
		return nil, false
	}
	return strings.Split(strings.TrimSuffix(string(output), "\x00"), "\x00"), true
}

func walk(folder string) ([]string, error) {
	var files []string
	err := filepath.WalkDir(folder, func(path string, entry fs.DirEntry, err error) error {
		switch {
		case err != nil && path == folder:
			return err
		case err != nil:
			return nil // one that can't be read doesn't hide the rest
		case path == folder:
			return nil
		case entry.IsDir() && (strings.HasPrefix(entry.Name(), ".") || slices.Contains(skipped, entry.Name())):
			return filepath.SkipDir
		case entry.IsDir():
			return nil
		case len(files) > fileLimit:
			return filepath.SkipAll
		}
		inside, err := filepath.Rel(folder, path)
		if err != nil {
			return err
		}
		files = append(files, filepath.ToSlash(inside))
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("listing the application's files: %w", err)
	}
	return files, nil
}

// Stamp stands for a file as it is: another when it is written to. "" is for
// one that is kept from the agent, or isn't there.
func Stamp(folder string, path string) string {
	if agent.Unread(path) {
		return ""
	}
	root, err := os.OpenRoot(folder)
	if err != nil {
		return ""
	}
	defer root.Close()
	info, err := root.Lstat(filepath.FromSlash(path))
	if err != nil || !info.Mode().IsRegular() {
		return ""
	}
	return fmt.Sprint(info.Size(), " ", info.ModTime().UnixNano())
}

// Changed is when a file was last written to; zero for one that is kept from the agent, or
// isn't there.
func Changed(folder string, path string) time.Time {
	if Stamp(folder, path) == "" {
		return time.Time{}
	}
	info, err := os.Lstat(filepath.Join(folder, filepath.FromSlash(path)))
	if err != nil {
		return time.Time{}
	}
	return info.ModTime()
}

// Read is a file's text, its line ends as \n. It never leaves the folder.
func Read(folder string, path string) (string, error) {
	data, err := Bytes(folder, path, sizeLimit)
	if err != nil {
		return "", err
	}
	if bytes.IndexByte(data, 0) >= 0 {
		return "", Unshown(path, ErrBinary)
	}
	return strings.ReplaceAll(strings.ToValidUTF8(string(data), "?"), "\r\n", "\n"), nil
}

// Unshown says of a file why it can't be shown.
func Unshown(path string, err error) error { return fmt.Errorf("%s can't be shown: %w", path, err) }

// Bytes are a file's as they are, of one that has no more than most. It never leaves the
// folder.
func Bytes(folder string, path string, most int) ([]byte, error) {
	fail := func(err error) ([]byte, error) { return nil, Unshown(path, err) }
	if agent.Unread(path) {
		return fail(ErrUnread)
	}
	root, err := os.OpenRoot(folder)
	if err != nil {
		return fail(err)
	}
	defer root.Close()
	local := filepath.FromSlash(path)
	info, err := root.Lstat(local)
	if err != nil {
		return fail(err)
	}
	if !info.Mode().IsRegular() {
		return fail(errors.New("it is no plain file"))
	}
	file, err := root.Open(local)
	if err != nil {
		return fail(err)
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, int64(most)+1))
	switch {
	case err != nil:
		return fail(err)
	case len(data) > most:
		return fail(ErrLarge)
	}
	return data, nil
}

// Sizes are how large files are, by their place in the list; 0 for one that is gone.
func Sizes(folder string, files []string) []int64 {
	sizes := make([]int64, len(files))
	for index, each := range files {
		if info, err := os.Lstat(filepath.Join(folder, filepath.FromSlash(each))); err == nil {
			sizes[index] = info.Size()
		}
	}
	return sizes
}

// Sums tell the texts of files from others, by their path. One that can't be read has none,
// and a very large one goes by when it was written to.
func Sums(folder string, files []string) map[string]string {
	made := map[string]string{}
	root, err := os.OpenRoot(folder)
	if err != nil {
		return made
	}
	defer root.Close()
	for _, each := range files {
		if agent.Unread(each) {
			continue
		}
		if info, err := root.Lstat(filepath.FromSlash(each)); err == nil && info.Size() > sizeLimit {
			made[each] = Stamp(folder, each)
			continue
		}
		if sum, err := sumIn(root, each); err == nil && sum != "" {
			made[each] = sum[:sumLetters]
		}
	}
	return made
}

// sumLetters is how much of a sum is enough to tell a file from what it was.
const sumLetters = 16

// There says a file, or for a path that ends with / a folder, is in the folder and may be
// read.
func There(folder string, path string) bool {
	if path == "" || agent.Unread(path) {
		return false
	}
	root, err := os.OpenRoot(folder)
	if err != nil {
		return false
	}
	defer root.Close()
	info, err := root.Stat(filepath.FromSlash(strings.TrimSuffix(path, "/")))
	return err == nil && (info.IsDir() || !strings.HasSuffix(path, "/"))
}
