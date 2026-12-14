package rules

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/0froq/oo/internal/context"
)

func mustParse(t *testing.T, src string) Config {
	t.Helper()
	cfg, err := Parse([]byte(src))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	return cfg
}

func TestParseValid(t *testing.T) {
	cfg := mustParse(t, `
[[rule]]
name = "github-issue"
group = "github"
match = '^#(\d+)$'
when = "git"
url = "https://{repo.host}/{repo.owner}/{repo.name}/issues/{1}"

[[rule]]
name = "file-line"
match = '^(?P<p>.+):(\d+)(?::(\d+))?$'
when = "path"
path = "{p}"
line = "{2}"
col = "{3}"
handler = "editor"

[[rule]]
name = "log"
match = '^\\d+$'
cmd = ["git", "log"]

[handlers]
browser = "Safari"
editor = "code -g {path}:{line}"
`)
	if len(cfg.Rules) != 3 {
		t.Fatalf("rules = %d, want 3", len(cfg.Rules))
	}
	if cfg.Rules[0].Name != "github-issue" || cfg.Rules[0].Group != "github" {
		t.Fatalf("rule 0 = %+v", cfg.Rules[0])
	}
	if cfg.Handlers.Browser != "Safari" || cfg.Handlers.Editor != "code -g {path}:{line}" {
		t.Fatalf("handlers = %+v", cfg.Handlers)
	}
	if cfg.Rules[0].Regexp() == nil {
		t.Fatal("compiled regex is nil")
	}
}

func TestParseErrors(t *testing.T) {
	cases := []struct {
		name string
		src  string
	}{
		{"unknown placeholder", `[[rule]]
name = "a"
match = '^#(\d+)$'
url = "https://x/{repo.owner}/{9}"`},
		{"unknown context", `[[rule]]
name = "a"
match = '^#(\d+)$'
url = "https://x/{repo.nope}"`},
		{"no action", `[[rule]]
name = "a"
match = '^x$'`},
		{"two actions", `[[rule]]
name = "a"
match = '^x$'
url = "https://x"
path = "{arg}"`},
		{"bad name", `[[rule]]
name = "Bad_Name"
match = '^x$'
url = "https://x"`},
		{"duplicate", `[[rule]]
name = "a"
match = '^x$'
url = "https://x"
[[rule]]
name = "a"
match = '^y$'
url = "https://y"`},
		{"bad regex", `[[rule]]
name = "a"
match = '^('
url = "https://x"`},
		{"bad when", `[[rule]]
name = "a"
match = '^x$'
when = "nowhere"
url = "https://x"`},
		{"bad handler", `[[rule]]
name = "a"
match = '^x$'
handler = "terminal"
url = "https://x"`},
		{"line without path", `[[rule]]
name = "a"
match = '^x$'
url = "https://x"
line = "1"`},
		{"placeholder index too big", `[[rule]]
name = "a"
match = '^x(y)$'
url = "https://x/{2}"`},
		{"bad toml", `[[rule]`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := Parse([]byte(tc.src)); err == nil {
				t.Fatalf("want error for %s", tc.name)
			}
		})
	}
}

func TestLoadMissingFileIsEmpty(t *testing.T) {
	cfg, err := Load(filepath.Join(t.TempDir(), "nope.toml"))
	if err != nil || len(cfg.Rules) != 0 {
		t.Fatalf("Load missing = %+v, %v", cfg, err)
	}
}

func TestResolveURLFirstMatchWins(t *testing.T) {
	cfg := mustParse(t, `
[[rule]]
name = "first"
match = '^#(\d+)$'
url = "https://one/{1}"

[[rule]]
name = "second"
match = '^#(\d+)$'
url = "https://two/{1}"
`)
	res, ok := Resolve("#225", context.Context{Cwd: "/tmp"}, cfg.Rules, Options{})
	if !ok {
		t.Fatal("no match")
	}
	if res.Rule.Name != "first" || res.Target.URL != "https://one/225" {
		t.Fatalf("got %+v", res)
	}
}

