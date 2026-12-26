package context

import (
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Detect builds a context for dir, reading the git repository when there is one.
func Detect(dir string) Context {
	c := Context{Cwd: dir}
	root := findGitRoot(dir)
	if root == "" {
		return c
	}
	if remote, err := git(root, "remote", "get-url", "origin"); err == nil {
		c.RepoHost, c.RepoOwner, c.RepoName = parseRemote(remote)
	}
	if branch, err := git(root, "symbolic-ref", "--short", "HEAD"); err == nil {
		c.Branch = branch
	} else if sha, err := git(root, "rev-parse", "--short", "HEAD"); err == nil {
		c.Branch = sha
	}
	return c
}

func findGitRoot(dir string) string {
	d := filepath.Clean(dir)
	for {
		if _, err := os.Stat(filepath.Join(d, ".git")); err == nil {
			return d
		}
		parent := filepath.Dir(d)
		if parent == d {
			return ""
		}
		d = parent
	}
}

func git(dir string, args ...string) (string, error) {
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	out, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

// parseRemote reads host, owner and name out of an origin URL. It accepts
// scp-like (git@host:owner/repo.git) and URL (https://host/owner/repo.git) forms.
func parseRemote(raw string) (host, owner, name string) {
	raw = strings.TrimSpace(raw)
	var rest string
	if strings.Contains(raw, "://") {
		u, err := url.Parse(raw)
		if err != nil {
			return "", "", ""
		}
		host = u.Hostname()
		rest = strings.TrimPrefix(u.Path, "/")
	} else {
		at := strings.Index(raw, "@")
		colon := strings.Index(raw, ":")
		if colon < 0 {
			return "", "", ""
		}
		if at >= 0 && at < colon {
			host = raw[at+1 : colon]
		} else {
			host = raw[:colon]
		}
		rest = raw[colon+1:]
		rest = strings.TrimPrefix(rest, "/")
	}
	rest = strings.TrimSuffix(rest, ".git")
	parts := strings.Split(rest, "/")
	if len(parts) < 2 || host == "" {
		return "", "", ""
	}
	name = parts[len(parts)-1]
	owner = strings.Join(parts[:len(parts)-1], "/")
	if owner == "" || name == "" {
		return "", "", ""
	}
	return host, owner, name
}
