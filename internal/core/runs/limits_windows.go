//go:build windows

package runs

// limitArgv leaves argv alone: on Windows the job object of the run enforces the limits.
func limitArgv(argv []string, _ Limits) ([]string, string) { return argv, "" }

// inService is for Linux only, where the service of qargus can run as a systemd unit.
func inService() bool { return false }

// UserManagerReachable is false: there is no systemd on Windows.
func UserManagerReachable() bool { return false }