func TestResolveFullStringOnly(t *testing.T) {
	cfg := mustParse(t, `
[[rule]]
name = "issue"
match = '#(\d+)'
url = "https://x/{1}"
`)
	if _, ok := Resolve("#12x", context.Context{}, cfg.Rules, Options{}); ok {
		t.Fatal("partial match should not count")
	}
	if _, ok := Resolve("x#12", context.Context{}, cfg.Rules, Options{}); ok {
		t.Fatal("partial match should not count")
	}
	if _, ok := Resolve("#12", context.Context{}, cfg.Rules, Options{}); !ok {
		t.Fatal("full match should count")
	}
}

func TestResolveGroupFilter(t *testing.T) {
	cfg := mustParse(t, `
[[rule]]
name = "plain"
match = '^x$'
url = "https://plain"

[[rule]]
name = "gh"
group = "github"
match = '^x$'
url = "https://gh"
`)
	res, ok := Resolve("x", context.Context{}, cfg.Rules, Options{Group: "github"})
	if !ok || res.Rule.Name != "gh" {
		t.Fatalf("got %+v %v", res, ok)
	}
	if _, ok := Resolve("x", context.Context{}, cfg.Rules, Options{Group: "other"}); ok {
		t.Fatal("unknown group should not match")
	}
}

func TestResolveWhenGit(t *testing.T) {
	cfg := mustParse(t, `
[[rule]]
name = "issue"
match = '^#(\d+)$'
when = "git"
url = "https://{repo.host}/{repo.owner}/{repo.name}/issues/{1}"
`)
	if _, ok := Resolve("#1", context.Context{Cwd: "/tmp"}, cfg.Rules, Options{}); ok {
		t.Fatal("outside a repo #1 must not match")
	}
	ctx := context.Context{Cwd: "/tmp", RepoHost: "github.com", RepoOwner: "o", RepoName: "r"}
	res, ok := Resolve("#1", ctx, cfg.Rules, Options{})
	if !ok || res.Target.URL != "https://github.com/o/r/issues/1" {
		t.Fatalf("got %+v %v", res, ok)
	}
}

func TestResolveMissingPlaceholderSkips(t *testing.T) {
	cfg := mustParse(t, `
[[rule]]
name = "needs-branch"
match = '^x$'
url = "https://host/{branch}"

[[rule]]
name = "fallback"
match = '^x$'
url = "https://fallback"
`)
	res, ok := Resolve("x", context.Context{Cwd: "/tmp"}, cfg.Rules, Options{})
	if !ok || res.Rule.Name != "fallback" {
		t.Fatalf("got %+v %v", res, ok)
	}
}

func TestResolvePathTargetAndLine(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "a.ts")
	if err := os.WriteFile(file, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg := mustParse(t, `
[[rule]]
name = "file-line"
match = '^(.+?):(\d+)(?::(\d+))?$'
when = "path"
path = "{1}"
line = "{2}"
col = "{3}"
handler = "editor"
`)
	res, ok := Resolve("a.ts:42:7", context.Context{Cwd: dir}, cfg.Rules, Options{})
	if !ok {
		t.Fatal("no match")
	}
	tg := res.Target
	if tg.Kind != KindPath || tg.Path != file || tg.Line != 42 || tg.Col != 7 || tg.Handler != "editor" {
		t.Fatalf("got %+v", tg)
	}
	res, ok = Resolve("a.ts:42", context.Context{Cwd: dir}, cfg.Rules, Options{})
	if !ok || res.Target.Line != 42 || res.Target.Col != 0 {
		t.Fatalf("got %+v %v", res.Target, ok)
	}
	if _, ok := Resolve("missing.ts:42", context.Context{Cwd: dir}, cfg.Rules, Options{}); ok {
		t.Fatal("missing file should not match when = path")
	}
	if _, ok := Resolve("a.ts:abc", context.Context{Cwd: dir}, cfg.Rules, Options{}); ok {
		t.Fatal("non-numeric line should not match")
	}
}

