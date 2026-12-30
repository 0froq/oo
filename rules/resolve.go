package rules

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"

	"github.com/trimwork/oo/context"
)

// Resolve returns the first rule that matches arg, if any.
func Resolve(arg string, ctx context.Context, all []Rule, opt Options) (Result, bool) {
	res, ok, _ := Trace(arg, ctx, all, opt)
	return res, ok
}

// isCaptureName reports whether name is a capture group of r.
func isCaptureName(r Rule, name string) bool {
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
	return false
}

// FullMatch reports whether re matches the whole of s.
func FullMatch(re *regexp.Regexp, s string) bool {
	loc := re.FindStringSubmatchIndex(s)
	return loc != nil && loc[0] == 0 && loc[1] == len(s)
}

// Trace walks every rule, records what each one did, and returns the first
// match. Reasoning strings are for error and trace output.
func Trace(arg string, ctx context.Context, all []Rule, opt Options) (Result, bool, []Attempt) {
	ctx.Arg = arg
	attempts := make([]Attempt, 0, len(all))
	for _, r := range all {
		t, reason := matchRule(r, arg, ctx, opt)
		a := Attempt{Rule: r, Reason: reason}
		if reason == "" {
			a.Matched = true
			a.Target = t
			attempts = append(attempts, a)
			return Result{Rule: r, Target: t}, true, attempts
		}
		attempts = append(attempts, a)
	}
	return Result{}, false, attempts
}

// matchRule returns the target when the rule matches, else a reason.
func matchRule(r Rule, arg string, ctx context.Context, opt Options) (Target, string) {
	if opt.Group != "" && r.Group != opt.Group {
		return Target{}, "group"
	}
	loc := r.re.FindStringSubmatchIndex(arg)
	if loc == nil || loc[0] != 0 || loc[1] != len(arg) {
		return Target{}, "no match"
	}
	caps := capturesOf(r, arg, loc)

	if r.When == "git" {
		if ctx.RepoOwner == "" || ctx.RepoName == "" {
			return Target{}, "when: git, no repository"
		}
	}
	if r.When == "port" {
		raw := arg
		if v, ok := caps.get("1"); ok {
			raw = v
		}
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1 || n > 65535 {
			return Target{}, "when: port, out of range"
		}
	}

	target := Target{Handler: r.Handler}
	switch {
	case r.URL != "":
		u, missing, ok := expand(r.URL, caps, ctx)
		if !ok {
			return Target{}, fmt.Sprintf("missing {%s}", missing)
		}
		target.Kind = KindURL
		target.URL = u
	case r.Path != "":
		p, missing, ok := expand(r.Path, caps, ctx)
		if !ok {
			return Target{}, fmt.Sprintf("missing {%s}", missing)
		}
		if !filepath.IsAbs(p) {
			p = filepath.Join(ctx.Cwd, p)
		}
		p = filepath.Clean(p)
		target.Kind = KindPath
		target.Path = p
		for _, f := range []struct {
			tmpl string
			dst  *int
			name string
		}{
			{r.Line, &target.Line, "line"},
			{r.Col, &target.Col, "col"},
		} {
			if f.tmpl == "" {
				continue
			}
			v, missing, ok := expand(f.tmpl, caps, ctx)
			if !ok {
				if isCaptureName(r, missing) {
					continue
				}
				return Target{}, fmt.Sprintf("missing {%s}", missing)
			}
			if v == "" {
				continue
			}
			n, err := strconv.Atoi(v)
			if err != nil || n < 0 {
				return Target{}, fmt.Sprintf("invalid %s %q", f.name, v)
			}
			*f.dst = n
		}
		if r.When == "path" {
			if _, err := os.Stat(p); err != nil {
				return Target{}, fmt.Sprintf("when: path, %s does not exist", p)
			}
		}
	case len(r.Cmd) > 0:
		argv := make([]string, 0, len(r.Cmd))
		for _, el := range r.Cmd {
			v, missing, ok := expand(el, caps, ctx)
			if !ok {
				return Target{}, fmt.Sprintf("missing {%s}", missing)
			}
			argv = append(argv, v)
		}
		target.Kind = KindCmd
		target.Cmd = argv
	case r.Local != "":
		name, missing, ok := expand(r.Local, caps, ctx)
		if !ok {
			return Target{}, fmt.Sprintf("missing {%s}", missing)
		}
		if opt.Local == nil {
			return Target{}, "when: local, lo is not installed"
		}
		servers, err := opt.Local.Find(name)
		if err != nil {
			return Target{}, fmt.Sprintf("when: local, %v", err)
		}
		if len(servers) == 0 {
			return Target{}, fmt.Sprintf("when: local, no server for %q", name)
		}
		target.Kind = KindURL
		if len(servers) == 1 {
			target.URL = servers[0].URL
		} else {
			target.Choices = servers
		}
	}
	if r.When == "path" && target.Kind != KindPath {
		return Target{}, "when: path, rule has no path"
	}
	return target, ""
}
