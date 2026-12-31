package reads

import (
	"os"
	"regexp"
	"slices"
	"strings"
)

// tool is a command that can only read, given no more than what is here.
type tool struct {
	// short are the flags of one letter, and valued those with a value after.
	short, valued string
	// long are the flags of a word: "name" alone, "name=" that may have a value
	// after its sign, "name:" that has one, there or in the next word.
	long []string
	// single has flags of a word with one dash, and none of one letter together.
	single bool
	// number allows -20.
	number bool
	// pattern says the first word is what to look for, not a file.
	pattern bool
	// through says it reads all in a folder, given some flags, and skipsDots that
	// it leaves out what begins with a dot.
	through   func(flags []string) bool
	skipsDots bool
	// also is what else must hold.
	also func(flags []string, rest []string) bool
}

func always([]string) bool { return true }

func with(wanted ...string) func(flags []string) bool {
	return func(flags []string) bool {
		return slices.ContainsFunc(wanted, func(each string) bool { return slices.Contains(flags, each) })
	}
}

func atMost(count int) func(flags []string, rest []string) bool {
	return func(_ []string, rest []string) bool { return len(rest) <= count }
}

var tools = map[string]tool{
	"ls":   {short: "aAbBcCdfFgGhHiklLmnNopqQrRsStuUvxXZ1", long: []string{"all", "almost-all", "human-readable", "recursive", "directory", "reverse", "size", "full-time", "group-directories-first", "color=", "sort=", "time=", "time-style="}},
	"tree": {short: "adfipshDCnFrtv", valued: "LIP", long: []string{"noreport", "dirsfirst", "gitignore", "prune", "du", "si", "filelimit:"}},
	"cat":  {short: "AbeEnstTuv", long: []string{"number", "number-nonblank", "show-all", "show-ends", "show-tabs", "show-nonprinting", "squeeze-blank"}},
	"head": {short: "qv", valued: "nc", number: true, long: []string{"lines:", "bytes:", "quiet", "silent", "verbose"}},
	"tail": {short: "qv", valued: "nc", number: true, long: []string{"lines:", "bytes:", "quiet", "silent", "verbose"}},
	"wc":   {short: "clmwL", long: []string{"bytes", "chars", "lines", "words", "max-line-length"}},
	"cut":  {short: "sz", valued: "bcdf", long: []string{"bytes:", "characters:", "delimiter:", "fields:", "complement", "only-delimited", "output-delimiter:"}},
	// A second file is one it writes.
	"uniq": {short: "cdDiuz", valued: "fsw", long: []string{"count", "repeated", "unique", "ignore-case", "skip-fields:", "skip-chars:", "check-chars:"}, also: atMost(1)},
	"diff": {
		short: "abBcdeEiNpqrstTuwy", valued: "CUW", long: []string{"brief", "unified=", "context=", "recursive", "new-file", "side-by-side", "ignore-all-space", "ignore-space-change", "ignore-blank-lines", "ignore-case", "report-identical-files", "suppress-common-lines", "color=", "width:", "text", "strip-trailing-cr"},
		through: with("-r", "--recursive"),
	},
	"file": {short: "bhiLN", long: []string{"brief", "mime", "mime-type", "mime-encoding", "dereference", "no-dereference"}},
	"stat": {short: "Lt", valued: "c", long: []string{"format:", "printf:", "dereference", "terse"}},
	"grep": {
		short: "aEFGHhIiLlnoPqrsTUvwxyzcZb", valued: "ABCem", number: true, pattern: true, through: with("-r", "--recursive"),
		long: []string{"extended-regexp", "fixed-strings", "basic-regexp", "perl-regexp", "regexp:", "ignore-case", "no-ignore-case", "invert-match", "word-regexp", "line-regexp", "count", "color=", "files-with-matches", "files-without-match", "max-count:", "only-matching", "quiet", "silent", "no-messages", "with-filename", "no-filename", "line-number", "after-context:", "before-context:", "context:", "text", "binary-files=", "include:", "exclude:", "exclude-dir:", "recursive", "null", "byte-offset"},
	},
	"rg": {
		short: "aFHIiclnNoPpqSsUuvwx0.", valued: "ABCegmMtTEjr", pattern: true, through: always, skipsDots: true,
		long: []string{"text", "fixed-strings", "with-filename", "no-filename", "ignore-case", "count", "count-matches", "files-with-matches", "files-without-match", "line-number", "no-line-number", "only-matching", "pcre2", "pretty", "quiet", "smart-case", "case-sensitive", "multiline", "multiline-dotall", "unrestricted", "invert-match", "word-regexp", "line-regexp", "after-context:", "before-context:", "context:", "regexp:", "glob:", "iglob:", "max-count:", "max-columns:", "max-depth:", "max-filesize:", "type:", "type-not:", "type-list", "encoding:", "threads:", "replace:", "files", "hidden", "no-ignore", "no-ignore-vcs", "no-heading", "heading", "color:", "column", "no-messages", "sort:", "sortr:", "stats", "trim", "json", "null", "vimgrep", "no-config"},
		// The user's own settings for it could name a program to run.
		also: func([]string, []string) bool { return os.Getenv("RIPGREP_CONFIG_PATH") == "" },
	},
	"sort": {short: "bcCdfghiMmnRrsuVz", valued: "kt", long: []string{"ignore-leading-blanks", "dictionary-order", "ignore-case", "general-numeric-sort", "human-numeric-sort", "month-sort", "numeric-sort", "reverse", "version-sort", "unique", "stable", "check=", "merge", "key:", "field-separator:", "zero-terminated"}},
	"sed": {
		short: "nErsuz", long: []string{"quiet", "silent", "regexp-extended", "separate", "unbuffered"}, pattern: true,
		also: func(flags []string, rest []string) bool {
			return with("-n", "--quiet", "--silent")(flags) && len(rest) > 0 && showsLines.MatchString(rest[0])
		},
	},
	"gofmt": {single: true, long: []string{"l", "d", "s", "e"}, also: func(flags []string, _ []string) bool { return with("-l", "-d")(flags) }},
}

