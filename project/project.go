// Package project keeps projects on disk: each a folder with one JSON file,
// written whole or not at all.
package project

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/wolfgarnet/pixframe/atomicfile"

	"github.com/wolfgarnet/norocks/build"
	"github.com/wolfgarnet/norocks/component"
	"github.com/wolfgarnet/norocks/guide"
	"github.com/wolfgarnet/norocks/kit"
	"github.com/wolfgarnet/norocks/material"
	"github.com/wolfgarnet/norocks/part"
	"github.com/wolfgarnet/norocks/question"
	"github.com/wolfgarnet/norocks/rail"
)

// version is the file's format. A file of a later one is refused, as saving
// it would lose what this app doesn't know.
const version = 47

const fileName = "project.json"

// ErrNewer is a project saved by a later version of the app.
var ErrNewer = errors.New("saved by a newer version of the app")

// Project is one application being specified.
type Project struct {
	Version int    `json:"version"`
	ID      string `json:"id"`
	// Title names it; Named says the user gave the title, so a reply
	// doesn't change it.
	Title       string `json:"title"`
	Named       bool   `json:"named,omitempty"`
	Description string `json:"description"`
	// Sent is the description as the agent last answered it.
	Sent string `json:"sent,omitempty"`
	// Begun says a first reply has come. Before it there can be parts too,
	// sent over from answers to questions.
	Begun bool `json:"begun,omitempty"`
	// Meaning is what the agent takes the application to be, in a few words,
	// and Agreed says the user agrees that it is.
	Meaning string       `json:"meaning,omitempty"`
	Agreed  bool         `json:"agreed,omitempty"`
	Created time.Time    `json:"created"`
	Changed time.Time    `json:"changed"`
	Parts   []*part.Part `json:"parts"`
	// LastPart is the number of the last ID a part was given.
	LastPart int `json:"last_part,omitempty"`
	// Unsent are the parts changed since the last round.
	Unsent []string `json:"unsent,omitempty"`
	// Folder is where the agent may read the application's files; "" for
	// nowhere.
	Folder string `json:"folder,omitempty"`
	// Materials go with everything the agent is asked.
	Materials []material.Material `json:"materials,omitempty"`
	// NoPicking says no documents are to be picked for a question.
	NoPicking bool `json:"no_picking,omitempty"`
	// Written is the spec as last written to the application's folder.
	Written Written `json:"written,omitzero"`
	// Builds are the iterations built or being built, and Mode how much the
	// agent does in one without asking, "" for its asking for everything.
	Builds []*build.Build `json:"builds,omitempty"`
	Mode   string         `json:"mode,omitempty"`
	// Agent is how the agent is run for this project, over the app's
	// settings.
	Agent Agent `json:"agent,omitzero"`
	// Answers are what was asked outside the spec, the oldest first.
	Answers []*question.Answer `json:"answers,omitempty"`
	// Guides are the specs told to the user, a card at a time.
	Guides []*guide.Guide `json:"guides,omitempty"`
	// Components are what the application is made of; nil while they weren't looked for.
	Components *component.Map `json:"components,omitempty"`
	// Looked is what the agent looked at for the spec, by its part.
	Looked map[string]material.Looks `json:"looked,omitempty"`
	// HideBeside keeps the list of what the agent goes by out of sight.
	HideBeside bool `json:"hide_beside,omitempty"`
	// Rails are its guard rails, and RailsWritten those as last written to the
	// application's folder.
	Rails        rail.Set `json:"rails,omitzero"`
	RailsWritten Written  `json:"rails_written,omitzero"`
	// Kits are what can be made in it without new code.
	Kits kit.Set `json:"kits,omitzero"`
	// Conclusions are those of conversations not used or dropped yet, by
	// what they are about.
	Conclusions map[string]string `json:"conclusions,omitempty"`
}

// Agent is what a project says of the agent. What is "" is as the app's
// settings have it.
type Agent struct {
	// Account is the folder of the account it is signed in with.
	Account string `json:"account,omitempty"`
	// Program is the agent's program, a path or a name.
	Program string `json:"program,omitempty"`
	Model   string `json:"model,omitempty"`
	Effort  string `json:"effort,omitempty"`
	// Own has the user's skills and CLAUDE.md used in answers and plans too,
	// not only in the work.
	Own bool `json:"own,omitempty"`
	// AskAll has commands that only read asked about too.
	AskAll bool `json:"ask_all,omitempty"`
}

// Written is a spec in the application's folder.
type Written struct {
	// Path is where, from the folder; Sum tells the text, "" while it isn't
	// written; Open is how many parts were left open.
	Path string    `json:"path"`
	Sum  string    `json:"sum,omitempty"`
	Open int       `json:"open,omitempty"`
	When time.Time `json:"when,omitzero"`
}

// Untitled is a project with no title yet.
const Untitled = "Untitled project"

