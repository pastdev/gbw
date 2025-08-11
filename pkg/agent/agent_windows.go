//go:build windows

package agent

import (
	"net"

	"github.com/Microsoft/go-winio"
)

func start() (net.Listener, error) {
	return winio.ListenPipe(`\\.\pipe\agent`, &winio.PipeConfig{})
}
