package agent

import (
	"slices"
	"strings"
)

// Running is what an agent says it runs with. What it doesn't have, or
// doesn't say, is "", and is then left out of what is shown: another agent
// may have none of it.
type Running struct {
	// Model is the model's full name.
	Model string
	// Effort is how much it thinks before it acts.
	Effort string
}

// Models are the names Claude Code knows without a version, and Efforts the
// levels it has, the least first.
var (
	Models  = []string{"fable", "opus", "sonnet", "haiku"}
	Efforts = []string{"low", "medium", "high", "xhigh", "max"}
)

// ModelName is a model's name as one says it: "claude-opus-5-6" is Opus 5.6.
// One that isn't built so stays as it is.
func ModelName(model string) string {
	pieces := strings.Split(strings.TrimPrefix(model, "claude-"), "-")
	if !slices.Contains(Models, pieces[0]) {
		return model
	}
	name := strings.ToUpper(pieces[0][:1]) + pieces[0][1:]
	if last := len(pieces) - 1; last > 0 && len(pieces[last]) == len("20261229") {
		pieces = pieces[:last] // the day it is from
	}
	if len(pieces) == 1 {
		return name
	}
	return name + " " + strings.Join(pieces[1:], ".")
}
