package main

import (
	"errors"
	"os"
	"os/exec"
	"os/signal"
	"syscall"
	"unsafe"
)

var (
	kernel32       = syscall.NewLazyDLL("kernel32.dll")
	setConsoleMode = kernel32.NewProc("SetConsoleMode")
	getBufferInfo  = kernel32.NewProc("GetConsoleScreenBufferInfo")
)

const (
	inputProcessed = 0x1
	inputLine      = 0x2
	inputEcho      = 0x4
	inputVT        = 0x200
	outputVT       = 0x4
)

func mode(f *os.File) (m uint32, err error) {
	err = syscall.GetConsoleMode(syscall.Handle(f.Fd()), &m)
	return m, err
}

func setMode(f *os.File, m uint32) error {
	if ok, _, err := setConsoleMode.Call(f.Fd(), uintptr(m)); ok == 0 {
		return err
	}
	return nil
}

func interactive() bool {
	_, in := mode(os.Stdin)
	_, out := mode(os.Stderr)
	return in == nil && out == nil
}

func makeRaw() (restore func(), err error) {
	in, err := mode(os.Stdin)
	if err != nil {
		return nil, err
	}
	out, err := mode(os.Stderr)
	if err != nil {
		return nil, err
	}
	restore = func() {
		_ = setMode(os.Stdin, in)
		_ = setMode(os.Stderr, out)
	}
	if err := setMode(os.Stdin, in&^(inputProcessed|inputLine|inputEcho)|inputVT); err != nil {
		return nil, err
	}
	if err := setMode(os.Stderr, out|outputVT); err != nil {
		restore()
		return nil, err
	}
	return restore, nil
}

func termSize() (width, height int) {
	var info struct {
		SizeX, SizeY, CursorX, CursorY int16
		Attributes                     uint16
		Left, Top, Right, Bottom       int16
		MaxX, MaxY                     int16
	}
	if ok, _, _ := getBufferInfo.Call(os.Stderr.Fd(), uintptr(unsafe.Pointer(&info))); ok == 0 {
		return 80, 24
	}
	return int(info.Right-info.Left) + 1, int(info.Bottom-info.Top) + 1
}

// run waits for just, because Windows cannot replace a process.
func run(bin string, args []string) error {
	signal.Ignore(os.Interrupt)
	cmd := exec.Command(bin, args...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	err := cmd.Run()
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		os.Exit(exit.ExitCode())
	}
	return err
}