// Name is what the user calls the project: the name they gave it, or else
// its folder's. A spec's title says what was asked for once, so it names the
// project only while there is no folder.
func (project *Project) Name() string {
	if project.Folder == "" || project.Named && project.Title != "" {
		return project.SpecTitle()
	}
	return filepath.Base(project.Folder)
}

// SpecTitle is what the spec is called: its title, or what there is of a
// description.
func (project *Project) SpecTitle() string {
	if project.Title != "" {
		return project.Title
	}
	line, _, _ := strings.Cut(strings.TrimSpace(project.Description), "\n")
	if line = strings.TrimSpace(line); line == "" {
		return Untitled
	}
	if letters := []rune(line); len(letters) > 48 {
		return strings.TrimSpace(string(letters[:47])) + "…"
	}
	return line
}

// Empty says there is nothing in it to keep.
func (project *Project) Empty() bool {
	return project.Title == "" && strings.TrimSpace(project.Description) == "" && len(project.Parts) == 0 &&
		len(project.Answers) == 0 && project.Folder == "" && project.Rails.IsZero() && project.Kits.IsZero()
}

// Store is the folder the projects are in.
type Store struct{ Folder string }

// DefaultStore is the user's own: $XDG_DATA_HOME, else ~/.local/share.
func DefaultStore(app string) (Store, error) {
	data := os.Getenv("XDG_DATA_HOME")
	if !filepath.IsAbs(data) {
		home, err := os.UserHomeDir()
		if err != nil {
			return Store{}, fmt.Errorf("finding the projects' folder: %w", err)
		}
		data = filepath.Join(home, ".local", "share")
	}
	return Store{Folder: filepath.Join(data, app, "projects")}, nil
}

// New is a project not saved yet, its ID from the time it was made.
func (store Store) New(now time.Time) *Project {
	id := now.UTC().Format("20060102-150405")
	for count := 2; ; count++ {
		if _, err := os.Stat(store.Path(id)); err != nil {
			break
		}
		id = fmt.Sprintf("%s-%d", now.UTC().Format("20060102-150405"), count)
	}
	return &Project{Version: version, ID: id, Created: now, Changed: now}
}

// Path is a project's folder.
func (store Store) Path(id string) string { return filepath.Join(store.Folder, id) }

// Encode is the project as its file has it.
func (project *Project) Encode() ([]byte, error) {
	data, err := json.MarshalIndent(project, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("writing the project %q: %w", project.Name(), err)
	}
	return append(data, '\n'), nil
}

// Write puts an encoded project on disk, the user's alone to read: it says
// what they are planning.
func (store Store) Write(id string, data []byte) error {
	if err := os.MkdirAll(store.Path(id), 0o700); err != nil {
		return fmt.Errorf("making the project's folder: %w", err)
	}
	if err := atomicfile.Write(filepath.Join(store.Path(id), fileName), data, 0o600); err != nil {
		return fmt.Errorf("saving the project: %w", err)
	}
	return nil
}

// Load reads a project.
func (store Store) Load(id string) (*Project, error) {
	data, err := os.ReadFile(filepath.Join(store.Path(id), fileName))
	if err != nil {
		return nil, fmt.Errorf("opening the project %s: %w", id, err)
	}
	loaded := &Project{}
	if err := json.Unmarshal(data, loaded); err != nil {
		return nil, fmt.Errorf("reading the project %s: %w", id, err)
	}
	if loaded.Version > version {
		return nil, fmt.Errorf("the project %s: %w", id, ErrNewer)
	}
	loaded.Parts = slices.DeleteFunc(loaded.Parts, func(each *part.Part) bool { return each == nil })
	loaded.Builds = slices.DeleteFunc(loaded.Builds, func(each *build.Build) bool { return each == nil })
	for _, each := range loaded.Builds {
		each.Open = slices.DeleteFunc(each.Open, func(open *build.Open) bool { return open == nil || len(open.Answers) >= len(open.List) })
	}
	loaded.Answers = slices.DeleteFunc(loaded.Answers, func(each *question.Answer) bool { return each == nil || len(each.Turns) == 0 })
	if loaded.Version < 3 {
		// Until then, parts came only with a reply.
		loaded.Begun = len(loaded.Parts) > 0
	}
	// The folder's name is where it is saved again.
	loaded.ID, loaded.Version = id, version
	return loaded, nil
}

// List is every project that can be read, the last changed first, and what
// was wrong with the others.
func (store Store) List() ([]*Project, error) {
	entries, err := os.ReadDir(store.Folder)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("listing the projects: %w", err)
	}
	var projects []*Project
	var problems []error
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		loaded, err := store.Load(entry.Name())
		switch {
		case errors.Is(err, fs.ErrNotExist):
			// A folder with no project in it.
		case err != nil:
			problems = append(problems, err)
		default:
			projects = append(projects, loaded)
		}
	}
	slices.SortFunc(projects, func(first *Project, second *Project) int {
		return cmp.Or(second.Changed.Compare(first.Changed), cmp.Compare(second.ID, first.ID))
	})
	return projects, errors.Join(problems...)
}
