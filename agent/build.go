package agent

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"time"
)

// Mode is how much the agent does without asking: its own modes, under the
// names it has for them.
type Mode struct {
	ID   string
	Name string
	Says string
}

// Manual is the mode that asks for everything.
const Manual = "manual"

// AcceptEdits is the mode that changes files without asking.
const AcceptEdits = "acceptEdits"

// Modes are those there are to choose from. The one that skips every check
// is left out.
var Modes = []Mode{
	{Manual, "Manual", "Asks before it changes a file or runs a command."},
	{AcceptEdits, "Accept edits", "Changes files without asking, and asks for the rest."},
	{"auto", "Auto", "Works without asking for each step: Claude Code judges what is safe, and refuses or asks for the rest."},
}

// Work is a turn of building: what is said, and where it is done. The
// agent's own settings apply, the user's and the folder's, as in a terminal.
type Work struct {
	Folder string
	Mode   string
	// Session names the conversation; Resume goes on with one begun before.
	Session string
	Resume  bool
	// Rules are added to what the agent goes by.
	Rules string
	Said  string
	// Limits are what it is held back from, whatever its mode.
	Limits Limits
	// Reads says a command only reads: it is then allowed without asking, in the
	// modes that ask. With nil all is asked.
	Reads func(command string) bool
}

// Step is something the agent reports as it builds: one of its fields.
type Step struct {
	// Says is something it says.
	Says string
	// Did is something it sets out to do, and Ended how that went.
	Did   *Action
	Ended *Outcome
	// Asks waits for a yes or a no, and Wonders for answers.
	Asks *Permission
	// Passed is the ID of an action allowed as it only reads.
	Passed  string
	Wonders *Questions
	// Withdrawn is the ID of something asked that no longer waits.
	Withdrawn string
	// Mode is the mode it is in now, and Refused why it can't be in the
	// one asked for.
	Mode    string
	Refused string
	// Runs is what it runs with.
	Runs *Running
	// Done says the turn is over; Err why it failed.
	Done bool
	Err  error
}

// Action is a tool used: in short, and all of it.
type Action struct {
	ID     string
	Short  string
	Detail string
	// Ran is the command, for one that runs one.
	Ran string
	// Skill is the skill it takes up; "" for none.
	Skill string
	// Look is the file or the search it is about; nil for none.
	Look *Look
}

// Outcome is how an action went.
type Outcome struct {
	ID     string
	Failed bool
	Text   string
}

// Permission is an action the agent may not do without a yes.
type Permission struct {
	ID string
	Action
	// Lasting says what a yes for the rest of the session would cover, a
	// line each; none when there is no such yes to give.
	Lasting []string
	// Edits says the mode that accepts edits would have allowed it.
	Edits bool
	// Limited says one of the limits it was given has it ask.
	Limited bool

	// plain says it is a command with no more to it, asked about for no other
	// reason than that it may not be run without a yes.
	plain   bool
	input   json.RawMessage
	updates []json.RawMessage
}

// Questions are what the agent asks the user, answered together.
type Questions struct {
	ID   string
	List []Question

	input json.RawMessage
}

// Question is one of them.
type Question struct {
	Text    string   `json:"question"`
	Several bool     `json:"multiSelect"`
	Options []Option `json:"options"`
}

// Option is an answer it suggests.
type Option struct {
	Label string `json:"label"`
	Says  string `json:"description"`
}

// Session is the agent at work on a turn.
type Session struct {
	// Steps are what it reports, closed when its program is gone.
	Steps <-chan Step
	lines chan any
	ctx   context.Context
	stop  context.CancelFunc
}

// lineRoom is how much can wait to be written to the agent.
const lineRoom = 64

// endWait is how long the agent gets to leave by itself after a turn.
const endWait = 5 * time.Second

func (settings Settings) workArguments(work Work) []string {
	arguments := append(slices.Clone(settings.Command),
		"-p", "--input-format", "stream-json", "--output-format", "stream-json", "--verbose",
		"--permission-prompt-tool", "stdio", "--permission-mode", work.Mode,
		"--append-system-prompt", work.Rules,
	)
	if work.Resume {
		arguments = append(arguments, "--resume", work.Session)
	} else {
		arguments = append(arguments, "--session-id", work.Session)
	}
	if settings.Model != "" {
		arguments = append(arguments, "--model", settings.Model)
	}
	if settings.Effort != "" {
		arguments = append(arguments, "--effort", settings.Effort)
	}
	return arguments
}

