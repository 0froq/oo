package rules

// Presets are the builtin rules, in matching order.
func Presets() []Rule {
	specs := []Rule{
		{Name: "path-line", Match: `^(.+?):(\d+)(?::(\d+))?$`, When: "path", Path: "{1}", Line: "{2}", Col: "{3}", Handler: "editor"},
		{Name: "path-exists", Match: `^.+$`, When: "path", Path: "{arg}"},
		{Name: "url-scheme", Match: `^[a-zA-Z][a-zA-Z0-9+.-]*://\S*$`, URL: "{arg}"},
		{Name: "url-host", Match: `^[\w-]+(\.[\w-]+)+(/\S*)?$`, URL: "https://{arg}"},
		{Name: "port", Match: `^:(\d{1,5})$`, When: "port", URL: "http://localhost:{1}"},
		{Name: "github-issue", Group: "github", Match: `^#?(\d+)$`, When: "git", URL: "https://{repo.host}/{repo.owner}/{repo.name}/issues/{1}"},
		{Name: "github-repo-short", Group: "github", Match: `^([\w.-]+)#(\d+)$`, When: "git", URL: "https://{repo.host}/{repo.owner}/{1}/issues/{2}"},
		{Name: "github-repo-ref", Group: "github", Match: `^([\w.-]+)/([\w.-]+)#(\d+)$`, When: "git", URL: "https://{repo.host}/{1}/{2}/issues/{3}"},
		{Name: "github-repo-ref-public", Group: "github", Match: `^([\w.-]+)/([\w.-]+)#(\d+)$`, URL: "https://github.com/{1}/{2}/issues/{3}"},
		{Name: "github-repo", Group: "github", Match: `^([\w.-]+)/([\w.-]+)$`, URL: "https://github.com/{1}/{2}"},
		{Name: "github-pr", Group: "github", Match: `^pr$`, When: "git", URL: "https://{repo.host}/{repo.owner}/{repo.name}/pulls?q=is:pr+head:{repo.owner}:{branch.encoded}"},
		{Name: "github-branch", Group: "github", Match: `^branch$`, When: "git", URL: "https://{repo.host}/{repo.owner}/{repo.name}/tree/{branch}"},
		{Name: "github-commit", Group: "github", Match: `^commit$`, When: "git", URL: "https://{repo.host}/{repo.owner}/{repo.name}/commit/{branch}"},
		{Name: "github-home", Group: "github", Match: `^repo$`, When: "git", URL: "https://{repo.host}/{repo.owner}/{repo.name}"},
	}
	for i := range specs {
		if err := compile(&specs[i]); err != nil {
			panic("preset " + specs[i].Name + ": " + err.Error())
		}
	}
	return specs
}
