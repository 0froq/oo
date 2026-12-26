package context

import "net/url"

// Context is everything a rule template can read about the caller.
type Context struct {
	Cwd       string
	Arg       string
	RepoHost  string
	RepoOwner string
	RepoName  string
	Branch    string
}

// Known reports whether name is a context variable a rule may use.
func Known(name string) bool {
	switch name {
	case "repo.host", "repo.owner", "repo.name", "branch", "branch.encoded", "cwd", "arg":
		return true
	}
	return false
}

// Value returns the value of a context variable, or "" when it has none.
func (c Context) Value(name string) string {
	switch name {
	case "repo.host":
		return c.RepoHost
	case "repo.owner":
		return c.RepoOwner
	case "repo.name":
		return c.RepoName
	case "branch":
		return c.Branch
	case "branch.encoded":
		if c.Branch == "" {
			return ""
		}
		return url.QueryEscape(c.Branch)
	case "cwd":
		return c.Cwd
	case "arg":
		return c.Arg
	}
	return ""
}
