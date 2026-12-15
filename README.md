# oo

Open things from the terminal with one argument.

```console
$ oo 'owner/repo#225'    # the issue or PR in your browser
$ oo '#225'              # the same, in the repository you are standing in
$ oo :3000               # the dev server you just started
$ oo src/app.ts:42       # that line, in your editor
$ oo .                   # this directory, in Finder
```

oo resolves the argument through an ordered list of rules. Each rule is a
regular expression and an action: open a URL, open a path, or run a command.
The built-in presets are rules too, same format and same power. Whatever oo
does, you can add in one `[[rule]]` in `~/.config/oo/config.toml`.

Resolution is predictable. First full-string match wins, in order: user rules
in file order, then presets. `oo rules trace <arg>` shows what each rule did.
`oo rules check` reports rules that can never win because an earlier rule
swallows their input.

## Where it sits

| Tool | What it is | Why not |
| --- | --- | --- |
| `open`, `xdg-open` | The system opener | Opens exactly what you typed. It has no idea that `#225` means an issue in this repository. |
| `gh browse` | GitHub CLI | Tied to GitHub and to `gh` being installed and logged in. Cannot open a file before the push, a directory, or `:3000`. |
| `git-open` | Git remote opener | Repository pages only. One more thing to remember for one more URL shape. |
| Shell aliases and functions | The twenty line version | Each one is a regex in a language you cannot inspect. They do not compose, and nothing tells you two of them overlap. |

oo is that pile of aliases made into one table with a name, a checker and a
tracer. It works offline, reads no tokens, and runs no network requests.

## Install

```sh
brew install 0froq/tap/oo
```

or with Go 1.24 or newer:

```sh
go install github.com/0froq/oo@latest
```

macOS is fully tested. Linux and Windows builds exist and are experimental:
Linux uses `xdg-open`, Windows uses `cmd /c start` and `explorer /select`.

## Shell setup

Arguments containing `#` need quoting in zsh (`oo 'owner/repo#225'`,
`oo '#225'`). Two zsh behaviours cause it, both in the shell before oo runs:

- With `EXTENDED_GLOB`, `#` is a pattern operator (`x#` is zero or more `x`),
  so an unquoted `owner/repo#225` fails with `no matches found`.
- In an interactive shell, `#` at the start of a word begins a comment, so
  `oo #225` becomes a bare `oo`.

Quoting works in every shell. To skip quoting the mid-word form in zsh, add
to `~/.zshrc`:

```zsh
eval "$(oo shell-init zsh)"
```

It expands to `alias oo='noglob oo'`, so the shell hands `owner/repo#225` to
oo untouched. A leading `#` is still a comment: write `oo 225` or quote it.
`noglob` also stops `oo src/*.ts` from expanding; quote globs in that case.
bash and fish need no setup; `oo shell-init bash` and `oo shell-init fish`
print nothing.

## Usage

```text
oo [flags] <arg>...
oo rules
oo rules check
oo rules trace <arg>
oo config
oo help
oo version
```

| Flag | Effect |
| --- | --- |
| `--print` | Print the resolved target to stdout and open nothing. Same as `--in print`. |
| `--in <handler>` | Force where it opens: `browser`, `editor`, `finder` or `print`. |
| `--gh` | Use only rules in the `github` group. |
| `--yes` | Run a command rule once without asking. |
| `--config <file>` | Use another rules file. |
| `--verbose` | Show on stderr why each rule matched or did not. |

`--print` makes oo scriptable. One line per argument on stdout, diagnostics
on stderr:

```console
$ oo --print #225 | pbcopy
https://github.com/owner/repo/issues/225
```

## Inputs

| Input | Opens |
| --- | --- |
| `src/app.ts:42` | Existing file at line 42, in the editor |
| `src/app.ts`, `.` | The file in the editor, the directory in Finder |
| `https://example.com/x` | The URL as is |
| `example.com` | `https://example.com` |
| `:3000` | `http://localhost:3000` |
| `#225`, `225` | Issue or PR 225 of the current repository |
| `owner/repo#225` | Issue or PR 225 of that repository |
| `owner/repo` | Repository home on github.com |
| `pr`, `branch`, `commit`, `repo` | Current branch PRs, tree, HEAD commit, repository home |

A path that exists always beats a URL shape, so a directory named `foo.com`
opens in Finder. `oo rules` lists the presets in their order.

## Rules

`~/.config/oo/config.toml` (or `$OO_CONFIG`, `$XDG_CONFIG_HOME/oo/config.toml`):

```toml
[[rule]]
name  = "linear"
match = '^([A-Z]+)-(\d+)$'
url   = "https://linear.app/team/issue/{1}-{2}"

[[rule]]
name  = "file-line"
match = '^(.+?):(\d+)(?::(\d+))?$'
when  = "path"
path  = "{1}"
line  = "{2}"
col   = "{3}"
handler = "editor"

[[rule]]
name = "log-today"
match = '^standup$'
when  = "git"
cmd  = ["git", "log", "--since", "midnight", "--oneline"]

[handlers]
browser = ""                     # empty = system default
editor  = "code -g {path}:{line}" # empty = $VISUAL, then $EDITOR
```

Placeholders: `{1}` to `{9}` captures, `{name}` named captures, and the
context: `{repo.host}`, `{repo.owner}`, `{repo.name}`, `{branch}`,
`{branch.encoded}`, `{cwd}`, `{arg}`. A placeholder with no value skips the
rule. `when` is `git`, `path`, `port` or `always`.

A command rule is an argv list, never a shell string. Positional placeholders
each stay one argv element, so captured text cannot become a second argument.
The first run of a command rule on a machine asks once and remembers in
`~/.local/state/oo/confirmed.json`; `--yes` allows a single run.

## Exit codes

| Code | Meaning |
| --- | --- |
| 0 | ok |
| 1 | usage or config error |
| 2 | no rule matched |
| 3 | handler failed |
| 4 | command rule not confirmed |
| 5 | `oo rules check` found shadowing |

## Docs

- [docs/design.md](docs/design.md)
