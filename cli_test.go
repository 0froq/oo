package main

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type result struct {
	code  int
	out   string
	errb  string
	calls [][]string
}

func run(t *testing.T, args []string, home string, env map[string]string, runErr error) result {
	t.Helper()
	var out, errb bytes.Buffer
	var calls [][]string
	s := Streams{
		Stdin:  strings.NewReader(""),
		Stdout: &out,
		Stderr: &errb,
		Getenv: func(k string) string {
			if k == "HOME" {
				return home
			}
			return env[k]
		},
		Cwd:  home,
		GOOS: "darwin",
		Run: func(argv []string, stdin io.Reader, stdout, stderr io.Writer) error {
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
