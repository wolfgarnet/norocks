package agent

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// Skill is a skill of the user's, or of the application's.
type Skill struct {
	Name string
	// Says is when it is for, in its own words.
	Says string
	// Folder is where it is, with all it needs.
	Folder string
}

const (
	// instructions is the file people write how to work with their code in.
	instructions = "CLAUDE.md"
	// carrier is what the skills are handed over in, and the first part of
	// their names there.
	carrier = "yours"
	// skillHead is how much of a skill is read to tell what it is for.
	skillHead = 16 << 10
)

// Instructions are the files that say how the user wants work done: the
// account's, then the application's, from the top of its repository down.
func (settings Settings) Instructions(folder string) []string {
	places := []string{filepath.Join(settings.Folder(), instructions)}
	for _, each := range within(folder) {
		places = append(places, filepath.Join(each, instructions), filepath.Join(each, ".claude", instructions), filepath.Join(each, "CLAUDE.local.md"))
	}
	var found []string
	for _, each := range places {
		if info, err := os.Stat(each); err == nil && info.Mode().IsRegular() && !slices.Contains(found, each) {
			found = append(found, each)
		}
	}
	return found
}

// Skills are those of the account, then the application's, by name. Those of
// plugins aren't among them.
func (settings Settings) Skills(folder string) []Skill {
	account := filepath.Join(settings.Folder(), "skills")
	places := []string{filepath.Join(account, "*"), filepath.Join(account, "synced", "*", "*")}
	for _, each := range within(folder) {
		places = append(places, filepath.Join(each, ".claude", "skills", "*"))
	}
	var found []Skill
	for _, place := range places {
		files, err := filepath.Glob(filepath.Join(place, "SKILL.md"))
		if err != nil {
			continue
		}
		for _, file := range files {
			made := Skill{Name: filepath.Base(filepath.Dir(file)), Folder: filepath.Dir(file)}
			if strings.HasPrefix(made.Name, ".") || slices.ContainsFunc(found, func(each Skill) bool { return each.Name == made.Name }) {
				continue
			}
			made.Says = saysFor(file)
			found = append(found, made)
		}
	}
	slices.SortFunc(found, func(one Skill, other Skill) int { return strings.Compare(one.Name, other.Name) })
	return found
}

// within is a folder and those over it up to the top of its repository, from
// the top; only itself where it is in none.
func within(folder string) []string {
	if folder == "" {
		return nil
	}
	var found []string
	for at := filepath.Clean(folder); ; at = filepath.Dir(at) {
		found = append([]string{at}, found...)
		if _, err := os.Stat(filepath.Join(at, ".git")); err == nil {
			return found
		}
		if filepath.Dir(at) == at {
			return []string{filepath.Clean(folder)}
		}
	}
}

// saysFor is a skill's description, from the lines its file begins with.
func saysFor(path string) string {
	file, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, skillHead))
	if err != nil {
		return ""
	}
	var said []string
	reads := false
	for index, line := range strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n") {
		switch text, begins := strings.CutPrefix(line, "description:"); {
		case index > 0 && line == "---", index == 0 && line != "---":
			return strings.Trim(strings.Join(said, " "), `"'`)
		case begins:
			reads = true
			if text = strings.TrimSpace(text); strings.Trim(text, "|>+-") != "" {
				said = append(said, text)
			}
		case reads && strings.HasPrefix(line, " "):
			said = append(said, strings.TrimSpace(line))
		default:
			reads = false
		}
	}
	return strings.Trim(strings.Join(said, " "), `"'`)
}

// carry makes a folder that hands over skills and nothing else that lies
// beside them, such as commands to run by themselves; remove takes it away.
func carry(skills []Skill) (folder string, remove func(), err error) {
	folder, err = os.MkdirTemp("", "productmanager-skills-")
	if err != nil {
		return "", nil, fmt.Errorf("handing over the skills: %w", err)
	}
	remove = func() { _ = os.RemoveAll(folder) } // of links: what they lead to stays
	fail := func(err error) (string, func(), error) {
		remove()
		return "", nil, fmt.Errorf("handing over the skills: %w", err)
	}
	for _, each := range []string{".claude-plugin", "skills"} {
		if err := os.Mkdir(filepath.Join(folder, each), 0o700); err != nil {
			return fail(err)
		}
	}
	if err := os.WriteFile(filepath.Join(folder, ".claude-plugin", "plugin.json"), []byte(`{"name":"`+carrier+`"}`), 0o600); err != nil {
		return fail(err)
	}
	for _, each := range skills {
		if err := os.Symlink(each.Folder, filepath.Join(folder, "skills", each.Name)); err != nil {
			return fail(err)
		}
	}
	return folder, remove, nil
}

// skillArguments let the agent use the skills carried in a folder, and read
// what is in them where it reads files at all. What they would have run on
// being opened isn't, and none brings in tools the agent isn't given.
func skillArguments(request Request, carried string) []string {
	arguments := []string{
		"--plugin-dir", carried, "--allowedTools", "Skill",
		"--settings", `{"disableSkillShellExecution":true,"disableAllHooks":true,"disableBundledSkills":true,"autoMemoryEnabled":false}`,
	}
	if request.Folder == "" {
		return arguments
	}
	arguments = append(arguments, "--add-dir")
	for _, each := range request.Skills {
		// Both what it is told the folder is, and what that leads to.
		arguments = append(arguments, filepath.Join(carried, "skills", each.Name))
		if real, err := filepath.EvalSymlinks(each.Folder); err == nil {
			arguments = append(arguments, real)
		}
	}
	return arguments
}

// skillName is a skill as the user knows it.
func skillName(name string) string { return strings.TrimPrefix(name, carrier+":") }
