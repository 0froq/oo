package main

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/trimwork/oo/rules"
)

type result struct {
	code  int
	out   string
	errb  string
	calls [][]string
}

func run(t *testing.T, args []string, home string, env map[string]string, runErr error) result {
	t.Helper()
	return runFull(t, args, home, env, false, "", runErr)
}

func runTTY(t *testing.T, args []string, home string, stdin string) result {
	t.Helper()
	return runFull(t, args, home, nil, true, stdin, nil)
}

func runFull(t *testing.T, args []string, home string, env map[string]string, tty bool, stdin string, runErr error) result {
	t.Helper()
	var out, errb bytes.Buffer
	var calls [][]string
	s := Streams{
		Stdin:  strings.NewReader(stdin),
		Stdout: &out,
		Stderr: &errb,
		Getenv: func(k string) string {
			if k == "HOME" {
				return home
			}
			return env[k]
		},
		Cwd:   home,
		GOOS:  "darwin",
		IsTTY: tty,
		Run: func(argv []string, in io.Reader, stdout, stderr io.Writer) error {
			calls = append(calls, argv)
			return runErr
		},
	}
	code := Run(args, s)
	return result{code: code, out: out.String(), errb: errb.String(), calls: calls}
}

func TestHelpAndVersion(t *testing.T) {
	home := t.TempDir()
	r := run(t, []string{"--help"}, home, nil, nil)
	if r.code != 0 || !strings.Contains(r.out, "Usage") {
		t.Fatalf("%+v", r)
	}
	r = run(t, []string{"help"}, home, nil, nil)
	if r.code != 0 || !strings.Contains(r.out, "Usage") {
		t.Fatalf("%+v", r)
	}
	r = run(t, []string{"version"}, home, nil, nil)
	if r.code != 0 || !strings.Contains(r.out, "oo") {
		t.Fatalf("%+v", r)
	}
	r = run(t, []string{"--version"}, home, nil, nil)
	if r.code != 0 || !strings.Contains(r.out, "oo") {
		t.Fatalf("%+v", r)
	}
}

func TestNoArgsAndUnknownFlag(t *testing.T) {
	home := t.TempDir()
	if r := run(t, nil, home, nil, nil); r.code != 1 || !strings.Contains(r.errb, "Usage") {
		t.Fatalf("%+v", r)
	}
	if r := run(t, []string{"--nope"}, home, nil, nil); r.code != 1 || r.errb == "" {
		t.Fatalf("%+v", r)
	}
}

func TestPrintURL(t *testing.T) {
	r := run(t, []string{"--print", "example.com"}, t.TempDir(), nil, nil)
	if r.code != 0 || r.out != "https://example.com\n" {
		t.Fatalf("%+v", r)
	}
	r = run(t, []string{"--in", "print", "example.com"}, t.TempDir(), nil, nil)
	if r.code != 0 || r.out != "https://example.com\n" {
		t.Fatalf("%+v", r)
	}
}

