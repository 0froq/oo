package handler

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/0froq/oo/internal/rules"
)

// Runner runs one argv and waits for it.
type Runner func(argv []string, stdin io.Reader, stdout, stderr io.Writer) error

// ExecRunner is the real runner.
func ExecRunner(argv []string, stdin io.Reader, stdout, stderr io.Writer) error {
	cmd := exec.Command(argv[0], argv[1:]...)
	cmd.Stdin = stdin
	cmd.Stdout = stdout
	cmd.Stderr = stderr
	return cmd.Run()
}

// Env is everything opening needs from outside.
type Env struct {
	GOOS     string
	Handlers rules.Handlers
	Getenv   func(string) string
	Run      Runner
	Stdin    io.Reader
	Stdout   io.Writer
	Stderr   io.Writer
}

// Effective returns the handler name for a target. The --in flag beats the
// rule's own handler, which beats the file/directory default.
func Effective(t rules.Target, override string) string {
	if override != "" {
		return override
	}
	if t.Kind == rules.KindCmd {
		return "cmd"
	}
	if t.Handler != "" {
		return t.Handler
	}
	switch t.Kind {
	case rules.KindURL:
		return "browser"
	case rules.KindPath:
		if info, err := os.Stat(t.Path); err == nil && info.IsDir() {
			return "finder"
		}
		return "editor"
	case rules.KindCmd:
		return "cmd"
	}
	return ""
}

// PrintLine is the one-line stdout form of a target.
func PrintLine(t rules.Target) string {
	switch t.Kind {
	case rules.KindURL:
		return t.URL
	case rules.KindPath:
		s := t.Path
		if t.Line > 0 {
			s += ":" + strconv.Itoa(t.Line)
			if t.Col > 0 {
				s += ":" + strconv.Itoa(t.Col)
			}
		}
		return s
	case rules.KindCmd:
		return strings.Join(t.Cmd, " ")
	}
	return ""
}

// Open performs the target through the named handler.
func Open(t rules.Target, name string, env Env) error {
	if env.Run == nil {
		env.Run = ExecRunner
	}
	if env.Getenv == nil {
		env.Getenv = os.Getenv
	}
	var argv []string
	switch name {
	case "print":
		_, err := fmt.Fprintln(env.Stdout, PrintLine(t))
		return err
	case "browser":
		if t.Kind != rules.KindURL {
			return fmt.Errorf("handler browser needs a URL target")
		}
		argv = browserArgv(env.GOOS, env.Handlers.Browser, t.URL)
	case "editor":
		if t.Kind != rules.KindPath {
			return fmt.Errorf("handler editor needs a path target")
		}
		argv = editorArgv(env, t)
	case "finder":
		if t.Kind != rules.KindPath {
			return fmt.Errorf("handler finder needs a path target")
		}
		argv = finderArgv(env.GOOS, t.Path)
	case "cmd":
		if t.Kind != rules.KindCmd {
			return fmt.Errorf("handler cmd needs a command target")
		}
		argv = t.Cmd
	default:
		return fmt.Errorf("unknown handler %q", name)
	}
	if err := env.Run(argv, env.Stdin, env.Stdout, env.Stderr); err != nil {
		return fmt.Errorf("%s %v: %w", name, argv, err)
	}
	return nil
}

func browserArgv(goos, app, url string) []string {
	switch goos {
	case "darwin":
		if app != "" {
			return []string{"open", "-a", app, url}
		}
		return []string{"open", url}
	case "windows":
		return []string{"rundll32", "url.dll,FileProtocolHandler", url}
	default:
		return []string{"xdg-open", url}
	}
}

func finderArgv(goos, path string) []string {
	switch goos {
	case "darwin":
		return []string{"open", "-R", path}
	case "windows":
		return []string{"explorer", "/select," + path}
	default:
		return []string{"xdg-open", filepath.Dir(path)}
	}
}

func editorArgv(env Env, t rules.Target) []string {
	tmpl := env.Handlers.Editor
	if tmpl == "" {
		tmpl = env.Getenv("VISUAL")
	}
	if tmpl == "" {
		tmpl = env.Getenv("EDITOR")
	}
	if tmpl == "" {
		switch env.GOOS {
		case "darwin":
			return []string{"open", t.Path}
		case "windows":
			return []string{"rundll32", "url.dll,FileProtocolHandler", t.Path}
		default:
			return []string{"xdg-open", t.Path}
		}
	}
	fields := strings.Fields(tmpl)
	hasPath := false
	out := make([]string, 0, len(fields)+1)
	for _, f := range fields {
		if strings.Contains(f, "{path}") {
			hasPath = true
		}
		nf := expandEditorField(f, t.Path, t.Line, t.Col)
		if nf == "" || !hasMeaning(nf) {
			continue
		}
		out = append(out, nf)
	}
	if !hasPath {
		out = append(out, t.Path)
	}
	return out
}

func expandEditorField(field, path string, line, col int) string {
	f := field
	if col <= 0 {
		f = dropToken(f, "{col}")
	} else {
		f = strings.ReplaceAll(f, "{col}", strconv.Itoa(col))
	}
	if line <= 0 {
		f = dropToken(f, "{line}")
	} else {
		f = strings.ReplaceAll(f, "{line}", strconv.Itoa(line))
	}
	f = strings.ReplaceAll(f, "{path}", path)
	return f
}

// dropToken removes an empty placeholder and one adjacent colon.
func dropToken(f, token string) string {
	for {
		idx := strings.Index(f, token)
		if idx < 0 {
			return f
		}
		before, after := f[:idx], f[idx+len(token):]
		if strings.HasSuffix(before, ":") {
			before = before[:len(before)-1]
		} else if strings.HasPrefix(after, ":") {
			after = after[1:]
		}
		f = before + after
	}
}

func hasMeaning(f string) bool {
	for _, r := range f {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '/' || r == '\\' || r == '.' || r == '~' || r == '_' {
			return true
		}
	}
	return false
}
