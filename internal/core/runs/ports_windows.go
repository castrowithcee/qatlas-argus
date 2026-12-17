package runs

import "net"

// listenConfig is the plain one: Go sets no SO_REUSEADDR on Windows, and a bind to a port the system has
// excluded, such as for Hyper-V, fails, so that port is skipped.
func listenConfig() *net.ListenConfig { return &net.ListenConfig{} }
