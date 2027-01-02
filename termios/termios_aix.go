//go:build aix
// +build aix

package termios

import "golang.org/x/sys/unix"

// AIX <sys/ioctl.h> and <sys/termio.h> request codes, from golang.org/x/sys/unix.
const (
	ioctlSets       = unix.TCSETS
	ioctlGets       = unix.TCGETS
	ioctlGetWinSize = unix.TIOCGWINSZ

	// unix.TIOCSWINSZ is the sign-extended value 0xffffffff80087467, which
	// overflows int on 64-bit AIX. Use the 32-bit request code.
	ioctlSetWinSize = -0x7ff78b99 // int32(0x80087467)
)

func setSpeed(*unix.Termios, uint32, uint32) {
	// Not supported on AIX: speeds are encoded in the CBAUD bits of Cflag.
}

func getSpeed(*unix.Termios) (uint32, uint32) {
	return 0, 0
}
