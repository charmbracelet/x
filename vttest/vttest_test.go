package vttest

import (
	"testing"
	"time"
)

func TestSnapshotWhileWriting(t *testing.T) {
	term, err := NewTerminal(t, 80, 24)
	if err != nil {
		t.Fatalf("failed to create terminal: %v", err)
	}
	// Terminal.Close has a data race in the vt version in go.mod.
	defer term.pty.Close()

	done := make(chan struct{})
	go func() {
		defer close(done)
		for range 10000 {
			// Moving the cursor calls back into the terminal.
			_, _ = term.Emulator.Write([]byte("\x1b[2;2H\r"))
		}
	}()

	timeout := time.After(30 * time.Second)
	for {
		snapped := make(chan struct{})
		go func() {
			defer close(snapped)
			term.Snapshot()
		}()
		select {
		case <-snapped:
		case <-timeout:
			t.Fatal("deadlock between Snapshot and Write")
		}

		select {
		case <-done:
			return
		default:
		}
	}
}
