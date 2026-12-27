package doctor

import (
	"context"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"

	kit "github.com/castrowithcee/qatlas-kit/doctor"
)

func TestTheRepairOfLingerTurnsItOn(t *testing.T) {
	home(t)
	id := strconv.Itoa(os.Getuid())
	on, did := "no", []string{}
	h := (&fakeHost{}).host("linux")
	h.UID = os.Getuid
	h.Installed = func(context.Context) (bool, error) { return true, nil }
	h.Output = func(_ context.Context, name string, args ...string) ([]byte, error) {
		if slices.Contains(args, "enable-linger") {
			did = append(did, name+" "+strings.Join(args, " "))
			on = "yes"
			return nil, nil
		}
		return []byte("Linger=" + on + "\n"), nil
	}
	n := &noted{}
	reg, r := repairing(t, t.TempDir(), h, n)
	rep := repairOf(t, r, "linger")
	if len(did) != 0 {
		t.Fatalf("the checks ran %v", did)
	}
	if err := rep.Run(context.Background()); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(did, []string{"loginctl --no-ask-password enable-linger " + id}) || did[0] != rep.Display[0] || len(n.did) != 0 {
		t.Errorf("ran %v and %v, plan %v", did, n.did, rep.Display)
	}
	want(t, rerun(t, reg), map[string]kit.Severity{"linger": kit.SeverityOK})
}
