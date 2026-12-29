package build

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

var (
	// ErrPending is a copy with changes to its files that aren't committed:
	// they couldn't be told from the other side's, or given back.
	ErrPending = errors.New("there are changes in the copy that aren't committed: commit them first")
	// ErrUnsettled is a merge in the copy that isn't done.
	ErrUnsettled = errors.New("not everything both sides changed is settled")
)

// Settling says a branch is being taken into the copy.
func (build *Build) Settling() bool { return build.Before != "" }

// Take begins to merge a branch into the copy, for what both changed to be
// settled there: the files have both sides, marked. The branch and the
// application's folder aren't touched. It says which files have to be
// settled. When it can't, all is as it was.
func (build *Build) Take(into string) ([]string, error) {
	if build.Tree == "" || build.Settling() {
		return nil, errors.New("there is no copy to settle it in, or it is begun already")
	}
	all, err := Pending(build.Tree)
	if err != nil {
		return nil, err
	}
	if slices.ContainsFunc(all, func(each Change) bool { return !each.unknown }) {
		return nil, ErrPending
	}
	head, err := git(build.Source, "rev-parse", "--verify", "refs/heads/"+into)
	if err != nil {
		return nil, fmt.Errorf("finding %s: %w", into, err)
	}
	head = strings.TrimSpace(head)
	if _, err := run(build.Tree, keepWait, "", "-c", "merge.autoStash=false", "merge", "--no-commit", "--no-ff", head); err != nil && !build.merges() {
		return nil, fmt.Errorf("taking %s into the copy: %w", into, err)
	}
	files, err := build.unmerged()
	if err != nil {
		return nil, err
	}
	// From here on, what the work changes is what it changes in that branch.
	build.Before, build.Base = build.Base, head
	return files, nil
}

// Untake gives the copy back as it was before Take. What was settled since
// is lost; files git doesn't know stay.
func (build *Build) Untake() error {
	build.ended()
	if !build.Settling() {
		return nil
	}
	if build.merges() {
		if _, err := git(build.Tree, "reset", "--quiet", "--hard", "HEAD"); err != nil {
			return fmt.Errorf("taking the merge back: %w", err)
		}
	}
	build.Base, build.Before = build.Before, ""
	return nil
}

// merges says a merge is under way in the copy.
func (build *Build) merges() bool {
	_, err := git(build.Folder, "rev-parse", "--verify", "--quiet", "MERGE_HEAD")
	return err == nil
}

// unmerged are the files git still has both sides of, from the copy's top.
func (build *Build) unmerged() ([]string, error) {
	listed, err := git(build.Tree, "diff", "--name-only", "--diff-filter=U", "-z")
	if err != nil {
		return nil, fmt.Errorf("finding what both sides changed: %w", err)
	}
	return strings.FieldsFunc(listed, func(letter rune) bool { return letter == 0 }), nil
}

// marked says a file still has the marks of a merge in it.
func marked(path string) bool {
	data, err := os.ReadFile(path)
	if err != nil {
		return false // gone: one way to settle it
	}
	begins := func(mark string) bool {
		return bytes.HasPrefix(data, []byte(mark)) || bytes.Contains(data, []byte("\n"+mark))
	}
	return begins("<<<<<<< ") && begins(">>>>>>> ")
}

// ended notes a merge that was ended by a commit made outside the app.
func (build *Build) ended() {
	if !build.Settling() || build.merges() {
		return
	}
	if _, err := git(build.Folder, "merge-base", "--is-ancestor", build.Base, "HEAD"); err == nil {
		build.Before = ""
	}
}

// ours leaves out what only the other side changed.
func (build *Build) ours(pending []Change) ([]Change, error) {
	changes, err := build.Changes()
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(pending, func(each Change) bool {
		return !slices.ContainsFunc(changes, func(changed Change) bool { return changed.Path == each.Path })
	}), nil
}

// settle ends the merge with a commit: all the other side has, and of the
// work's own what is chosen. When it fails, all is as it was.
func (build *Build) settle(chosen []Change, message string) (err error) {
	if !build.merges() {
		return fmt.Errorf("%w: the merge in the copy was ended by something else", ErrUnsettled)
	}
	files, err := build.unmerged()
	if err != nil {
		return err
	}
	var left []string
	for _, each := range files {
		if marked(filepath.Join(build.Tree, filepath.FromSlash(each))) {
			left = append(left, each)
		}
	}
	if len(left) > 0 {
		return fmt.Errorf("%w: %s", ErrUnsettled, strings.Join(left, ", "))
	}
	pending, err := build.Pending()
	if err != nil {
		return err
	}
	prefix, err := git(build.Folder, "rev-parse", "--show-prefix")
	if err != nil {
		return fmt.Errorf("committing: %w", err)
	}
	prefix = strings.TrimSuffix(prefix, "\n")

	index, err := git(build.Folder, "rev-parse", "--path-format=absolute", "--git-path", "index")
	if err != nil {
		return fmt.Errorf("committing: %w", err)
	}
	index = strings.TrimSuffix(index, "\n")
	before, err := os.ReadFile(index)
	if err != nil {
		return fmt.Errorf("committing: %w", err)
	}
	defer func() {
		if err != nil {
			err = errors.Join(fmt.Errorf("committing: %w", err), os.WriteFile(index, before, 0o600))
		}
	}()
	taken := slices.Clone(files)
	for _, each := range chosen {
		if path := prefix + each.Path; !slices.Contains(taken, path) {
			taken = append(taken, path)
		}
	}
	for _, each := range pending {
		if slices.ContainsFunc(chosen, func(one Change) bool { return one.Path == each.Path }) {
			continue
		}
		if slices.Contains(files, prefix+each.Path) {
			return fmt.Errorf("%s was changed on both sides, so it can't be left out", each.Path)
		}
		if !each.unknown {
			// As the other side has it, or not at all.
			if _, err := git(build.Folder, "--literal-pathspecs", "restore", "--staged", "--source="+build.Base, "--", each.Path); err != nil {
				return err
			}
		}
	}
	if len(taken) > 0 {
		if _, err := git(build.Tree, append([]string{"--literal-pathspecs", "add", "--all", "--force", "--"}, build.there(taken)...)...); err != nil {
			return err
		}
	}
	if _, err := run(build.Folder, keepWait, message, "commit", "--file=-"); err != nil {
		return err
	}
	build.Before = ""
	return nil
}

// there leaves out files that are gone and that git has forgotten already:
// it would refuse to be told of them.
func (build *Build) there(paths []string) []string {
	return slices.DeleteFunc(slices.Clone(paths), func(path string) bool {
		if _, err := os.Lstat(filepath.Join(build.Tree, filepath.FromSlash(path))); err == nil {
			return false
		}
		known, err := git(build.Tree, "--literal-pathspecs", "ls-files", "--", path)
		return err == nil && known == ""
	})
}
