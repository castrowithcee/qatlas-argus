package core

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
)

// GitAccessState says how the access of a project was found.
type GitAccessState string

// The outcomes of the choice.
const (
	// GitAccessNone: no access is for the remote; Git reaches it the way the user has set it up.
	GitAccessNone GitAccessState = "none"
	// GitAccessAssigned: the project names the access.
	GitAccessAssigned GitAccessState = "assigned"
	// GitAccessMatched: the access is the most exact one for the remote.
	GitAccessMatched GitAccessState = "matched"
	// GitAccessAmbiguous: several accesses are equally exact, so none is used and the remote is not reached.
	GitAccessAmbiguous GitAccessState = "ambiguous"
	// GitAccessUnusable: the project names an access that is not for its remote; the remote is not reached.
	GitAccessUnusable GitAccessState = "unusable"
)

// GitSelection is the access for the remote of a project and why it is this one.
type GitSelection struct {
	State GitAccessState
	// Access is the assigned or matched access.
	Access GitAccess
	// Path is the entry of Access.Paths that decided for a matched access; empty means the whole server.
	Path string
	// Candidates are the equally exact accesses of an ambiguous choice.
	Candidates []GitAccess
	// Server and Repository are those of the remote; empty when it is on no server reached by SSH or HTTPS.
	Server, Repository string
	// URL is the HTTPS address of the repository the access is used for.
	URL string
}

// Reason is the choice in one sentence.
func (g GitSelection) Reason() string {
	switch g.State {
	case GitAccessAssigned:
		return "assigned to the project"
	case GitAccessMatched:
		if g.Path == "" {
			return "matches the server " + g.Server
		}
		return "matches " + g.Path + " on " + g.Server
	case GitAccessAmbiguous, GitAccessUnusable:
		return g.Problem().Error()
	}
	if g.Server == "" {
		return "the remote is on no server reached by SSH or HTTPS"
	}
	return "no Git access is for " + g.Server + "/" + g.Repository
}

// Problem is why the remote cannot be reached with this choice, with the way out; nil when nothing is wrong.
func (g GitSelection) Problem() error {
	switch {
	case g.State == GitAccessAmbiguous:
		var names []string
		for _, a := range g.Candidates {
			names = append(names, a.Label())
		}
		return fmt.Errorf("these Git accesses match equally well: %s. Assign one to the project or narrow their paths", strings.Join(names, " and "))
	case g.State != GitAccessUnusable:
		return nil
	case g.Access.Name == "":
		return errors.New("the Git access assigned to the project no longer exists. Assign another one or take the assignment off")
	case g.Server == "":
		return fmt.Errorf("the Git access %s cannot be used: the remote is on no server reached by SSH or HTTPS. Take the assignment off", g.Access.Label())
	}
	return fmt.Errorf("the Git access %s is for %s only, but the remote is on %s. Assign an access of that server or take the assignment off",
		g.Access.Label(), strings.TrimPrefix(g.Access.Origin(), "https://"), g.Server)
}

// remoteAddress is a repository on a server.
type remoteAddress struct {
	ssh bool
	// host is in lower case; port is empty for the usual one.
	host, port, path string
}

// parseRemote reads an address Git reaches by SSH or HTTPS; ok is false for any other one.
func parseRemote(raw string) (r remoteAddress, ok bool) {
	r.ssh = isSSH(raw)
	path := ""
	if strings.Contains(raw, "://") {
		u, err := url.Parse(raw)
		if err != nil || !r.ssh && !strings.EqualFold(u.Scheme, "https") || strings.ContainsAny(raw, "?#") || !usablePort(u) {
			return r, false
		}
		r.host, r.port, path = u.Hostname(), httpsPort(u), u.Path
	} else {
		if !r.ssh {
			return r, false
		}
		r.host, path, _ = strings.Cut(raw, ":")
		r.host = r.host[strings.LastIndexByte(r.host, '@')+1:]
	}
	r.host = strings.ToLower(r.host)
	r.path, ok = repoPath(path)
	return r, ok && usableServer(r.host)
}

// repoPath is the path without empty parts. One that could lead elsewhere than it says is refused.
func repoPath(path string) (string, bool) {
	var parts []string
	for _, part := range strings.Split(path, "/") {
		switch part {
		case "":
			continue
		case ".", "..":
			return "", false
		}
		parts = append(parts, part)
	}
	path = strings.Join(parts, "/")
	return path, path != "" && plainText(path, maxAccessValue)
}

// serves reports whether the remote is on the server of the access.
func (a GitAccess) serves(r remoteAddress) bool {
	if r.host == a.Server && (r.ssh || r.port == "") {
		return true
	}
	return !r.ssh && "https://"+hostPort(r.host, r.port) == a.Origin()
}

// urlFor is the HTTPS address of a repository on the server of the access.
func (a GitAccess) urlFor(r remoteAddress) string {
	// Git splits a setting of its command line at the first "=".
	return a.Origin() + strings.ReplaceAll((&url.URL{Path: "/" + r.path}).EscapedPath(), "=", "%3D")
}

