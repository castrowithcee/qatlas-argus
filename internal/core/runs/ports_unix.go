//go:build !windows

package runs

import (
	"net"
	"syscall"
)

// listenConfig leaves out SO_REUSEADDR, which Go sets on a listener: with it a port that connections still
// linger on would pass the check and the service of the recipe would not get it.
func listenConfig() *net.ListenConfig {
	return &net.ListenConfig{Control: func(_, _ string, c syscall.RawConn) error {
		var err error
		if cerr := c.Control(func(fd uintptr) { err = syscall.SetsockoptInt(int(fd), syscall.SOL_SOCKET, syscall.SO_REUSEADDR, 0) }); cerr != nil {
			return cerr
		}
		return err
	}}
}