func TestPrintPath(t *testing.T) {
	home := t.TempDir()
	file := filepath.Join(home, "a.ts")
	if err := os.WriteFile(file, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := run(t, []string{"--print", "a.ts:12"}, home, nil, nil)
	if r.code != 0 || r.out != file+":12\n" {
		t.Fatalf("%+v", r)
	}
}

func TestNoMatchExit2(t *testing.T) {
	r := run(t, []string{"zzz-nothing"}, t.TempDir(), nil, nil)
	if r.code != 2 || !strings.Contains(r.errb, "owner/repo#225") {
		t.Fatalf("%+v", r)
	}
	if r.out != "" {
		t.Fatalf("stdout = %q", r.out)
	}
}

func TestGHFlag(t *testing.T) {
	home := t.TempDir()
	if r := run(t, []string{"--gh", "--print", "example.com"}, home, nil, nil); r.code != 2 {
		t.Fatalf("%+v", r)
	}
	r := run(t, []string{"--gh", "--print", "void-zero/void#225"}, home, nil, nil)
	if r.code != 0 || r.out != "https://github.com/void-zero/void/issues/225\n" {
		t.Fatalf("%+v", r)
	}
}

func TestInFinderOverride(t *testing.T) {
	home := t.TempDir()
	file := filepath.Join(home, "a.ts")
	if err := os.WriteFile(file, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := run(t, []string{"--in", "finder", "a.ts"}, home, nil, nil)
	if r.code != 0 || len(r.calls) != 1 || r.calls[0][0] != "open" || r.calls[0][1] != "-R" || r.calls[0][2] != file {
		t.Fatalf("%+v", r)
	}
}

func TestMultiArgFirstFailureCode(t *testing.T) {
	home := t.TempDir()
	r := run(t, []string{"zzz-nothing", "example.com"}, home, nil, nil)
	if r.code != 2 || len(r.calls) != 1 || r.calls[0][0] != "open" {
		t.Fatalf("%+v", r)
	}
	r = run(t, []string{"example.com", "zzz-nothing"}, home, nil, nil)
	if r.code != 2 || len(r.calls) != 1 {
		t.Fatalf("%+v", r)
	}
}

func TestHandlerFailureExit3(t *testing.T) {
	r := run(t, []string{"example.com"}, t.TempDir(), nil, errors.New("boom"))
	if r.code != 3 || !strings.Contains(r.errb, "boom") {
		t.Fatalf("%+v", r)
	}
}

func TestVerboseOnStderr(t *testing.T) {
	r := run(t, []string{"--verbose", "--print", "example.com"}, t.TempDir(), nil, nil)
	if r.code != 0 || !strings.Contains(r.errb, "url-host") || !strings.Contains(r.errb, "path-exists") {
		t.Fatalf("%+v", r)
	}
}

func TestRulesList(t *testing.T) {
	r := run(t, []string{"rules"}, t.TempDir(), nil, nil)
	if r.code != 0 {
		t.Fatalf("%+v", r)
	}
	for _, want := range []string{"preset", "path-line", "github-issue"} {
		if !strings.Contains(r.out, want) {
			t.Fatalf("missing %q in %q", want, r.out)
		}
	}
	if strings.Index(r.out, "path-line") > strings.Index(r.out, "github-issue") {
		t.Fatal("preset order is wrong")
	}
}

func TestRulesTrace(t *testing.T) {
	home := t.TempDir()
	r := run(t, []string{"rules", "trace", "example.com"}, home, nil, nil)
	if r.code != 0 || !strings.Contains(r.out, "✓ url-host") || !strings.Contains(r.out, "https://example.com") {
		t.Fatalf("%+v", r)
	}
	r = run(t, []string{"rules", "trace", "zzz-nothing"}, home, nil, nil)
	if r.code != 2 || !strings.Contains(r.out, "✗") {
		t.Fatalf("%+v", r)
	}
	r = run(t, []string{"rules", "trace"}, home, nil, nil)
	if r.code != 1 {
		t.Fatalf("%+v", r)
	}
}

func TestConfigCreatesStarterAndOpens(t *testing.T) {
	home := t.TempDir()
	r := run(t, []string{"config"}, home, nil, nil)
	if r.code != 0 {
		t.Fatalf("%+v", r)
	}
	cfg := filepath.Join(home, ".config", "oo", "config.toml")
	if _, err := os.Stat(cfg); err != nil {
		t.Fatalf("starter not created: %v", err)
	}
	if len(r.calls) != 1 || r.calls[0][len(r.calls[0])-1] != cfg {
		t.Fatalf("calls = %v", r.calls)
	}
}

func TestBadConfigExit1(t *testing.T) {
	home := t.TempDir()
	bad := filepath.Join(home, "bad.toml")
	if err := os.WriteFile(bad, []byte("[[rule]"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := run(t, []string{"--config", bad, "--print", "example.com"}, home, nil, nil)
	if r.code != 1 || r.errb == "" {
		t.Fatalf("%+v", r)
	}
}

func TestConfigPathSources(t *testing.T) {
	home := t.TempDir()

	ooCfg := filepath.Join(home, "oo.toml")
	if err := os.WriteFile(ooCfg, []byte("[[rule]]\nname = \"foo\"\nmatch = '^foo$'\nurl = \"https://oo-env\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := run(t, []string{"--print", "foo"}, home, map[string]string{"OO_CONFIG": ooCfg}, nil)
	if r.code != 0 || r.out != "https://oo-env\n" {
		t.Fatalf("%+v", r)
	}

	xdg := filepath.Join(home, "xdg")
	if err := os.MkdirAll(filepath.Join(xdg, "oo"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(xdg, "oo", "config.toml"), []byte("[[rule]]\nname = \"bar\"\nmatch = '^bar$'\nurl = \"https://xdg\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r = run(t, []string{"--print", "bar"}, home, map[string]string{"XDG_CONFIG_HOME": xdg}, nil)
	if r.code != 0 || r.out != "https://xdg\n" {
		t.Fatalf("%+v", r)
	}

	homeCfg := filepath.Join(home, ".config", "oo", "config.toml")
	if err := os.MkdirAll(filepath.Dir(homeCfg), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(homeCfg, []byte("[[rule]]\nname = \"baz\"\nmatch = '^baz$'\nurl = \"https://home\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r = run(t, []string{"--print", "baz"}, home, nil, nil)
	if r.code != 0 || r.out != "https://home\n" {
		t.Fatalf("%+v", r)
	}

	flagCfg := filepath.Join(home, "flag.toml")
	if err := os.WriteFile(flagCfg, []byte("[[rule]]\nname = \"qux\"\nmatch = '^qux$'\nurl = \"https://flag\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r = run(t, []string{"--config", flagCfg, "--print", "qux"}, home, map[string]string{"OO_CONFIG": ooCfg}, nil)
	if r.code != 0 || r.out != "https://flag\n" {
		t.Fatalf("%+v", r)
	}
}

func TestUserRuleBeatsPreset(t *testing.T) {
	home := t.TempDir()
	cfg := filepath.Join(home, "config.toml")
	if err := os.WriteFile(cfg, []byte("[[rule]]\nname = \"mine\"\nmatch = '^example\\.com$'\nurl = \"https://mine\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := run(t, []string{"--config", cfg, "--print", "example.com"}, home, nil, nil)
	if r.code != 0 || r.out != "https://mine\n" {
		t.Fatalf("%+v", r)
	}
}

func TestDoubleDashStopsSubcommand(t *testing.T) {
	home := t.TempDir()
	cfg := filepath.Join(home, "config.toml")
	if err := os.WriteFile(cfg, []byte("[[rule]]\nname = \"v\"\nmatch = '^version$'\nurl = \"https://v\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := run(t, []string{"--config", cfg, "--print", "--", "version"}, home, nil, nil)
	if r.code != 0 || r.out != "https://v\n" {
		t.Fatalf("%+v", r)
	}
}

func cmdConfig(t *testing.T) (string, string) {
	t.Helper()
	home := t.TempDir()
	cfg := filepath.Join(home, "config.toml")
	src := "[[rule]]\nname = \"log\"\nmatch = '^log$'\ncmd = [\"git\", \"log\"]\n"
	if err := os.WriteFile(cfg, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	return home, cfg
}

func TestCmdNotConfirmedNonTTY(t *testing.T) {
	home, cfg := cmdConfig(t)
	r := run(t, []string{"--config", cfg, "log"}, home, nil, nil)
	if r.code != 4 || len(r.calls) != 0 {
		t.Fatalf("%+v", r)
	}
}

func TestCmdYesRunsWithoutRecording(t *testing.T) {
	home, cfg := cmdConfig(t)
	r := run(t, []string{"--config", cfg, "--yes", "log"}, home, nil, nil)
	if r.code != 0 || len(r.calls) != 1 || r.calls[0][0] != "git" || r.calls[0][1] != "log" {
		t.Fatalf("%+v", r)
	}
	r = run(t, []string{"--config", cfg, "log"}, home, nil, nil)
	if r.code != 4 {
		t.Fatalf("--yes must not record: %+v", r)
	}
}

func TestCmdTTYPromptYesRemembers(t *testing.T) {
	home, cfg := cmdConfig(t)
	r := runTTY(t, []string{"--config", cfg, "log"}, home, "y\n")
	if r.code != 0 || len(r.calls) != 1 {
		t.Fatalf("%+v", r)
	}
	r = run(t, []string{"--config", cfg, "log"}, home, nil, nil)
	if r.code != 0 || len(r.calls) != 1 {
		t.Fatalf("second run should not ask: %+v", r)
	}
}

func TestCmdTTYPromptNo(t *testing.T) {
	home, cfg := cmdConfig(t)
	r := runTTY(t, []string{"--config", cfg, "log"}, home, "n\n")
	if r.code != 4 || len(r.calls) != 0 {
		t.Fatalf("%+v", r)
	}
}

func TestCmdPrintNeverPrompts(t *testing.T) {
	home, cfg := cmdConfig(t)
	r := run(t, []string{"--config", cfg, "--print", "log"}, home, nil, nil)
	if r.code != 0 || r.out != "git log\n" || len(r.calls) != 0 {
		t.Fatalf("%+v", r)
	}
}

func TestCmdFailureExit3(t *testing.T) {
	home, cfg := cmdConfig(t)
	r := runFull(t, []string{"--config", cfg, "log"}, home, nil, true, "y\n", errors.New("exit 1"))
	if r.code != 3 {
		t.Fatalf("%+v", r)
	}
}

func TestCmdStateUsesXDGStateHome(t *testing.T) {
	home, cfg := cmdConfig(t)
	stateHome := filepath.Join(home, "state")
	var out, errb bytes.Buffer
	var calls [][]string
	s := Streams{
		Stdin:  strings.NewReader("y\n"),
		Stdout: &out,
		Stderr: &errb,
		Getenv: func(k string) string {
			switch k {
			case "HOME":
				return home
			case "XDG_STATE_HOME":
				return stateHome
			}
			return ""
		},
		Cwd:   home,
		GOOS:  "darwin",
		IsTTY: true,
		Run: func(argv []string, in io.Reader, stdout, stderr io.Writer) error {
			calls = append(calls, argv)
			return nil
		},
	}
	if code := Run([]string{"--config", cfg, "log"}, s); code != 0 {
		t.Fatalf("code = %d stderr=%s", code, errb.String())
	}
	if _, err := os.Stat(filepath.Join(stateHome, "oo", "confirmed.json")); err != nil {
		t.Fatalf("state file: %v", err)
	}
}

func TestRulesCheckClean(t *testing.T) {
	r := run(t, []string{"rules", "check"}, t.TempDir(), nil, nil)
	if r.code != 0 || r.out != "" {
		t.Fatalf("%+v", r)
	}
}

func TestRulesCheckShadowExit5(t *testing.T) {
	home := t.TempDir()
	cfg := filepath.Join(home, "config.toml")
	src := "[[rule]]\nname = \"catch-all\"\nmatch = '^.*$'\nwhen = \"git\"\nurl = \"https://x\"\n"
	if err := os.WriteFile(cfg, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	r := run(t, []string{"--config", cfg, "rules", "check"}, home, nil, nil)
	if r.code != 5 || !strings.Contains(r.out, "is shadowed by catch-all") || !strings.Contains(r.out, "sample:") {
		t.Fatalf("%+v", r)
	}
}

func TestRulesCheckBadConfigExit1(t *testing.T) {
	home := t.TempDir()
	bad := filepath.Join(home, "bad.toml")
	if err := os.WriteFile(bad, []byte("[[rule]"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := run(t, []string{"--config", bad, "rules", "check"}, home, nil, nil)
	if r.code != 1 || r.errb == "" {
		t.Fatalf("%+v", r)
	}
}

func TestConfigOpensEvenWhenBroken(t *testing.T) {
	home := t.TempDir()
	cfg := filepath.Join(home, ".config", "oo", "config.toml")
	if err := os.MkdirAll(filepath.Dir(cfg), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(cfg, []byte("[[rule]"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := run(t, []string{"config"}, home, nil, nil)
	if r.code != 0 || len(r.calls) != 1 || r.calls[0][len(r.calls[0])-1] != cfg {
		t.Fatalf("%+v", r)
	}
	if r.errb == "" {
		t.Fatal("expected a warning on stderr")
	}
}

func TestPrintConfigDoesNotOpen(t *testing.T) {
	home := t.TempDir()
	r := run(t, []string{"--print", "config"}, home, nil, nil)
	want := filepath.Join(home, ".config", "oo", "config.toml")
	if r.code != 0 || r.out != want+"\n" || len(r.calls) != 0 {
		t.Fatalf("%+v", r)
	}
}

func TestMismatchedInExit3(t *testing.T) {
	home := t.TempDir()
	file := filepath.Join(home, "a.txt")
	if err := os.WriteFile(file, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := run(t, []string{"--in", "browser", "a.txt"}, home, nil, nil)
	if r.code != 3 || len(r.calls) != 0 {
		t.Fatalf("%+v", r)
	}
	r = run(t, []string{"--in", "finder", "example.com"}, home, nil, nil)
	if r.code != 3 || len(r.calls) != 0 {
		t.Fatalf("%+v", r)
	}
}

func TestShellInitZsh(t *testing.T) {
	r := run(t, []string{"shell-init", "zsh"}, t.TempDir(), nil, nil)
	if r.code != 0 || !strings.Contains(r.out, "alias oo='noglob oo'") {
		t.Fatalf("%+v", r)
	}
}

func TestShellInitBashAndFishPrintNothing(t *testing.T) {
	for _, sh := range []string{"bash", "fish"} {
		r := run(t, []string{"shell-init", sh}, t.TempDir(), nil, nil)
		if r.code != 0 || r.out != "" {
			t.Fatalf("%s: %+v", sh, r)
		}
	}
}

type fixedLocal struct {
	servers []rules.LocalServer
	target  string
}

func (f *fixedLocal) Find(target string) ([]rules.LocalServer, error) {
	f.target = target
	return f.servers, nil
}

func TestLocalServerTarget(t *testing.T) {
	home := t.TempDir()
	var out, errb bytes.Buffer
	finder := &fixedLocal{servers: []rules.LocalServer{{URL: "http://localhost:3000", Label: "http://localhost:3000  ghfs"}}}
	s := Streams{
		Stdout: &out,
		Stderr: &errb,
		Getenv: func(k string) string {
			if k == "HOME" {
				return home
			}
			return ""
		},
		Cwd:   home,
		GOOS:  "darwin",
		Local: finder,
	}
	if code := Run([]string{"--print", ":ghfs"}, s); code != 0 || out.String() != "http://localhost:3000\n" || finder.target != "ghfs" {
		t.Fatalf("code=%d out=%q err=%q target=%q", code, out.String(), errb.String(), finder.target)
	}

	finder.servers = append(finder.servers, rules.LocalServer{URL: "http://localhost:5173", Label: "http://localhost:5173  ghfs"})
	out.Reset()
	errb.Reset()
	if code := Run([]string{"--print", ":ghfs"}, s); code != 2 || out.Len() != 0 || !strings.Contains(errb.String(), "multiple servers match") || !strings.Contains(errb.String(), "http://localhost:5173") {
		t.Fatalf("multiple code=%d out=%q err=%q", code, out.String(), errb.String())
	}
}

func TestShellInitBadShell(t *testing.T) {
	r := run(t, []string{"shell-init", "tcsh"}, t.TempDir(), nil, nil)
	if r.code != 1 || r.errb == "" {
		t.Fatalf("%+v", r)
	}
	r = run(t, []string{"shell-init"}, t.TempDir(), nil, nil)
	if r.code != 1 {
		t.Fatalf("%+v", r)
	}
}
