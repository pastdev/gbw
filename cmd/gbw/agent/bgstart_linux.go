//go:build linux

package agent

import (
	"fmt"
	"os"
	"os/exec"
	"syscall"

	"github.com/pastdev/gbw/pkg/log"
)

func bgstart() error {
	exePath, err := os.Executable()
	if err != nil {
		return fmt.Errorf("executable path: %w", err)
	}

	cmd := exec.Command(exePath, "agent", "run")
	cmd.SysProcAttr = &syscall.SysProcAttr{
		Setpgid: true,
	}

	log.Info().Str("path", cmd.Path).Strs("args", cmd.Args).Msg("start agent command")
	err = cmd.Start()
	if err != nil {
		return fmt.Errorf("run: %w", err)
	}

	return nil
}
