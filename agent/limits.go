package agent

import (
	"encoding/json"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// Limits are the files, folders and commands that work is held back from: by
// asking first, or altogether.
type Limits struct {
	Ask   []string
	Never []string
}

// rules are limits as the agent's own rules for what it may do.
type rules struct {
	Ask  []string `json:"ask,omitempty"`
	Deny []string `json:"deny,omitempty"`
}

func (rules rules) none() bool { return len(rules.Ask) == 0 && len(rules.Deny) == 0 }

func (limits Limits) rules(folder string) rules {
	return rules{Ask: rulesFor(limits.Ask, folder), Deny: rulesFor(limits.Never, folder)}
}

func rulesFor(places []string, folder string) []string {
	roots := []string{filepath.ToSlash(folder)}
	if real, err := filepath.EvalSymlinks(folder); err == nil && real != folder {
		roots = append(roots, filepath.ToSlash(real))
	}
	var made []string
	add := func(rule string) {
		if !slices.Contains(made, rule) {
			made = append(made, rule)
		}
	}
	for _, place := range places {
		file, everything := placed(place)
		for _, root := range roots {
			// Two slashes begin a path from the top of the disk.
			add("Edit(/" + path.Join("/", literal(root), file) + ")")
		}
		if everything || !mayBeCommand(place, folder) {
			continue
		}
		add("Bash(" + place + ")")
		if !strings.HasSuffix(place, "*") {
			add("Bash(" + place + " *)")
		}
	}
	return made
}

// placed is a place as a pattern from the folder, as rail.Rail.Touched reads it: a
// name with no slash is one anywhere. True says it is all there is.
func placed(place string) (string, bool) {
	file := path.Clean(strings.ReplaceAll(place, `\`, "/"))
	file = strings.TrimSuffix(strings.TrimSuffix(file, "/**"), "/*")
	switch file {
	case ".", "/", "*", "**":
		return "**", true
	}
	if _, err := path.Match(file, ""); err != nil {
		file = literal(file)
	}
	if !strings.Contains(file, "/") {
		file = "**/" + file
	}
	return file, false
}

// mayBeCommand says a place could name a command. What is a file or folder there
// isn't taken for one, nor what begins with a star, which would be any command
// with those letters in it.
func mayBeCommand(place string, folder string) bool {
	if strings.HasPrefix(place, "*") || strings.HasSuffix(place, "/") {
		return false
	}
	_, err := os.Lstat(filepath.Join(folder, filepath.FromSlash(place)))
	return err != nil
}

// literal has the letters of a path stand for themselves in a pattern.
func literal(text string) string {
	return strings.NewReplacer(`\`, `\\`, "*", `\*`, "?", `\?`, "[", `\[`, "]", `\]`).Replace(text)
}

// limitsRequest names the request that gives the agent its limits.
const limitsRequest = "limits"

// limitsWait is how long the agent gets to say it has its limits.
var limitsWait = 30 * time.Second

// limitsAnswered reads a line for what the agent says of its limits: true once it
// says it runs with all of them. An error says it doesn't, and no work is to begin.
func limitsAnswered(line []byte, wanted rules) (bool, error) {
	var message struct {
		Type     string `json:"type"`
		Response struct {
			Subtype   string `json:"subtype"`
			RequestID string `json:"request_id"`
			Error     string `json:"error"`
			Response  struct {
				Effective struct {
					Permissions rules `json:"permissions"`
				} `json:"effective"`
			} `json:"response"`
		} `json:"response"`
	}
	answer := &message.Response
	if json.Unmarshal(line, &message) != nil || message.Type != "control_response" {
		return false, nil
	}
	if answer.RequestID != limitsRequest && answer.RequestID != settingsRequest {
		return false, nil
	}
	if answer.Subtype != "success" {
		return false, fmt.Errorf("%w: %s", ErrLimits, answer.Error)
	}
	if answer.RequestID == limitsRequest {
		return false, nil // what it runs with is told next
	}
	has := answer.Response.Effective.Permissions
	missing := func(there []string) func(string) bool {
		return func(rule string) bool { return !slices.Contains(there, rule) }
	}
	if slices.ContainsFunc(wanted.Ask, missing(has.Ask)) || slices.ContainsFunc(wanted.Deny, missing(has.Deny)) {
		return false, ErrLimits
	}
	return true, nil
}
