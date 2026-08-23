//go:build !windows

package proc

import (
	"context"
	"reflect"
	"testing"
)

func TestNewCommandContextPreservesDefaultProcessAttributes(t *testing.T) {
	cmd := NewCommandContext(context.Background(), "git", "status")

	if want := []string{"git", "status"}; !reflect.DeepEqual(cmd.Args, want) {
		t.Fatalf("command arguments = %q; want %q", cmd.Args, want)
	}
	if cmd.SysProcAttr != nil {
		t.Fatalf("SysProcAttr = %#v; want nil", cmd.SysProcAttr)
	}
}
