package provision

import (
	"context"
	"errors"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/castrowithcee/qatlas-kit/userservice"
)

// TestEnableLinger: loginctl of the kit goes first, sudo only where that is refused, and with the ID of this user.
func TestEnableLinger(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	id := strconv.Itoa(os.Getuid())
	first := "loginctl --no-ask-password enable-linger " + id
	for name, c := range map[string]struct {
		refuses, ask, root bool
		sudoFails          bool
		sudo               string
		ok                 bool
	}{
		"allowed":                  {ok: true},
		"asked at the terminal":    {refuses: true, ask: true, sudo: "sudo loginctl enable-linger " + id, ok: true},
		"no terminal":              {refuses: true, sudo: "sudo -n loginctl enable-linger " + id, sudoFails: true},
		"root needs no sudo":       {refuses: true, root: true},
		"a wrong password at sudo": {refuses: true, ask: true, sudo: "sudo loginctl enable-linger " + id, sudoFails: true},
	} {
		t.Run(name, func(t *testing.T) {
			var asked []string
			u, err := userservice.New(userservice.Config{Program: "qargus"}, userservice.WithRunner(
				func(_ context.Context, name string, args ...string) ([]byte, error) {
					line := name + " " + strings.Join(args, " ")
					if line == first {
						asked = append(asked, line)
						if c.refuses {
							return nil, errors.New("refused")
						}
						return nil, nil
					}
					return []byte("Linger=no\n"), nil
				}))
			if err != nil {
				t.Fatal(err)
			}
			f := &fake{ask: c.ask, allowed: []string{c.sudo}, errs: map[string]error{}}
			if c.sudoFails {
				f.errs[c.sudo] = exit(1)
			}
			err = EnableLinger(context.Background(), u, f.runner(), c.root)
			var want []string
			if c.sudo != "" {
				want = []string{c.sudo}
			}
			if (err == nil) != c.ok || len(asked) != 1 || !slices.Equal(f.did, want) {
				t.Fatalf("error %v, asked %v, ran %v", err, asked, f.did)
			}
			var failed *Failed
			if c.sudoFails && (!errors.As(err, &failed) || failed.ByHand != "sudo loginctl enable-linger "+id) {
				t.Fatalf("error %v does not name the command", err)
			}
		})
	}
}
