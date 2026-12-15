package rules

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/0froq/oo/internal/context"
)

func TestPresetResolution(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "a.ts")
	if err := os.WriteFile(file, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, "foo.com"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "pr"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}

	repo := context.Context{
		Cwd:       t.TempDir(),
		RepoHost:  "github.com",
		RepoOwner: "0froq",
		RepoName:  "oo",
		Branch:    "feat/x",
	}
	enterprise := repo
	enterprise.RepoHost = "git.corp.example"
	home := context.Context{Cwd: t.TempDir()}

	cases := []struct {
		name    string
		arg     string
		ctx     context.Context
		opt     Options
		wantURL string
		wantOK  bool
	}{
		{"issue short", "#225", repo, Options{}, "https://github.com/0froq/oo/issues/225", true},
		{"issue bare number", "225", repo, Options{}, "https://github.com/0froq/oo/issues/225", true},
		{"bare number outside repo", "225", home, Options{}, "", false},
		{"repo short inside repo", "void#225", repo, Options{}, "https://github.com/0froq/void/issues/225", true},
		{"repo short enterprise host", "void#225", enterprise, Options{}, "https://git.corp.example/0froq/void/issues/225", true},
		{"repo short outside repo", "void#225", home, Options{}, "", false},
		{"repo ref inside repo", "void-zero/void#225", repo, Options{}, "https://github.com/void-zero/void/issues/225", true},
		{"repo ref enterprise host", "void-zero/void#225", enterprise, Options{}, "https://git.corp.example/void-zero/void/issues/225", true},
		{"repo ref outside repo", "void-zero/void#225", home, Options{}, "https://github.com/void-zero/void/issues/225", true},
		{"repo home", "0froq/oo", home, Options{}, "https://github.com/0froq/oo", true},
		{"pr", "pr", repo, Options{}, "https://github.com/0froq/oo/pulls?q=is:pr+head:0froq:feat%2Fx", true},
		{"branch", "branch", repo, Options{}, "https://github.com/0froq/oo/tree/feat/x", true},
		{"commit", "commit", repo, Options{}, "https://github.com/0froq/oo/commit/feat/x", true},
		{"repo keyword", "repo", repo, Options{}, "https://github.com/0froq/oo", true},
		{"port", ":3000", home, Options{}, "http://localhost:3000", true},
		{"url with scheme", "https://example.com/x?a=1", home, Options{}, "https://example.com/x?a=1", true},
		{"bare host", "example.com", home, Options{}, "https://example.com", true},
		{"bare host with path", "example.com/a", home, Options{}, "https://example.com/a", true},
		{"gh flag on a host", "example.com", home, Options{Group: "github"}, "", false},
		{"gh flag on repo ref", "void-zero/void#225", home, Options{Group: "github"}, "https://github.com/void-zero/void/issues/225", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			res, ok := Resolve(tc.arg, tc.ctx, Presets(), tc.opt)
			if ok != tc.wantOK {
				t.Fatalf("ok = %v, want %v (rule %s)", ok, tc.wantOK, res.Rule.Name)
			}
			if ok && res.Target.URL != tc.wantURL {
				t.Fatalf("url = %q, want %q (rule %s)", res.Target.URL, tc.wantURL, res.Rule.Name)
			}
		})
	}
}

func TestPresetPathBeatsURLAndKeywords(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "foo.com"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "pr"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "a.ts"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	ctx := context.Context{Cwd: dir, RepoHost: "github.com", RepoOwner: "o", RepoName: "r", Branch: "main"}

	res, ok := Resolve("foo.com", ctx, Presets(), Options{})
	if !ok || res.Target.Kind != KindPath || res.Target.Path != filepath.Join(dir, "foo.com") {
		t.Fatalf("foo.com = %+v %v", res.Target, ok)
	}
	res, ok = Resolve("pr", ctx, Presets(), Options{})
	if !ok || res.Target.Kind != KindPath || res.Target.Path != filepath.Join(dir, "pr") {
		t.Fatalf("pr = %+v %v", res.Target, ok)
	}
	res, ok = Resolve("a.ts:7", ctx, Presets(), Options{})
	if !ok || res.Target.Kind != KindPath || res.Target.Path != filepath.Join(dir, "a.ts") || res.Target.Line != 7 || res.Target.Handler != "editor" {
		t.Fatalf("a.ts:7 = %+v %v", res.Target, ok)
	}
	res, ok = Resolve("a.ts", ctx, Presets(), Options{})
	if !ok || res.Target.Kind != KindPath || res.Rule.Name != "path-exists" {
		t.Fatalf("a.ts = %+v %v", res, ok)
	}
}

func TestPresetDotResolvesToDirectory(t *testing.T) {
	dir := t.TempDir()
	res, ok := Resolve(".", context.Context{Cwd: dir}, Presets(), Options{})
	if !ok || res.Target.Kind != KindPath || res.Target.Path != dir || res.Target.Handler != "" {
		t.Fatalf("got %+v %v", res, ok)
	}
}

func TestBranchEncoded(t *testing.T) {
	c := context.Context{Branch: "feat/x y"}
	if got := c.Value("branch.encoded"); got != "feat%2Fx+y" {
		t.Fatalf("branch.encoded = %q", got)
	}
	if got := (context.Context{}).Value("branch.encoded"); got != "" {
		t.Fatalf("empty branch.encoded = %q", got)
	}
}
