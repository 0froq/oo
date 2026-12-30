package main

import (
	"bufio"
	"fmt"
	"io"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/trimwork/oo/context"
	"github.com/trimwork/oo/handler"
	"github.com/trimwork/oo/internal/check"
	"github.com/trimwork/oo/internal/state"
	"github.com/trimwork/oo/local"
	"github.com/trimwork/oo/rules"
)

// Version is the reported version, overridable with -ldflags.
var Version = "0.1.0"

const usageText = `oo <arg>...

Open a URL, a file, a directory or run a rule's command from one argument.

Usage:
  oo [flags] <arg>...
  oo rules
  oo rules check
  oo rules trace <arg>
  oo config
  oo shell-init <zsh|bash|fish>
  oo help
  oo version

Flags:
  --print          Print the resolved target to stdout instead of opening
  --in <handler>   browser, editor, finder or print
  --gh             Use only rules in the github group
  --yes            Run a command rule once without asking
  --config <file>  Use another rules file
  --verbose        Show why each rule matched or did not, on stderr

Exit codes: 0 ok, 1 usage or config error, 2 no rule matched or several
localhost servers matched, 3 handler failed, 4 command rule not confirmed,
5 rules check found shadowing.
`

const starterConfig = `# oo rules, see https://github.com/trimwork/oo
#
# [[rule]]
# name  = "linear"
# match = '^([A-Z]+)-(\d+)$'
# url   = "https://linear.app/team/issue/{1}-{2}"

[handlers]
# browser = "Google Chrome"
# editor  = "code -g {path}:{line}"
`

// Streams is everything Run touches outside the rule engine.
type Streams struct {
	Stdin  io.Reader
	Stdout io.Writer
	Stderr io.Writer
	Getenv func(string) string
	Cwd    string
	GOOS   string
	IsTTY  bool
	Run    handler.Runner
	Local  rules.LocalFinder
}

type flags struct {
	print   bool
	in      string
	gh      bool
	yes     bool
	config  string
	verbose bool
	help    bool
	version bool
}

// Run executes one command line and returns the exit code.
func Run(args []string, s Streams) int {
	f, positional, dashdash, err := parseFlags(args)
	if err != nil {
		fmt.Fprintf(s.Stderr, "oo: %v\n", err)
		return 1
	}
	if f.help {
		fmt.Fprint(s.Stdout, usageText)
		return 0
	}
	if f.version {
		fmt.Fprintf(s.Stdout, "oo %s\n", Version)
		return 0
	}
	if len(positional) > 0 && isSubcommand(positional[0]) && !dashdash {
		switch positional[0] {
		case "help":
			fmt.Fprint(s.Stdout, usageText)
			return 0
		case "version":
			fmt.Fprintf(s.Stdout, "oo %s\n", Version)
			return 0
		case "config":
			return runConfig(f, s)
		case "rules":
			return runRules(f, positional[1:], s)
		case "shell-init":
			return runShellInit(positional[1:], s)
		}
	}
	if len(positional) == 0 {
		fmt.Fprint(s.Stderr, usageText)
		return 1
	}
	if f.in != "" && !validIn(f.in) {
		fmt.Fprintf(s.Stderr, "oo: unknown --in %q\n", f.in)
		return 1
	}
	cfg, err := rules.Load(resolveConfigPath(f.config, s))
	if err != nil {
		fmt.Fprintf(s.Stderr, "oo: %v\n", err)
		return 1
	}
	all := append(append([]rules.Rule{}, cfg.Rules...), rules.Presets()...)
	opt := rules.Options{Local: localFinder(s)}
	if f.gh {
		opt.Group = "github"
	}
	override := f.in
	if f.print {
		override = "print"
	}
	henv := handler.Env{
		GOOS:     s.GOOS,
		Handlers: cfg.Handlers,
		Getenv:   s.Getenv,
		Run:      s.Run,
		Stdin:    s.Stdin,
		Stdout:   s.Stdout,
		Stderr:   s.Stderr,
	}
	firstFail := 0
	ctx := context.Detect(s.Cwd)
	for _, arg := range positional {
		res, ok, attempts := rules.Trace(arg, ctx, all, opt)
		if f.verbose {
			for _, a := range attempts {
				fmt.Fprintln(s.Stderr, formatAttempt(a))
			}
		}
		if !ok {
			fmt.Fprintf(s.Stderr, "oo: no rule matches %q\n", arg)
			fmt.Fprintf(s.Stderr, "  try: oo owner/repo#225   oo :3000   oo :my-repo   oo ./some-file\n")
			if firstFail == 0 {
				firstFail = 2
			}
			continue
		}
		target := res.Target
		if len(target.Choices) > 0 {
			chosen, code := chooseLocal(target, arg, override, s)
			if code != 0 {
				if firstFail == 0 {
					firstFail = code
				}
				continue
			}
			target = chosen
		}
		name := handler.Effective(target, override)
		if name == "cmd" && override != "print" {
			if code := runCmd(res.Rule.Name, target, f, s, henv); code != 0 && firstFail == 0 {
				firstFail = code
			}
			continue
		}
		if err := handler.Open(target, name, henv); err != nil {
			fmt.Fprintf(s.Stderr, "oo: %v\n", err)
			if firstFail == 0 {
				firstFail = 3
			}
		}
	}
	return firstFail
}

