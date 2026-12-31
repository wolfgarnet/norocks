package reads

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func secret(name string) bool {
	return strings.HasPrefix(filepath.Base(name), ".env") || strings.HasSuffix(name, ".pem")
}

// place is a folder in git, with one beside it that isn't to be read.
func place(t *testing.T) string {
	t.Helper()
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("CDPATH", "")
	t.Setenv("RIPGREP_CONFIG_PATH", "")
	top := t.TempDir()
	folder := filepath.Join(top, "work")
	for _, each := range []string{"work/sub/deep", "work/keys", "beside"} {
		require.NoError(t, os.MkdirAll(filepath.Join(top, each), 0o700))
	}
	for _, each := range []string{"work/main.go", "work/a b.txt", "work/sub/one.go", "work/sub/deep/two.go", "work/keys/site.pem", "beside/other.txt"} {
		require.NoError(t, os.WriteFile(filepath.Join(top, each), []byte("text\n"), 0o600))
	}
	require.NoError(t, os.Symlink("../beside", filepath.Join(folder, "out")))
	require.NoError(t, os.Symlink("keys/site.pem", filepath.Join(folder, "innocent")))
	require.NoError(t, os.Symlink("sub/deep", filepath.Join(folder, "near")))
	run(t, folder, "init", "-q")
	run(t, folder, "add", "main.go", "sub")
	run(t, folder, "-c", "user.name=T", "-c", "user.email=t@example.com", "commit", "-q", "-m", "First")
	return folder
}

func run(t *testing.T, folder string, arguments ...string) {
	t.Helper()
	output, err := exec.Command("git", append([]string{"-C", folder}, arguments...)...).CombinedOutput()
	require.NoError(t, err, string(output))
}

func TestWhatOnlyReads(t *testing.T) {
	folder := place(t)
	for _, command := range []string{
		"pwd", "cd sub", "cd sub && cat one.go", "cd " + folder + "/sub; cat ../main.go", "ls", "ls -la sub", "tree -L 2",
		"cat main.go sub/one.go", "cat 'a b.txt'", `cat a\ b.txt`, "cat -n " + folder + "/main.go", "head -20 main.go", "tail -n 5 main.go", "wc -l *.go", "wc -l sub/*.go", "cut -d: -f1 main.go", "uniq -c main.go",
		"diff -u main.go sub/one.go", "diff -r sub sub/deep", "file main.go", "stat -c %s main.go", "cat not-there.go", "cat near/two.go", "cat near/../../main.go",
		"grep -n 'a|b' main.go", "grep -rn --include='*.go' text sub", "grep -e /etc main.go", "rg -n 'func (.*)' sub", "rg --files sub", "cat main.go | grep text | sort -u | uniq -c | head -3",
		"find . -name '*.go' -not -path './sub/*' -type f", `find . \( -name a -o -name b \) -prune`, "sort -k2,2n -t, main.go",
		"sed -n '1,20p' main.go", "sed -n 5p main.go", `sed -n -E '/^func/,/^\/x/p;$p' main.go`, "sed -n '/a/,+3p' main.go",
		"git status", "git status --short", "git log --oneline -5", "git log -p -- main.go", "git show HEAD:main.go", "git show --stat HEAD", "git diff HEAD~0..HEAD", "git --no-pager diff --stat", "git blame -L 1,1 main.go", "git ls-files", "git rev-parse --abbrev-ref HEAD",
		"go version", "go list ./...", "go list -m -json all", "go env GOPATH GOFLAGS", "gofmt -l .", "gofmt -d main.go",
		"cat main.go 2>/dev/null", "git status > /dev/null 2>&1", "cat main.go || cat sub/one.go", "cat main.go\ncat sub/one.go", "# What is there\nls",
	} {
		assert.True(t, Only(command, folder, secret), command)
	}
}

