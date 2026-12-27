package runs

import (
	"context"
	"encoding/json"
	"fmt"
	"runtime"
	"slices"
	"strings"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/core/mask"
	"github.com/castrowithcee/qatlas-argus/internal/core/vault"
)

// readValues asks the vault of the data directory; tests without a vault replace it.
var readValues = func(ctx context.Context, s *core.Store, projectID string) ([]vault.Value, error) {
	return vault.New(s.Dir()).Values(ctx, projectID)
}

// projectValues returns the values of the vault for a recipe of the project. No recipe runs without them: the error
// wraps vault.ErrLocked where the project needs values and the vault is locked.
func projectValues(ctx context.Context, s *core.Store, projectID, project string) ([]vault.Value, error) {
	values, err := readValues(ctx, s, projectID)
	if err != nil {
		return nil, fmt.Errorf("the project %q needs its values of the vault: %w", project, err)
	}
	return values, nil
}

// maskOf is the mask of the values for the log; nil for none.
func maskOf(values []vault.Value) *mask.Mask {
	var secrets [][]byte
	for _, v := range values {
		secrets = append(secrets, v.Secret)
	}
	return mask.New(secrets)
}

// withValues adds the values to an environment, each in place of a variable of the same name.
func withValues(env []string, values []vault.Value) []string {
	for _, v := range values {
		env = slices.DeleteFunc(env, func(kv string) bool {
			name, _, _ := strings.Cut(kv, "=")
			return name == v.Variable || runtime.GOOS == "windows" && strings.EqualFold(name, v.Variable)
		})
		env = append(env, v.Variable+"="+string(v.Secret))
	}
	return env
}

func variablesOf(values []vault.Value) []string {
	var names []string
	for _, v := range values {
		names = append(names, v.Variable)
	}
	return names
}

// encodeVariables is the stored form of the names of the variables a run got.
func encodeVariables(names []string) string { return encodeArgs(names) }

func decodeVariables(stored string) (names []string, err error) {
	if err = json.Unmarshal([]byte(stored), &names); len(names) == 0 {
		names = nil
	}
	return names, err
}
