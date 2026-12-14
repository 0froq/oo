package check

import (
	"regexp"
	"strings"
	"testing"

	"github.com/0froq/oo/internal/rules"
)

func TestSampleMatchesItsRegex(t *testing.T) {
	patterns := []string{
		`^#(\d+)$`,
		`^#?(\d+)$`,
		`^(.+?):(\d+)(?::(\d+))?$`,
		`^[a-zA-Z][a-zA-Z0-9+.-]*://\S*$`,
		`^[\w-]+(\.[\w-]+)+(/\S*)?$`,
		`^:(\d{1,5})$`,
		`^([\w.-]+)/([\w.-]+)#(\d+)$`,
		`^(foo|bar)$`,
		`^x{2,4}$`,
	}
	for _, p := range patterns {
		re := regexp.MustCompile(p)
		s := Sample(re)
		if s == "" {
			t.Errorf("%s: empty sample", p)
			continue
		}
		if !rules.FullMatch(re, s) {
			t.Errorf("%s: sample %q does not match", p, s)
		}
	}
}

func TestSampleImpossibleRegex(t *testing.T) {
	re := regexp.MustCompile(`a^b`)
	if s := Sample(re); s != "" && !rules.FullMatch(re, s) {
		t.Fatalf("bad sample %q", s)
	}
}

func parseRules(t *testing.T, src string) []rules.Rule {
	t.Helper()
	cfg, err := rules.Parse([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	return cfg.Rules
}

func TestShadowReportsBroadEarlierRule(t *testing.T) {
	rulesList := parseRules(t, `
[[rule]]
name = "catch-all"
match = '^.*$'
url = "https://catch"

[[rule]]
name = "specific"
match = '^abc$'
url = "https://abc"
`)
	shadows := Shadow(rulesList)
	if len(shadows) != 1 {
		t.Fatalf("shadows = %+v", shadows)
	}
	if shadows[0].Rule.Name != "specific" || shadows[0].By.Name != "catch-all" || shadows[0].Sample != "abc" {
		t.Fatalf("shadow = %+v", shadows[0])
	}
}

func TestShadowIgnoresComplementaryWhen(t *testing.T) {
	rulesList := parseRules(t, `
[[rule]]
name = "in-repo"
when = "git"
match = '^a$'
url = "https://repo/{repo.owner}"

[[rule]]
name = "fallback"
match = '^a$'
url = "https://fallback"
`)
	if got := Shadow(rulesList); len(got) != 0 {
		t.Fatalf("shadows = %+v", got)
	}
}

func TestShadowSameWhenReports(t *testing.T) {
	rulesList := parseRules(t, `
[[rule]]
name = "first"
when = "git"
match = '^a$'
url = "https://one/{repo.owner}"

[[rule]]
name = "second"
when = "git"
match = '^a$'
url = "https://two/{repo.owner}"
`)
	got := Shadow(rulesList)
	if len(got) != 1 || got[0].Rule.Name != "second" {
		t.Fatalf("shadows = %+v", got)
	}
}

func TestShadowUnconditionalBeatsConditional(t *testing.T) {
	rulesList := parseRules(t, `
[[rule]]
name = "always"
match = '^a$'
url = "https://always"

[[rule]]
name = "when-git"
when = "git"
match = '^a$'
url = "https://repo/{repo.owner}"
`)
	got := Shadow(rulesList)
	if len(got) != 1 || got[0].Rule.Name != "when-git" {
		t.Fatalf("shadows = %+v", got)
	}
}

func TestShadowCleanPresets(t *testing.T) {
	// A user rule that only matches a specific string must not be shadowed by
	// any preset, and presets must not shadow each other.
	user := parseRules(t, `
[[rule]]
name = "my-linear"
match = '^LIN-(\d+)$'
url = "https://linear.app/team/issue/LIN-{1}"
`)
	all := append(user, rules.Presets()...)
	shadows := Shadow(all)
	// url-host's sample may contain a dot; my-linear does not match it.
	for _, sh := range shadows {
		if strings.Contains(sh.Sample, "LIN-") {
			t.Fatalf("unexpected shadow %+v", sh)
		}
	}
	if len(shadows) != 0 {
		t.Fatalf("presets should not shadow each other: %+v", shadows)
	}
}