const (
	// A square bracket could hold a slash that ends the pattern to some programs
	// and not to others.
	sedPattern = `/(?:[^/\\\n\[]|\\[^\n])*/`
	sedLine    = `(?:\d+|\$|` + sedPattern + `)`
	sedShows   = `\s*(?:` + sedLine + `(?:,(?:` + sedLine + `|[+~]\d+))?)?\s*p\s*`
)

// showsLines is a sed script that shows some lines, by number or pattern.
var showsLines = regexp.MustCompile(`^` + sedShows + `(?:[;\n]` + sedShows + `)*;?\s*$`)

var isNumber = regexp.MustCompile(`^-\d+$`)

// split takes the flags from the rest of what a tool is given. False says there is
// one it isn't to have.
func (tool tool) split(words []string) (flags []string, rest []string, ok bool) {
	for index := 0; index < len(words); index++ {
		each := words[index]
		switch {
		case each == "--":
			return flags, append(rest, words[index+1:]...), true
		case each == "-" || !strings.HasPrefix(each, "-"):
			rest = append(rest, each)
		case tool.number && isNumber.MatchString(each):
			flags = append(flags, each)
		case tool.single || strings.HasPrefix(each, "--"):
			name, _, valued := strings.Cut(strings.TrimPrefix(strings.TrimPrefix(each, "-"), "-"), "=")
			switch {
			case !valued && (slices.Contains(tool.long, name) || slices.Contains(tool.long, name+"=")):
			case valued && (slices.Contains(tool.long, name+"=") || slices.Contains(tool.long, name+":")):
			case !valued && slices.Contains(tool.long, name+":"):
				if index++; index >= len(words) {
					return nil, nil, false
				}
			default:
				return nil, nil, false
			}
			if tool.single {
				name = "-" + name
			} else {
				name = "--" + name
			}
			flags = append(flags, name)
		default:
			for at, letter := range each[1:] {
				flags = append(flags, "-"+string(letter))
				if strings.ContainsRune(tool.short, letter) {
					continue
				}
				if !strings.ContainsRune(tool.valued, letter) {
					return nil, nil, false
				}
				if at+1+len(string(letter)) == len(each) {
					if index++; index >= len(words) {
						return nil, nil, false
					}
				}
				break // the rest of it is the value
			}
		}
	}
	return flags, rest, true
}

var (
	diffFlags = []string{"stat=", "shortstat", "numstat", "name-only", "name-status", "summary", "cached", "staged", "patch", "no-patch", "minimal", "no-color", "color=", "diff-filter:", "check", "exit-code", "quiet", "word-diff=", "merge-base", "no-ext-diff", "no-textconv", "ignore-all-space", "ignore-space-change", "ignore-blank-lines", "unified:", "find-renames=", "no-renames", "function-context", "relative="}
	logFlags  = append([]string{"oneline", "graph", "all", "branches=", "remotes=", "tags=", "author:", "committer:", "since:", "until:", "after:", "before:", "grep:", "format=", "pretty=", "date:", "decorate=", "no-decorate", "abbrev-commit", "abbrev=", "reverse", "follow", "no-merges", "merges", "first-parent", "max-count:", "skip:", "regexp-ignore-case", "left-right", "cherry-pick"}, diffFlags...)
)

