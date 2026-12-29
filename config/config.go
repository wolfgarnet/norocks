// Package config is the app's settings: a JSON file the user writes, read
// when the app starts.
package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/wolfgarnet/productmanager/agent"
)

// AppName names the app's folders.
const AppName = "productmanager"

// Settings are the user's.
type Settings struct {
	Agent AgentSettings `json:"agent"`
}

// AgentSettings say which agent is asked, and how it is run.
type AgentSettings struct {
	// Command is the agent's program, "claude" when left out.
	Command []string `json:"command"`
	// Model is the model asked for; the agent's default when left out.
	Model string `json:"model"`
	// Effort is how much the agent is to think; its default when left out.
	Effort string `json:"effort,omitempty"`
	// Environment are variables set for the agent, as CLAUDE_CONFIG_DIR,
	// which picks the account it is signed in with.
	Environment map[string]string `json:"environment"`
}

// Defaults are the settings with no file.
func Defaults() Settings {
	return Settings{Agent: AgentSettings{Command: []string{"claude"}}}
}

// Run is how the agent is run.
func (settings AgentSettings) Run() agent.Settings {
	return agent.Settings{Command: settings.Command, Model: settings.Model, Effort: settings.Effort, Environment: settings.Environment}
}

// Path is where the settings file is.
func Path() (string, error) {
	folder, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("finding the settings' folder: %w", err)
	}
	return filepath.Join(folder, AppName, "settings.json"), nil
}

// Load reads the settings file; the defaults when there is none, and, with
// the error, when it can't be read.
func Load(path string) (Settings, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return Defaults(), nil
	}
	if err != nil {
		return Defaults(), fmt.Errorf("reading the settings: %w", err)
	}
	settings := Defaults()
	decoder := json.NewDecoder(bytes.NewReader(data))
	// A name misspelt would otherwise be a setting quietly not followed.
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&settings); err != nil {
		return Defaults(), fmt.Errorf("reading %s: %w", path, err)
	}
	if len(settings.Agent.Command) == 0 {
		settings.Agent.Command = Defaults().Agent.Command
	}
	return settings, nil
}
