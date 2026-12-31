// Command wishme shows an animated ASCII greeting in the terminal.
package main

import (
	"errors"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/MEHighKing/wishme/internal/canvas"
	"github.com/MEHighKing/wishme/internal/options"
	"github.com/MEHighKing/wishme/internal/scene"
	"github.com/MEHighKing/wishme/internal/terminal"
)

// version is set at build time through -ldflags.
var version = "dev"

const frameTime = 50 * time.Millisecond

func main() {
	opts, err := options.Parse(os.Args[1:], time.Now())
	if err != nil {
		fmt.Fprintf(os.Stderr, "wishme: %v\nRun 'wishme -help' for usage.\n", err)
		os.Exit(2)
	}
	switch {
	case opts.Help:
		fmt.Print(options.Usage)
		return
	case opts.Version:
		fmt.Println("wishme", version)
		return
	}
	if err := run(opts); err != nil {
		fmt.Fprintln(os.Stderr, "wishme:", err)
		os.Exit(1)
	}
}

func run(opts options.Options) (err error) {
	// Catch signals before touching the terminal, so that it is always restored.
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)

	term, err := terminal.Open()
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, term.Close()) }()

	var (
		color   = os.Getenv("NO_COLOR") == ""
		current scene.Scene
		front   *canvas.Canvas
		last    = time.Now()
		ticker  = time.NewTicker(frameTime)
	)
	defer ticker.Stop()

	for {
		w, h, err := term.Size()
		if err != nil {
			return err
		}
		if front == nil || front.W != w || front.H != h {
			current = scene.New(opts, w, h)
			front = nil
		}

		back := canvas.New(w, h)
		current.Draw(back)
		if err := term.Write(back.Render(front, color)); err != nil {
			return err
		}
		front = back

		select {
		case <-stop:
			return nil
		case <-term.Quit():
			return nil
		case <-ticker.C:
		}
		now := time.Now()
		// Cap the step so that a suspended laptop does not cause a jump.
		current.Update(min(now.Sub(last), 4*frameTime).Seconds())
		last = now
	}
}
