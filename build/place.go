package build

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
)

// copies is where copies are in a repository: where Claude Code keeps its own.
var copies = filepath.Join(".claude", "worktrees")

// manifests are the files that say what code is built from, which can be named
// by where it lies.
var manifests = []string{
	"go.mod", "go.work", "package.json", "tsconfig*.json", "Cargo.toml", "pyproject.toml", "requirements*.txt", "CMakeLists.txt",
	"*.csproj", "*.sln", "settings.gradle*", "build.gradle*", "Makefile", "*compose*.yml", "*compose*.yaml", "pubspec.yaml",
	"Package.swift", "Gemfile", "composer.json",
}

// upward is a path that begins by going up.
var upward = regexp.MustCompile(`(?:\.\./)+[^\s"'` + "`" + `,;:)\]}<>]*`)

// placeFor is where a copy with a name goes: in the repository, or beside it when
// what is committed there is built from something that lies next to it.
func placeFor(top string, name string) string {
	if hasNeighbours(top) {
		return filepath.Join(filepath.Dir(top), filepath.Base(top)+"-"+name)
	}
	return filepath.Join(top, copies, name)
}

// hasNeighbours says a file of the last commit names something there is outside
// the repository, by the way to it.
func hasNeighbours(top string) bool {
	arguments := []string{"grep", "-I", "-z", "--full-name", "-F", "-e", "../", "HEAD", "--"}
	for _, each := range manifests {
		arguments = append(arguments, ":(glob)**/"+each)
	}
	found, err := git(top, arguments...)
	if err != nil {
		return false // it ends so when nothing is found
	}
	for line := range strings.Lines(found) {
		file, text, _ := strings.Cut(strings.TrimPrefix(line, "HEAD:"), "\x00")
		if text = strings.TrimSpace(text); strings.HasPrefix(text, "//") || strings.HasPrefix(text, "#") {
			continue
		}
		for _, each := range upward.FindAllString(text, -1) {
			outside := path.Join(path.Dir(file), each)
			if outside != ".." && !strings.HasPrefix(outside, "../") {
				continue
			}
			if _, err := os.Stat(filepath.Join(top, filepath.FromSlash(outside))); err == nil {
				return true
			}
		}
	}
	return false
}

// hide has git leave the copies in a repository out of what it tells of, in a
// file of its own that is no part of the application.
func hide(top string, tree string) error {
	inside, err := filepath.Rel(top, tree)
	if err != nil || !filepath.IsLocal(inside) {
		return nil // beside it: git doesn't look there
	}
	if _, err := git(top, "check-ignore", "--quiet", "--", filepath.ToSlash(inside)); err == nil {
		return nil
	}
	name, err := git(top, "rev-parse", "--git-path", "info/exclude")
	if err != nil {
		return err
	}
	if name = strings.TrimSuffix(name, "\n"); !filepath.IsAbs(name) {
		name = filepath.Join(top, name)
	}
	if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
		return fmt.Errorf("making the folder of %s: %w", name, err)
	}
	file, err := os.OpenFile(name, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return fmt.Errorf("opening %s: %w", name, err)
	}
	// The line before may not have ended.
	_, err = file.WriteString("\n/" + filepath.ToSlash(copies) + "/\n")
	if closed := file.Close(); err == nil {
		err = closed
	}
	if err != nil {
		return fmt.Errorf("writing %s: %w", name, err)
	}
	return nil
}

// tidy takes away the folder the copies were in once it is empty.
func tidy(tree string) {
	folder := filepath.Dir(tree)
	if strings.HasSuffix(folder, string(filepath.Separator)+copies) && os.Remove(folder) == nil {
		_ = os.Remove(filepath.Dir(folder)) // it stays when there is more in it
	}
}
