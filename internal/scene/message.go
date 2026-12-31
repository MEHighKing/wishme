package scene

import (
	"github.com/MEHighKing/wishme/internal/canvas"
)

// message is the greeting: large letters when they fit, plain text otherwise,
// with an optional plain note below.
type message struct {
	w, h   int
	banner canvas.Banner
	lines  []string // plain text below the banner
	colors []canvas.Style
}

// newMessage fits a greeting into w by h cells. Each attempt is less
// demanding than the one before: everything large, only the heading large,
// everything plain.
func newMessage(heading, name, note string, w, h int, colors []canvas.Style) message {
	w, h = max(w, 2), max(h, 1)
	full := heading
	if name != "" {
		full += "\n" + name
	}
	var noteLines []string
	if note != "" {
		noteLines = canvas.Wrap(note, w)
	}

	m := message{colors: colors}
	space := h - len(noteLines)
	if len(noteLines) > 0 {
		space--
	}
	if b, ok := canvas.NewBanner(full, w, space); ok {
		m.banner, m.lines = b, noteLines
	} else {
		if name != "" {
			noteLines = append(canvas.Wrap(name, w), noteLines...)
		}
		if b, ok := canvas.NewBanner(heading, w, h-len(noteLines)-1); ok && name != "" {
			m.banner, m.lines = b, noteLines
		} else {
			m.lines = append(canvas.Wrap(heading, w), noteLines...)
		}
	}

	if len(m.banner.Points) > 0 {
		m.w, m.h = m.banner.W, m.banner.H
		if len(m.lines) > 0 {
			m.h++
		}
	}
	if room := h - m.h; len(m.lines) > room {
		m.lines = m.lines[:max(room, 0)]
	}
	m.h += len(m.lines)
	for _, l := range m.lines {
		m.w = max(m.w, canvas.Width(l))
	}
	return m
}

// draw paints the message with a clear margin, so that it stays readable in
// front of a busy scene. The colors move through the letters over time.
func (m message) draw(c *canvas.Canvas, x, y int, t float64) {
	shift := int(t * 1.5)
	bx := x + (m.w-m.banner.W)/2
	for _, p := range m.banner.Points {
		for dy := -1; dy <= 1; dy++ {
			for dx := -2; dx <= 2; dx++ {
				c.Clear(bx+p.X+dx, y+p.Y+dy)
			}
		}
	}
	for _, p := range m.banner.Points {
		c.Set(bx+p.X, y+p.Y, '#', m.colors[(p.Letter+shift)%len(m.colors)])
	}
	top := y + m.h - len(m.lines)
	for i, l := range m.lines {
		w := canvas.Width(l)
		lx := x + (m.w-w)/2
		for dx := -2; dx < w+2; dx++ {
			for dy := -1; dy <= 1; dy++ {
				if (dy < 0 && i > 0) || (dy > 0 && i < len(m.lines)-1) {
					continue
				}
				c.Clear(lx+dx, top+i+dy)
			}
		}
		c.Text(lx, top+i, l, white)
	}
}
