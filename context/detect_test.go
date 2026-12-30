package context

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func gitRun(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func newRepo(t *testing.T, remote string) string {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	dir := t.TempDir()
	gitRun(t, dir, "init", "-q", "-b", "main")
	if remote != "" {
		gitRun(t, dir, "remote", "add", "origin", remote)
	}
	return dir
}

func TestDetectOutsideRepo(t *testing.T) {
	dir := t.TempDir()
	c := Detect(dir)
	if c.Cwd != dir {
		t.Fatalf("Cwd = %q", c.Cwd)
	}
	if c.RepoHost != "" || c.RepoOwner != "" || c.RepoName != "" || c.Branch != "" {
		t.Fatalf("got %+v", c)
	}
}

func TestDetectSSHRemote(t *testing.T) {
	dir := newRepo(t, "git@github.com:void-zero/void.git")
	c := Detect(dir)
	if c.RepoHost != "github.com" || c.RepoOwner != "void-zero" || c.RepoName != "void" {
		t.Fatalf("got %+v", c)
	}
	if c.Branch != "main" {
		t.Fatalf("branch = %q", c.Branch)
	}
}

func TestDetectHTTPSRemote(t *testing.T) {
	dir := newRepo(t, "https://github.com/trimwork/oo.git")
	c := Detect(dir)
	if c.RepoHost != "github.com" || c.RepoOwner != "trimwork" || c.RepoName != "oo" {
		t.Fatalf("got %+v", c)
	}
}

func TestDetectSubdirectory(t *testing.T) {
	dir := newRepo(t, "https://git.example.com/team/sub/repo.git")
	sub := filepath.Join(dir, "a", "b")
	if err := exec.Command("mkdir", "-p", sub).Run(); err != nil {
		t.Fatal(err)
	}
	c := Detect(sub)
	if c.Cwd != sub {
		t.Fatalf("Cwd = %q", c.Cwd)
	}
	if c.RepoHost != "git.example.com" || c.RepoOwner != "team/sub" || c.RepoName != "repo" {
		t.Fatalf("got %+v", c)
	}
}

func TestDetectNoOrigin(t *testing.T) {
	dir := newRepo(t, "")
	c := Detect(dir)
	if c.RepoHost != "" || c.RepoOwner != "" || c.RepoName != "" {
		t.Fatalf("got %+v", c)
	}
	if c.Branch != "main" {
		t.Fatalf("branch = %q", c.Branch)
	}
}

func TestDetectDetachedHead(t *testing.T) {
	dir := newRepo(t, "https://github.com/trimwork/oo.git")
	gitRun(t, dir, "-c", "user.email=a@b.c", "-c", "user.name=n", "commit", "-q", "--allow-empty", "-m", "init")
	gitRun(t, dir, "checkout", "-q", "--detach")
	sha := gitRun(t, dir, "rev-parse", "--short", "HEAD")
	c := Detect(dir)
	if c.Branch != sha {
		t.Fatalf("branch = %q, want %q", c.Branch, sha)
	}
}
