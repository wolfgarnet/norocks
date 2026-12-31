package build

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// gitWait is how long git gets.
const gitWait = 60 * time.Second

// ErrTaken is a folder or a branch there already.
var ErrTaken = errors.New("it is there already")

// git runs git in a folder, for something short.
func git(folder string, arguments ...string) (string, error) {
	return run(folder, gitWait, "", arguments...)
}

// reasonLines is how much of what git says of a failure is told.
const reasonLines = 8

func run(folder string, wait time.Duration, input string, arguments ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), wait)
	defer cancel()
	command := exec.CommandContext(ctx, "git", append([]string{"-c", "core.fsmonitor=false"}, arguments...)...)
	command.Dir = folder
	command.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0")
	command.Stdin = strings.NewReader(input)
	alone(command)
	command.WaitDelay = time.Second
	var stdout, stderr bytes.Buffer
	command.Stdout, command.Stderr = &stdout, &stderr
	if err := command.Run(); err != nil {
		if ctx.Err() != nil {
			return stdout.String(), fmt.Errorf("git took longer than %s: %w", wait, ctx.Err())
		}
		lines := strings.Split(strings.TrimSpace(stderr.String()), "\n")
		if len(lines) > reasonLines {
			lines = lines[len(lines)-reasonLines:] // the end says what failed
		}
		return stdout.String(), fmt.Errorf("git: %w: %s", err, strings.Join(lines, "\n"))
	}
	return stdout.String(), nil
}

// code is what git ended with; 0 for no error, -1 when it didn't run.
func code(err error) int {
	var ended *exec.ExitError
	switch {
	case err == nil:
		return 0
	case errors.As(err, &ended):
		return ended.ExitCode()
	}
	return -1
}

// State is how a folder stands with git.
type State struct {
	// Repository says it is in one, and Head is the last commit, "" for
	// none.
	Repository bool
	Head       string
	Branch     string
	// Uncommitted is how many files differ from the last commit.
	Uncommitted int
	top         string
}

// Look finds how a folder stands with git.
func Look(folder string) State {
	var state State
	top, err := git(folder, "rev-parse", "--show-toplevel")
	if err != nil {
		return state
	}
	state.Repository, state.top = true, strings.TrimSuffix(top, "\n")
	if head, err := git(folder, "rev-parse", "--verify", "--quiet", "HEAD"); err == nil {
		state.Head = strings.TrimSpace(head)
	}
	if branch, err := git(folder, "branch", "--show-current"); err == nil {
		state.Branch = strings.TrimSpace(branch)
	}
	if status, err := git(folder, "status", "--porcelain", "-z", "--no-renames", "--untracked-files=all"); err == nil {
		state.Uncommitted = strings.Count(status, "\x00")
	}
	return state
}

// Found begins a repository in a folder that is in none, with a first
// commit that has nothing in it.
func Found(folder string) error {
	if !Look(folder).Repository {
		if _, err := git(folder, "init"); err != nil {
			return err
		}
	}
	_, err := git(folder, "commit", "--allow-empty", "--only", "-m", "Begin")
	return err
}

// Copy makes a worktree of the last commit, on a branch of its own. It says
// where in it the folder is.
func Copy(folder string, name string) (tree string, inside string, branch string, err error) {
	state := Look(folder)
	if state.Head == "" {
		return "", "", "", errors.New("there is no commit to copy")
	}
	prefix, err := git(folder, "rev-parse", "--show-prefix")
	if err != nil {
		return "", "", "", err
	}
	branch = "iteration/" + name
	for count := 2; ; count++ {
		tree = placeFor(state.top, strings.ReplaceAll(strings.TrimPrefix(branch, "iteration/"), "/", "-"))
		_, missing := os.Lstat(tree)
		_, known := git(folder, "show-ref", "--verify", "--quiet", "refs/heads/"+branch)
		if errors.Is(missing, fs.ErrNotExist) && known != nil {
			break
		}
		if count > 50 {
			return "", "", "", fmt.Errorf("making a copy at %s: %w", tree, ErrTaken)
		}
		branch = "iteration/" + name + "-" + strconv.Itoa(count)
	}
	if err := hide(state.top, tree); err != nil {
		return "", "", "", fmt.Errorf("making a copy to build in: %w", err)
	}
	if _, err := git(folder, "worktree", "add", "-b", branch, tree, state.Head); err != nil {
		return "", "", "", fmt.Errorf("making a copy to build in: %w", err)
	}
	inside = filepath.Join(tree, filepath.FromSlash(strings.TrimSuffix(prefix, "\n")))
	if err := os.MkdirAll(inside, 0o755); err != nil {
		return "", "", "", fmt.Errorf("making a copy to build in: %w", err)
	}
	return tree, inside, branch, nil
}