// Begin sets the agent to work.
func Begin(settings Settings, work Work) (*Session, error) {
	if len(settings.Command) == 0 {
		return nil, fmt.Errorf("%w: no command is set", ErrNotFound)
	}
	if !slices.ContainsFunc(Modes, func(each Mode) bool { return each.ID == work.Mode }) {
		return nil, fmt.Errorf("no such mode: %q", work.Mode)
	}
	ctx, stop := context.WithCancel(context.Background())
	arguments := settings.workArguments(work)
	command := exec.CommandContext(ctx, arguments[0], arguments[1:]...)
	command.Dir, command.Env = work.Folder, settings.environment()
	if work.Reads != nil {
		// Each command begins in the folder, so what it names can be found.
		command.Env = append(command.Env, "CLAUDE_BASH_MAINTAIN_PROJECT_WORKING_DIR=1")
	}
	ownProcessGroup(command)
	var stderr bytes.Buffer
	command.Stderr = &stderr
	fail := func(err error) (*Session, error) {
		stop()
		if errors.Is(err, exec.ErrNotFound) {
			return nil, fmt.Errorf("%w: %s", ErrNotFound, arguments[0])
		}
		return nil, fmt.Errorf("starting the agent: %w", err)
	}
	stdin, err := command.StdinPipe()
	if err != nil {
		return fail(err)
	}
	stdout, err := command.StdoutPipe()
	if err != nil {
		return fail(err)
	}
	if err := command.Start(); err != nil {
		return fail(err)
	}

	steps := make(chan Step, lineRoom)
	session := &Session{Steps: steps, lines: make(chan any, lineRoom), ctx: ctx, stop: stop}
	over := make(chan struct{})
	go func() {
		// Apart from the window: a pipe that is full makes who writes wait.
		defer stdin.Close()
		encoder := json.NewEncoder(stdin)
		for {
			select {
			case line := <-session.lines:
				if encoder.Encode(line) != nil {
					return
				}
			case <-over:
				return
			case <-ctx.Done():
				return
			}
		}
	}()
	session.control("begin", map[string]any{"subtype": "initialize"})
	limits := work.Limits.rules(work.Folder)
	if !limits.none() {
		// Not in its arguments, which others can see, nor in a file, which the
		// agent could change.
		session.control(limitsRequest, map[string]any{"subtype": "apply_flag_settings", "settings": map[string]any{"permissions": limits}})
	}
	// The answer holds all of its settings: only what it applies is read.
	session.control(settingsRequest, map[string]any{"subtype": "get_settings"})
	said := map[string]any{"type": "user", "message": map[string]any{"role": "user", "content": work.Said}}
	if limits.none() {
		session.lines <- said
	}

	go func() {
		defer close(steps)
		defer stop()
		ended := false
		scanner := bufio.NewScanner(stdout)
		scanner.Buffer(nil, 64<<20)
		mode, held := work.Mode, !limits.none()
		var late atomic.Bool
		waits := time.AfterFunc(limitsWait, func() {
			late.Store(true)
			stop()
		})
		defer waits.Stop()
		if !held {
			waits.Stop()
		}
		for scanner.Scan() {
			told := readStep(scanner.Bytes())
			if held {
				// Nothing is said to it before it has its limits.
				switch answered, err := limitsAnswered(scanner.Bytes(), limits); {
				case err != nil:
					told = []Step{{Err: err}}
				case answered && waits.Stop():
					held = false
					session.send(said)
				}
			}
			for _, step := range told {
				if step.Mode != "" {
					mode = step.Mode
				}
				if asked := step.Asks; asked != nil && asked.plain && (mode == Manual || mode == AcceptEdits) && work.Reads != nil && work.Reads(asked.Ran) {
					session.Allow(asked, false)
					step = Step{Passed: asked.Action.ID}
				}
				if (step.Done || step.Err != nil) && !ended {
					ended = true
					close(over)
					// It leaves once nothing more can be said to it.
					time.AfterFunc(endWait, stop)
				}
				select {
				case steps <- step:
				case <-ctx.Done():
				}
			}
		}
		readErr := scanner.Err()
		stop() // reading is over: whatever still runs is of no use
		waitErr := command.Wait()
		if ended {
			return
		}
		if late.Load() {
			select {
			case steps <- Step{Err: fmt.Errorf("%w: it doesn't answer", ErrLimits)}:
			default: // no one reads any more
			}
			return
		}
		reason := lastLines(stderr.String(), 3)
		if reason == "" && readErr != nil {
			reason = readErr.Error()
		}
		if reason == "" && waitErr != nil {
			reason = waitErr.Error()
		}
		select {
		case steps <- Step{Err: fmt.Errorf("the agent stopped: %s", reason)}:
		default: // no one reads any more
		}
	}()
	return session, nil
}

