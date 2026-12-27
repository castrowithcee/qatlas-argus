package core

import (
	"context"
	"sync"
)

// GitAccessReach is whether an access reaches the repository of a project.
type GitAccessReach struct {
	Access  GitAccess
	Project Project
	URL     string
	Reached bool
	// Problem says why not, with the way out.
	Problem string
	// Used is true when this is the access the project uses now.
	Used bool
}

// maxAccessChecks is how many servers are asked at once.
const maxAccessChecks = 4

// CheckGitAccess asks with the access with the ID or name for the repository of every project on its server,
// whatever its paths. Each question has a time limit.
func (s *Store) CheckGitAccess(ctx context.Context, ref string) ([]GitAccessReach, error) {
	a, err := s.FindGitAccess(ctx, ref)
	if err != nil {
		return nil, err
	}
	projects, err := s.Projects(ctx)
	if err != nil {
		return nil, err
	}
	return s.checkReach(ctx, []GitAccess{a}, projects)
}

// CheckProjectGitAccess asks with every access of the server of its remote for the repository of the named
// project: the ones that reach it are those to assign. Each question has a time limit.
func (s *Store) CheckProjectGitAccess(ctx context.Context, name string) ([]GitAccessReach, error) {
	p, err := s.FindProject(ctx, name)
	if err != nil {
		return nil, err
	}
	all, err := s.GitAccesses(ctx)
	if err != nil {
		return nil, err
	}
	return s.checkReach(ctx, all, []Project{p})
}

// checkReach tries each access on each project that is on its server.
func (s *Store) checkReach(ctx context.Context, accesses []GitAccess, projects []Project) ([]GitAccessReach, error) {
	all, err := s.GitAccesses(ctx)
	if err != nil {
		return nil, err
	}
	var out []GitAccessReach
	for _, p := range projects {
		remotes := remoteAddresses(ctx, p, p.RemoteName())
		used := selectAccess(all, p.GitAccess, remotes)
		for _, a := range accesses {
			if r, ok := a.servedOf(remotes); ok {
				out = append(out, GitAccessReach{Access: a, Project: p, URL: a.urlFor(r), Used: used.Access.ID == a.ID})
			}
		}
	}
	var wait sync.WaitGroup
	places := make(chan struct{}, maxAccessChecks)
	for i := range out {
		wait.Go(func() {
			places <- struct{}{}
			defer func() { <-places }()
			if _, err := s.accessRefs(ctx, out[i].Access, out[i].URL); err != nil {
				out[i].Problem = err.Error()
			} else {
				out[i].Reached = true
			}
		})
	}
	wait.Wait()
	return out, ctx.Err()
}
