package check

import (
	"regexp"
	"regexp/syntax"
	"strings"

	"github.com/0froq/oo/internal/rules"
)

// Finding is one rule that can never win because an earlier rule also matches
// its sample.
type Finding struct {
	Rule   rules.Rule
	By     rules.Rule
	Sample string
}

// Sample builds one concrete string that fully matches re, or "" when the
// pattern matches nothing.
func Sample(re *regexp.Regexp) string {
	tree, err := syntax.Parse(re.String(), syntax.Perl)
	if err != nil {
		return ""
	}
	tree = tree.Simplify()
	var b strings.Builder
	if !gen(tree, &b) {
		return ""
	}
	out := b.String()
	if !rules.FullMatch(re, out) {
		return ""
	}
	return out
}

func gen(re *syntax.Regexp, b *strings.Builder) bool {
	switch re.Op {
	case syntax.OpLiteral:
		b.WriteString(string(re.Rune))
		return true
	case syntax.OpCharClass:
		if len(re.Rune) >= 2 {
			b.WriteRune(pickRune(re.Rune))
			return true
		}
		return false
	case syntax.OpAnyChar, syntax.OpAnyCharNotNL:
		b.WriteByte('a')
		return true
	case syntax.OpConcat:
		tmp := &strings.Builder{}
		for _, sub := range re.Sub {
			if !gen(sub, tmp) {
				return false
			}
		}
		b.WriteString(tmp.String())
		return true
	case syntax.OpAlternate:
		return gen(re.Sub[0], b)
	case syntax.OpCapture:
		return gen(re.Sub[0], b)
	case syntax.OpStar, syntax.OpQuest:
		return true
	case syntax.OpPlus:
		return gen(re.Sub[0], b)
	case syntax.OpRepeat:
		for i := 0; i < re.Min; i++ {
			if !gen(re.Sub[0], b) {
				return false
			}
		}
		return true
	case syntax.OpNoMatch:
		return false
	}
	return true
}

// pickRune picks an alphanumeric rune from a char class when there is one, so
// samples look like ordinary input.
func pickRune(ranges []rune) rune {
	for i := 0; i+1 < len(ranges); i += 2 {
		lo, hi := ranges[i], ranges[i+1]
		for _, cand := range []rune{'a', '0', 'A'} {
			if cand >= lo && cand <= hi {
				return cand
			}
		}
	}
	return ranges[0]
}

// Shadow reports every rule whose sample is also matched in full by an
// earlier rule that can fire under the same conditions.
func Shadow(all []rules.Rule) []Finding {
	samples := make([]string, len(all))
	for i, r := range all {
		if r.Regexp() != nil {
			samples[i] = Sample(r.Regexp())
		}
	}
	var out []Finding
	for i, later := range all {
		s := samples[i]
		if s == "" || later.Regexp() == nil {
			continue
		}
		for j := 0; j < i; j++ {
			earlier := all[j]
			if earlier.Regexp() == nil {
				continue
			}
			if !shadows(earlier, later) {
				continue
			}
			if rules.FullMatch(earlier.Regexp(), s) {
				out = append(out, Finding{Rule: later, By: earlier, Sample: s})
				break
			}
		}
	}
	return out
}

// shadows reports whether an earlier rule can fire wherever the later one can.
// A conditional rule followed by an unconditional one is a deliberate fallback,
// not a shadow.
func shadows(earlier, later rules.Rule) bool {
	ew := normalizeWhen(earlier.When)
	lw := normalizeWhen(later.When)
	if ew == "always" {
		return true
	}
	return ew == lw
}

func normalizeWhen(w string) string {
	if w == "" {
		return "always"
	}
	return w
}
