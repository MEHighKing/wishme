//go:build linux || darwin

package terminal

import (
	"os"
	"syscall"
	"unsafe"
)

func ioctl(f *os.File, request uintptr, arg unsafe.Pointer) error {
	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, f.Fd(), request, uintptr(arg))
	if errno != 0 {
		return errno
	}
	return nil
}

func isTerminal(f *os.File) bool {
	var t syscall.Termios
	return ioctl(f, getTermios, unsafe.Pointer(&t)) == nil
}

// setup turns off echo, line buffering and signal keys on the input.
func setup() (restore func() error, err error) {
	var old syscall.Termios
	if ioctl(os.Stdin, getTermios, unsafe.Pointer(&old)) != nil {
		return func() error { return nil }, nil // input is not a terminal
	}
	raw := old
	raw.Lflag &^= syscall.ECHO | syscall.ICANON | syscall.ISIG | syscall.IEXTEN
	raw.Cc[syscall.VMIN] = 1
	raw.Cc[syscall.VTIME] = 0
	if err := ioctl(os.Stdin, setTermios, unsafe.Pointer(&raw)); err != nil {
		return nil, err
	}
	return func() error { return ioctl(os.Stdin, setTermios, unsafe.Pointer(&old)) }, nil
}

func size() (w, h int, err error) {
	var ws struct{ rows, cols, x, y uint16 }
	err = ioctl(os.Stdout, syscall.TIOCGWINSZ, unsafe.Pointer(&ws))
	return int(ws.cols), int(ws.rows), err
}
