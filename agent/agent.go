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
	"path"
	"path/filepath"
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
	// Effort is how much it is to think, of Efforts; "" is its own default.
	Effort string
	// Environment are variables set for the agent. A value may start with
	// ~/ and name other variables as $NAME.
	Environment map[string]string
	// Account is the folder of the account to use, over what the variables
	// say; "" goes by them.
	Account string
}

// Request is one thing asked. It stands alone: no session is kept, as the
// project, not the agent, remembers.
type Request struct {
	System string
	Prompt string
	// Schema is the JSON Schema the reply must fit.
	Schema string
	// Folder is where the agent may read and search files, and nowhere
	// else; "" leaves it without tools.
	Folder string
	// Skills are the user's it may use; none keeps all of theirs out.
	Skills []Skill
}

// Event is something the agent reported. The last one of a run has Done or
// Err; a cancelled run ends with neither.
type Event struct {
	// Partial is more of the reply's JSON, as it is written.
	Partial string
	// Activity says what the agent is doing, as reading a file.
	Activity string
	// Looked is what it has looked at, once it got to see it.
	Looked *Look
	// Model is the model it runs with, told once as it begins.
	Model string
	// Done says the reply is whole: Reply is its JSON, or Text what came
	// instead when it didn't fit the schema.
	Done  bool
	Reply json.RawMessage
	Text  string
	Err   error
}

// Look is a file the agent opened or changed, as it names it, what it
// searched for, or a skill it used.
type Look struct {
	Path    string
	Search  string
	Changed bool
	// Skill is one of the user's it took up.
	Skill string
}

// lookOf is what a tool looks at; nil for one that looks at nothing named.
func lookOf(tool string, input json.RawMessage) *Look {
	var read struct {
		File     string `json:"file_path"`
		Notebook string `json:"notebook_path"`
		Pattern  string `json:"pattern"`
		Skill    string `json:"skill"`
	}
	if json.Unmarshal(input, &read) != nil {
		return nil
	}
	if read.File == "" {
		read.File = read.Notebook
	}
	switch tool {
	case "Skill":
		if read.Skill != "" {
			return &Look{Skill: skillName(read.Skill)}
		}
	case "Read":
		if read.File != "" {
			return &Look{Path: read.File}
		}
	case "Write", "Edit", "MultiEdit", "NotebookEdit":
		if read.File != "" {
			return &Look{Path: read.File, Changed: true}
		}
	case "Grep", "Glob":
		if read.Pattern != "" {
			return &Look{Search: read.Pattern}
		}
	}
	return nil
}

// ErrNotFound is an agent whose program isn't there.
var ErrNotFound = errors.New("the agent's program was not found")

// ErrLimits is an agent that can't be held to the limits given.
var ErrLimits = errors.New("the agent could not be given its limits")

// unread are the files kept from the agent in a folder it may read: they
// tend to hold secrets, and what it reads is sent to its provider.
var unread = []string{".env", ".env.*", "*.pem", "*.key", "id_rsa*", "id_ed25519*"}

// Unread says a file is kept from the agent, by its name.
func Unread(name string) bool {
	return slices.ContainsFunc(unread, func(pattern string) bool {
		matches, err := path.Match(pattern, strings.ToLower(path.Base(name)))
		return err == nil && matches
	})
}

