package bt

import (
	"fmt"
	"image/color"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/charmbracelet/x/vttest"
	"github.com/charmbracelet/x/vttest/snapshot"
)

type testModel struct {
	t     testing.TB
	count int
}

type testTickMsg struct{}

func testTickCmd() tea.Cmd {
	return tea.Tick(time.Second, func(t time.Time) tea.Msg {
		return testTickMsg{}
	})
}

func (m testModel) Init() tea.Cmd {
	return testTickCmd()
}

func (m testModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case testTickMsg:
		m.t.Logf("tick %d", m.count+1)
		m.count++
		if m.count >= 5 {
			return m, tea.Quit
		}

		return m, testTickCmd()

	case tea.WindowSizeMsg:
		m.t.Logf("window size changed: %dx%d", msg.Width, msg.Height)
		return m, tea.Printf("Window size changed: %dx%d", msg.Width, msg.Height)

	case tea.KeyPressMsg:
		m.t.Logf("key pressed: %q", msg.String())
		return m, tea.Printf("You pressed \"%s\"", msg.String())
	}

	return m, nil
}

func (m testModel) View() tea.View {
	var v tea.View
	str := "\x1b[3;31mPress any key to see it echoed back. \x1b[1mWaiting for 5 ticks...\x1b[m\n\n"
	str += "\n"
	str += fmt.Sprintf("\x1b[4mTick count: \x1b[1;%dm%d\x1b[m\n", ansi.White+30, m.count)
	v.SetContent(str)
	v.BackgroundColor = color.Black
	v.WindowTitle = "TestModel"
	return v
}

func TestBubbleTeaInlineProgram(t *testing.T) {
	if helper := os.Getenv("GO_TEST_HELPER_PROCESS"); helper == "1" {
		ttIn, ttOut := os.Stdin, os.Stdout
		m := testModel{t: t}
		p := tea.NewProgram(m,
			tea.WithInput(ttIn),
			tea.WithOutput(ttOut),
		)

		if _, err := p.Run(); err != nil {
			t.Fatalf("failed to run program: %v", err)
		}

		return
	}

	tt, err := vttest.NewTerminal(t, 80, 24)
	if err != nil {
		t.Fatalf("failed to create terminal: %v", err)
	}

	defer tt.Close()

	cmd := exec.Command(os.Args[0], fmt.Sprintf("-test.run=^%s$", t.Name()))
	cmd.Env = append(os.Environ(), "GO_TEST_HELPER_PROCESS=1",
		// The styles in the output depend on these, and CI has no TERM.
		"TERM=xterm-256color", "COLORTERM=truecolor", "NO_COLOR=")
	if err := tt.Start(cmd); err != nil {
		t.Fatalf("failed to start command: %v", err)
	}

	// Each snapshot is taken after a tick, and the next key is sent right after
	// it, well before the next tick.
	takeSnapshot(t, tt, 1, "Window size changed: 80x24", "Tick count: 0")
	for i, key := range []string{"a", "b", "c"} {
		tt.SendText(key)
		takeSnapshot(t, tt, i+2, fmt.Sprintf("You pressed %q", key), fmt.Sprintf("Tick count: %d", i+1))
	}

	if err := tt.Wait(cmd); err != nil {
		t.Fatalf("command failed: %v", err)
	}
}

// fixedSnapshot is a snapshot that was already taken.
type fixedSnapshot vttest.Snapshot

func (s fixedSnapshot) Snapshot() vttest.Snapshot { return vttest.Snapshot(s) }

// takeSnapshot compares the screen once it shows all the given texts and has
// stopped changing.
func takeSnapshot(t testing.TB, term *vttest.Terminal, num int, texts ...string) {
	t.Helper()

	var last string
	deadline := time.Now().Add(10 * time.Second)
	for {
		screen := term.Emulator.Render()
		if screen == last && containsAll(ansi.Strip(screen), texts) {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("snapshot %d: screen does not show %q:\n%s", num, texts, ansi.Strip(screen))
		}
		last = screen
		time.Sleep(50 * time.Millisecond)
	}

	snap := term.Snapshot()
	if runtime.GOOS == "windows" {
		// Set by ConPTY itself, not by the program.
		delete(snap.Modes.DEC, ansi.ModeFocusEvent)
		delete(snap.Modes.DEC, ansi.ModeWin32Input)
		if num == 1 && !snap.Cursor.Visible {
			// ConPTY starts with a repaint of the whole screen, and leaves the
			// hidden cursor at the end of it until the next frame.
			snap.Cursor.Position = vttest.Position{X: 13, Y: 4}
		}
	}

	snapshot.TestdataEqualf(t, fmt.Sprintf("%d", num), fixedSnapshot(snap), "snapshot %d does not match expected", num)
}

func containsAll(s string, texts []string) bool {
	for _, text := range texts {
		if !strings.Contains(s, text) {
			return false
		}
	}
	return true
}