func TestResolveWhenPathAbsolute(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "f.txt")
	if err := os.WriteFile(file, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg := mustParse(t, `
[[rule]]
name = "exists"
match = '^.+$'
when = "path"
path = "{arg}"
`)
	res, ok := Resolve(file, context.Context{Cwd: "/elsewhere"}, cfg.Rules, Options{})
	if !ok || res.Target.Path != file || res.Target.Kind != KindPath {
		t.Fatalf("got %+v %v", res, ok)
	}
}

func TestResolveWhenPort(t *testing.T) {
	cfg := mustParse(t, `
[[rule]]
name = "port"
match = '^:(\d{1,5})$'
when = "port"
url = "http://localhost:{1}"
`)
	cases := map[string]bool{":3000": true, ":0": false, ":65536": false}
	for arg, want := range cases {
		_, ok := Resolve(arg, context.Context{}, cfg.Rules, Options{})
		if ok != want {
			t.Errorf("%s: ok = %v, want %v", arg, ok, want)
		}
	}
}

func TestResolveCmdArgv(t *testing.T) {
	cfg := mustParse(t, `
[[rule]]
name = "log"
match = '^log:(\w+)$'
cmd = ["git", "log", "--grep", "{1}"]
`)
	res, ok := Resolve("log:fix", context.Context{}, cfg.Rules, Options{})
	if !ok || res.Target.Kind != KindCmd {
		t.Fatalf("got %+v %v", res, ok)
	}
	want := []string{"git", "log", "--grep", "fix"}
	if len(res.Target.Cmd) != len(want) {
		t.Fatalf("cmd = %v", res.Target.Cmd)
	}
	for i := range want {
		if res.Target.Cmd[i] != want[i] {
			t.Fatalf("cmd = %v", res.Target.Cmd)
		}
	}
}

func TestTraceRecordsReasons(t *testing.T) {
	cfg := mustParse(t, `
[[rule]]
name = "nolike"
match = '^a$'
url = "https://a"

[[rule]]
name = "hit"
match = '^b$'
url = "https://b"
`)
	_, ok, attempts := Trace("b", context.Context{}, cfg.Rules, Options{})
	if !ok || len(attempts) != 2 {
		t.Fatalf("ok=%v attempts=%d", ok, len(attempts))
	}
	if attempts[0].Matched || attempts[0].Reason == "" {
		t.Fatalf("attempt 0 = %+v", attempts[0])
	}
	if !attempts[1].Matched || attempts[1].Target.URL != "https://b" {
		t.Fatalf("attempt 1 = %+v", attempts[1])
	}
}

func TestParseRejectsUnknownKeys(t *testing.T) {
	src := `[[rule]]
name = "a"
match = '^x$'
whne = "git"
url = "https://x"`
	if _, err := Parse([]byte(src)); err == nil {
		t.Fatal("unknown key must be an error")
	}
}

func TestParseRejectsHandlerOnCmd(t *testing.T) {
	src := `[[rule]]
name = "a"
match = '^x$'
cmd = ["echo", "hi"]
handler = "editor"`
	if _, err := Parse([]byte(src)); err == nil {
		t.Fatal("handler on cmd must be an error")
	}
}

func TestResolveLineContextMissingSkipsRule(t *testing.T) {
	cfg := mustParse(t, `
[[rule]]
name = "branch-line"
match = '^x$'
path = "{arg}"
line = "{branch}"

[[rule]]
name = "fallback"
match = '^x$'
url = "https://fallback"
`)
	res, ok := Resolve("x", context.Context{Cwd: "/tmp"}, cfg.Rules, Options{})
	if !ok || res.Rule.Name != "fallback" {
		t.Fatalf("got %+v %v", res, ok)
	}
}
