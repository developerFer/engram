//go:build windows

package proc

import (
	"context"
	"os/exec"
	"syscall"
)

// NewCommandContext returns an *exec.Cmd configured to hide its console
// window on Windows, preventing transient console flashes when Engram spawns
// external CLI subprocesses (e.g. git, claude, opencode, mise).
func NewCommandContext(ctx context.Context, name string, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	return cmd
}
