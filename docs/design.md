# oo design

One command turns one string from the terminal into one open action: a URL, a
file, a directory, or a command from a rule.

## What it is for

oo serves ordinary developers handling issues and PRs from the terminal. After
a push you want the diff. An error stack names `src/x.ts:42`. A dev server is
up on `:3000`. Someone sent `void-zero/void#225`. Today each of those is URL
assembly or a few app switches. oo makes each one command.

What separates it from shell aliases, `open` and `gh browse`: resolution is
ordered and predictable, rules are one file the user can read and edit, and
built-in behaviour has no special power. `oo rules trace` shows how a match
was reached. `oo rules check` finds rules that overlap.

## Goals and non-goals

Goals:

- One string in, one action out. The order is predictable, printable and
  testable.
- User rules are as strong as presets. A preset may be a built-in action
  wrapper, not necessarily a line in the same file, but a user rule can do
  everything a preset does.
- Offline by default. No tokens, no `gh` dependency.
- `--print` makes oo scriptable and keeps tests away from real browsers.

Not in v1:

- Network requests, logins, APIs. `gh` stays out.
- Shortcut namespaces (npm, MDN, X, YouTube). They are just rules.
- Forge presets beyond github.com. The host is a variable.
- A terminal handler. The handler vocabulary is open; `terminal` can come
  later without changing the rule format.
- TUI, fuzzy search, history, shell completion.
- Rule priority numbers. File order is the order.

## Vocabulary

| Word | Meaning |
| --- | --- |
| rule | One `match` regex plus one action. |
| preset | A rule shipped with oo, written in the same format, ordered after user rules. |
| target | What a rule produces: a URL, a path, or an argv. |
| handler | Browser, editor, Finder, print. The target picks the default. |
| context | What a template can read: `repo.host`, `repo.owner`, `repo.name`, `branch`, `branch.encoded`, `cwd`, `arg`. |

## Model

An argument enters and each rule is asked in turn: does the regex match in
full, is the `when` condition true, can every placeholder be filled? The first
rule that passes all three wins. The winner produces a target and the target
goes to a handler.

Order is fixed: user rules in file order, then presets in their fixed order.
User rules come first so a user can override a preset without deleting it.
Matching is full-string. Patterns are RE2, so no backtracking.

## Rule format

TOML at `~/.config/oo/config.toml` (`$XDG_CONFIG_HOME` first, overridden by
`$OO_CONFIG` and `--config`). User rules live in the file; presets may be TOML
or an action wrapper in code, with the same matching, condition, placeholder
and handler semantics.

```toml
[[rule]]
name  = "github-issue"
group = "github"
match = '^#(\d+)$'
when  = "git"
url   = "https://{repo.host}/{repo.owner}/{repo.name}/issues/{1}"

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
browser = ""
editor  = "code -g {path}:{line}"
```

| Field | Required | Meaning |
| --- | --- | --- |
| `name` | yes | Lowercase and hyphens, unique in the file. |
| `match` | yes | RE2 regex, full-string match. |
| `group` | no | For flag filtering. Presets in the GitHub family use `github`. |
| `when` | no | `git`, `path`, `port`, `always` (default). |
| `url` `path` `cmd` | one of three | The action. |
| `handler` | no | Override the default handler: `browser`, `editor`, `finder`. |
| `line` `col` | no | With `path` only. Templates for the editor line and column. |

Placeholders: `{1}`..`{9}` are capture groups, `{name}` are named capture
groups or context variables. A placeholder with no value at resolve time
skips the rule without error. An unknown placeholder name is a config error.

## Context

| Variable | Source |
| --- | --- |
| `repo.host` `repo.owner` `repo.name` | Walk up from cwd for `.git`, read `origin` with `git remote get-url origin`. Both `git@host:owner/repo.git` and `https://host/owner/repo.git` parse. |
| `branch` | `git symbolic-ref --short HEAD`, or short sha when detached. |
| `branch.encoded` | `url.QueryEscape(branch)`, for query strings. |
| `cwd` | Absolute current directory. |
| `arg` | The raw argument. |

`when = "git"` needs `repo.owner` and `repo.name`. `when = "path"` needs the
expanded `path` to exist. `when = "port"` needs capture 1 (or the argument)
to be a number from 1 to 65535.

## Presets (v1)

In this order:

| Preset | Matches | Condition | Result |
| --- | --- | --- | --- |
| path-line | `path:12`, `path:12:7` | path exists | editor at line |
| path-exists | existing file or directory | exists | file to editor, directory to Finder |
| url-scheme | `https://...` | | browser |
| url-host | `example.com`, `example.com/a` | | browser, https added |
| port | `:3000` | | browser at `http://localhost:3000` |
| localhost-project | `:ghfs`, `:owner/repo`, `:worktree`, `:repo@worktree`, `:repo@branch`, `:.` | `lo` has a matching server | browser at that server URL |
| github-issue | `#225`, `225` | git | current repo issue/PR |
| github-repo-ref | `owner/repo#225` | git | that repo's #225 on the current host |
| github-repo-ref-public | `owner/repo#225` | | fallback on github.com |
| github-repo | `owner/repo` | | github.com repository |
| github-pr | `pr` | git | `pulls?q=is:pr+head:owner:branch` |
| github-branch | `branch` | git | current branch tree |
| github-commit | `commit` | git | current branch head commit |
| github-home | `repo` | git | current repo home |

