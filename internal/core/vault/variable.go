package vault

import (
	"slices"
	"strings"
)

// ownPrefix starts the variables a run sets itself, which no entry may replace.
const ownPrefix = "QARGUS_"

// The variables that decide which programs and libraries a process starts and loads, in upper case: the search path,
// the shell, the loader and the task runners.
var (
	startVariables = []string{"PATH", "PATHEXT", "COMSPEC", "SHELL", "SYSTEMROOT", "WINDIR", "IFS", "BASH_ENV", "BASHOPTS",
		"SHELLOPTS", "MAKEFLAGS", "GNUMAKEFLAGS", "MFLAGS", "MAKEFILES"}
	startPrefixes = []string{"LD_", "DYLD_", "JUST_"}
)

// checkVariable refuses the variables no value of the vault may set. Case does not matter, on every system.
func checkVariable(name string) error {
	name = strings.ToUpper(name)
	if strings.HasPrefix(name, ownPrefix) {
		return invalid("variables that start with %s belong to qargus", ownPrefix)
	}
	if slices.Contains(startVariables, name) || slices.ContainsFunc(startPrefixes, func(p string) bool { return strings.HasPrefix(name, p) }) {
		return invalid("the variable %s decides which programs start, so the vault cannot set it", name)
	}
	return nil
}