// runCmd asks once before running a command rule on this machine.
func runCmd(ruleName string, t rules.Target, f flags, s Streams, henv handler.Env) int {
	dir := stateDir(s)
	store, err := state.Load(dir)
	if err != nil {
		fmt.Fprintf(s.Stderr, "oo: %v\n", err)
		return 1
	}
	key := state.Key(ruleName, t.Cmd)
	if !store.IsConfirmed(key) {
		switch {
		case f.yes:
		case !s.IsTTY:
			fmt.Fprintf(s.Stderr, "oo: rule %q is not confirmed; run it in a terminal or pass --yes\n", ruleName)
			return 4
		default:
			fmt.Fprintf(s.Stderr, "run rule %q: %s [y/N] ", ruleName, strings.Join(t.Cmd, " "))
			line, _ := bufio.NewReader(s.Stdin).ReadString('\n')
			ans := strings.ToLower(strings.TrimSpace(line))
			if ans != "y" && ans != "yes" {
				return 4
			}
			if err := store.Confirm(key); err != nil {
				fmt.Fprintf(s.Stderr, "oo: warning: %v\n", err)
			}
		}
	}
	if err := handler.Open(t, "cmd", henv); err != nil {
		fmt.Fprintf(s.Stderr, "oo: %v\n", err)
		return 3
	}
	return 0
}

func stateDir(s Streams) string {
	if v := s.Getenv("XDG_STATE_HOME"); v != "" {
		return filepath.Join(v, "oo")
	}
	return filepath.Join(s.Getenv("HOME"), ".local", "state", "oo")
}

func validIn(v string) bool {
	switch v {
	case "browser", "editor", "finder", "print":
		return true
	}
	return false
}

func isSubcommand(w string) bool {
	switch w {
	case "rules", "config", "shell-init", "help", "version":
		return true
	}
	return false
}

func resolveConfigPath(flag string, s Streams) string {
	return rules.ConfigPath(flag, s.Getenv)
}

