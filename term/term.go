// Package term provides platform-independent interfaces for interacting with
// terminals and TTY devices.
//
// For functions that take a file descriptor (fd), use [os.File.Fd] on the
// stream you want to query or configure. For example, use os.Stdin.Fd() for
// keyboard input and os.Stdout.Fd() or os.Stderr.Fd() for terminal output.
package term

// State contains platform-specific state of a terminal.
type State struct {
	state
}

// IsTerminal returns whether the given file descriptor is a terminal.
func IsTerminal(fd uintptr) bool {
	return isTerminal(fd)
}

// MakeRaw puts the terminal connected to the given file descriptor into raw
// mode and returns the previous state of the terminal so that it can be
// restored.
func MakeRaw(fd uintptr) (*State, error) {
	return makeRaw(fd)
}

// GetState returns the current state of a terminal which may be useful to
// restore the terminal after a signal.
func GetState(fd uintptr) (*State, error) {
	return getState(fd)
}

// SetState sets the given state of the terminal.
func SetState(fd uintptr, state *State) error {
	return setState(fd, state)
}

// Restore restores the terminal connected to the given file descriptor to a
// previous state.
func Restore(fd uintptr, oldState *State) error {
	return restore(fd, oldState)
}

// GetSize returns the visible dimensions of the terminal connected to fd.
//
// These dimensions don't include any scrollback buffer height.
//
// For example, standard output may be redirected to a file or pipe, so
// check the error before using the dimensions.
//
//	width, height, err := term.GetSize(os.Stdout.Fd())
//	if err != nil {
//		fmt.Fprintln(os.Stderr, err)
//		return
//	}
//	fmt.Printf("%dx%d\n", width, height)
func GetSize(fd uintptr) (width, height int, err error) {
	return getSize(fd)
}

// ReadPassword reads a line of input from a terminal without local echo.  This
// is commonly used for inputting passwords and other sensitive data. The slice
// returned does not include the \n.
func ReadPassword(fd uintptr) ([]byte, error) {
	return readPassword(fd)
}
