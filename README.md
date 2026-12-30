# oo

Open things from the terminal with one argument.

```console
$ oo 'owner/repo#225'    # the issue or PR in your browser
$ oo '#225'              # the same, in the repository you are standing in
$ oo :3000               # the dev server you just started
$ oo :ghfs               # a localhost server in the ghfs repository
$ oo src/app.ts:42       # that line, in your editor
$ oo .                   # this directory, in Finder
```

oo resolves one argument through an ordered list of rules. Each rule is a
regular expression and an action: open a URL, open a path, run a command, or
resolve a local dev server. The built-in presets use the same format and the
same power as user rules. You can add anything in `~/.config/oo/config.toml`.

Resolution is predictable. The first full-string match wins, in this order:
user rules in file order, then presets. `oo rules trace <arg>` shows what each
rule tried. `oo rules check` reports rules that can never win because an
earlier rule swallows their input.

## Install

```sh
brew install 0froq/tap/oo
```

or with Go 1.24 or newer:

```sh
go install github.com/trimwork/oo@latest
```

macOS is fully tested. Linux and Windows builds exist and are experimental:
Linux uses `xdg-open`, Windows uses `cmd /c start` and `explorer /select`.

## Inputs

| Input | Opens |
| --- | --- |
| `src/app.ts:42` | Existing file at line 42 in the editor |
| `src/app.ts`, `.` | The file in the editor, the directory in Finder |
| `https://example.com/x` | The URL as is |
| `example.com` | `https://example.com` |
| `:3000` | `http://localhost:3000` |
| `:ghfs`, `:owner/repo`, `:worktree` | Localhost dev server matched through `lo` by repository, `owner/repo`, or worktree name |
| `:ghfs@worktree`, `:ghfs@branch`, `:owner/repo@branch` | Localhost dev server in that project matching a worktree or branch |
| `:.` | Localhost dev server in the current repository or worktree |
| `#225`, `225` | Issue or PR 225 of the current repository |
| `owner/repo#225` | Issue or PR 225 of that repository |
| `owner/repo` | Repository home on github.com |
| `pr`, `branch`, `commit`, `repo` | Current branch PRs, tree, HEAD commit, repository home |

A path that exists always beats a URL shape, so a directory named `foo.com`
opens in Finder.

### Localhost servers

`lo` is the data source for localhost servers. oo runs `lo --json` once and
matches targets the same way `lo open` does:

- repository name, for example `:ghfs`
- `owner/repo`, for example `:0froq/ghfs`
- worktree name, for example `:feat-responsive`
- project plus worktree or branch, for example `:ghfs@feat-responsive` or
  `:ghfs@main`
- `.` for the repository or worktree containing the current directory

`:ghfs` matches every server in that repository, including servers in linked
worktrees. Use `:ghfs@branch` or `:ghfs@worktree` to pick one checkout, or use
`:3000` to go straight by port. A worktree name and a branch name are different
things. `:ghfs@name` checks both.

One match opens its URL. Several matches prompt in a terminal. Under `--print`
or without a terminal they list on stderr and exit 2. Without `lo` on PATH the
localhost preset does not match.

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

It expands to `alias oo='noglob oo'`, so the shell hands `owner/repo#225` to oo
untouched. A leading `#` is still a comment. Write `oo 225` or quote it.
`noglob` also stops `oo src/*.ts` from expanding, so quote globs in that case.
bash and fish need no setup. `oo shell-init bash` and `oo shell-init fish`
print nothing.

## Usage

```text
oo [flags] <arg>...
oo rules
oo rules check
oo rules trace <arg>
oo config
oo shell-init <zsh|bash|fish>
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

`--print` makes oo scriptable. One line per argument goes to stdout and
diagnostics go to stderr:

```console
$ oo --print '#225' | pbcopy
https://github.com/owner/repo/issues/225
```

## Rules

Rules live in `~/.config/oo/config.toml`. `$OO_CONFIG` overrides the path, and
`$XDG_CONFIG_HOME/oo/config.toml` is used when `XDG_CONFIG_HOME` is set.

```toml
[[rule]]
name  = "linear"
match = '^([A-Z]+)-(\d+)$'
url   = "https://linear.app/team/issue/{1}-{2}"