func parseFlags(args []string) (flags, []string, bool, error) {
	var f flags
	var pos []string
	dashdash := false
	for i := 0; i < len(args); i++ {
		a := args[i]
		if dashdash {
			pos = append(pos, a)
			continue
		}
		if a == "--" {
			dashdash = true
			continue
		}
		if !strings.HasPrefix(a, "-") || a == "-" {
			pos = append(pos, a)
			continue
		}
		name := a
		val := ""
		hasVal := false
		if eq := strings.Index(a, "="); eq >= 0 {
			name, val, hasVal = a[:eq], a[eq+1:], true
		}
		takeVal := func() (string, error) {
			if hasVal {
				return val, nil
			}
			if i+1 >= len(args) {
				return "", fmt.Errorf("%s needs a value", name)
			}
			i++
			return args[i], nil
		}
		switch name {
		case "--print":
			f.print = true
		case "--gh":
			f.gh = true
		case "--yes":
			f.yes = true
		case "--verbose":
			f.verbose = true
		case "--help", "-h":
			f.help = true
		case "--version":
			f.version = true
		case "--in":
			v, err := takeVal()
			if err != nil {
				return f, nil, dashdash, err
			}
			if !validIn(v) {
				return f, nil, dashdash, fmt.Errorf("unknown --in %q", v)
			}
			f.in = v
		case "--config":
			v, err := takeVal()
			if err != nil {
				return f, nil, dashdash, err
			}
			f.config = v
		default:
			return f, nil, dashdash, fmt.Errorf("unknown flag %q", name)
		}
	}
	return f, pos, dashdash, nil
}

func localFinder(s Streams) rules.LocalFinder {
	if s.Local != nil {
		return s.Local
	}
	return &local.Client{Dir: s.Cwd}
}

func chooseLocal(target rules.Target, arg, override string, s Streams) (rules.Target, int) {
	choices := target.Choices
	if override == "print" || !s.IsTTY {
		fmt.Fprintf(s.Stderr, "oo: multiple servers match %q:\n", arg)
		for _, ch := range choices {
			fmt.Fprintf(s.Stderr, "  %s\n", ch.Label)
		}
		return target, 2
	}
	fmt.Fprintf(s.Stderr, "multiple servers match %q:\n", arg)
	for i, ch := range choices {
		fmt.Fprintf(s.Stderr, "  %d) %s\n", i+1, ch.Label)
	}
	fmt.Fprintf(s.Stderr, "open which? [1-%d] ", len(choices))
	line, _ := bufio.NewReader(s.Stdin).ReadString('\n')
	n, err := strconv.Atoi(strings.TrimSpace(line))
	if err != nil || n < 1 || n > len(choices) {
		fmt.Fprintln(s.Stderr, "oo: invalid selection")
		return target, 1
	}
	target.URL = choices[n-1].URL
	target.Choices = nil
	return target, 0
}

func formatAttempt(a rules.Attempt) string {
	if a.Matched {
		if len(a.Target.Choices) > 0 {
			lines := []string{fmt.Sprintf("✓ %s  →  %d servers match", a.Rule.Name, len(a.Target.Choices))}
			for _, ch := range a.Target.Choices {
				lines = append(lines, "    "+ch.Label)
			}
			return strings.Join(lines, "\n")
		}
		return fmt.Sprintf("✓ %s  →  %s", a.Rule.Name, handler.PrintLine(a.Target))
	}
	return fmt.Sprintf("✗ %s (%s)", a.Rule.Name, a.Reason)
}

func runRules(f flags, rest []string, s Streams) int {
	if len(rest) > 0 && rest[0] == "check" {
		return runCheck(f, s)
	}
	if len(rest) > 0 && rest[0] == "trace" {
		return runTrace(f, rest[1:], s)
	}
	if len(rest) > 0 {
		fmt.Fprintf(s.Stderr, "oo: unknown rules subcommand %q\n", rest[0])
		return 1
	}
	cfg, err := rules.Load(resolveConfigPath(f.config, s))
	if err != nil {
		fmt.Fprintf(s.Stderr, "oo: %v\n", err)
		return 1
	}
	for i, r := range cfg.Rules {
		fmt.Fprintf(s.Stdout, "%-3d %-6s %-24s %-32s %s\n", i+1, "user", r.Name, r.Match, actionDesc(r))
	}
	for i, r := range rules.Presets() {
		fmt.Fprintf(s.Stdout, "%-3d %-6s %-24s %-32s %s\n", len(cfg.Rules)+i+1, "preset", r.Name, r.Match, actionDesc(r))
	}
	return 0
}

