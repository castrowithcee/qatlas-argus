//go:build windows

package runs

// limitArgv leaves argv alone: on Windows the job object of the run enforces the limits.
func limitArgv(argv []string, _ Limits) ([]string, string) { return argv, "" }
