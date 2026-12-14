package rules

import (
	"regexp"

	"github.com/0froq/oo/internal/context"
)

var placeholderRe = regexp.MustCompile(`\{([A-Za-z0-9_.]+)\}`)

// capture is the named and positional capture values of one match.
type capture struct {
	pos   []string
	named map[string]string
}

func (c capture) get(name string) (string, bool) {
	if isDigits(name) {
		n := 0
		for _, ch := range name {
			n = n*10 + int(ch-'0')
		}
		if n < 1 || n >= len(c.pos) {
			return "", false
		}
		if c.pos[n] == "" {
			return "", false
		}
		return c.pos[n], true
	}
	v, ok := c.named[name]
	if !ok || v == "" {
		return "", false
	}
	return v, true
}

// expand fills placeholders in one template. missing is the first empty
// placeholder, and ok is false when there is one.
func expand(t string, caps capture, ctx context.Context) (out string, missing string, ok bool) {
	if t == "" {
		return "", "", true
	}
	var b []byte
	last := 0
	for _, m := range placeholderRe.FindAllStringSubmatchIndex(t, -1) {
		name := t[m[2]:m[3]]
		var val string
		if v, found := caps.get(name); found {
			val = v
		} else if context.Known(name) {
			val = ctx.Value(name)
			if val == "" {
				return "", name, false
			}
		} else {
			return "", name, false
		}
		b = append(b, t[last:m[0]]...)
		b = append(b, val...)
		last = m[1]
	}
	b = append(b, t[last:]...)
	return string(b), "", true
}

func capturesOf(r Rule, arg string, loc []int) capture {
	names := r.re.SubexpNames()
	pos := make([]string, len(loc)/2)
	named := map[string]string{}
	for i := 1; i < len(pos); i++ {
		start, end := loc[2*i], loc[2*i+1]
		v := ""
		if start >= 0 && end >= 0 {
			v = arg[start:end]
		}
		pos[i] = v
		if i < len(names) && names[i] != "" && v != "" {
			named[names[i]] = v
		}
	}
	return capture{pos: pos, named: named}
}
