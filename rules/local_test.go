package rules

import (
	"strings"
	"testing"

	"github.com/trimwork/oo/context"
)

type fakeLocal struct {
	target  string
	servers []LocalServer
	err     error
}

func (f *fakeLocal) Find(target string) ([]LocalServer, error) {
	f.target = target
	return f.servers, f.err
}

func TestLocalPresetSingleAndMultiple(t *testing.T) {
	ctx := context.Context{Cwd: "/work"}
	fake := &fakeLocal{servers: []LocalServer{{URL: "http://localhost:3000", Label: "http://localhost:3000  ghfs"}}}
	res, ok := Resolve(":ghfs", ctx, Presets(), Options{Local: fake})
	if !ok || res.Rule.Name != "localhost-project" || res.Target.Kind != KindURL || res.Target.URL != "http://localhost:3000" {
		t.Fatalf("single local = %+v, %v", res, ok)
	}
	if fake.target != "ghfs" {
		t.Fatalf("finder target = %q, want ghfs", fake.target)
	}
	fake.servers = append(fake.servers, LocalServer{URL: "http://localhost:5173", Label: "http://localhost:5173  ghfs"})
	res, ok = Resolve(":0froq/ghfs", ctx, Presets(), Options{Local: fake})
	if !ok || len(res.Target.Choices) != 2 || res.Target.URL != "" {
		t.Fatalf("multiple local = %+v, %v", res, ok)
	}
	if port, ok := Resolve(":3000", ctx, Presets(), Options{Local: fake}); !ok || port.Rule.Name != "port" {
		t.Fatalf("port preset = %+v, %v, want port before local", port, ok)
	}
}

func TestLocalPresetWithoutFinderDoesNotMatch(t *testing.T) {
	res, ok, attempts := Trace(":ghfs", context.Context{Cwd: "/work"}, Presets(), Options{})
	if ok || res.Rule.Name != "" {
		t.Fatalf("local without finder = %+v, %v", res, ok)
	}
	var reason string
	for _, a := range attempts {
		if a.Rule.Name == "localhost-project" {
			reason = a.Reason
		}
	}
	if !strings.Contains(reason, "lo is not installed") {
		t.Fatalf("attempt reason = %q, want lo missing", reason)
	}
}

func TestLocalRuleParses(t *testing.T) {
	cfg := mustParse(t, `
[[rule]]
name = "my-server"
match = '^dev:(.+)$'
local = "{1}"
`)
	if len(cfg.Rules) != 1 || cfg.Rules[0].Local != "{1}" {
		t.Fatalf("rules = %+v, want local action", cfg.Rules)
	}
}
