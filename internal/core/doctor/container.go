package doctor

import (
	"context"
	"strings"

	kit "github.com/castrowithcee/qatlas-kit/doctor"
)

// container reports the container runtimes and whether they run without root. It never runs podman, whose
// first command creates its storage in the home of the user; podman runs rootless for every user but root.
func (c *checker) container(ctx context.Context) ([]kit.Finding, error) {
	var out []kit.Finding
	for _, name := range []string{"docker", "podman"} {
		if _, err := c.host.LookPath(name); err != nil {
			continue
		}
		id := "container." + name
		rootful := c.host.UID() == 0
		switch {
		case c.host.GOOS != "linux":
			out = append(out, ok(id, name, c.msg(CauseContainerVM)))
			continue
		case name == "docker":
			info, err := c.host.Output(ctx, name, "info", "--format", "{{json .SecurityOptions}}")
			if err != nil {
				out = append(out, unchecked(id, name, c.msg(ReasonContainerDown)))
				continue
			}
			rootful = !strings.Contains(string(info), "rootless")
		}
		if rootful {
			out = append(out, finding(id, kit.SeverityInfo, name, c.msg(CauseRootful), c.msg(NextRootful)))
		} else {
			out = append(out, ok(id, name, ""))
		}
	}
	if out == nil {
		out = []kit.Finding{finding("container", kit.SeverityInfo, c.msg(TitleContainer), c.msg(CauseNoContainer), c.msg(NextNoContainer))}
	}
	return out, nil
}
