package handler

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/0froq/oo/internal/rules"
)

func envWith(goos string, h rules.Handlers, vars map[string]string) (Env, *[][]string) {
	var calls [][]string
	e := Env{
		GOOS:     goos,
		Handlers: h,
		Getenv: func(k string) string {
			return vars[k]
		},
		Run: func(argv []string, stdin io.Reader, stdout, stderr io.Writer) error {
			calls = append(calls, argv)
			return nil
		},
	}
	return e, &calls
}

func TestBrowserArgv(t *testing.T) {
	cases := []struct {
		goos string
		app  string
		url  string
		want []string
	}{
		{"darwin", "", "https://x.com", []string{"open", "https://x.com"}},
		{"darwin", "Safari", "https://x.com", []string{"open", "-a", "Safari", "https://x.com"}},
		{"linux", "", "https://x.com", []string{"xdg-open", "https://x.com"}},
		{"linux", "Safari", "https://x.com", []string{"xdg-open", "https://x.com"}},
		{"windows", "", "https://x.com", []string{"rundll32", "url.dll,FileProtocolHandler", "https://x.com"}},
	}
	for _, tc := range cases {
		got := browserArgv(tc.goos, tc.app, tc.url)
		if !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s/%s: got %v, want %v", tc.goos, tc.app, got, tc.want)
		}
	}
}

func TestFinderArgv(t *testing.T) {
	cases := []struct {
		goos string
		path string
		want []string
	}{
		{"darwin", "/a/b.ts", []string{"open", "-R", "/a/b.ts"}},
		{"linux", "/a/b.ts", []string{"xdg-open", "/a"}},
		{"windows", `C:\a\b.ts`, []string{"explorer", `/select,C:\a\b.ts`}},
	}
	for _, tc := range cases {
		got := finderArgv(tc.goos, tc.path)
		if !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s: got %v, want %v", tc.goos, got, tc.want)
		}
	}
}

