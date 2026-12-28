package agent

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// accountVariable names the folder Claude Code keeps an account in: who is
// signed in, their settings, and the conversations. Unset, it is the usual
// one.
const accountVariable = "CLAUDE_CONFIG_DIR"

// statusWait is how long the agent gets to say who is signed in.
const statusWait = 20 * time.Second

// usualAccount is the folder used when none is named.
func usualAccount() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".claude")
}

// Folder is the folder of the account these settings use.
func (settings Settings) Folder() string {
	folder := ""
	for _, each := range settings.environment() {
		if value, found := strings.CutPrefix(each, accountVariable+"="); found {
			folder = value // the last one counts
		}
	}
	if folder == "" {
		return usualAccount()
	}
	return filepath.Clean(folder)
}

// Accounts are the folders in the user's home that look like accounts: the
// usual one, and those named after it.
func Accounts() []string {
	usual := usualAccount()
	found, err := filepath.Glob(usual + "*")
	if usual == "" || err != nil {
		return nil
	}
	found = slices.DeleteFunc(found, func(folder string) bool {
		if folder != usual && !strings.HasPrefix(folder, usual+"-") {
			return true
		}
		return !slices.ContainsFunc([]string{".credentials.json", ".claude.json", "settings.json"}, func(name string) bool {
			_, err := os.Stat(filepath.Join(folder, name))
			return err == nil
		})
	})
	slices.Sort(found)
	return found
}

// SignIn is the command that signs in to these settings' account, for a
// terminal.
func (settings Settings) SignIn() string {
	program := "claude"
	if len(settings.Command) > 0 {
		program = strings.Join(quotedAll(settings.Command), " ")
	}
	if folder := settings.Folder(); folder != usualAccount() {
		return accountVariable + "=" + shellQuoted(folder) + " " + program + " auth login"
	}
	return "env -u " + accountVariable + " " + program + " auth login"
}

func quotedAll(words []string) []string {
	var quoted []string
	for _, each := range words {
		quoted = append(quoted, shellQuoted(each))
	}
	return quoted
}

func shellQuoted(text string) string {
	plain := func(letter rune) bool {
		return letter >= 'a' && letter <= 'z' || letter >= 'A' && letter <= 'Z' || letter >= '0' && letter <= '9' || strings.ContainsRune("/._-", letter)
	}
	if text != "" && strings.IndexFunc(text, func(letter rune) bool { return !plain(letter) }) < 0 {
		return text
	}
	return "'" + strings.ReplaceAll(text, "'", `'\''`) + "'"
}

// Status is what the agent's program says of itself and its account.
type Status struct {
	Version  string
	SignedIn bool
	Email    string
	Plan     string
	// Method is how it is signed in, when it isn't with a Claude account.
	Method string
}

// Ask finds the program's version and who is signed in.
func (settings Settings) Ask(ctx context.Context) (Status, error) {
	ctx, cancel := context.WithTimeout(ctx, statusWait)
	defer cancel()
	version, err := settings.output(ctx, "--version")
	if err != nil {
		return Status{}, err
	}
	first, _, _ := strings.Cut(strings.TrimSpace(version), "\n")
	status := Status{Version: first}
	said, err := settings.output(ctx, "auth", "status", "--json")
	var read struct {
		SignedIn *bool  `json:"loggedIn"`
		Method   string `json:"authMethod"`
		Email    string `json:"email"`
		Plan     string `json:"subscriptionType"`
	}
	// Signed out, it says so and ends with a failure.
	if json.Unmarshal([]byte(said), &read) != nil || read.SignedIn == nil {
		if err == nil {
			err = errors.New("the program doesn't say who is signed in")
		}
		return status, err
	}
	status.SignedIn, status.Email, status.Plan = *read.SignedIn, read.Email, read.Plan
	if read.Method != "claude.ai" && read.Method != "none" {
		status.Method = read.Method
	}
	return status, nil
}

// output runs the program for something short.
func (settings Settings) output(ctx context.Context, arguments ...string) (string, error) {
	if len(settings.Command) == 0 {
		return "", fmt.Errorf("%w: no command is set", ErrNotFound)
	}
	command := exec.CommandContext(ctx, settings.Command[0], append(slices.Clone(settings.Command[1:]), arguments...)...)
	command.Env = settings.environment()
	// Nothing in the folder the app was started in is to count.
	command.Dir = os.TempDir()
	ownProcessGroup(command)
	command.WaitDelay = time.Second
	var stdout, stderr bytes.Buffer
	command.Stdout, command.Stderr = &stdout, &stderr
	err := command.Run()
	switch {
	case err == nil:
		return stdout.String(), nil
	case errors.Is(err, exec.ErrNotFound) || errors.Is(err, os.ErrNotExist):
		return "", fmt.Errorf("%w: %s", ErrNotFound, settings.Command[0])
	case ctx.Err() != nil:
		return "", fmt.Errorf("%s didn't answer: %w", settings.Command[0], ctx.Err())
	}
	if tail := lastLines(stderr.String(), 2); tail != "" {
		return stdout.String(), fmt.Errorf("%s: %w: %s", settings.Command[0], err, tail)
	}
	return stdout.String(), fmt.Errorf("%s: %w", settings.Command[0], err)
}
