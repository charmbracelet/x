package term

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
)

// state tells whether the terminal is in raw mode.
type state struct {
	raw bool
}

// rawConsctl holds the open consctl file of each terminal that is in raw mode.
// Plan 9 has no call that returns the mode of a terminal, and the raw mode ends
// when the consctl file is closed, see cons(3).
var (
	rawConsctlMu sync.Mutex
	rawConsctl   = map[string]*os.File{}
)

// termName returns the name of the terminal or os.ErrNotExist if there is no terminal.
func termName(fd uintptr) (string, error) {
	ctl, err := os.ReadFile(filepath.Join("/fd", fmt.Sprintf("%dctl", fd)))
	if err != nil {
		return "", err
	}
	f := strings.Fields(string(ctl))
	if len(f) == 0 {
		return "", os.ErrNotExist
	}
	// This is /dev/cons, #c/cons for the console of the kernel, or for example
	// /mnt/term/dev/cons for the terminal of a remote user.
	name := f[len(f)-1]
	if !strings.HasSuffix(name, "/dev/cons") && name != "#c/cons" {
		return "", os.ErrNotExist
	}
	return name, nil
}

func isTerminal(fd uintptr) bool {
	_, err := termName(fd)
	return err == nil
}

func makeRaw(fd uintptr) (*State, error) {
	old, err := getState(fd)
	if err != nil {
		return nil, err
	}
	if err := setState(fd, &State{state: state{raw: true}}); err != nil {
		return nil, err
	}
	return old, nil
}

func getState(fd uintptr) (*State, error) {
	t, err := termName(fd)
	if err != nil {
		return nil, err
	}
	rawConsctlMu.Lock()
	defer rawConsctlMu.Unlock()
	return &State{state: state{raw: rawConsctl[t] != nil}}, nil
}

func restore(fd uintptr, state *State) error {
	return setState(fd, state)
}

func setState(fd uintptr, state *State) error {
	t, err := termName(fd)
	if err != nil {
		return err
	}

	rawConsctlMu.Lock()
	defer rawConsctlMu.Unlock()

	ctl := rawConsctl[t]
	if !state.raw {
		if ctl == nil {
			return nil
		}
		delete(rawConsctl, t)
		_, err := ctl.WriteString("rawoff")
		if cerr := ctl.Close(); err == nil {
			err = cerr
		}
		return err
	}

	if ctl == nil {
		if ctl, err = os.OpenFile(t+"ctl", os.O_WRONLY, 0); err != nil {
			return err
		}
	}
	if _, err := ctl.WriteString("rawon"); err != nil {
		delete(rawConsctl, t)
		_ = ctl.Close()
		return err
	}
	rawConsctl[t] = ctl
	return nil
}

// getSize returns the size of the terminal in cells. Terminal emulators such as
// vt(1) keep it in /env/COLS and /env/LINES. The size is 0, 0 when they are not
// set, for example on a serial console.
func getSize(fd uintptr) (int, int, error) {
	if _, err := termName(fd); err != nil {
		return 0, 0, err
	}
	return envInt("COLS"), envInt("LINES"), nil
}

// envInt returns the number in an environment variable, or 0. It reads the file
// in /env because [os.Getenv] does not see changes by other processes.
func envInt(name string) int {
	b, err := os.ReadFile("/env/" + name)
	if err != nil {
		return 0
	}
	n, err := strconv.Atoi(strings.Trim(string(b), " \n\x00"))
	if err != nil || n < 0 {
		return 0
	}
	return n
}

func readPassword(fd uintptr) ([]byte, error) {
	f := os.NewFile(fd, "cons")
	var b [128]byte
	n, err := f.Read(b[:])
	if err != nil {
		return nil, err
	}
	return b[:n], nil
}
