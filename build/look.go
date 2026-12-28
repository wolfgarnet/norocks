package build

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// Print stands for the work as it is: another when anything in it is
// changed.
func (build *Build) Print() (string, error) {
	changes, err := build.Changes()
	if err != nil {
		return "", err
	}
	whole := sha256.New()
	for _, each := range changes {
		fmt.Fprintf(whole, "%q %s ", each.Path, each.How)
		if err := printFile(whole, filepath.Join(build.Folder, filepath.FromSlash(each.Path))); err != nil {
			return "", fmt.Errorf("reading %s: %w", each.Path, err)
		}
	}
	return hex.EncodeToString(whole.Sum(nil)), nil
}

func printFile(onto io.Writer, path string) error {
	info, err := os.Lstat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	fmt.Fprintf(onto, "%s ", info.Mode())
	switch {
	case info.Mode()&fs.ModeSymlink != 0:
		target, err := os.Readlink(path)
		fmt.Fprintf(onto, "%q ", target)
		return err
	case !info.Mode().IsRegular():
		return nil
	}
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()
	content := sha256.New()
	if _, err := io.Copy(content, file); err != nil {
		return err
	}
	fmt.Fprintf(onto, "%x ", content.Sum(nil))
	return nil
}

// Shown is a change with its lines.
type Shown struct {
	Path string `json:"path"`
	How  string `json:"how"`
	Diff string `json:"diff"`
}

// Show gives the changes with their lines, as far as a number of bytes goes,
// and the paths of those left out: kept away, too long, or no text.
func (build *Build) Show(limit int, kept func(path string) bool) ([]Shown, []string, error) {
	changes, err := build.Changes()
	if err != nil {
		return nil, nil, err
	}
	var shown []Shown
	var out []string
	for _, each := range changes {
		if kept(each.Path) {
			out = append(out, each.Path)
			continue
		}
		diff, err := build.Diff(each)
		if err != nil {
			return nil, nil, err
		}
		if len(diff) > limit || slices.Contains(unshown, diff) || strings.Contains(diff, "\nBinary files ") {
			out = append(out, each.Path)
			continue
		}
		limit -= len(diff)
		shown = append(shown, Shown{Path: each.Path, How: each.How, Diff: diff})
	}
	return shown, out, nil
}

// Check is a command the agent ran to see that the work holds.
type Check struct {
	Command string
	Failed  bool
}

// checking are words in the commands that check an application. It is a
// guess: no more is known of the application here.
var checking = regexp.MustCompile(`(?i)\b(tests?|vet|lint|check|build|compile|tsc|pytest|clippy|mypy|ruff|eslint|rspec|phpunit)\b`)

// Checks are the checks the agent ran, each as it went the last time.
func (build *Build) Checks() []Check {
	var checks []Check
	for _, each := range build.Log {
		if !checking.MatchString(each.Ran) {
			continue
		}
		checks = slices.DeleteFunc(checks, func(before Check) bool { return before.Command == each.Ran })
		checks = append(checks, Check{Command: each.Ran, Failed: each.Failed})
	}
	return checks
}

// Libraries are those the application names in go.mod, package.json,
// requirements.txt, Cargo.toml or pyproject.toml, and didn't when the build
// began.
func (build *Build) Libraries() ([]string, error) {
	changes, err := build.Changes()
	if err != nil {
		return nil, err
	}
	var fresh []string
	for _, each := range changes {
		read := reader(path.Base(each.Path))
		if read == nil || each.How == "gone" {
			continue
		}
		data, err := os.ReadFile(filepath.Join(build.Folder, filepath.FromSlash(each.Path)))
		if err != nil {
			return nil, fmt.Errorf("reading %s: %w", each.Path, err)
		}
		// One that wasn't there named none.
		before, _ := git(build.Folder, "show", build.Base+":./"+each.Path)
		known := read(before)
		for _, name := range read(string(data)) {
			if !slices.Contains(known, name) && !slices.Contains(fresh, name) {
				fresh = append(fresh, name)
			}
		}
	}
	slices.Sort(fresh)
	return fresh, nil
}

// reader reads the libraries a file of a name lists; nil for any other file.
func reader(name string) func(text string) []string {
	switch {
	case name == "go.mod":
		return goModules
	case name == "package.json":
		return packages
	case strings.HasPrefix(name, "requirements") && strings.HasSuffix(name, ".txt"):
		return requirements
	case name == "Cargo.toml" || name == "pyproject.toml":
		return tables
	}
	return nil
}

var goModule = regexp.MustCompile(`^\s*(?:require\s+)?([^\s()]+)\s+v\d\S*\s*(//.*)?$`)

// goModules are those a go.mod asks for itself, not what they bring along.
func goModules(text string) []string {
	var names []string
	for line := range strings.Lines(text) {
		found := goModule.FindStringSubmatch(strings.TrimRight(line, "\r\n"))
		if found != nil && !strings.Contains(found[2], "indirect") {
			names = append(names, found[1])
		}
	}
	return names
}

func packages(text string) []string {
	var read map[string]json.RawMessage
	if json.Unmarshal([]byte(text), &read) != nil {
		return nil
	}
	var names []string
	for _, group := range []string{"dependencies", "devDependencies", "peerDependencies", "optionalDependencies"} {
		var listed map[string]any
		if json.Unmarshal(read[group], &listed) == nil {
			for name := range listed {
				names = append(names, name)
			}
		}
	}
	return names
}

var library = regexp.MustCompile(`^\s*["']?([A-Za-z0-9][A-Za-z0-9._-]*)`)

func requirements(text string) []string {
	var names []string
	for line := range strings.Lines(text) {
		if found := library.FindStringSubmatch(line); found != nil {
			names = append(names, strings.ToLower(found[1]))
		}
	}
	return names
}

var (
	quoted = regexp.MustCompile(`["']([A-Za-z0-9][A-Za-z0-9._-]*)[^"']*["']`)
	listed = regexp.MustCompile(`^\s*dependencies\s*=\s*\[`)
)

// tables are the libraries in a TOML file: the keys of its tables of
// dependencies, and the entries of a list of them.
func tables(text string) []string {
	var names []string
	inTable, inList := false, false
	for line := range strings.Lines(text) {
		line = strings.TrimSpace(line)
		if !inList && strings.HasPrefix(line, "[") {
			table := strings.Trim(line, "[] ")
			group, name, named := strings.Cut(table, "dependencies.")
			inTable = strings.HasSuffix(table, "dependencies")
			if named && (group == "" || strings.HasSuffix(group, ".") || strings.HasSuffix(group, "-")) {
				names = append(names, name)
			}
			continue
		}
		if listed.MatchString(line) {
			inList = true
			_, line, _ = strings.Cut(line, "[")
		}
		switch {
		case inList:
			for _, found := range quoted.FindAllStringSubmatch(line, -1) {
				names = append(names, found[1])
			}
			// An extra, as in "name[extra]", closes inside its quotes.
			inList = !strings.HasSuffix(strings.TrimRight(line, ", "), "]")
		case inTable && strings.Contains(line, "="):
			if found := library.FindStringSubmatch(line); found != nil && found[1] != "python" {
				names = append(names, found[1])
			}
		}
	}
	return names
}
