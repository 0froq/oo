package rules

import "regexp"

// Kind is what a matched rule produces.
type Kind int

const (
	KindURL Kind = iota + 1
	KindPath
	KindCmd
)

// Rule is one match pattern and the action it resolves to.
type Rule struct {
	Name    string
	Group   string
	Match   string
	When    string
	URL     string
	Path    string
	Line    string
	Col     string
	Cmd     []string
	Local   string
	Handler string

	re *regexp.Regexp
}

// Regexp is the compiled Match pattern.
func (r Rule) Regexp() *regexp.Regexp { return r.re }

// Target is what a rule resolves an argument to.
type Target struct {
	Kind    Kind
	URL     string
	Path    string
	Line    int
	Col     int
	Cmd     []string
	Handler string
	// Choices holds several matching local servers; the caller picks one and
	// fills URL.
	Choices []LocalServer
}

// LocalServer is one listening dev server returned by a LocalFinder.
type LocalServer struct {
	URL   string
	Label string
}

// LocalFinder resolves a local server target (repository name, owner/repo,
// worktree name or ".") to the servers listening for it.
type LocalFinder interface {
	Find(target string) ([]LocalServer, error)
}

// Handlers are the user-configurable open commands.
type Handlers struct {
	Browser string
	Editor  string
}

// Config is a parsed user rules file.
type Config struct {
	Rules    []Rule
	Handlers Handlers
}

// Options narrows the rules a lookup may use.
type Options struct {
	Group string
	Local LocalFinder
}

// Result is the winning rule and its target.
type Result struct {
	Rule   Rule
	Target Target
}

// Attempt records what one rule did, for trace and verbose output.
type Attempt struct {
	Rule    Rule
	Matched bool
	Reason  string
	Target  Target
}
