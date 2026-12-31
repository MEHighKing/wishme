// Package terminal prepares the terminal for animation and restores it.
package terminal

import (
	"bytes"
	"errors"
	"os"
)

const (
	// Alternate screen, hidden cursor, no line wrap, clear.
	enter = "\x1b[?1049h\x1b[?25l\x1b[?7l\x1b[0m\x1b[2J"
	leave = "\x1b[0m\x1b[?7h\x1b[?25h\x1b[?1049l"

	// Limits that keep memory use bounded whatever size is reported.
	maxWidth, maxHeight = 1000, 400
)

// Terminal is an open full-screen session.
type Terminal struct {
	restore func() error
	quit    chan struct{}
}

// Open switches the terminal to full-screen mode.
func Open() (*Terminal, error) {
	if !isTerminal(os.Stdout) || os.Getenv("TERM") == "dumb" {
		return nil, errors.New("the output is not a terminal that can show animations")
	}
	restore, err := setup()
	if err != nil {
		return nil, err
	}
	t := &Terminal{restore: restore, quit: make(chan struct{})}
	if err := t.Write([]byte(enter)); err != nil {
		return nil, errors.Join(err, t.Close())
	}
	if isTerminal(os.Stdin) {
		go t.watchKeys()
	}
	return t, nil
}

// Close gives the terminal back in its original state.
func (t *Terminal) Close() error {
	return errors.Join(t.Write([]byte(leave)), t.restore())
}

// Write sends raw output.
func (t *Terminal) Write(b []byte) error {
	if len(b) == 0 {
		return nil
	}
	_, err := os.Stdout.Write(b)
	return err
}

// Size reports the size in character cells.
func (t *Terminal) Size() (w, h int, err error) {
	w, h, err = size()
	if w <= 0 || h <= 0 {
		w, h = 80, 24
	}
	return min(w, maxWidth), min(h, maxHeight), err
}

// Quit is closed when the user asks to leave.
func (t *Terminal) Quit() <-chan struct{} { return t.quit }

func (t *Terminal) watchKeys() {
	buf := make([]byte, 64)
	for {
		n, err := os.Stdin.Read(buf)
		if err != nil {
			return
		}
		if isQuit(buf[:n]) {
			close(t.quit)
			return
		}
	}
}

// isQuit reports whether the input is q, Ctrl+C or a lone Esc. Arrow and
// function keys also start with Esc, but arrive with more bytes.
func isQuit(b []byte) bool {
	if len(b) > 0 && b[0] == 0x1b {
		return len(b) == 1
	}
	return bytes.ContainsAny(b, "qQ\x03")
}
