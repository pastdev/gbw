//go:build linux

package agent

import (
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strconv"
)

func (a *Agent) start() (net.Listener, error) {
	userRunDir, ok := os.LookupEnv("XDG_RUNTIME_DIR")
	if !ok {
		userRunDir = filepath.Join("/run/user", strconv.Itoa(os.Getuid()))
	}

	runDir := filepath.Join(userRunDir, "gbw")
	err := os.MkdirAll(runDir, 0700)
	if err != nil {
		return nil, fmt.Errorf("make runtime dir: %w", err)
	}

	pidPath := filepath.Join(runDir, "agent.pid")
	if _, err := os.Stat(pidPath); err == nil {
		return nil, fmt.Errorf("pid file found, ensure gbw agent is not running or delete %s", pidPath)
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("unable to check pid file %s", pidPath)
	}

	err = os.WriteFile(pidPath, []byte(strconv.Itoa(os.Getpid())), 0600)

	unixSocketPath := filepath.Join(runDir, "agent.sock")
	err = os.RemoveAll(unixSocketPath)
	if err != nil {
		return nil, fmt.Errorf("remove socket file: %w", err)
	}

	listener, err := net.Listen("unix", unixSocketPath)
	if err != nil {
		return nil, fmt.Errorf("open socket: %w", err)
	}

	err = os.Chmod(unixSocketPath, 0600)
	if err != nil {
		return nil, fmt.Errorf("chmod socket: %w", err)
	}

	return listener, nil
}