func TestEditorArgvTemplate(t *testing.T) {
	cases := []struct {
		name string
		tmpl string
		line int
		col  int
		want []string
	}{
		{"line", "code -g {path}:{line}", 42, 0, []string{"code", "-g", "/a/b.ts:42"}},
		{"no line drops colon", "code -g {path}:{line}", 0, 0, []string{"code", "-g", "/a/b.ts"}},
		{"line and col", "code -g {path}:{line}:{col}", 42, 7, []string{"code", "-g", "/a/b.ts:42:7"}},
		{"no col drops colon", "code -g {path}:{line}:{col}", 42, 0, []string{"code", "-g", "/a/b.ts:42"}},
		{"nothing drops both", "code -g {path}:{line}:{col}", 0, 0, []string{"code", "-g", "/a/b.ts"}},
		{"plus line", "nvim {path} +{line}", 42, 0, []string{"nvim", "/a/b.ts", "+42"}},
		{"plus line dropped", "nvim {path} +{line}", 0, 0, []string{"nvim", "/a/b.ts"}},
		{"no {path} appends it", "subl", 0, 0, []string{"subl", "/a/b.ts"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			env, _ := envWith("darwin", rules.Handlers{Editor: tc.tmpl}, nil)
			got := editorArgv(env, rules.Target{Kind: rules.KindPath, Path: "/a/b.ts", Line: tc.line, Col: tc.col})
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}

func TestEditorArgvEnvFallback(t *testing.T) {
	target := rules.Target{Kind: rules.KindPath, Path: "/a/b.ts"}

	env, _ := envWith("darwin", rules.Handlers{}, map[string]string{"VISUAL": "nvim", "EDITOR": "vim"})
	if got := editorArgv(env, target); !reflect.DeepEqual(got, []string{"nvim", "/a/b.ts"}) {
		t.Fatalf("VISUAL: got %v", got)
	}
	env, _ = envWith("darwin", rules.Handlers{}, map[string]string{"EDITOR": "vim -u NONE"})
	if got := editorArgv(env, target); !reflect.DeepEqual(got, []string{"vim", "-u", "NONE", "/a/b.ts"}) {
		t.Fatalf("EDITOR: got %v", got)
	}
	env, _ = envWith("darwin", rules.Handlers{}, nil)
	if got := editorArgv(env, target); !reflect.DeepEqual(got, []string{"open", "/a/b.ts"}) {
		t.Fatalf("default darwin: got %v", got)
	}
	env, _ = envWith("linux", rules.Handlers{}, nil)
	if got := editorArgv(env, target); !reflect.DeepEqual(got, []string{"xdg-open", "/a/b.ts"}) {
		t.Fatalf("default linux: got %v", got)
	}
}

func TestPrintLine(t *testing.T) {
	cases := []struct {
		target rules.Target
		want   string
	}{
		{rules.Target{Kind: rules.KindURL, URL: "https://x.com"}, "https://x.com"},
		{rules.Target{Kind: rules.KindPath, Path: "/a/b.ts"}, "/a/b.ts"},
		{rules.Target{Kind: rules.KindPath, Path: "/a/b.ts", Line: 42}, "/a/b.ts:42"},
		{rules.Target{Kind: rules.KindPath, Path: "/a/b.ts", Line: 42, Col: 7}, "/a/b.ts:42:7"},
		{rules.Target{Kind: rules.KindCmd, Cmd: []string{"git", "log", "--oneline"}}, "git log --oneline"},
	}
	for _, tc := range cases {
		if got := PrintLine(tc.target); got != tc.want {
			t.Errorf("PrintLine(%+v) = %q, want %q", tc.target, got, tc.want)
		}
	}
}

func TestOpenPrintWritesStdoutOnly(t *testing.T) {
	var out, errb bytes.Buffer
	env, calls := envWith("darwin", rules.Handlers{}, nil)
	env.Stdout = &out
	env.Stderr = &errb
	err := Open(rules.Target{Kind: rules.KindURL, URL: "https://x.com"}, "print", env)
	if err != nil {
		t.Fatal(err)
	}
	if out.String() != "https://x.com\n" {
		t.Fatalf("stdout = %q", out.String())
	}
	if errb.Len() != 0 || len(*calls) != 0 {
		t.Fatalf("stderr = %q calls = %v", errb.String(), *calls)
	}
}

func TestOpenBrowserRunsArgv(t *testing.T) {
	env, calls := envWith("darwin", rules.Handlers{}, nil)
	var out bytes.Buffer
	env.Stdout = &out
	err := Open(rules.Target{Kind: rules.KindURL, URL: "https://x.com"}, "browser", env)
	if err != nil {
		t.Fatal(err)
	}
	if len(*calls) != 1 || (*calls)[0][0] != "open" || (*calls)[0][1] != "https://x.com" {
		t.Fatalf("calls = %v", *calls)
	}
}

func TestOpenUsesConfigBrowserApp(t *testing.T) {
	env, calls := envWith("darwin", rules.Handlers{Browser: "Arc"}, nil)
	var out bytes.Buffer
	env.Stdout = &out
	if err := Open(rules.Target{Kind: rules.KindURL, URL: "https://x.com"}, "browser", env); err != nil {
		t.Fatal(err)
	}
	want := []string{"open", "-a", "Arc", "https://x.com"}
	if !reflect.DeepEqual((*calls)[0], want) {
		t.Fatalf("calls = %v", *calls)
	}
}

func TestOpenWrapsRunnerError(t *testing.T) {
	env, _ := envWith("darwin", rules.Handlers{}, nil)
	env.Run = func([]string, io.Reader, io.Writer, io.Writer) error {
		return errors.New("boom")
	}
	err := Open(rules.Target{Kind: rules.KindURL, URL: "https://x.com"}, "browser", env)
	if err == nil || !strings.Contains(err.Error(), "boom") {
		t.Fatalf("err = %v", err)
	}
}

func TestOpenUnknownHandler(t *testing.T) {
	env, _ := envWith("darwin", rules.Handlers{}, nil)
	if err := Open(rules.Target{Kind: rules.KindURL, URL: "https://x.com"}, "teleport", env); err == nil {
		t.Fatal("want error")
	}
}

func TestEffective(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "f.ts")
	if err := os.WriteFile(file, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := Effective(rules.Target{Kind: rules.KindURL, URL: "https://x"}, ""); got != "browser" {
		t.Errorf("url = %q", got)
	}
	if got := Effective(rules.Target{Kind: rules.KindPath, Path: file}, ""); got != "editor" {
		t.Errorf("file = %q", got)
	}
	if got := Effective(rules.Target{Kind: rules.KindPath, Path: dir}, ""); got != "finder" {
		t.Errorf("dir = %q", got)
	}
	if got := Effective(rules.Target{Kind: rules.KindPath, Path: file, Handler: "finder"}, ""); got != "finder" {
		t.Errorf("rule handler = %q", got)
	}
	if got := Effective(rules.Target{Kind: rules.KindPath, Path: file, Handler: "finder"}, "editor"); got != "editor" {
		t.Errorf("override = %q", got)
	}
	if got := Effective(rules.Target{Kind: rules.KindCmd, Cmd: []string{"x"}}, ""); got != "cmd" {
		t.Errorf("cmd = %q", got)
	}
}

func TestWindowsBrowserAvoidsCmdExe(t *testing.T) {
	url := "https://example.com/?a=1&b=2"
	got := browserArgv("windows", "", url)
	for _, a := range got {
		if strings.Contains(a, "cmd") {
			t.Fatalf("windows browser must not go through cmd.exe: %v", got)
		}
	}
	if got[len(got)-1] != url {
		t.Fatalf("url missing: %v", got)
	}
}

func TestOpenRejectsMismatchedHandler(t *testing.T) {
	env, _ := envWith("darwin", rules.Handlers{}, nil)
	if err := Open(rules.Target{Kind: rules.KindPath, Path: "/a"}, "browser", env); err == nil {
		t.Fatal("browser on path must fail")
	}
	if err := Open(rules.Target{Kind: rules.KindURL, URL: "https://x"}, "finder", env); err == nil {
		t.Fatal("finder on url must fail")
	}
	if err := Open(rules.Target{Kind: rules.KindCmd, Cmd: []string{"x"}}, "editor", env); err == nil {
		t.Fatal("editor on cmd must fail")
	}
}