// arguments are the command line for a request. The agent loads none of the
// user's hooks, plugins or instructions, and has no tools, or with a folder
// only those that read, which --restricted keeps inside it. It may use the
// skills carried in a folder, "" for none, which safe mode would leave out:
// --restricted still does so with everything else of the user's.
func (settings Settings) arguments(request Request, carried string) []string {
	tools, usual := "", "--safe-mode"
	if request.Folder != "" {
		tools = "Read,Grep,Glob"
	}
	if carried != "" {
		tools, usual = strings.TrimPrefix(tools+",Skill", ","), "--restricted"
	}
	arguments := append(slices.Clone(settings.Command),
		"-p", usual, "--strict-mcp-config",
		"--no-session-persistence",
		"--output-format", "stream-json", "--verbose", "--include-partial-messages",
		"--system-prompt", request.System,
		"--json-schema", request.Schema,
	)
	if request.Folder == "" {
		arguments = append(arguments, "--tools", tools)
	} else {
		if usual != "--restricted" {
			arguments = append(arguments, "--restricted")
		}
		arguments = append(arguments, "--tools", tools, "--disallowedTools")
		for _, pattern := range unread {
			arguments = append(arguments, "Read(**/"+pattern+")")
		}
	}
	if carried != "" {
		arguments = append(arguments, skillArguments(request, carried)...)
	}
	if settings.Model != "" {
		arguments = append(arguments, "--model", settings.Model)
	}
	if settings.Effort != "" {
		arguments = append(arguments, "--effort", settings.Effort)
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
	if settings.Account == "" {
		return environment
	}
	environment = slices.DeleteFunc(environment, func(each string) bool { return strings.HasPrefix(each, accountVariable+"=") })
	if filepath.Clean(settings.Account) == usualAccount() {
		// Named, it isn't the same to Claude Code: part of what belongs to
		// the usual account lies outside its folder.
		return environment
	}
	return append(environment, accountVariable+"="+settings.Account)
}

// Run asks the agent, started in the request's folder, or in directory when
// it has none, and reports on the channel,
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
	carried := ""
	if len(request.Skills) > 0 {
		folder, remove, err := carry(request.Skills)
		if err != nil {
			return Event{Err: err}
		}
		defer remove()
		carried = folder
	}
	arguments := settings.arguments(request, carried)
	command := exec.CommandContext(running, arguments[0], arguments[1:]...)
	command.Dir = directory
	if request.Folder != "" {
		command.Dir = request.Folder
	}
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
	lines := &reader{}
	scanner := bufio.NewScanner(stdout)
	scanner.Buffer(make([]byte, 64<<10), maxLine)
	for scanner.Scan() {
		event, ends := lines.read(scanner.Bytes())
		for _, each := range lines.looked {
			send(Event{Looked: each})
		}
		lines.looked = nil
		switch {
		case ends:
			last = &event
		case event.Partial != "" || event.Activity != "" || event.Model != "":
			send(event)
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

// replyTool is the tool Claude Code gives the reply with.
const replyTool = "StructuredOutput"

// reader reads Claude Code's stream-json, line by line.
type reader struct {
	// other says a tool other than the reply's is being written, whose
	// input is no part of the reply.
	other bool
	// looks are those whose result hasn't come, by the tool's use, and looked
	// those that went well since they were last taken.
	looks  map[string]*Look
	looked []*Look
}

// follow notes what is looked at in a message, and how it went.
func (reader *reader) follow(content json.RawMessage) {
	var blocks []struct {
		Type   string          `json:"type"`
		ID     string          `json:"id"`
		Name   string          `json:"name"`
		Input  json.RawMessage `json:"input"`
		UseID  string          `json:"tool_use_id"`
		Failed bool            `json:"is_error"`
	}
	if json.Unmarshal(content, &blocks) != nil {
		return
	}
	for _, block := range blocks {
		switch block.Type {
		case "tool_use":
			if look := lookOf(block.Name, block.Input); look != nil {
				if reader.looks == nil {
					reader.looks = map[string]*Look{}
				}
				reader.looks[block.ID] = look
			}
		case "tool_result":
			if look := reader.looks[block.UseID]; look != nil && !block.Failed {
				reader.looked = append(reader.looked, look)
			}
			delete(reader.looks, block.UseID)
		}
	}
}

// read is what a line says: more of the reply, what the agent does, or the
// result, which ends the run. Other lines are an empty event.
func (reader *reader) read(line []byte) (event Event, ends bool) {
	var message struct {
		Type    string `json:"type"`
		Subtype string `json:"subtype"`
		IsError bool   `json:"is_error"`
		Result  string `json:"result"`
		Model   string `json:"model"`
		// Errors say what went wrong, for a result with no text.
		Errors     []string        `json:"errors"`
		Structured json.RawMessage `json:"structured_output"`
		Event      struct {
			Type  string `json:"type"`
			Block struct {
				Name string `json:"name"`
			} `json:"content_block"`
			Delta struct {
				Type    string `json:"type"`
				Partial string `json:"partial_json"`
			} `json:"delta"`
		} `json:"event"`
		Message struct {
			Content json.RawMessage `json:"content"`
		} `json:"message"`
	}
	if json.Unmarshal(line, &message) != nil {
		return Event{}, false
	}
	switch message.Type {
	case "system":
		return Event{Model: message.Model}, false
	case "stream_event":
		if message.Event.Type == "content_block_start" {
			reader.other = message.Event.Block.Name != "" && message.Event.Block.Name != replyTool
		}
		if message.Event.Delta.Type == "input_json_delta" && !reader.other {
			return Event{Partial: message.Event.Delta.Partial}, false
		}
	case "user":
		reader.follow(message.Message.Content)
	case "assistant":
		reader.follow(message.Message.Content)
		return Event{Activity: activity(message.Message.Content)}, false
	case "result":
		if message.IsError || message.Subtype != "success" {
			reason := message.Result
			if reason == "" {
				reason = strings.Join(message.Errors, "; ")
			}
			if reason == "" {
				reason = strings.ReplaceAll(message.Subtype, "_", " ")
			}
			return Event{Err: fmt.Errorf("the agent failed: %s", reason)}, true
		}
		done := Event{Done: true, Text: message.Result}
		if len(message.Structured) > 0 && string(message.Structured) != "null" {
			done.Reply = message.Structured
		}
		return done, true
	}
	return Event{}, false
}

// activity says what the tools in a message do: "Reading main.go".
func activity(content json.RawMessage) string {
	var blocks []struct {
		Type  string `json:"type"`
		Name  string `json:"name"`
		Input struct {
			File    string `json:"file_path"`
			Pattern string `json:"pattern"`
			Skill   string `json:"skill"`
		} `json:"input"`
	}
	if json.Unmarshal(content, &blocks) != nil {
		return ""
	}
	said := ""
	for _, block := range blocks {
		switch {
		case block.Type != "tool_use":
		case block.Input.Skill != "":
			said = "Using the skill " + skillName(block.Input.Skill)
		case block.Input.File != "":
			said = "Reading " + filepath.Base(block.Input.File)
		case block.Input.Pattern != "":
			said = "Searching for " + block.Input.Pattern
			if letters := []rune(said); len(letters) > 60 {
				said = string(letters[:59]) + "…"
			}
		}
	}
	return said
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
