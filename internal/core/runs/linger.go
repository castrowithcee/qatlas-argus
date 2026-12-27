package runs

import (
	"context"
	"os"
	"strconv"
	"strings"
)

// Linger reports whether the services of this user run without a login; run executes loginctl. loginctl fails
// for a user who neither is logged in nor lingers, which callers may read as no linger.
func Linger(ctx context.Context, run func(ctx context.Context, name string, args ...string) ([]byte, error)) (bool, error) {
	out, err := run(ctx, "loginctl", "show-user", strconv.Itoa(os.Getuid()), "--property=Linger")
	return err == nil && strings.TrimSpace(string(out)) == "Linger=yes", err
}
