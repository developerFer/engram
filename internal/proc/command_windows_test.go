//go:build windows

package proc

import (
	"context"
	"reflect"
	"testing"
)

func TestNewCommandContextHidesWindow(t *testing.T) {
	cmd := NewCommandContext(context.Background(), "git", "status")

	if want := []string{"git", "status"}; !reflect.DeepEqual(cmd.Args, want) {
		t.Fatalf("command arguments = %q; want %q", cmd.Args, want)
	}
	if cmd.SysProcAttr == nil {
		t.Fatal("SysProcAttr is nil; want Windows process attributes")
	}
	if !cmd.SysProcAttr.HideWindow {
		t.Fatal("SysProcAttr.HideWindow is false; want true")
	}
}
