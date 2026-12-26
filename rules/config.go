package rules

import (
	"os"
	"path/filepath"
	"strings"
)

// ConfigPath resolves the rules file path from an explicit flag, OO_CONFIG,
// XDG_CONFIG_HOME, or HOME, matching the oo CLI.
func ConfigPath(flag string, getenv func(string) string) string {
	if getenv == nil {
		getenv = os.Getenv
	}
	home := getenv("HOME")
	if flag != "" {
		return expandHome(flag, home)
	}
	if v := getenv("OO_CONFIG"); v != "" {
		return expandHome(v, home)
	}
	if v := getenv("XDG_CONFIG_HOME"); v != "" {
		return filepath.Join(v, "oo", "config.toml")
	}
	return filepath.Join(home, ".config", "oo", "config.toml")
}

func expandHome(p, home string) string {
	if home == "" {
		return p
	}
	if p == "~" {
		return home
	}
	if strings.HasPrefix(p, "~/") {
		return filepath.Join(home, p[2:])
	}
	return p
}
