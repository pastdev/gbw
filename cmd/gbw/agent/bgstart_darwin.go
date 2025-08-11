//go:build darwin

package agent

import (
	"fmt"
	"os"
	"os/exec"
	"syscall"
)

func bgstart() error {
	exePath, err := os.Executable()
	if err != nil {
		return fmt.Errorf("executable path: %w", err)
	}

	cmd := exec.Command(exePath, "agent", "bgstart")
	cmd.SysProcAttr = &syscall.SysProcAttr{
		Setpgid: true,
	}

	err = cmd.Start()
	if err != nil {
		return fmt.Errorf("bgstart: %w", err)
	}
	return nil
}