// gits are what git can be asked, that only reads.
var gits = map[string]tool{
	"status":    {short: "sbvz", long: []string{"short", "branch", "porcelain=", "long", "ignored=", "untracked-files=", "show-stash", "ahead-behind", "no-renames"}},
	"log":       {short: "pumisbwz", valued: "nSGU", number: true, long: logFlags},
	"show":      {short: "pumisbwzq", valued: "nSGU", number: true, long: logFlags},
	"diff":      {short: "pubswzRWa", valued: "SGU", long: diffFlags},
	"blame":     {short: "beflnpstwCM", valued: "L", long: []string{"porcelain", "line-porcelain", "show-name", "show-number", "show-email", "date:", "root", "abbrev="}},
	"ls-files":  {short: "cdmostuvz", valued: "x", long: []string{"cached", "deleted", "modified", "others", "ignored", "stage", "unmerged", "killed", "directory", "exclude-standard", "exclude:", "error-unmatch", "full-name", "eol", "abbrev="}},
	"rev-parse": {short: "q", long: []string{"abbrev-ref=", "short=", "verify", "quiet", "symbolic-full-name", "symbolic", "show-toplevel", "show-prefix", "show-cdup", "git-dir", "absolute-git-dir", "git-common-dir", "is-inside-work-tree", "is-inside-git-dir", "is-bare-repository", "all", "branches", "tags", "remotes"}},
}

func (reader *reader) git(words []string) bool {
	if len(words) > 0 && words[0] == "--no-pager" {
		words = words[1:]
	}
	if len(words) == 0 {
		return false
	}
	tool, known := gits[words[0]]
	flags, rest, ok := tool.split(words[1:])
	if !known || !ok {
		return false
	}
	for _, each := range rest {
		// The name of a commit is looked at as a file would be, which is no less
		// strict. After a colon comes the file in it.
		if strings.HasPrefix(each, ":") {
			return false
		}
		if _, file, inCommit := strings.Cut(each, ":"); inCommit && reader.hidden(file) {
			return false
		}
		if _, ok := reader.place(each); !ok {
			return false
		}
	}
	shows := words[0] == "show" || words[0] == "diff" || words[0] == "log" && with("-p", "-u", "-m", "--patch", "-U", "--unified", "-W", "--word-diff", "--function-context")(flags)
	return !shows || !reader.gitHolds()
}

var goTools = map[string]tool{
	"version": {single: true, long: []string{"m", "v"}},
	"list":    {single: true, long: []string{"m", "json=", "f:", "deps", "test", "e", "find", "versions"}},
	"env":     {single: true, long: []string{"json", "changed"}},
}

var goVariable = regexp.MustCompile(`^[A-Z][A-Z0-9_]*$`)

func (reader *reader) goes(words []string) bool {
	if len(words) == 0 {
		return false
	}
	tool, known := goTools[words[0]]
	_, rest, ok := tool.split(words[1:])
	return known && ok && !slices.ContainsFunc(rest, func(each string) bool {
		if words[0] == "env" {
			return !goVariable.MatchString(each)
		}
		_, ok := reader.place(each)
		return !ok
	})
}

// finds are the words of what find is to look for: how many follow each.
var finds = map[string]int{
	"(": 0, ")": 0, "!": 0, "-not": 0, "-a": 0, "-and": 0, "-o": 0, "-or": 0, "-print": 0, "-print0": 0, "-prune": 0, "-empty": 0, "-ls": 0, "-quit": 0, "-true": 0, "-false": 0, "-readable": 0, "-executable": 0, "-writable": 0, "-xdev": 0, "-mount": 0, "-depth": 0,
	"-name": 1, "-iname": 1, "-path": 1, "-ipath": 1, "-wholename": 1, "-regex": 1, "-iregex": 1, "-regextype": 1, "-type": 1, "-maxdepth": 1, "-mindepth": 1, "-size": 1, "-mtime": 1, "-mmin": 1, "-atime": 1, "-amin": 1, "-ctime": 1, "-cmin": 1, "-user": 1, "-group": 1, "-perm": 1, "-links": 1, "-printf": 1,
	"-newer": 1,
}

func (reader *reader) find(words []string) bool {
	index := 0
	for ; index < len(words) && !strings.HasPrefix(words[index], "-") && words[index] != "(" && words[index] != "!"; index++ {
		if _, ok := reader.place(words[index]); !ok {
			return false
		}
	}
	for ; index < len(words); index++ {
		follows, known := finds[words[index]]
		if !known || index+follows >= len(words) {
			return false
		}
		if words[index] == "-newer" {
			if _, ok := reader.place(words[index+1]); !ok {
				return false
			}
		}
		index += follows
	}
	return true
}
