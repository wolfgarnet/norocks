# No Rocks

A calm desktop app on top of [Claude Code](https://claude.com/claude-code), for
steering an AI agent through building an application without living in a terminal.

**The agent proposes, you decide.** What it would otherwise have chosen silently is
shown as a decision, with its alternatives. Nothing is built before you agree to it.

- **Ask in your own words**, about your code or for something to be done.
- **Answers in parts:** questions, decisions and risks are cards. Settle, discuss
  or change each one by itself.
- **See the plan** before the work starts, as a list or as a picture.
- **Follow the work:** what the agent does, what it changed, and what it asks.
- **Keep it when it is right:** commit, merge and push only when you press for it.
- **For what is large,** a spec, built one iteration at a time.

It is young, and has only been tried on Linux.

## Getting started

You need Go 1.26 or newer, git, Claude Code installed and signed in, and
[what Ebitengine needs](https://ebitengine.org/en/documents/install.html) on your
system.

```bash
git clone https://github.com/wolfgarnet/norocks.git
cd norocks
GOWORK=off go build
./norocks
```

`./norocks -demo` shows made-up replies: no agent is asked, and nothing is saved.

`go install` with the address doesn't work, as `go.mod` replaces a module.

## Good to know

- Requests go through your own Claude Code, and count towards its usage.
- Projects are kept on your computer, in `~/.local/share/norocks` on Linux.
- Until you start a piece of work, the agent can only read, and only in the folder
  you connected.

## More

- [How it works, and what is planned](docs/norocks/spec.md)
- [How the code is laid out](CLAUDE.md)

Built on [pixframe](https://github.com/wolfgarnet/pixframe). The font is
[Inter](lettering/OFL.txt), under the SIL Open Font License.
