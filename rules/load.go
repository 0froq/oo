package rules

import (
	"fmt"
	"os"
	"regexp"
	"strings"

	"github.com/BurntSushi/toml"
	"github.com/trimwork/oo/context"
)

var nameRe = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

type rawConfig struct {
	Rule     []rawRule `toml:"rule"`
	Handlers Handlers  `toml:"handlers"`
}

type rawRule struct {
	Name    string   `toml:"name"`
	Group   string   `toml:"group"`
	Match   string   `toml:"match"`
	When    string   `toml:"when"`
	URL     string   `toml:"url"`
	Path    string   `toml:"path"`
	Line    string   `toml:"line"`
	Col     string   `toml:"col"`
	Cmd     []string `toml:"cmd"`
	Local   string   `toml:"local"`
	Handler string   `toml:"handler"`
}

// Load reads a rules file. A missing file is an empty config, not an error.
func Load(path string) (Config, error) {
	if path == "" {
		return Config{}, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return Config{}, nil
		}
		return Config{}, err
	}
	return Parse(data)
}

// Parse decodes and validates a rules file.
func Parse(data []byte) (Config, error) {
	var raw rawConfig
	md, err := toml.Decode(string(data), &raw)
	if err != nil {
		return Config{}, fmt.Errorf("rules: %w", err)
	}
	if und := md.Undecoded(); len(und) > 0 {
		keys := make([]string, len(und))
		for i, k := range und {
			keys[i] = k.String()
		}
		return Config{}, fmt.Errorf("rules: unknown keys: %s", strings.Join(keys, ", "))
	}
	cfg := Config{Handlers: raw.Handlers}
	seen := map[string]bool{}
	for i, rr := range raw.Rule {
		r := Rule{
			Name:    rr.Name,
			Group:   rr.Group,
			Match:   rr.Match,
			When:    rr.When,
			URL:     rr.URL,
			Path:    rr.Path,
			Line:    rr.Line,
			Col:     rr.Col,
			Cmd:     rr.Cmd,
			Local:   rr.Local,
			Handler: rr.Handler,
		}
		if err := compile(&r); err != nil {
			return Config{}, fmt.Errorf("rule %d: %w", i+1, err)
		}
		if seen[r.Name] {
			return Config{}, fmt.Errorf("rule %d: duplicate name %q", i+1, r.Name)
		}
		seen[r.Name] = true
		cfg.Rules = append(cfg.Rules, r)
	}
	return cfg, nil
}

// Compile validates one rule and stores its compiled pattern.
func compile(r *Rule) error {
	if !nameRe.MatchString(r.Name) {
		return fmt.Errorf("invalid name %q", r.Name)
	}
	if r.Match == "" {
		return fmt.Errorf("%s: empty match", r.Name)
	}
	re, err := regexp.Compile(r.Match)
	if err != nil {
		return fmt.Errorf("%s: %w", r.Name, err)
	}
	r.re = re
	switch r.When {
	case "", "always", "git", "path", "port":
	default:
		return fmt.Errorf("%s: unknown when %q", r.Name, r.When)
	}
	switch r.Handler {
	case "", "browser", "editor", "finder":
	default:
		return fmt.Errorf("%s: unknown handler %q", r.Name, r.Handler)
	}
	actions := 0
	if r.URL != "" {
		actions++
	}
	if r.Path != "" {
		actions++
	}
	if len(r.Cmd) > 0 {
		actions++
	}
	if r.Local != "" {
		actions++
	}
	if actions != 1 {
		return fmt.Errorf("%s: need exactly one of url, path, cmd, local", r.Name)
	}
	if (r.Line != "" || r.Col != "") && r.Path == "" {
		return fmt.Errorf("%s: line and col need path", r.Name)
	}
	if r.Handler != "" && len(r.Cmd) > 0 {
		return fmt.Errorf("%s: handler does not apply to cmd", r.Name)
	}
	templates := []string{r.URL, r.Path, r.Line, r.Col, r.Local}
	templates = append(templates, r.Cmd...)
	for _, t := range templates {
		for _, name := range PlaceholderNames(t) {
			if !validPlaceholder(name, r) {
				return fmt.Errorf("%s: unknown placeholder {%s}", r.Name, name)
			}
		}
	}
	return nil
}

func validPlaceholder(name string, r *Rule) bool {
	if isDigits(name) {
		n := 0
		for _, ch := range name {
			n = n*10 + int(ch-'0')
		}
		return n >= 1 && n <= r.re.NumSubexp()
	}
	for _, got := range r.re.SubexpNames() {
		if got == name {
			return true
		}
	}
	return context.Known(name)
}

func isDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, ch := range s {
		if ch < '0' || ch > '9' {
			return false
		}
	}
	return true
}

// PlaceholderNames returns the placeholder names used in a template, in order.
func PlaceholderNames(t string) []string {
	var out []string
	for _, m := range placeholderRe.FindAllStringSubmatch(t, -1) {
		out = append(out, m[1])
	}
	return out
}

// HasPlaceholder reports whether a template mentions name.
func HasPlaceholder(t, name string) bool {
	return strings.Contains(t, "{"+name+"}")
}