// Discard removes a build's copy and its branch, with all that is in them. A
// build in the application's own folder has none, and nothing is touched.
func (build *Build) Discard() error {
	if build.Tree == "" || build.Branch == "" {
		return nil
	}
	if _, err := os.Lstat(build.Tree); err == nil {
		if _, err := git(build.Source, "worktree", "remove", "--force", build.Tree); err != nil {
			return fmt.Errorf("removing the copy: %w", err)
		}
	} else if _, err := git(build.Source, "worktree", "prune"); err != nil {
		return fmt.Errorf("removing the copy: %w", err)
	}
	tidy(build.Tree)
	if _, err := git(build.Source, "show-ref", "--verify", "--quiet", "refs/heads/"+build.Branch); err != nil {
		return nil // gone already
	}
	if _, err := git(build.Source, "branch", "-D", build.Branch); err != nil {
		return fmt.Errorf("removing the branch: %w", err)
	}
	return nil
}

// Change is a file that isn't as it was when the build began.
type Change struct {
	Path string
	// How is "new", "changed" or "gone".
	How string
	// unknown says git hasn't been told of it.
	unknown bool
}

// Past says the copy is gone, and what changed is read from git: between the
// commit the build began from and the one it ended at.
func (build *Build) Past() bool { return build.Removed && build.Last != "" }

// Readable says what changed can be read.
func (build *Build) Readable() bool { return !build.Removed || build.Past() }

// since is where to ask git what changed, and between what.
func (build *Build) since() (folder string, commits []string) {
	if build.Past() {
		return build.Source, []string{build.Base, build.Last}
	}
	return build.Folder, []string{build.Base}
}

// Changes are the files changed since the build began, committed or not.
func (build *Build) Changes() ([]Change, error) {
	folder, commits := build.since()
	listed, err := git(folder, append(append([]string{"diff", "--no-ext-diff", "--no-renames", "--name-status", "-z", "--relative"}, commits...), "--", ".")...)
	if err != nil {
		return nil, fmt.Errorf("finding what changed: %w", err)
	}
	var changes []Change
	fields := strings.Split(strings.TrimSuffix(listed, "\x00"), "\x00")
	for index := 0; index+1 < len(fields); index += 2 {
		how := map[string]string{"A": "new", "D": "gone"}[fields[index]]
		if how == "" {
			how = "changed"
		}
		changes = append(changes, Change{Path: fields[index+1], How: how})
	}
	if build.Past() {
		return changes, nil // what git wasn't told of went with the copy
	}
	fresh, err := git(build.Folder, "ls-files", "-z", "--others", "--exclude-standard", "--", ".")
	if err != nil {
		return nil, fmt.Errorf("finding what changed: %w", err)
	}
	for each := range strings.SplitSeq(strings.TrimSuffix(fresh, "\x00"), "\x00") {
		if each != "" {
			changes = append(changes, Change{Path: each, How: "new"})
		}
	}
	return changes, nil
}

// freshLimit is the largest new file shown whole, in bytes.
const freshLimit = 200 << 10

// What Diff says of a file it can't give the lines of.
const (
	notPlain = "no plain file\n"
	tooLarge = "too large to show\n"
	notText  = "not text\n"
)

var unshown = []string{notPlain, tooLarge, notText}

// Diff is a change as lines taken away and added.
func (build *Build) Diff(change Change) (string, error) {
	text, err := git(build.Folder, "diff", "--no-ext-diff", "--no-textconv", "--no-color", "--relative", build.Base, "--", ":(literal)"+change.Path)
	if err != nil {
		return "", fmt.Errorf("reading the changes to %s: %w", change.Path, err)
	}
	if text != "" {
		return text, nil
	}
	// One git doesn't know yet.
	path := filepath.Join(build.Folder, filepath.FromSlash(change.Path))
	info, err := os.Lstat(path)
	switch {
	case err != nil:
		return "", fmt.Errorf("reading %s: %w", change.Path, err)
	case !info.Mode().IsRegular():
		return notPlain, nil
	case info.Size() > freshLimit:
		return tooLarge, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("reading %s: %w", change.Path, err)
	}
	if bytes.IndexByte(data, 0) >= 0 {
		return notText, nil
	}
	return "+" + strings.ReplaceAll(strings.TrimSuffix(strings.ToValidUTF8(string(data), "?"), "\n"), "\n", "\n+") + "\n", nil
}
