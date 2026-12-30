// Package local resolves localhost dev servers through the lo CLI.
package local

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"sync"
	"time"

	"github.com/trimwork/oo/rules"
)

// ErrUnavailable reports that the lo command could not be run.
var ErrUnavailable = errors.New("lo is not installed")

// Runner executes one command and returns its stdout.
type Runner func(ctx context.Context, dir, name string, args ...string) ([]byte, error)

// Client runs lo --json once and matches targets the same way lo open does.
type Client struct {
	Command string
	Dir     string
	Run     Runner

	once    sync.Once
	servers []server
	loadErr error
}

type payload struct {
	SchemaVersion int      `json:"schema_version"`
	Servers       []server `json:"servers"`
}

type server struct {
	Port      int       `json:"port"`
	URL       string    `json:"url"`
	Repo      *repo     `json:"repo"`
	Branch    *string   `json:"branch"`
	Worktree  *worktree `json:"worktree"`
	IsCurrent bool      `json:"is_current"`
}

type repo struct {
	Name  string  `json:"name"`
	Owner *string `json:"owner"`
}

type worktree struct {
	IsWorktree bool    `json:"is_worktree"`
	Name       *string `json:"name"`
}

// Find matches a repository name, owner/repo, worktree name or "." against
// the servers reported by lo --json.
func (c *Client) Find(target string) ([]rules.LocalServer, error) {
	if c == nil {
		return nil, ErrUnavailable
	}
	target = strings.TrimSpace(target)
	if target == "" {
		return nil, nil
	}
	c.once.Do(c.load)
	if c.loadErr != nil {
		return nil, c.loadErr
	}
	lower := strings.ToLower(target)
	var out []rules.LocalServer
	for _, sv := range c.servers {
		if matches(sv, lower) {
			out = append(out, rules.LocalServer{URL: sv.url(), Label: sv.label()})
		}
	}
	return out, nil
}

func (c *Client) load() {
	command := strings.TrimSpace(c.Command)
	if command == "" {
		command = "lo"
	}
	run := c.Run
	if run == nil {
		run = osRun
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	data, err := run(ctx, c.Dir, command, "--json")
	if err != nil {
		if errors.Is(err, exec.ErrNotFound) {
			c.loadErr = fmt.Errorf("%w: %v", ErrUnavailable, err)
		} else {
			c.loadErr = err
		}
		return
	}
	var p payload
	if err := json.Unmarshal(data, &p); err != nil {
		c.loadErr = fmt.Errorf("lo json: %w", err)
		return
	}
	if p.SchemaVersion != 1 {
		c.loadErr = fmt.Errorf("lo json: unsupported schema_version %d", p.SchemaVersion)
		return
	}
	c.servers = p.Servers
}

func osRun(ctx context.Context, dir, name string, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	if dir != "" {
		cmd.Dir = dir
	}
	out, err := cmd.Output()
	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			msg := strings.TrimSpace(string(exitErr.Stderr))
			if msg != "" {
				return out, fmt.Errorf("%s: %w: %s", name, err, msg)
			}
		}
		return out, err
	}
	return out, nil
}

func matches(sv server, lower string) bool {
	if lower == "." {
		return sv.IsCurrent
	}
	if project, ref, ok := strings.Cut(lower, "@"); ok {
		return matchesProject(sv, project) && (matchesWorktree(sv, ref) || matchesBranch(sv, ref))
	}
	return matchesProject(sv, lower) || matchesWorktree(sv, lower)
}

func matchesProject(sv server, lower string) bool {
	if sv.Repo == nil || lower == "" {
		return false
	}
	if strings.ToLower(sv.Repo.Name) == lower {
		return true
	}
	if sv.Repo.Owner != nil && *sv.Repo.Owner != "" {
		if strings.ToLower(*sv.Repo.Owner+"/"+sv.Repo.Name) == lower {
			return true
		}
	}
	return false
}

func matchesWorktree(sv server, lower string) bool {
	if sv.Worktree == nil || !sv.Worktree.IsWorktree || sv.Worktree.Name == nil || lower == "" {
		return false
	}
	return strings.ToLower(*sv.Worktree.Name) == lower
}

func matchesBranch(sv server, lower string) bool {
	if sv.Branch == nil || lower == "" {
		return false
	}
	return strings.ToLower(strings.TrimSpace(*sv.Branch)) == lower
}

func (sv server) url() string {
	if u := strings.TrimSpace(sv.URL); u != "" {
		return u
	}
	return fmt.Sprintf("http://localhost:%d", sv.Port)
}

func (sv server) label() string {
	u := sv.url()
	if sv.Repo == nil || strings.TrimSpace(sv.Repo.Name) == "" {
		return u
	}
	name := sv.Repo.Name
	if sv.Repo.Owner != nil && strings.TrimSpace(*sv.Repo.Owner) != "" {
		name = *sv.Repo.Owner + "/" + name
	}
	if sv.Worktree != nil && sv.Worktree.IsWorktree && sv.Worktree.Name != nil && strings.TrimSpace(*sv.Worktree.Name) != "" {
		name += " [wt: " + *sv.Worktree.Name + "]"
	}
	return u + "  " + name
}