Issues and PRs share `/issues/N`; GitHub redirects a PR to `/pull/N`. No API
call needed. An existing path beats a URL shape. A bare number is an issue
only inside a repository; a port needs the colon.

A colon followed by a non-numeric name resolves through `lo --json`, matching
repository name, `owner/repo`, worktree name, `repo@worktree`, `repo@branch`, or
`.` for the current repository or worktree. One match opens its URL. Several matches prompt in a terminal;
under `--print` or without a terminal they list on stderr and exit 2. Without
`lo` on PATH the preset does not match and trace reports the reason.

## Handlers

| Handler | macOS | Linux | Windows |
| --- | --- | --- | --- |
| browser | `open` (or `open -a <app>`) | `xdg-open` | `cmd /c start ""` |
| editor | configured template, then `$VISUAL`, `$EDITOR`, then `open` | same | same |
| finder | `open -R` | opens the parent directory | `explorer /select` |
| print | one line to stdout, opens nothing | same | same |

`handlers.browser` applies on macOS only. The editor template is split on
spaces, with `{path}`, `{line}`, `{col}` replaced per field, never through a
shell. An empty line or column drops its placeholder and the adjacent colon,
and a field left with nothing is dropped. A handler that fails exits 3.

## Command rules

`cmd` is an argv array, never a shell. Each placeholder stays one argv
element. To use the shell, write `["sh", "-c", "..."]`.

The first run of a given command rule on a machine asks once on stderr:
`run rule "log-today": git log ... [y/N]`. Yes records the rule name and
command hash in `~/.local/state/oo/confirmed.json` (`$XDG_STATE_HOME` first).
No exits 4 without recording. Non-TTY without `--yes` exits 4. `--yes` allows
one run without recording. Inherited stdio. Under `--print` the argv is
printed and never run or confirmed.

## Command line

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
| `--print` | Print the target to stdout. Same as `--in print`. |
| `--in <name>` | `browser`, `editor`, `finder`, `print`. |
| `--gh` | Only rules with `group = "github"`. |
| `--yes` | Allow one command-rule run without asking. |
| `--config <file>` | Another rules file. |
| `--verbose` | Per-rule match reasons on stderr. |

Arguments are processed in order; a failure does not stop later ones; the
exit code is the first failure's. `--print` writes one plain-text line per
argument to stdout: the URL as is, an absolute path with `:line[:col]`, or
the expanded argv joined by spaces. Diagnostics go to stderr.

## Exit codes

| Code | Meaning |
| --- | --- |
| 0 | ok |
| 1 | usage or config error (bad flag, bad TOML, bad placeholder) |
| 2 | no rule matched |
| 3 | handler failed |
| 4 | command rule not confirmed |
| 5 | `oo rules check` found shadowing |

Config errors always exit 1; 5 is for shadowing only.

## Shadow checking

Order decides, first match wins. The checker reports shadowing: it generates
one concrete sample per regex using `regexp/syntax` (first alternative, first
character of a class, minimum repeats), then tests that sample against every
earlier rule. A shadow is printed as:

```text
rule github-repo-ref is shadowed by my-broad-rule
  sample: void-zero/void#225 matches both
```

A rule only shadows another when it can fire wherever the other fires: the
earlier `when` is `always`, or both `when` values are equal. A conditional
rule followed by an unconditional fallback is not a shadow.

`oo rules trace` walks the same matcher and prints each rule in order:
`✓ github-issue  →  https://github.com/owner/repo/issues/225` or
`✗ file-line (when: path, void-zero/void#225 does not exist)`.

## Platforms and state

macOS is fully verified. Linux uses `xdg-open`; Windows uses `cmd /c start`
and `explorer /select`. Linux and Windows ship marked experimental. Platform
differences sit in one switch on GOOS rather than build tags.

Go 1.24, standard library plus BurntSushi/toml, no cgo, one binary.

| Path | Contents |
| --- | --- |
| `~/.config/oo/config.toml` | User rules and `[handlers]`. Lookup: `--config`, `$OO_CONFIG`, `$XDG_CONFIG_HOME/oo/config.toml`, `~/.config/oo/config.toml`. |
| `~/.local/state/oo/confirmed.json` | Confirmed command rules. |

## Decisions that are ours

- Context variables stay at the six above plus derived `branch.encoded`. No
  `{commit}`; `github-commit` uses `/commit/{branch}`.
- `github-repo-ref` uses `repo.host` inside a repo; `github-repo-ref-public`
  is the github.com fallback outside one, so `oo owner/repo#225` works
  anywhere.
- `line` and `col` treat an empty capture as no line or column instead of
  skipping the rule.
- `file-line` uses a non-greedy `(.+?)`; greedy `(.+)` eats `a.ts:42` as the
  path on `a.ts:42:7`.
- `oo` with no arguments prints usage to stderr and exits 1. `rules`,
  `config`, `help` and `version` are subcommands only as the first argument;
  `--` ends flag and subcommand parsing.
- `oo config` creates a commented starter file when missing, then opens it.
- An unknown placeholder is a config error (1); a known placeholder with no
  value skips the rule.
