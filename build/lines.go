package build

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// Spread is how many lines were changed in a folder.
type Spread struct {
	Folder string
	Lines  int
}

// Lines is how the changes are spread over the application's folders, the most
// first: lines added or taken away, by the first folder where their paths
// differ. "" is beside those folders. What is no text isn't counted.
func (build *Build) Lines(changes []Change) ([]Spread, error) {
	folder, commits := build.since()
	listed, err := git(folder, append(append([]string{"diff", "--no-ext-diff", "--no-textconv", "--no-renames", "--numstat", "-z", "--relative"}, commits...), "--", ".")...)
	if err != nil {
		return nil, fmt.Errorf("counting what changed: %w", err)
	}
	counted := map[string]int{}
	for each := range strings.SplitSeq(strings.TrimSuffix(listed, "\x00"), "\x00") {
		fields := strings.SplitN(each, "\t", 3)
		if len(fields) != 3 {
			continue
		}
		added, err := strconv.Atoi(fields[0])
		if err != nil {
			continue // "-", for what is no text
		}
		gone, err := strconv.Atoi(fields[1])
		if err != nil {
			continue
		}
		counted[fields[2]] = added + gone
	}
	for _, each := range changes {
		if _, known := counted[each.Path]; known || each.How != "new" {
			continue
		}
		// One git doesn't know yet.
		text, err := build.Diff(each)
		if err == nil && !slices.Contains(unshown, text) && !strings.HasPrefix(text, "diff ") {
			counted[each.Path] = strings.Count(text, "\n")
		}
	}
	return spread(counted), nil
}

func spread(counted map[string]int) []Spread {
	var shared []string
	first := true
	for path := range counted {
		folders := strings.Split(path, "/")
		folders = folders[:len(folders)-1]
		if first {
			shared, first = folders, false
			continue
		}
		same := 0
		for same < min(len(shared), len(folders)) && shared[same] == folders[same] {
			same++
		}
		shared = shared[:same]
	}
	lines := map[string]int{}
	for path, count := range counted {
		folders := strings.Split(path, "/")
		folders = folders[:len(folders)-1]
		name := ""
		if len(folders) > len(shared) {
			name = folders[len(shared)]
		}
		lines[name] += count
	}
	var made []Spread
	for folder, count := range lines {
		if count > 0 {
			made = append(made, Spread{Folder: folder, Lines: count})
		}
	}
	slices.SortFunc(made, func(one Spread, other Spread) int {
		if one.Lines != other.Lines {
			return other.Lines - one.Lines
		}
		return strings.Compare(one.Folder, other.Folder)
	})
	return made
}
