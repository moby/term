//go:build !darwin && !dragonfly && !freebsd && !js && !netbsd && !openbsd && !plan9 && !wasip1 && !windows

package term

import (
	"golang.org/x/sys/unix"
)

const (
	getTermios = unix.TCGETS
	setTermios = unix.TCSETS
)
