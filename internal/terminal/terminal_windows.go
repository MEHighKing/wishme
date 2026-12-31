package terminal

import (
	"errors"
	"os"
	"syscall"
	"unsafe"
)

const (
	enableProcessedInput  = 0x1
	enableLineInput       = 0x2
	enableEchoInput       = 0x4
	enableProcessedOutput = 0x1
	enableVirtualTerminal = 0x4
)

var (
	kernel32         = syscall.NewLazyDLL("kernel32.dll")
	setConsoleMode   = kernel32.NewProc("SetConsoleMode")
	screenBufferInfo = kernel32.NewProc("GetConsoleScreenBufferInfo")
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

func isTerminal(f *os.File) bool {
	_, err := mode(f)
	return err == nil
}

func setup() (restore func() error, err error) {
	out, err := mode(os.Stdout)
	if err != nil {
		return nil, err
	}
	if err := setMode(os.Stdout, out|enableProcessedOutput|enableVirtualTerminal); err != nil {
		return nil, errors.New("this console does not support ANSI output, try Windows Terminal")
	}
	in, err := mode(os.Stdin)
	if err != nil { // input is not a console
		return func() error { return setMode(os.Stdout, out) }, nil
	}
	raw := in &^ (enableProcessedInput | enableLineInput | enableEchoInput)
	if err := setMode(os.Stdin, raw); err != nil {
		return nil, errors.Join(err, setMode(os.Stdout, out))
	}
	return func() error {
		return errors.Join(setMode(os.Stdin, in), setMode(os.Stdout, out))
	}, nil
}

func size() (w, h int, err error) {
	var info struct {
		sizeX, sizeY, cursorX, cursorY int16
		attributes                     uint16
		left, top, right, bottom       int16
		maxX, maxY                     int16
	}
	ok, _, err := screenBufferInfo.Call(os.Stdout.Fd(), uintptr(unsafe.Pointer(&info)))
	if ok == 0 {
		return 0, 0, err
	}
	return int(info.right-info.left) + 1, int(info.bottom-info.top) + 1, nil
}