// match returns the most exact path of the access that covers the repository, and how many parts it has; the
// whole server has none, and -1 stands for no match. Whole parts are compared, regardless of case.
func (a GitAccess) match(repository string) (path string, parts int) {
	if len(a.Paths) == 0 {
		return "", 0
	}
	parts = -1
	repo := strings.Split(strings.TrimSuffix(repository, ".git"), "/")
	for _, p := range a.Paths {
		want := strings.Split(p, "/")
		if len(want) > parts && len(want) <= len(repo) && strings.EqualFold(p, strings.Join(repo[:len(want)], "/")) {
			path, parts = p, len(want)
		}
	}
	return path, parts
}

// remoteAddresses are the addresses of the remote: as the project has it and, where insteadOf changes it, as Git
// resolves it. The first one goes first, so that insteadOf does not move a repository away from its access.
func remoteAddresses(ctx context.Context, p Project, remote string) []remoteAddress {
	var out []remoteAddress
	set, _ := Git(ctx, p.Path, "config", "--get-all", "remote."+remote+".url") // fails when it is not set
	resolved, _ := Git(ctx, p.Path, "ls-remote", "--get-url", remote)
	for _, raw := range []string{set, resolved} {
		first, _, _ := strings.Cut(raw, "\n")
		if r, ok := parseRemote(strings.TrimSpace(first)); ok && (len(out) == 0 || out[0] != r) {
			out = append(out, r)
		}
	}
	return out
}

// GitAccessFor chooses the Git access for the remote of the project. It reaches no network.
func (s *Store) GitAccessFor(ctx context.Context, p Project) (GitSelection, error) {
	all, err := s.GitAccesses(ctx)
	if err != nil {
		return GitSelection{}, err
	}
	return selectAccess(all, p.GitAccess, remoteAddresses(ctx, p, p.RemoteName())), nil
}

// accessFor is GitAccessFor for a command that reaches the remote: a choice that must not be used is an error.
func (s *Store) accessFor(ctx context.Context, p Project, remote string) (GitSelection, error) {
	all, err := s.GitAccesses(ctx)
	if err != nil {
		return GitSelection{}, err
	}
	if len(all) == 0 && p.GitAccess == "" {
		return GitSelection{State: GitAccessNone}, nil
	}
	g := selectAccess(all, p.GitAccess, remoteAddresses(ctx, p, remote))
	return g, g.Problem()
}

func selectAccess(all []GitAccess, assigned string, remotes []remoteAddress) GitSelection {
	none := GitSelection{State: GitAccessNone}
	if len(remotes) > 0 {
		none.Server, none.Repository = remotes[0].host, remotes[0].path
	}
	if assigned != "" {
		g := none
		g.State, g.Access = GitAccessUnusable, GitAccess{ID: assigned}
		for _, a := range all {
			if a.ID == assigned {
				g.Access = a
				if r, ok := a.servedOf(remotes); ok {
					g.State, g.Server, g.Repository, g.URL = GitAccessAssigned, r.host, r.path, a.urlFor(r)
				}
			}
		}
		return g
	}
	for _, r := range remotes {
		if g := mostExact(all, r); g.State != GitAccessNone {
			return g
		}
	}
	return none
}

// servedOf is the first of the addresses that is on the server of the access.
func (a GitAccess) servedOf(remotes []remoteAddress) (remoteAddress, bool) {
	for _, r := range remotes {
		if a.serves(r) {
			return r, true
		}
	}
	return remoteAddress{}, false
}

func mostExact(all []GitAccess, r remoteAddress) GitSelection {
	g := GitSelection{State: GitAccessNone, Server: r.host, Repository: r.path}
	best := -1
	for _, a := range all {
		path, parts := a.match(r.path)
		switch {
		case !a.serves(r) || parts < 0 || parts < best:
		case parts == best:
			g.Candidates = append(g.Candidates, a)
		default:
			best, g.Path, g.Candidates = parts, path, []GitAccess{a}
		}
	}
	switch len(g.Candidates) {
	case 0:
	case 1:
		g.State, g.Access, g.Candidates = GitAccessMatched, g.Candidates[0], nil
		g.URL = g.Access.urlFor(r)
	default:
		g.State = GitAccessAmbiguous
	}
	return g
}

// GitAccessProjects are the projects that use the access with the ID or name now, assigned or found by their
// remote. It reaches no network.
func (s *Store) GitAccessProjects(ctx context.Context, ref string) ([]Project, error) {
	a, err := s.FindGitAccess(ctx, ref)
	if err != nil {
		return nil, err
	}
	projects, err := s.Projects(ctx)
	if err != nil {
		return nil, err
	}
	var out []Project
	for _, p := range projects {
		g, err := s.GitAccessFor(ctx, p)
		if err != nil {
			return nil, err
		}
		if g.Access.ID == a.ID {
			out = append(out, p)
		}
	}
	return out, nil
}