[[rule]]
name    = "file-line"
match   = '^(.+?):(\d+)(?::(\d+))?$'
when    = "path"
path    = "{1}"
line    = "{2}"
col     = "{3}"
handler = "editor"

[[rule]]
name = "log-today"
match = '^standup$'
when  = "git"
cmd  = ["git", "log", "--since", "midnight", "--oneline"]

[[rule]]
name  = "api-server"
match = '^api:(.+)$'
local = "{1}"

[handlers]
browser = ""                      # empty = system default
editor  = "code -g {path}:{line}" # empty = $VISUAL, then $EDITOR
```

Each rule has one action: `url`, `path`, `cmd` or `local`.

| Field | Meaning |
| --- | --- |
| `name` | Lowercase rule name, unique in the file |
| `match` | RE2 regex, matched against the whole argument |
| `group` | Optional group used by flags such as `--gh` |
| `when` | `git`, `path`, `port` or `always` (default) |
| `url` | URL template |
| `path`, `line`, `col` | Path template and optional line and column |
| `cmd` | Command argv array |
| `local` | Local server target resolved through `lo` |
| `handler` | `browser`, `editor` or `finder` override |

Placeholders are `{1}` to `{9}` for capture groups, `{name}` for named captures,
and the context variables `{repo.host}`, `{repo.owner}`, `{repo.name}`,
`{branch}`, `{branch.encoded}`, `{cwd}` and `{arg}`. A placeholder with no value
skips the rule. `when = "git"` requires a git repository. `when = "path"`
requires the path to exist. `when = "port"` checks the port range.

A `local` rule uses the same matcher as `:name`. It needs `lo` on PATH.

A command rule is an argv list, never a shell string. Each positional
placeholder stays one argv element, so captured text cannot become a second
argument. Use `["sh", "-c", "..."]` when you want a shell. The first run of a
command rule on a machine asks once and records the rule name and command hash
in `~/.local/state/oo/confirmed.json` (`$XDG_STATE_HOME/oo` when set). `--yes`
allows one run without recording.

## Handlers

| Handler | macOS | Linux | Windows |
| --- | --- | --- | --- |
| `browser` | `open` or `open -a <app>` | `xdg-open` | `cmd /c start ""` |
| `editor` | configured template, then `$VISUAL`, `$EDITOR`, then `open` | same | same |
| `finder` | `open -R` | opens the parent directory | `explorer /select` |
| `print` | one line to stdout | same | same |
| `cmd` | runs the rule argv directly | same | same |

`handlers.browser` applies on macOS only. The editor template is split on
spaces, with `{path}`, `{line}` and `{col}` replaced per field, never through a
shell. An empty line or column drops its placeholder and the adjacent colon. A
field left with nothing is dropped.

## Exit codes

| Code | Meaning |
| --- | --- |
| 0 | ok |
| 1 | usage or config error |
| 2 | no rule matched, or several local servers matched without a terminal choice |
| 3 | handler failed |
| 4 | command rule not confirmed |
| 5 | `oo rules check` found shadowing |

## Use from Go

The resolver is available as Go packages:

- `github.com/trimwork/oo/rules` for loading, validating and tracing rules
- `github.com/trimwork/oo/context` for cwd, repository and branch context
- `github.com/trimwork/oo/handler` for turning a target into a browser, editor, finder or command action
- `github.com/trimwork/oo/local` for matching localhost servers through `lo`

[termcast](https://github.com/0froq/termcast) embeds these packages, so oo
arguments such as `:3000`, `#225`, `owner/repo#225` and `:ghfs@main` work
directly in its launcher. oo itself stays a standalone CLI for terminal use.

## Links

- Homepage: [oo.froq.me](https://oo.froq.me)
- Design notes: [docs/design.md](docs/design.md)
