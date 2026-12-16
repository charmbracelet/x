//go:build darwin || netbsd || freebsd || openbsd || linux || dragonfly || solaris
// +build darwin netbsd freebsd openbsd linux dragonfly solaris

package termios

import "syscall"

// AIX does not define VWERASE or VDISCARD in package syscall.
func init() {
	allCcOpts[WERASE] = syscall.VWERASE
	allCcOpts[DISCARD] = syscall.VDISCARD
}
