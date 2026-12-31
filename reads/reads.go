// Package reads tells a command that only reads, inside one folder, from any
// other. Whatever it can't tell for certain, it takes for another. It knows
// nothing of the UI or of any agent.
package reads

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"mvdan.cc/sh/v3/syntax"
)

const (
	// longest is how long a command is looked at.
	longest = 10_000
	// mostFiles is how many files are looked through for those that are hidden.
	mostFiles = 50_000
	// gitWait is how long git gets to say what it has of those.
	gitWait = 2 * time.Second
)

// Only says a command, run in a folder, does nothing but read what is in it, and
// takes in no file that is hidden.
func Only(command string, folder string, hidden func(name string) bool) bool {
	if len(command) > longest || strings.ContainsFunc(command, func(letter rune) bool { return letter < ' ' && letter != '\n' && letter != '\t' || letter == 0x7f }) {
		return false
	}
	file, err := syntax.NewParser(syntax.Variant(syntax.LangBash)).Parse(strings.NewReader(command), "")
	if err != nil || len(file.Stmts) == 0 {
		return false
	}
	root, err := filepath.EvalSymlinks(folder)
	if err != nil || !filepath.IsAbs(root) {
		return false
	}
	reader := &reader{root: root, at: root, hidden: hidden, begins: true}
	for _, each := range file.Stmts {
		if !reader.statement(each, false) {
			return false
		}
	}
	return true
}

// reader goes through a command in the order it is run.
type reader struct {
	// root is the folder to stay in, and at the one the command has come to.
	root, at string
	hidden   func(name string) bool
	// begins says nothing but cd was run yet, so a cd here is sure to be.
	begins bool
}

func (reader *reader) statement(statement *syntax.Stmt, piped bool) bool {
	if statement.Negated || statement.Background || statement.Coprocess || statement.Disown {
		return false
	}
	for _, each := range statement.Redirs {
		if !harmless(each) {
			return false
		}
	}
	switch command := statement.Cmd.(type) {
	case *syntax.BinaryCmd:
		switch command.Op {
		case syntax.AndStmt:
		case syntax.OrStmt:
			if !reader.statement(command.X, piped) {
				return false
			}
			reader.begins = false // what follows may not be run
			return reader.statement(command.Y, piped)
		case syntax.Pipe, syntax.PipeAll:
			piped = true
		default:
			return false
		}
		return reader.statement(command.X, piped) && reader.statement(command.Y, piped)
	case *syntax.CallExpr:
		return len(command.Assigns) == 0 && reader.call(command.Args, piped)
	}
	return false
}

// harmless says a redirection writes no file: it goes nowhere, or to where the
// rest is shown.
func harmless(redirect *syntax.Redirect) bool {
	if redirect.N != nil && redirect.N.Value != "1" && redirect.N.Value != "2" || redirect.Word == nil {
		return false
	}
	target := redirect.Word.Lit()
	switch redirect.Op {
	case syntax.RdrOut, syntax.AppOut, syntax.RdrAll, syntax.AppAll:
		return target == os.DevNull
	case syntax.DplOut:
		return target == "1" || target == "2"
	}
	return false
}

// word is one of a command: its text, and the pattern it is, where the shell puts
// the names of files in its place.
type word struct {
	text    string
	pattern string
}

// read gives a word as the shell has it. False is one it changes in a way that
// isn't followed here.
func read(given *syntax.Word) (word, bool) {
	var text, pattern strings.Builder
	names := false
	quoted := func(value string) {
		text.WriteString(value)
		for _, letter := range value {
			if strings.ContainsRune(`*?[]\`, letter) {
				pattern.WriteByte('\\')
			}
			pattern.WriteRune(letter)
		}
	}
	for index, part := range given.Parts {
		switch part := part.(type) {
		case *syntax.SglQuoted:
			if part.Dollar {
				return word{}, false
			}
			quoted(part.Value)
		case *syntax.DblQuoted:
			if part.Dollar {
				return word{}, false
			}
			for _, inner := range part.Parts {
				literal, ok := inner.(*syntax.Lit)
				if !ok {
					return word{}, false
				}
				quoted(unescaped(literal.Value, "$`\"\\"))
			}
		case *syntax.Lit:
			if index == 0 && strings.HasPrefix(part.Value, "~") || index == 0 && strings.HasPrefix(part.Value, "=") {
				return word{}, false
			}
			escaped := false
			for _, letter := range part.Value {
				switch {
				case escaped:
					quoted(string(letter))
					escaped = false
				case letter == '\\':
					escaped = true
				case strings.ContainsRune("{[", letter):
					return word{}, false
				case letter == '*' || letter == '?':
					names = true
					text.WriteRune(letter)
					pattern.WriteRune(letter)
				default:
					quoted(string(letter))
				}
			}
			if escaped {
				return word{}, false
			}
		default:
			return word{}, false
		}
	}
	made := word{text: text.String()}
	if names {
		made.pattern = pattern.String()
	}
	// Two stars go through folders in some shells and not in others.
	return made, !strings.Contains(made.pattern, "**")
}

// unescaped takes the backslashes away that stand before some letters.
func unescaped(value string, before string) string {
	var out strings.Builder
	for index := 0; index < len(value); index++ {
		if value[index] == '\\' && index+1 < len(value) && strings.IndexByte(before, value[index+1]) >= 0 {
			index++
		}
		out.WriteByte(value[index])
	}
	return out.String()
}