func (session *Session) send(line any) {
	select {
	case session.lines <- line:
	case <-session.ctx.Done():
	default:
		// A full queue is an agent that reads nothing: it is as good as gone.
		session.stop()
	}
}

func (session *Session) control(id string, request map[string]any) {
	session.send(map[string]any{"type": "control_request", "request_id": id, "request": request})
}

func (session *Session) reply(id string, response map[string]any) {
	session.send(map[string]any{"type": "control_response", "response": map[string]any{"subtype": "success", "request_id": id, "response": response}})
}

// Allow says yes, once or for the rest of the session.
func (session *Session) Allow(asked *Permission, lasting bool) {
	response := map[string]any{"behavior": "allow", "updatedInput": asked.input}
	if lasting {
		response["updatedPermissions"] = asked.updates
	}
	session.reply(asked.ID, response)
}

// Refuse says no, and why.
func (session *Session) Refuse(asked *Permission, why string) {
	if why = strings.TrimSpace(why); why == "" {
		why = "The product manager said no. Find another way that keeps to the plan, or ask."
	} else {
		why = "The product manager said no: " + why
	}
	session.reply(asked.ID, map[string]any{"behavior": "deny", "message": why})
}

// Answer gives the answers, one a question, in order.
func (session *Session) Answer(asked *Questions, answers []string) {
	input, given := map[string]any{}, map[string]string{}
	for index, each := range asked.List {
		given[each.Text] = answers[index]
	}
	if json.Unmarshal(asked.input, &input) != nil {
		input = map[string]any{}
	}
	input["answers"] = given
	session.reply(asked.ID, map[string]any{"behavior": "allow", "updatedInput": input})
}

// modeRequest names the request to change mode, to know its reply by.
const modeRequest = "mode"

// settingsRequest names the request for what it runs with.
const settingsRequest = "settings"

// SetMode asks the agent to go on in another mode. A step says when it has.
func (session *Session) SetMode(mode string) {
	session.control(modeRequest, map[string]any{"subtype": "set_permission_mode", "mode": mode})
}

// Stop ends it at once. What it did stays.
func (session *Session) Stop() { session.stop() }

// questionTool is the tool the agent asks the user with.
const questionTool = "AskUserQuestion"

