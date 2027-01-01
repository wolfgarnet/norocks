package codebase

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"
)

const (
	// usesShown and commitsShown are the most that are told of, and
	// commitLetters how much of one message.
	usesShown     = 12
	commitsShown  = 12
	commitLetters = 1500
	// usedSize is the largest file looked in for uses, and usesWait how long
	// looking may take.
	usedSize = 512 << 10
	usesWait = 5 * time.Second
	// lineLetters cuts long lines, as of a file a program made.
	lineLetters = 200
)

// Found is something found out about code: a text, and how many places or
// commits it tells of.
type Found struct {
	Text  string
	Count int
}

// identifier is a name as code has it.
var identifier = regexp.MustCompile(`[\pL_$][\pL\pN_$]*`)

// NameOf is the bare name in a unit's, as "Total" in "func Total"; "" when
// it has none that can be looked for.
func NameOf(unit string) string {
	head, _, _ := strings.Cut(unit, "…")
	names := identifier.FindAllString(head, -1)
	if len(names) < 2 || head != unit || len(names[len(names)-1]) < 3 {
		return ""
	}
	return names[len(names)-1]
}

// Uses are the places outside its own lines, first to last, where a name in
// a file is written: tests after the rest.
func Uses(folder string, files []string, name string, own string, first int, last int) Found {
	until := time.Now().Add(usesWait)
	isTest := func(path string) bool { return strings.Contains(strings.ToLower(path), "test") }
	ordered := slices.Clone(files)
	slices.SortStableFunc(ordered, func(one string, other string) int {
		switch {
		case isTest(one) == isTest(other):
			return 0
		case isTest(one):
			return 1
		}
		return -1
	})
	documents := Documents(files)
	var out strings.Builder
	count := 0
	for _, path := range ordered {
		if time.Now().After(until) {
			break
		}
		if _, isDocument := slices.BinarySearch(documents, path); isDocument {
			continue
		}
		info, err := os.Lstat(filepath.Join(folder, filepath.FromSlash(path)))
		if err != nil || info.Size() > usedSize {
			continue
		}
		text, err := Read(folder, path)
		if err != nil || !strings.Contains(text, name) {
			continue
		}
		lines := strings.Split(text, "\n")
		shown := -1
		for index, line := range lines {
			if !hasWord(line, name) || path == own && index+1 >= first && index+1 <= last {
				continue
			}
			count++
			if count > usesShown || index <= shown {
				continue
			}
			from, to := max(index-2, shown+1), min(index+3, len(lines)-1)
			fmt.Fprintf(&out, "%s, line %d:\n", path, index+1)
			for _, each := range lines[from : to+1] {
				if letters := []rune(each); len(letters) > lineLetters {
					each = string(letters[:lineLetters]) + "…"
				}
				out.WriteString("    " + each + "\n")
			}
			out.WriteString("\n")
			shown = to
		}
	}
	if count == 0 {
		return Found{}
	}
	lead := "Found by the name alone, so some may be another thing of the same name.\n"
	if count > usesShown {
		lead += fmt.Sprintf("There are %d; the first are shown.\n", count)
	}
	return Found{Text: lead + "\n" + strings.TrimSpace(out.String()), Count: count}
}

// Names says a file has a name in it, as a word of its own. Of "page.next" it is "next".
func Names(folder string, file string, name string) bool {
	text, err := Read(folder, file)
	name = name[strings.LastIndex(name, ".")+1:]
	return err == nil && name != "" && hasWord(text, name)
}

// hasWord says a line has a name as a word of its own.
func hasWord(line string, name string) bool {
	inName := func(letter rune) bool {
		return letter == '_' || letter == '$' || unicode.IsLetter(letter) || unicode.IsDigit(letter)
	}
	for from := 0; ; {
		at := strings.Index(line[from:], name)
		if at < 0 {
			return false
		}
		at += from
		end := at + len(name)
		before := []rune(line[:at])
		after := []rune(line[end:])
		if (len(before) == 0 || !inName(before[len(before)-1])) && (len(after) == 0 || !inName(after[0])) {
			return true
		}
		from = end
	}
}

// signed are the lines of a message that say who, not why.
var signed = regexp.MustCompile(`(?mi)^[a-z-]+-by:.*\n?`)

// History is what the commits say that made lines of a file what they are,
// or for no lines the file, the latest first. Who made them is left out.
func History(folder string, path string, first int, last int) Found {
	if strings.HasPrefix(path, ":") {
		return Found{} // git would read it as more than a path
	}
	picked := []string{fmt.Sprintf("--max-count=%d", commitsShown), "HEAD", "--", path}
	if first > 0 {
		blamed, err := git(folder, "blame", "--porcelain", "--no-textconv", "-L", fmt.Sprintf("%d,%d", first, last), "--", path)
		if err != nil {
			return Found{}
		}
		var commits []string
		for line := range strings.SplitSeq(blamed, "\n") {
			hash, rest, _ := strings.Cut(line, " ")
			// Code lines begin with a tab; no commit is all zeros.
			if len(hash) >= 40 && rest != "" && strings.Trim(hash, "0123456789abcdef") == "" && strings.Trim(hash, "0") != "" && !slices.Contains(commits, hash) {
				commits = append(commits, hash)
			}
		}
		if len(commits) == 0 {
			return Found{}
		}
		picked = append([]string{"--no-walk=sorted"}, commits[:min(len(commits), 200)]...)
		picked = append(picked, "--")
	}
	logged, err := git(folder, append([]string{"log", "--no-show-signature", "--no-color", "--date=short", "--format=%ad%x1f%B%x1e"}, picked...)...)
	if err != nil {
		return Found{}
	}
	var out strings.Builder
	count := 0
	for each := range strings.SplitSeq(logged, "\x1e") {
		date, message, ok := strings.Cut(strings.TrimSpace(each), "\x1f")
		if !ok || count == commitsShown {
			continue
		}
		message = strings.TrimSpace(signed.ReplaceAllString(message, ""))
		if letters := []rune(message); len(letters) > commitLetters {
			message = string(letters[:commitLetters]) + "…"
		}
		if message == "" {
			continue
		}
		count++
		out.WriteString(date + ": " + message + "\n\n")
	}
	if count == 0 {
		return Found{}
	}
	return Found{Text: "What the commits say that last changed it, the latest first.\n\n" + strings.TrimSpace(out.String()), Count: count}
}

// git runs git to read, in the folder.
func git(folder string, arguments ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), listWait)
	defer cancel()
	command := exec.CommandContext(ctx, "git", append([]string{"-c", "core.fsmonitor=false"}, arguments...)...)
	command.Dir = folder
	// Reading must neither fetch nor lock.
	command.Env = append(os.Environ(), "GIT_NO_LAZY_FETCH=1", "GIT_OPTIONAL_LOCKS=0", "GIT_LITERAL_PATHSPECS=1")
	output, err := command.Output()
	if err != nil {
		return "", fmt.Errorf("asking git: %w", err)
	}
	return strings.ToValidUTF8(string(output), "?"), nil
}

// Comments are the comments among lines of code, which say in words what it
// is about.
func Comments(text string) string {
	var said []string
	for line := range strings.SplitSeq(text, "\n") {
		line = strings.TrimSpace(line)
		for _, mark := range []string{"//", "#", "/*", "*", "--", `"""`, "<!--"} {
			if strings.HasPrefix(line, mark) {
				said = append(said, line)
				break
			}
		}
	}
	return strings.Join(said, "\n")
}
