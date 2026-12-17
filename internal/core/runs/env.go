package runs

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-kit/fileretry"
)

// recipeVars are the names of the variables a recipe gets from its run; the same names of the environment of
// the process are replaced, so nothing from outside passes for them.
var recipeVars = []string{"QARGUS_RUN", "QARGUS_RUN_SLUG", "QARGUS_PROJECT", "QARGUS_RECIPE", "QARGUS_COMMIT", "QARGUS_TMP"}

// tmpDir is the temporary directory of a run, which the run owns and removes when it ends.
func tmpDir(s *core.Store, id string) string { return filepath.Join(s.Dir(), "tmp", id) }

// removeTmp removes the temporary directory of a run, trying again where a file is still locked.
func removeTmp(s *core.Store, id string) error {
	return fileretry.Do(func() error { return os.RemoveAll(tmpDir(s, id)) }, fileretry.Options{Transient: fileretry.Transient})
}

// runSlug is the run's short name for names of resources, such as a Compose project: lower-case letters, digits
// and "-", starting with a letter. The run ID is hexadecimal and unique.
func runSlug(id string) string { return "r" + id }

// recipeEnv is the environment of the recipe: that of the process plus the variables of the run, all of which
// are data. It is the one place where this environment is built; further variables belong here.
func (h *Handle) recipeEnv() []string {
	add := []string{"QARGUS_RUN=" + h.run.ID, "QARGUS_RUN_SLUG=" + runSlug(h.run.ID), "QARGUS_PROJECT=" + h.run.Project,
		"QARGUS_RECIPE=" + h.run.Recipe, "QARGUS_TMP=" + tmpDir(h.s, h.run.ID)}
	if h.run.Commit != "" {
		add = append(add, "QARGUS_COMMIT="+h.run.Commit)
	}
	add = append(add, portVars(h.ports)...)
	var env []string
	for _, kv := range os.Environ() {
		name, _, _ := strings.Cut(kv, "=")
		if !isRecipeVar(name) {
			env = append(env, kv)
		}
	}
	return append(env, add...)
}

// isRecipeVar reports whether name is one of recipeVars or a port variable; Windows ignores the case of names.
func isRecipeVar(name string) bool {
	fold := runtime.GOOS == "windows"
	if strings.HasPrefix(name, portEnvPrefix) || fold && strings.HasPrefix(strings.ToUpper(name), portEnvPrefix) {
		return true
	}
	for _, v := range recipeVars {
		if name == v || fold && strings.EqualFold(name, v) {
			return true
		}
	}
	return false
}

// makeTmp creates the temporary directory of the run, readable only by the user.
func (h *Handle) makeTmp() error {
	dir := tmpDir(h.s, h.run.ID)
	if err := os.MkdirAll(filepath.Dir(dir), 0o700); err != nil {
		return err
	}
	return os.Mkdir(dir, 0o700)
}
