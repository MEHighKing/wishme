// Package canvas is a small grid of character cells that knows how to draw
// itself, and only what changed, to a terminal.
package canvas

import (
	"bytes"
	"strconv"
)

// Style is a color from the 256-color palette; 0 is the default color.
type Style struct {
	Color uint8
	Bold  bool
}

type cell struct {
	text  string // empty for the second half of a wide character
	style Style
}

var blank = cell{text: " "}

// Canvas is one frame.
type Canvas struct {
	W, H  int
	cells []cell
}

// New returns an empty canvas.
func New(w, h int) *Canvas {
	c := &Canvas{W: w, H: h, cells: make([]cell, w*h)}
	for i := range c.cells {
		c.cells[i] = blank
	}
	return c
}

// Set draws an ASCII character. Positions outside the canvas are ignored.
func (c *Canvas) Set(x, y int, ch byte, s Style) {
	c.put(x, y, Cluster{string(rune(ch)), 1}, s)
}

// Clear blanks one cell.
func (c *Canvas) Clear(x, y int) { c.put(x, y, Cluster{" ", 1}, Style{}) }

// Text draws a line of text.
func (c *Canvas) Text(x, y int, text string, s Style) {
	for _, cl := range Clusters(text) {
		c.put(x, y, cl, s)
		x += cl.Width
	}
}

func (c *Canvas) put(x, y int, cl Cluster, s Style) {
	if x < 0 || y < 0 || y >= c.H || x+cl.Width > c.W {
		return
	}
	row := c.cells[y*c.W : (y+1)*c.W]
	// Do not leave half of a wide character behind.
	if row[x].text == "" {
		row[x-1] = blank
	}
	if end := x + cl.Width; end < c.W && row[end].text == "" {
		row[end] = blank
	}
	row[x] = cell{cl.Text, s}
	if cl.Width == 2 {
		row[x+1] = cell{"", s}
	}
}

// Line returns a row as plain text.
func (c *Canvas) Line(y int) string {
	var b bytes.Buffer
	for _, cl := range c.cells[y*c.W : (y+1)*c.W] {
		b.WriteString(cl.text)
	}
	return b.String()
}

// Render returns the output that turns the previous frame into this one. A
// nil previous frame means that the whole screen is redrawn.
func (c *Canvas) Render(prev *Canvas, color bool) []byte {
	var b bytes.Buffer
	if prev == nil {
		b.WriteString("\x1b[0m\x1b[2J")
		prev = New(c.W, c.H)
	}
	var style Style
	for y := range c.H {
		cursor := -1
		for x := range c.W {
			i := y*c.W + x
			cl := c.cells[i]
			if cl == prev.cells[i] || cl.text == "" {
				continue
			}
			if cursor != x {
				b.WriteString("\x1b[" + strconv.Itoa(y+1) + ";" + strconv.Itoa(x+1) + "H")
			}
			if color && cl.style != style && cl.text != " " {
				style = cl.style
				writeStyle(&b, style)
			}
			b.WriteString(cl.text)
			cursor = x + 1
			if cl.text[0] >= 0x80 {
				cursor = -1 // terminals disagree on some widths, so reposition
			}
		}
	}
	if style != (Style{}) {
		b.WriteString("\x1b[0m")
	}
	return b.Bytes()
}

func writeStyle(b *bytes.Buffer, s Style) {
	b.WriteString("\x1b[0")
	if s.Bold {
		b.WriteString(";1")
	}
	if s.Color != 0 {
		b.WriteString(";38;5;" + strconv.Itoa(int(s.Color)))
	}
	b.WriteByte('m')
}
