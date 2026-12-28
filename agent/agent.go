// Package agent runs an AI agent's command line for one request and reports
// what comes back. Claude Code is the one profile there is; the rest of the
// app knows only Request and Event, so others can follow.
package agent

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strings"
)

// maxLine is the longest line of output read: the last holds the whole
// reply.
const maxLine = 16 << 20

// Settings say how the agent is run.
type Settings struct {
	// Command is the program and any arguments before the app's own.
	Command []string
	// Model is the model asked for; "" is the agent's own default.
	Model string
	// Environment are variables set for the agent. A value may start with
	// ~/ and name other variables as $NAME.
	Environment map[string]string
}

// Request is one thing asked. It stands alone: no session is kept, as the
// project, not the agent, remembers.
type Request struct {
	System string
	Prompt string
	// Schema is the JSON Schema the reply must fit.
	Schema string
}

// Event is something the agent reported. The last one of a run has Done or
// Err; a cancelled run ends with neither.
type Event struct {
	// Partial is more of the reply's JSON, as it is written.
	Partial string
	// Done says the reply is whole: Reply is its JSON, or Text what came
	// instead when it didn't fit the schema.
	Done  bool
	Reply json.RawMessage
	Text  string
	Err   error
}

// ErrNotFound is an agent whose program isn't there.
var ErrNotFound = errors.New("the agent's program was not found")

// arguments are the command line for a request. The agent has no tools and
// loads none of the user's hooks, plugins or instructions: it is given all
// it may know in the prompt.
func (settings Settings) arguments(request Request) []string {
	arguments := append(slices.Clone(settings.Command),
		"-p", "--safe-mode", "--tools", "", "--strict-mcp-config",
		"--no-session-persistence",
		"--output-format", "stream-json", "--verbose", "--include-partial-messages",
		"--system-prompt", request.System,
		"--json-schema", request.Schema,
	)
	if settings.Model != "" {
		arguments = append(arguments, "--model", settings.Model)
	}
	return arguments
}

// environment is the app's own with the settings' variables over it.
func (settings Settings) environment() []string {
	environment := os.Environ()
	for name, value := range settings.Environment {
		value = os.ExpandEnv(value)
		if home, err := os.UserHomeDir(); err == nil && (value == "~" || strings.HasPrefix(value, "~/")) {
			value = home + value[1:]
		}
		environment = append(environment, name+"="+value)
	}
	return environment
}

// Run asks the agent, started in directory, and reports on the channel,
// closed when it is done. Cancelling ctx stops it.
func Run(ctx context.Context, settings Settings, directory string, request Request) <-chan Event {
	events := make(chan Event, 64)
	go func() {
		defer close(events)
		send := func(event Event) {
			select {
			case events <- event:
			case <-ctx.Done():
			}
		}
		last := run(ctx, settings, directory, request, send)
		if ctx.Err() == nil {
			send(last)
		}
	}()
	return events
}

// run is Run's work; its result is the last event.
func run(ctx context.Context, settings Settings, directory string, request Request, send func(Event)) Event {
	if len(settings.Command) == 0 {
		return Event{Err: fmt.Errorf("%w: no command is set", ErrNotFound)}
	}
	running, stop := context.WithCancel(ctx)
	defer stop()
	arguments := settings.arguments(request)
	command := exec.CommandContext(running, arguments[0], arguments[1:]...)
	command.Dir = directory
	command.Env = settings.environment()
	command.Stdin = strings.NewReader(request.Prompt)
	ownProcessGroup(command)
	var stderr bytes.Buffer
	command.Stderr = &stderr
	stdout, err := command.StdoutPipe()
	if err != nil {
		return Event{Err: fmt.Errorf("reading the agent's output: %w", err)}
	}
	if err := command.Start(); err != nil {
		if errors.Is(err, exec.ErrNotFound) {
			return Event{Err: fmt.Errorf("%w: %s", ErrNotFound, arguments[0])}
		}
		return Event{Err: fmt.Errorf("starting %s: %w", arguments[0], err)}
	}

	var last *Event
	scanner := bufio.NewScanner(stdout)
	scanner.Buffer(make([]byte, 64<<10), maxLine)
	for scanner.Scan() {
		partial, result := readLine(scanner.Bytes())
		if partial != "" {
			send(Event{Partial: partial})
		}
		if result != nil {
			last = result
		}
	}
	readErr := scanner.Err()
	if readErr != nil {
		// Unread, the agent would block writing and never end.
		stop()
	}
	waitErr := command.Wait()
	switch {
	case last != nil:
		return *last
	case readErr != nil:
		return Event{Err: fmt.Errorf("reading the agent's output: %w", readErr)}
	case waitErr != nil:
		if tail := lastLines(stderr.String(), 3); tail != "" {
			return Event{Err: fmt.Errorf("%s: %w: %s", arguments[0], waitErr, tail)}
		}
		return Event{Err: fmt.Errorf("%s: %w", arguments[0], waitErr)}
	}
	return Event{Err: errors.New("the agent ended without a reply")}
}

// readLine reads a line of Claude Code's stream-json: more of the reply, or
// the result, which ends the run. Other lines are neither.
func readLine(line []byte) (string, *Event) {
	var message struct {
		Type    string `json:"type"`
		Subtype string `json:"subtype"`
		IsError bool   `json:"is_error"`
		Result  string `json:"result"`
		// Errors say what went wrong, for a result with no text.
		Errors     []string        `json:"errors"`
		Structured json.RawMessage `json:"structured_output"`
		Event      struct {
			Type  string `json:"type"`
			Delta struct {
				Type    string `json:"type"`
				Partial string `json:"partial_json"`
			} `json:"delta"`
		} `json:"event"`
	}
	if json.Unmarshal(line, &message) != nil {
		return "", nil
	}
	switch message.Type {
	case "stream_event":
		if message.Event.Delta.Type == "input_json_delta" {
			return message.Event.Delta.Partial, nil
		}
	case "result":
		if message.IsError || message.Subtype != "success" {
			reason := message.Result
			if reason == "" {
				reason = strings.Join(message.Errors, "; ")
			}
			if reason == "" {
				reason = strings.ReplaceAll(message.Subtype, "_", " ")
			}
			return "", &Event{Err: fmt.Errorf("the agent failed: %s", reason)}
		}
		done := &Event{Done: true, Text: message.Result}
		if len(message.Structured) > 0 && string(message.Structured) != "null" {
			done.Reply = message.Structured
		}
		return "", done
	}
	return "", nil
}

// lastLines is the last count lines with text, joined.
func lastLines(text string, count int) string {
	var lines []string
	for line := range strings.Lines(text) {
		if line = strings.TrimSpace(line); line != "" {
			lines = append(lines, line)
		}
	}
	return strings.Join(lines[max(0, len(lines)-count):], " / ")
}
