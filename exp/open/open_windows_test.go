//go:build windows
// +build windows

package open

import (
	"context"
	"errors"
	"testing"
)

// A named app is launched through "cmd /C start", and that branch used to build
// its command with exec.Command, so the ctx the caller passed was dropped: a
// cancelled context still launched the process.
func TestBuildCmdHonoursContextForNamedApp(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	cmd := buildCmd(ctx, "definitely-not-an-app", "file.txt")
	if cmd == nil {
		t.Fatal("buildCmd returned nil for a named app")
	}
	if err := cmd.Start(); !errors.Is(err, context.Canceled) {
		if cmd.Process != nil {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
		}
		t.Fatalf("Start() with a cancelled context returned %v, want context.Canceled: the named-app branch ignored the context", err)
	}
}