// call looks at one command and what is given to it.
func (reader *reader) call(given []*syntax.Word, piped bool) bool {
	if len(given) == 0 {
		return false
	}
	name := given[0].Lit()
	if strings.Contains(name, `\`) {
		return false
	}
	var words []string
	for _, each := range given[1:] {
		read, ok := read(each)
		if !ok {
			return false
		}
		if read.pattern == "" {
			words = append(words, read.text)
			continue
		}
		pattern := read.pattern
		if !strings.HasPrefix(pattern, "/") {
			pattern = escape(reader.at) + "/" + pattern
		}
		found, err := filepath.Glob(pattern)
		if err != nil || len(found) > mostFiles {
			return false
		}
		if len(found) == 0 {
			found = []string{read.text}
		} else if !strings.HasPrefix(read.pattern, "/") {
			for index := range found {
				found[index] = strings.TrimPrefix(found[index], strings.TrimSuffix(reader.at, "/")+"/")
			}
		}
		words = append(words, found...)
	}
	if name == "cd" {
		return !piped && reader.goTo(words)
	}
	reader.begins = false
	if name == "pwd" {
		return len(words) == 0
	}
	if name == "git" {
		return reader.git(words)
	}
	if name == "go" {
		return reader.goes(words)
	}
	if name == "find" {
		return reader.find(words)
	}
	tool, known := tools[name]
	if !known {
		return false
	}
	flags, rest, ok := tool.split(words)
	return ok && (tool.also == nil || tool.also(flags, rest)) && reader.files(tool, flags, rest)
}

func escape(path string) string {
	return strings.NewReplacer(`\`, `\\`, "*", `\*`, "?", `\?`, "[", `\[`).Replace(path)
}

// goTo follows a cd, where it is certain to go.
func (reader *reader) goTo(words []string) bool {
	if !reader.begins || len(words) != 1 || words[0] == "" || strings.HasPrefix(words[0], "-") {
		return false
	}
	if !filepath.IsAbs(words[0]) && os.Getenv("CDPATH") != "" {
		return false
	}
	path := reader.from(words[0])
	found, err := filepath.EvalSymlinks(path)
	// The shell takes .. from the name, and the computer from where it leads.
	plain, plainErr := filepath.EvalSymlinks(filepath.Clean(path))
	if err != nil || plainErr != nil || plain != found || !reader.within(found) {
		return false
	}
	if about, err := os.Stat(found); err != nil || !about.IsDir() {
		return false
	}
	reader.at = found
	return true
}

func (reader *reader) from(path string) string {
	if filepath.IsAbs(path) {
		return path
	}
	return reader.at + "/" + path // not joined, which would take .. from the name
}

func (reader *reader) within(path string) bool {
	return path == reader.root || strings.HasPrefix(path, strings.TrimSuffix(reader.root, "/")+"/")
}

// place is where a path leads, when that is in the folder and not hidden. What
// isn't there is where it would be.
func (reader *reader) place(path string) (string, bool) {
	if path == "" || reader.hidden(path) {
		return "", false
	}
	whole := reader.from(path)
	found, err := filepath.EvalSymlinks(whole)
	if err == nil {
		return found, reader.within(found) && !reader.hidden(found)
	}
	for above := whole; ; {
		if _, err := os.Lstat(above); err == nil {
			return "", false // a link to nothing, or a folder that can't be read
		}
		cut := strings.LastIndex(strings.TrimRight(above, "/"), "/")
		if cut <= 0 || slices.Contains(strings.Split(whole[cut:], "/"), "..") {
			return "", false
		}
		above = above[:cut]
		if found, err := filepath.EvalSymlinks(above); err == nil {
			return whole, reader.within(found)
		}
	}
}

// files looks at the files a tool is given, and all in the folders it goes through.
func (reader *reader) files(tool tool, flags []string, rest []string) bool {
	if tool.pattern && !slices.ContainsFunc(flags, func(flag string) bool { return flag == "-e" || flag == "--regexp" || flag == "--files" }) {
		if len(rest) == 0 {
			return false
		}
		rest = rest[1:]
	}
	through := tool.through != nil && tool.through(flags)
	if through && len(rest) == 0 {
		rest = []string{"."}
	}
	for _, each := range rest {
		if each == "-" {
			continue
		}
		path, ok := reader.place(each)
		if !ok || through && reader.holdsHidden(path, tool.skipsDots && !slices.ContainsFunc(flags, func(flag string) bool {
			return slices.Contains([]string{"-u", "--unrestricted", "--hidden", "-."}, flag)
		})) {
			return false
		}
	}
	return true
}

// holdsHidden says a folder has a hidden file somewhere in it, or too many to tell.
func (reader *reader) holdsHidden(path string, skipsDots bool) bool {
	count := 0
	return filepath.WalkDir(path, func(at string, entry os.DirEntry, err error) error {
		if count++; err != nil || count > mostFiles {
			return errHidden // it can't be told
		}
		if skipsDots && at != path && strings.HasPrefix(entry.Name(), ".") {
			if entry.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if !entry.IsDir() && reader.hidden(entry.Name()) {
			return errHidden
		}
		return nil
	}) != nil
}

var errHidden = os.ErrPermission

// gitHolds says git has a hidden file, now or in a commit, which what it shows of
// changes could hold.
func (reader *reader) gitHolds() bool {
	ctx, stop := context.WithTimeout(context.Background(), gitWait)
	defer stop()
	output, err := exec.CommandContext(ctx, "git", "-C", reader.at, "ls-files", "-z", "--full-name", ":/").Output()
	if err != nil {
		return true
	}
	names := strings.Split(string(output), "\x00")
	output, err = exec.CommandContext(ctx, "git", "-C", reader.at, "log", "--all", "-z", "--format=", "--name-only", "--diff-filter=AR", "--no-renames").Output()
	if err != nil {
		return true
	}
	return slices.ContainsFunc(append(names, strings.Split(string(output), "\x00")...), func(name string) bool {
		return reader.hidden(strings.Trim(name, "\n"))
	})
}
