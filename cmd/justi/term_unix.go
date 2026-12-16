//go:build linux || darwin

package main

import (
	"os"
	"syscall"
	"unsafe"
)

func ioctl(fd, req uintptr, arg unsafe.Pointer) error {
	if _, _, e := syscall.Syscall(syscall.SYS_IOCTL, fd, req, uintptr(arg)); e != 0 {
		return e
	}
	return nil
}

func isTerminal(f *os.File) bool {
	var t syscall.Termios
	return ioctl(f.Fd(), ioctlGet, unsafe.Pointer(&t)) == nil
}

func interactive() bool { return isTerminal(os.Stdin) && isTerminal(os.Stderr) }

func makeRaw() (restore func(), err error) {
	fd := os.Stdin.Fd()
	var old syscall.Termios
	if err := ioctl(fd, ioctlGet, unsafe.Pointer(&old)); err != nil {
		return nil, err
	}
	raw := old
	raw.Iflag &^= syscall.ICRNL | syscall.IXON | syscall.ISTRIP | syscall.INLCR | syscall.IGNCR
	raw.Lflag &^= syscall.ECHO | syscall.ICANON | syscall.ISIG | syscall.IEXTEN
	raw.Cc[syscall.VMIN], raw.Cc[syscall.VTIME] = 1, 0
	if err := ioctl(fd, ioctlSet, unsafe.Pointer(&raw)); err != nil {
		return nil, err
	}
	return func() { _ = ioctl(fd, ioctlSet, unsafe.Pointer(&old)) }, nil
}

func termSize() (width, height int) {
	var ws struct{ Row, Col, X, Y uint16 }
	if ioctl(os.Stderr.Fd(), syscall.TIOCGWINSZ, unsafe.Pointer(&ws)) != nil || ws.Col == 0 {
		return 80, 24
	}
	return int(ws.Col), int(ws.Row)
}

// run replaces this process, so signals and exit codes are just's own.
func run(bin string, args []string) error {
	return syscall.Exec(bin, append([]string{"just"}, args...), os.Environ())
}
