//go:build !windows

package proc

import (
	"context"
	"os/exec"
)

// NewCommandContext returns an *exec.Cmd with default process attributes on
// non-Windows platforms, where no console window exists to hide.
func NewCommandContext(ctx context.Context, name string, args ...string) *exec.Cmd {
	return exec.CommandContext(ctx, name, args...)
}
