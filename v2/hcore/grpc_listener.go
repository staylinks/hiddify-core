package hcore

import (
	"errors"
	"net"
	"os"
	"syscall"
	"time"
)

// Mobile callers supply a socket in the application-private container. Recover
// a socket left behind by a killed process without unlinking a live endpoint.
func listenCore(network, address string) (net.Listener, error) {
	listener, err := net.Listen(network, address)
	if network != "unix" || !errors.Is(err, syscall.EADDRINUSE) {
		return listener, err
	}
	info, statErr := os.Lstat(address)
	if statErr != nil || info.Mode()&os.ModeSocket == 0 {
		return nil, err
	}
	conn, dialErr := net.DialTimeout("unix", address, time.Second)
	if dialErr == nil {
		conn.Close()
		return nil, err
	}
	if !errors.Is(dialErr, syscall.ECONNREFUSED) {
		return nil, err
	}
	if err := os.Remove(address); err != nil {
		return nil, err
	}
	return net.Listen("unix", address)
}