func actionDesc(r rules.Rule) string {
	switch {
	case r.URL != "":
		return "url " + r.URL
	case r.Path != "":
		return "path " + r.Path
	case len(r.Cmd) > 0:
		return "cmd " + strings.Join(r.Cmd, " ")
	case r.Local != "":
		return "local " + r.Local
	}
	return ""
}

func runTrace(f flags, rest []string, s Streams) int {
	if len(rest) != 1 {
		fmt.Fprintln(s.Stderr, "oo: usage: oo rules trace <arg>")
		return 1
	}
	cfg, err := rules.Load(resolveConfigPath(f.config, s))
	if err != nil {
		fmt.Fprintf(s.Stderr, "oo: %v\n", err)
		return 1
	}
	all := append(append([]rules.Rule{}, cfg.Rules...), rules.Presets()...)
	opt := rules.Options{Local: localFinder(s)}
	if f.gh {
		opt.Group = "github"
	}
	ctx := context.Detect(s.Cwd)
	_, ok, attempts := rules.Trace(rest[0], ctx, all, opt)
	for _, a := range attempts {
		fmt.Fprintln(s.Stdout, formatAttempt(a))
	}
	if !ok {
		return 2
	}
	return 0
}

// runShellInit prints the rc line that makes unquoted # arguments reach oo.
func runShellInit(rest []string, s Streams) int {
	if len(rest) != 1 {
		fmt.Fprintln(s.Stderr, "oo: usage: oo shell-init <zsh|bash|fish>")
		return 1
	}
	switch rest[0] {
	case "zsh":
		fmt.Fprintln(s.Stdout, "alias oo='noglob oo'")
	case "bash", "fish":
		// Neither shell expands # inside a word, so nothing is needed there.
	default:
		fmt.Fprintf(s.Stderr, "oo: unknown shell %q\n", rest[0])
		return 1
	}
	return 0
}

func runConfig(f flags, s Streams) int {
	path := resolveConfigPath(f.config, s)
	if err := writeStarterIfMissing(path); err != nil {
		fmt.Fprintf(s.Stderr, "oo: %v\n", err)
		return 1
	}
	if f.print || f.in == "print" {
		fmt.Fprintln(s.Stdout, path)
		return 0
	}
	cfg, err := rules.Load(path)
	if err != nil {
		fmt.Fprintf(s.Stderr, "oo: warning: %v\n", err)
		cfg = rules.Config{}
	}
	henv := handler.Env{
		GOOS:     s.GOOS,
		Handlers: cfg.Handlers,
		Getenv:   s.Getenv,
		Run:      s.Run,
		Stdin:    s.Stdin,
		Stdout:   s.Stdout,
		Stderr:   s.Stderr,
	}
	t := rules.Target{Kind: rules.KindPath, Path: path}
	override := "editor"
	if f.in != "" {
		override = f.in
	}
	if err := handler.Open(t, handler.Effective(t, override), henv); err != nil {
		fmt.Fprintf(s.Stderr, "oo: %v\n", err)
		return 3
	}
	return 0
}

func runCheck(f flags, s Streams) int {
	cfg, err := rules.Load(resolveConfigPath(f.config, s))
	if err != nil {
		fmt.Fprintf(s.Stderr, "oo: %v\n", err)
		return 1
	}
	all := append(append([]rules.Rule{}, cfg.Rules...), rules.Presets()...)
	shadows := check.Shadow(all)
	for _, sh := range shadows {
		fmt.Fprintf(s.Stdout, "rule %s is shadowed by %s\n", sh.Rule.Name, sh.By.Name)
		fmt.Fprintf(s.Stdout, "  sample: %s matches both\n", sh.Sample)
	}
	if len(shadows) > 0 {
		return 5
	}
	return 0
}
