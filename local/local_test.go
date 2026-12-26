package local

import (
	"context"
	"errors"
	"os/exec"
	"strings"
	"testing"
)

const sampleJSON = `{
  "schema_version": 1,
  "generated_at": "2026-12-27T00:00:00+08:00",
  "servers": [
    {"port": 3000, "url": "http://localhost:3000", "repo": {"name": "ghfs", "owner": "0froq", "root": "/work/ghfs", "subdir": ""}, "branch": "feat-login", "worktree": {"is_worktree": true, "name": "feat-responsive", "path": "/work/ghfs-wt"}, "is_current": true},
    {"port": 5173, "url": "", "repo": {"name": "ghfs", "owner": "0froq", "root": "/work/ghfs", "subdir": ""}, "branch": "main", "worktree": {"is_worktree": false, "name": null, "path": null}, "is_current": false},
    {"port": 8080, "url": "http://localhost:8080", "repo": null, "worktree": null, "is_current": false}
  ]
}`

func TestFindMatchesRepoOwnerWorktreeAndCurrent(t *testing.T) {
	var calls []string
	c := &Client{
		Command: "lo",
		Dir:     "/work",
		Run: func(ctx context.Context, dir, name string, args ...string) ([]byte, error) {
			calls = append(calls, dir+" "+name+" "+strings.Join(args, " "))
			return []byte(sampleJSON), nil
		},
	}
	servers, err := c.Find("ghfs")
	if err != nil || len(servers) != 2 {
		t.Fatalf("Find(ghfs) = %+v, %v, want two servers", servers, err)
	}
	if servers[0].URL != "http://localhost:3000" || servers[1].URL != "http://localhost:5173" {
		t.Fatalf("servers = %+v, want urls with fallback port", servers)
	}
	if !strings.Contains(servers[0].Label, "ghfs") || !strings.Contains(servers[0].Label, "feat-responsive") {
		t.Fatalf("label = %q, want repo and worktree", servers[0].Label)
	}
	if servers, err := c.Find("0FROQ/GHFS"); err != nil || len(servers) != 2 {
		t.Fatalf("Find(owner/repo) = %+v, %v, want two servers", servers, err)
	}
	if servers, err := c.Find("feat-responsive"); err != nil || len(servers) != 1 || servers[0].URL != "http://localhost:3000" {
		t.Fatalf("Find(worktree) = %+v, %v", servers, err)
	}
	if servers, err := c.Find("ghfs@feat-responsive"); err != nil || len(servers) != 1 || servers[0].URL != "http://localhost:3000" {
		t.Fatalf("Find(repo@worktree) = %+v, %v", servers, err)
	}
	if servers, err := c.Find("0FROQ/GHFS@FEAT-RESPONSIVE"); err != nil || len(servers) != 1 || servers[0].URL != "http://localhost:3000" {
		t.Fatalf("Find(owner/repo@worktree) = %+v, %v", servers, err)
	}
	if servers, err := c.Find("ghfs@main"); err != nil || len(servers) != 1 || servers[0].URL != "http://localhost:5173" {
		t.Fatalf("Find(repo@branch main) = %+v, %v, want main server", servers, err)
	}
	if servers, err := c.Find("0FROQ/GHFS@FEAT-LOGIN"); err != nil || len(servers) != 1 || servers[0].URL != "http://localhost:3000" {
		t.Fatalf("Find(owner/repo@branch) = %+v, %v, want worktree branch server", servers, err)
	}
	if servers, err := c.Find("ghfs@missing"); err != nil || len(servers) != 0 {
		t.Fatalf("Find(repo@missing) = %+v, %v, want none", servers, err)
	}
	if servers, err := c.Find("main"); err != nil || len(servers) != 0 {
		t.Fatalf("Find(branch alone) = %+v, %v, want none", servers, err)
	}
	if servers, err := c.Find("."); err != nil || len(servers) != 1 || servers[0].URL != "http://localhost:3000" {
		t.Fatalf("Find(.) = %+v, %v, want only current server", servers, err)
	}
	if servers, err := c.Find("missing"); err != nil || len(servers) != 0 {
		t.Fatalf("Find(missing) = %+v, %v, want none", servers, err)
	}
	if len(calls) != 1 || calls[0] != "/work lo --json" {
		t.Fatalf("calls = %v, want one cached lo --json in Dir", calls)
	}
}

func TestFindReportsMissingLo(t *testing.T) {
	c := &Client{Run: func(ctx context.Context, dir, name string, args ...string) ([]byte, error) {
		return nil, exec.ErrNotFound
	}}
	if _, err := c.Find("ghfs"); err == nil || !errors.Is(err, ErrUnavailable) {
		t.Fatalf("Find error = %v, want ErrUnavailable", err)
	}
}

func TestFindRejectsBadSchema(t *testing.T) {
	c := &Client{Run: func(ctx context.Context, dir, name string, args ...string) ([]byte, error) {
		return []byte(`{"schema_version":2,"servers":[]}`), nil
	}}
	if _, err := c.Find("ghfs"); err == nil {
		t.Fatal("Find with schema 2 succeeded, want error")
	}
}
