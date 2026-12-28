package codebase

import (
	"os/exec"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUses(t *testing.T) {
	folder := t.TempDir()
	files := map[string]string{
		"a_test.go": "package farm\n\nvar tested = Total(nil)\n",
		"farm.go":   "package farm\n\nfunc Total() int {\n\treturn Total2\n}\n\nvar Total2 = 1\n",
		"show.go":   "package farm\n\nfunc show() {\n\tprintln(Total())\n}\n",
		"notes.md":  "Total is good",
	}
	write(t, folder, files)
	listed, _, err := Files(folder)
	require.NoError(t, err)
	found := Uses(folder, listed, "Total", "farm.go", 3, 5)
	assert.Equal(t, 2, found.Count, "neither itself, nor Total2, nor a document")
	assert.Regexp(t, `(?s)show.go, line 4:.*println\(Total\(\)\).*a_test.go, line 3`, found.Text)
	assert.Zero(t, Uses(folder, listed, "Nothing", "farm.go", 3, 5))
}

func TestNamesToLookFor(t *testing.T) {
	for unit, name := range map[string]string{"func Total": "Total", "type Pull": "Pull", "": "", "x := 1": "", "func aVeryLongName…": "", "func go": ""} {
		assert.Equal(t, name, NameOf(unit), unit)
	}
}

func TestHistory(t *testing.T) {
	folder := t.TempDir()
	run := func(arguments ...string) {
		t.Helper()
		arguments = append([]string{"-C", folder, "-c", "user.name=Tester", "-c", "user.email=tester@example.com", "-c", "commit.gpgsign=false"}, arguments...)
		output, err := exec.Command("git", arguments...).CombinedOutput()
		require.NoError(t, err, string(output))
	}
	assert.Zero(t, History(folder, "a.go", 0, 0), "no repository")
	run("init", "-q")
	write(t, folder, map[string]string{"a.go": "one\ntwo\nthree\n"})
	run("add", ".")
	run("commit", "-q", "-m", "First")
	write(t, folder, map[string]string{"a.go": "one\n2\nthree\n"})
	run("commit", "-q", "-a", "-m", "Count in digits", "-m", "Farmers read them faster.\n\nCo-Authored-By: Someone <someone@example.com>")
	write(t, folder, map[string]string{"a.go": "new\none\n2\nthree\n"})

	found := History(folder, "a.go", 3, 3)
	assert.Equal(t, 1, found.Count, "the line as it is now, though it moved")
	assert.Contains(t, found.Text, "Farmers read them faster.")
	assert.NotContains(t, found.Text, "omeone", "who is left out")
	assert.NotContains(t, found.Text, "Tester")
	assert.Equal(t, 2, History(folder, "a.go", 0, 0).Count)
	assert.Zero(t, History(folder, "a.go", 1, 1), "not committed yet")
}
