package build

import (
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// keepWait is how long a commit, a merge or a push gets: the repository's
// hooks may run its tests.
const keepWait = 15 * time.Minute

// commitsShown is how many commits are listed at most.
const commitsShown = 200

var (
	// ErrElsewhere is the application's folder on another branch than the
	// work is for.
	ErrElsewhere = errors.New("the application's folder is on another branch")
	// ErrMerging is a merge begun there and not ended.
	ErrMerging = errors.New("a merge is under way in the application's folder: end it first")
	// ErrUnmerged is work that isn't in the branch it is for.
	ErrUnmerged = errors.New("the work isn't merged")
)

// Conflict is work that can't be merged by itself.
type Conflict struct{ Files []string }

func (conflict *Conflict) Error() string {
	return "the same lines were changed on both sides: " + strings.Join(conflict.Files, ", ")
}

// Pending are the changes in the build's folder that aren't committed.
// While another branch is taken in, that branch's own aren't among them.
func (build *Build) Pending() ([]Change, error) {
	pending, err := Pending(build.Folder)
	if err != nil || !build.Settling() {
		return pending, err
	}
	return build.ours(pending)
}

// Pending are the changes in a folder that aren't committed.
func Pending(folder string) ([]Change, error) {
	prefix, err := git(folder, "rev-parse", "--show-prefix")
	if err != nil {
		return nil, fmt.Errorf("finding what isn't committed: %w", err)
	}
	status, err := git(folder, "status", "--porcelain", "-z", "--no-renames", "--untracked-files=all", "--", ".")
	if err != nil {
		return nil, fmt.Errorf("finding what isn't committed: %w", err)
	}
	var changes []Change
	for each := range strings.SplitSeq(strings.TrimSuffix(status, "\x00"), "\x00") {
		if len(each) < 4 {
			continue
		}
		change := Change{Path: strings.TrimPrefix(each[3:], strings.TrimSuffix(prefix, "\n")), How: "changed", unknown: each[:2] == "??"}
		switch {
		case change.unknown || each[0] == 'A':
			change.How = "new"
		case strings.Contains(each[:2], "D"):
			change.How = "gone"
		}
		changes = append(changes, change)
	}
	return changes, nil
}

// Commit commits some of the changes, and nothing else, whatever else is
// changed or staged. When it fails, all is as it was.
func (build *Build) Commit(changes []Change, message string) error {
	if build.ended(); build.Settling() {
		return build.settle(changes, message)
	}
	if len(changes) == 0 {
		return errors.New("there is nothing to commit")
	}
	var paths, unknown []string
	for _, each := range changes {
		paths = append(paths, each.Path)
		if each.unknown {
			unknown = append(unknown, each.Path)
		}
	}
	if len(unknown) > 0 {
		// Git has to know of a file before it can be named.
		if _, err := git(build.Folder, append([]string{"--literal-pathspecs", "add", "--intent-to-add", "--"}, unknown...)...); err != nil {
			return fmt.Errorf("committing: %w", err)
		}
	}
	_, err := run(build.Folder, keepWait, message, append([]string{"--literal-pathspecs", "commit", "--file=-", "--only", "--"}, paths...)...)
	if err != nil {
		err = fmt.Errorf("committing: %w", err)
		if len(unknown) > 0 {
			_, undone := git(build.Folder, append([]string{"--literal-pathspecs", "reset", "--quiet", "--"}, unknown...)...)
			err = errors.Join(err, undone)
		}
	}
	return err
}

// Stand is how far a build's work is kept.
type Stand struct {
	// Pending are the changes not committed, and Outside how many there are
	// in the copy that don't lie in the application's folder.
	Pending []Change
	Outside int
	// Commits are those made since the build began, the latest first, as a
	// short name and a subject.
	Commits []string
	// Into is the branch the work is for, On the one the application's folder
	// is on, and Merged says the work is in Into.
	Into   string
	On     string
	Merged bool
	// Settling says Into is being taken into the copy, which a commit ends.
	Settling bool
}

// Stand finds how far the work is kept.
func (build *Build) Stand() (Stand, error) {
	stand := Stand{On: Look(build.Source).Branch, Into: build.Into}
	if stand.Into == "" {
		stand.Into = stand.On
	}
	if build.Removed {
		stand.Merged = true
		return stand, nil
	}
	build.ended()
	var err error
	if stand.Pending, err = build.Pending(); err != nil {
		return Stand{}, err
	}
	if stand.Commits, err = commits(build.Folder, build.Base+"..HEAD"); err != nil {
		return Stand{}, err
	}
	if build.Tree == "" {
		return stand, nil
	}
	all, err := Pending(build.Tree)
	if err != nil {
		return Stand{}, err
	}
	if stand.Settling = build.Settling(); stand.Settling {
		return stand, nil // what lies outside is mostly the other side's
	}
	stand.Outside = len(all) - len(stand.Pending)
	stand.Merged = len(stand.Commits) > 0 && stand.Into != "" && build.within(stand.Into)
	return stand, nil
}

// within says a branch has all of the build's.
func (build *Build) within(branch string) bool {
	_, err := git(build.Source, "merge-base", "--is-ancestor", "refs/heads/"+build.Branch, "refs/heads/"+branch)
	return err == nil
}

func commits(folder string, which ...string) ([]string, error) {
	arguments := append([]string{"log", "--no-color", fmt.Sprintf("--max-count=%d", commitsShown), "--format=%h %s"}, which...)
	listed, err := git(folder, append(arguments, "--")...)
	if err != nil {
		return nil, fmt.Errorf("listing the commits: %w", err)
	}
	if listed = strings.TrimSpace(listed); listed == "" {
		return nil, nil
	}
	return strings.Split(listed, "\n"), nil
}

// Merge takes the build's branch into another, which the application's
// folder must be on. When it can't, all is as it was: a *Conflict says which
// files stand in the way. own is a file in the folder that may be written
// over though it isn't committed, "" for none.
func (build *Build) Merge(into string, own string) error {
	if Look(build.Source).Branch != into || into == "" {
		return ErrElsewhere
	}
	if build.merging() {
		return ErrMerging
	}
	branch := "refs/heads/" + build.Branch
	// Tried without touching a file. A git too old for it finds out below.
	if listed, err := git(build.Source, "merge-tree", "--write-tree", "--name-only", "--no-messages", "HEAD", branch); code(err) == 1 {
		files := strings.Split(strings.TrimSpace(listed), "\n")
		return &Conflict{Files: files[1:]}
	}
	restore, err := build.putAside(own)
	if err != nil {
		return err
	}
	if _, err := run(build.Source, keepWait, "", "-c", "merge.autoStash=false", "merge", "--no-edit", build.Branch); err != nil {
		err = fmt.Errorf("merging: %w", err)
		if build.merging() {
			_, aborted := git(build.Source, "merge", "--abort")
			err = errors.Join(err, aborted)
		}
		return errors.Join(err, restore())
	}
	return nil
}

func (build *Build) merging() bool {
	_, err := git(build.Source, "rev-parse", "--verify", "--quiet", "MERGE_HEAD")
	return err == nil
}

// putAside takes a file not committed out of the way of the one the branch
// has, and gives what puts it back.
func (build *Build) putAside(own string) (restore func() error, err error) {
	nothing := func() error { return nil }
	if own == "" {
		return nothing, nil
	}
	if _, err := git(build.Source, "cat-file", "-e", build.Branch+":./"+own); err != nil {
		return nothing, nil // the branch hasn't got it
	}
	status, err := git(build.Source, "--literal-pathspecs", "status", "--porcelain", "-z", "--untracked-files=all", "--", own)
	if err != nil {
		return nil, fmt.Errorf("merging: %w", err)
	}
	known := strings.HasPrefix(status, " M ")
	if !known && !strings.HasPrefix(status, "?? ") {
		return nothing, nil
	}
	path := filepath.Join(build.Source, filepath.FromSlash(own))
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() {
		return nothing, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("merging: %w", err)
	}
	if known {
		_, err = git(build.Source, "--literal-pathspecs", "checkout", "--quiet", "--", own)
	} else {
		err = os.Remove(path)
	}
	if err != nil {
		return nil, fmt.Errorf("merging: %w", err)
	}
	return func() error {
		if err := os.WriteFile(path, data, info.Mode().Perm()); err != nil {
			return fmt.Errorf("putting %s back: %w", own, err)
		}
		return nil
	}, nil
}

// RemoveCopy removes the copy and its branch once the work is merged. A copy
// with anything not committed in it stays. It gives the commit the work ended
// at, which into has: what changed can be read by it when the copy is gone.
func (build *Build) RemoveCopy(into string) (end string, err error) {
	if build.Tree == "" || !build.within(into) {
		return "", ErrUnmerged
	}
	head, err := git(build.Source, "rev-parse", "--verify", "refs/heads/"+build.Branch)
	if err != nil {
		return "", fmt.Errorf("finding where the work ended: %w", err)
	}
	if _, err := os.Lstat(build.Tree); !errors.Is(err, fs.ErrNotExist) {
		if _, err := git(build.Source, "worktree", "remove", build.Tree); err != nil {
			return "", fmt.Errorf("removing the copy: %w", err)
		}
	} else if _, err := git(build.Source, "worktree", "prune"); err != nil {
		return "", fmt.Errorf("removing the copy: %w", err)
	}
	tidy(build.Tree)
	if _, err := git(build.Source, "branch", "-D", build.Branch); err != nil {
		return "", fmt.Errorf("removing the branch: %w", err)
	}
	return strings.TrimSpace(head), nil
}

// Destination is a place a branch can be pushed to.
type Destination struct {
	Branch string
	Remote string
	// Address is the remote's, without any password, and Target the branch's
	// name there.
	Address string
	Target  string
	// New says the branch isn't there, as far as is known here. Commits are
	// those that would go, the latest first.
	New     bool
	Commits []string
	// follows says the branch has a remote it belongs to already.
	follows bool
}

// Destinations are where a branch can be pushed, the one it belongs to
// first. What the remotes have is as last heard: nothing is fetched.
func Destinations(folder string, branch string) ([]Destination, error) {
	listed, err := git(folder, "remote")
	if err != nil {
		return nil, fmt.Errorf("listing the remotes: %w", err)
	}
	setting := func(name string) string {
		value, _ := git(folder, "config", "--get", "branch."+branch+"."+name) // none is an error too
		return strings.TrimSpace(value)
	}
	belongs, target := setting("remote"), strings.TrimPrefix(setting("merge"), "refs/heads/")
	var found []Destination
	for _, remote := range strings.Fields(listed) {
		each := Destination{Branch: branch, Remote: remote, Target: branch, follows: belongs != "" && target != ""}
		if remote == belongs && target != "" {
			each.Target = target
		}
		if address, err := git(folder, "remote", "get-url", "--push", "--", remote); err == nil {
			each.Address = withoutSecrets(strings.TrimSpace(address))
		}
		there := "refs/remotes/" + remote + "/" + each.Target
		if _, err := git(folder, "show-ref", "--verify", "--quiet", there); err != nil {
			each.New = true
			each.Commits, err = commits(folder, "refs/heads/"+branch, "--not", "--remotes="+remote)
			if err != nil {
				return nil, err
			}
		} else if each.Commits, err = commits(folder, there+"..refs/heads/"+branch); err != nil {
			return nil, err
		}
		found = append(found, each)
	}
	slices.SortStableFunc(found, func(first Destination, second Destination) int {
		switch {
		case first.Remote == belongs && second.Remote != belongs:
			return -1
		case second.Remote == belongs && first.Remote != belongs:
			return 1
		}
		return 0
	})
	return found, nil
}

// withoutSecrets is an address without the name and password in it.
func withoutSecrets(address string) string {
	read, err := url.Parse(address)
	if err != nil || read.User == nil || read.Scheme == "ssh" {
		return address
	}
	read.User = nil
	return read.String()
}

// Push sends the branch there, and only it. Nothing there is written over:
// when it has what isn't here, it is refused.
func Push(folder string, to Destination) error {
	arguments := []string{"push", "--no-follow-tags"}
	if !to.follows {
		arguments = append(arguments, "--set-upstream")
	}
	if _, err := run(folder, keepWait, "", append(arguments, "--", to.Remote, "refs/heads/"+to.Branch+":refs/heads/"+to.Target)...); err != nil {
		return fmt.Errorf("pushing: %w", err)
	}
	return nil
}