// readStep reads a line of what the agent writes. What isn't known is left
// out: its programs come to say more over time.
func readStep(line []byte) []Step {
	var message struct {
		Type      string   `json:"type"`
		Subtype   string   `json:"subtype"`
		IsError   bool     `json:"is_error"`
		Result    string   `json:"result"`
		Errors    []string `json:"errors"`
		Mode      string   `json:"permissionMode"`
		Parent    string   `json:"parent_tool_use_id"`
		RequestID string   `json:"request_id"`
		Request   struct {
			Subtype     string            `json:"subtype"`
			Tool        string            `json:"tool_name"`
			Input       json.RawMessage   `json:"input"`
			ToolID      string            `json:"tool_use_id"`
			Suggestions []json.RawMessage `json:"permission_suggestions"`
			Reason      string            `json:"decision_reason_type"`
			From        string            `json:"decision_reason_rule_source"`
		} `json:"request"`
		Response struct {
			Subtype   string `json:"subtype"`
			RequestID string `json:"request_id"`
			Error     string `json:"error"`
			Response  struct {
				Applied struct {
					Model  string `json:"model"`
					Effort string `json:"effort"`
				} `json:"applied"`
			} `json:"response"`
		} `json:"response"`
		Message struct {
			Content json.RawMessage `json:"content"`
		} `json:"message"`
	}
	if json.Unmarshal(line, &message) != nil {
		return nil
	}
	switch message.Type {
	case "system":
		if message.Mode != "" {
			return []Step{{Mode: modeOf(message.Mode)}}
		}
	case "control_response":
		if message.Response.RequestID == modeRequest && message.Response.Subtype == "error" {
			return []Step{{Refused: message.Response.Error}}
		}
		if applied := message.Response.Response.Applied; message.Response.RequestID == settingsRequest && applied.Model != "" {
			return []Step{{Runs: &Running{Model: applied.Model, Effort: applied.Effort}}}
		}
	case "control_cancel_request":
		return []Step{{Withdrawn: message.RequestID}}
	case "control_request":
		request := message.Request
		if request.Subtype != "can_use_tool" {
			return nil
		}
		if request.Tool == questionTool {
			asked := &Questions{ID: message.RequestID, input: request.Input}
			var input struct {
				Questions []Question `json:"questions"`
			}
			if json.Unmarshal(request.Input, &input) == nil && len(input.Questions) > 0 {
				asked.List = input.Questions
				return []Step{{Wonders: asked}}
			}
		}
		asked := permission(message.RequestID, request.ToolID, request.Tool, request.Input, request.Suggestions)
		asked.Limited = request.Reason == "rule" && request.From == "flagSettings"
		asked.plain = request.Tool == "Bash" && (request.Reason == "" || request.Reason == "other") && plainCommand(request.Input)
		return []Step{{Asks: asked}}
	case "assistant", "user":
		return blocks(message.Message.Content, message.Parent == "")
	case "result":
		if message.IsError || message.Subtype != "success" {
			reason := message.Result
			if reason == "" {
				reason = strings.Join(message.Errors, "; ")
			}
			if reason == "" {
				reason = strings.ReplaceAll(message.Subtype, "_", " ")
			}
			return []Step{{Err: fmt.Errorf("the agent failed: %s", reason)}}
		}
		return []Step{{Done: true}}
	}
	return nil
}

// plainCommand says a command is asked for with nothing that changes how it is run.
func plainCommand(input json.RawMessage) bool {
	var given map[string]json.RawMessage
	if json.Unmarshal(input, &given) != nil {
		return false
	}
	for name := range given {
		if !slices.Contains([]string{"command", "description", "timeout"}, name) {
			return false
		}
	}
	return true
}

// modeOf is a mode by the name to ask for it by.
func modeOf(told string) string {
	if told == "default" {
		return Manual
	}
	return told
}

// blocks are the steps in a message. What a helper of the agent says is for
// the agent, so only what it does is told.
func blocks(content json.RawMessage, own bool) []Step {
	var read []struct {
		Type    string          `json:"type"`
		Text    string          `json:"text"`
		ID      string          `json:"id"`
		Name    string          `json:"name"`
		Input   json.RawMessage `json:"input"`
		UseID   string          `json:"tool_use_id"`
		IsError bool            `json:"is_error"`
		Content json.RawMessage `json:"content"`
	}
	if json.Unmarshal(content, &read) != nil {
		return nil
	}
	var steps []Step
	for _, block := range read {
		switch {
		case block.Type == "text" && own && strings.TrimSpace(block.Text) != "":
			steps = append(steps, Step{Says: strings.TrimSpace(block.Text)})
		case block.Type == "tool_use" && block.Name != questionTool:
			made := describe(block.Name, block.Input)
			made.ID, made.Look = block.ID, lookOf(block.Name, block.Input)
			steps = append(steps, Step{Did: &made})
		case block.Type == "tool_result":
			steps = append(steps, Step{Ended: &Outcome{ID: block.UseID, Failed: block.IsError, Text: plain(block.Content)}})
		}
	}
	return steps
}

// plain is a tool's result as text.
func plain(content json.RawMessage) string {
	var text string
	if json.Unmarshal(content, &text) == nil {
		return text
	}
	var parts []struct {
		Text string `json:"text"`
	}
	if json.Unmarshal(content, &parts) != nil {
		return ""
	}
	var lines []string
	for _, each := range parts {
		if each.Text != "" {
			lines = append(lines, each.Text)
		}
	}
	return strings.Join(lines, "\n")
}