func TestWhatMayDoMore(t *testing.T) {
	folder := place(t)
	for _, command := range []string{
		"", " ", "rm main.go", "echo hi", "xargs rm", "./cat main.go", "/bin/cat main.go", `\cat main.go`, "'cat' main.go",
		// Written to, sent on, or run beside.
		"cat main.go > copy.go", "cat main.go >> copy.go", "cat main.go &> copy.go", "cat main.go 2> log", "cat main.go >&copy.go", "cat < main.go", "cat <<< text", "cat <<END\ntext\nEND", "cat main.go &", "cat main.go | tee copy.go", "cat main.go | sh", "ls && rm main.go", "ls; rm main.go", "ls || rm main.go", "ls\nrm main.go",
		// What is only known when it is run.
		"cat $HOME/x", "cat $(ls)", "cat `ls`", "cat \"$FILE\"", "cat <(ls)", "FOO=1 ls", "FOO=1", "cat ~/x", "cat {main,other}.go", "cat [a-m]ain.go", "cat **/*.go", "cat $'\\x2f'", "cat ?(main).go", "ls =cat", "(ls)", "{ ls; }", "! ls", "time ls", "for x in a; do ls; done", "if ls; then ls; fi", "ls() { rm x; }; ls", "cat 'main.go", "cat main.go\r", "eval ls", "command ls", "env ls",
		// Outside the folder.
		"cat /etc/passwd", "cat ../beside/other.txt", "cat sub/../../beside/other.txt", "cat out/other.txt", "ls out", "ls ..", "ls /", "cd ..", "cd", "cd -", "cd out", "cd out/..", "cd /", "find .. -name x", "find /", "ls ../*", "grep -r text ..", "cat " + folder + "x", "find . -newer /etc/passwd", "git diff -- ../beside", "diff main.go /etc/passwd", "wc -l out/*",
		// A cd that may not have been run.
		"ls && cd sub", "ls | cd sub", "cd sub | cat one.go", "cd nowhere; cat x", "cd main.go", "cd sub || cd keys", "ls; cd sub; cat ../main.go",
		// Files that tend to hold secrets.
		"cat keys/site.pem", "cat keys/*", "cat innocent", "head .env", "cat .env.local", "grep -r text .", "grep -r text", "rg text", "rg text keys", "diff -r sub keys", "git show HEAD:.env", "git show HEAD:keys/site.pem", "git log -p -- '*.pem'", "stat keys/site.pem",
		// Flags that write, run or go elsewhere.
		"rg --pre ./x text sub", "rg --pre=./x text sub", "rg -L text sub", "rg -z text sub", "rg --hostname-bin x text sub", "grep -R text sub", "grep -f keys/site.pem main.go", "grep",
		"find . -exec rm {} ;", "find . -execdir x", "find . -ok rm", "find . -delete", "find . -fprint x", "find . -fprintf x y", "find . -fls x", "find -L .", "find . -name", "find . -files0-from x",
		"sort -o main.go main.go", "sort -uo main.go main.go", "sort --output=x main.go", "sort --compress-program=x main.go", "sort -T /tmp main.go", "sort --files0-from=x", "uniq main.go copy.go", "tree -o x", "tree -l", "tail -f main.go", "file -C -m x", "file -f main.go", "file -z main.go", "wc --files0-from=x",
		"sed p main.go", "sed -n -i p main.go", "sed -ni p main.go", "sed -n 'w x' main.go", "sed -n '1w x' main.go", "sed -n '1p;w x' main.go", "sed -n '1e ls' main.go", "sed -n 's/a/b/p' main.go", "sed -n 's/a/b/e' main.go", "sed -n '/a/w x' main.go", "sed -n '/[/p;/]w x/p' main.go", "sed -n -f x main.go", "sed -n -e p main.go", "sed -n '1p\nw x' main.go", "sed -n '1r /etc/passwd' main.go", "sed -n 1p out/other.txt",
		"git", "git commit -m x", "git -c core.pager=x log", "git -C .. log", "git log --output=x", "git diff --output x", "git diff --ext-diff", "git show --textconv", "git diff --no-index a b", "git diff -O x", "git branch x", "git config x y", "git blame --contents out/other.txt main.go", "git grep x", "git stash", "git status :/", "git log --exec=x", "git log --outpu=x",
		"go build ./...", "go test ./...", "go run .", "go env -w A=b", "go env -u A", "go env A=b", "go list -toolexec x ./...", "go list -mod=mod ./...", "go list -export ./...", "go list -C .. ./...", "go list ../...", "go vet", "go", "gofmt -w main.go", "gofmt -l -w .", "gofmt main.go", "gofmt -cpuprofile x -l .", "gofmt -l -r 'a -> b' .",
		"ls " + strings.Repeat("a", longest),
	} {
		assert.False(t, Only(command, folder, secret), command)
	}
}

func TestAFileNamedAsAFlag(t *testing.T) {
	folder := place(t)
	require.NoError(t, os.WriteFile(filepath.Join(folder, "sub", "--pre=x"), nil, 0o600))
	assert.True(t, Only("cd sub && cat one.go", folder, secret))
	assert.False(t, Only("cd sub && rg text *", folder, secret), "the shell puts the name there")
}

func TestWhatGitHolds(t *testing.T) {
	folder := place(t)
	require.True(t, Only("git diff", folder, secret))
	run(t, folder, "add", "keys")
	assert.False(t, Only("git diff", folder, secret))
	run(t, folder, "-c", "user.name=T", "-c", "user.email=t@example.com", "commit", "-q", "-m", "Keys")
	run(t, folder, "rm", "-q", "--cached", "-r", "keys")
	run(t, folder, "-c", "user.name=T", "-c", "user.email=t@example.com", "commit", "-q", "-m", "No keys")
	assert.False(t, Only("git log -p", folder, secret), "it is there in what was")
	assert.False(t, Only("git show", folder, secret))
	assert.True(t, Only("git log --oneline", folder, secret))
	assert.True(t, Only("git status", folder, secret))
}

func TestTheProgramsSettingsOfItsOwn(t *testing.T) {
	folder := place(t)
	t.Setenv("RIPGREP_CONFIG_PATH", "x")
	assert.False(t, Only("rg text sub", folder, secret))
	t.Setenv("CDPATH", "/")
	assert.False(t, Only("cd sub", folder, secret))
	assert.True(t, Only("cd "+folder+"/sub", folder, secret))
	assert.False(t, Only("ls", filepath.Join(folder, "gone"), secret))
}