// describe says what a tool is used for, in plain words.
func describe(tool string, input json.RawMessage) Action {
	var read struct {
		Command     string `json:"command"`
		Description string `json:"description"`
		File        string `json:"file_path"`
		Notebook    string `json:"notebook_path"`
		Content     string `json:"content"`
		Old         string `json:"old_string"`
		New         string `json:"new_string"`
		Pattern     string `json:"pattern"`
		URL         string `json:"url"`
		Query       string `json:"query"`
		Skill       string `json:"skill"`
		Args        string `json:"args"`
	}
	// A field of another shape leaves the rest: all of it shows below.
	_ = json.Unmarshal(input, &read)
	switch tool {
	case "Bash", "PowerShell":
		short, _, more := strings.Cut(read.Command, "\n")
		if more {
			short += " …"
		}
		detail := read.Command
		if read.Description != "" {
			detail += "\n\n" + read.Description
		}
		return Action{Short: "Run: " + short, Detail: detail, Ran: read.Command}
	case "Write":
		return Action{Short: "Write " + filepath.Base(read.File), Detail: read.File + "\n\n" + marked("+ ", read.Content)}
	case "Edit":
		return Action{Short: "Change " + filepath.Base(read.File), Detail: read.File + "\n\n" + marked("- ", read.Old) + marked("+ ", read.New)}
	case "Read":
		return Action{Short: "Read " + filepath.Base(read.File), Detail: read.File}
	case "Grep", "Glob":
		return Action{Short: "Search for " + read.Pattern, Detail: read.Pattern}
	case "Skill":
		if read.Skill != "" {
			return Action{Short: "Use the skill " + read.Skill, Detail: strings.TrimSpace(read.Skill + "\n\n" + read.Args), Skill: read.Skill}
		}
	case "WebFetch":
		return Action{Short: "Open " + read.URL, Detail: read.URL}
	case "WebSearch":
		return Action{Short: "Search the web for " + read.Query, Detail: read.Query}
	}
	var out bytes.Buffer
	if json.Indent(&out, input, "", "  ") != nil {
		out.Reset()
		out.Write(input)
	}
	return Action{Short: tool, Detail: out.String()}
}

// marked is a text with a mark before each line, as a change is written.
func marked(mark string, text string) string {
	if text == "" {
		return ""
	}
	return mark + strings.ReplaceAll(strings.TrimSuffix(text, "\n"), "\n", "\n"+mark) + "\n"
}

// permission reads what is asked, and what a lasting yes would cover: all
// the agent suggests but a change of mode, and for this session only.
func permission(id string, toolID string, tool string, input json.RawMessage, suggestions []json.RawMessage) *Permission {
	asked := &Permission{ID: id, Action: describe(tool, input), input: input}
	asked.Action.ID, asked.Look = toolID, lookOf(tool, input)
	for _, each := range suggestions {
		var update map[string]any
		var read struct {
			Type  string `json:"type"`
			Mode  string `json:"mode"`
			Rules []struct {
				Tool string `json:"toolName"`
				Rule string `json:"ruleContent"`
			} `json:"rules"`
			Directories []string `json:"directories"`
		}
		if json.Unmarshal(each, &update) != nil || json.Unmarshal(each, &read) != nil {
			continue
		}
		switch read.Type {
		case "setMode":
			asked.Edits = asked.Edits || read.Mode == AcceptEdits
			continue
		case "addRules":
			for _, rule := range read.Rules {
				if rule.Rule == "" {
					asked.Lasting = append(asked.Lasting, "Everything done with "+rule.Tool)
				} else {
					asked.Lasting = append(asked.Lasting, rule.Tool+": "+rule.Rule)
				}
			}
		case "addDirectories":
			for _, folder := range read.Directories {
				asked.Lasting = append(asked.Lasting, "Files in "+folder)
			}
		default:
			continue // not known, so it can't be told what it allows
		}
		update["destination"] = "session"
		if data, err := json.Marshal(update); err == nil {
			asked.updates = append(asked.updates, data)
		}
	}
	if len(asked.updates) == 0 {
		asked.Lasting = nil
	}
	return asked
}
