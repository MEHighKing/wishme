package canvas

import "strings"

const glyphHeight = 5

// Point is one filled cell of a banner.
type Point struct{ X, Y, Letter int }

// Banner is text drawn in large letters.
type Banner struct {
	W, H    int
	Letters int
	Points  []Point
}

// NewBanner lays text out in the largest letters that fit into w by h cells.
// It reports false when the text does not fit or has characters that the
// large font lacks.
func NewBanner(text string, w, h int) (Banner, bool) {
	for scale := 2; scale > 0; scale-- {
		if b, ok := layout(text, w, h, scale); ok {
			return b, true
		}
	}
	return Banner{}, false
}

func layout(text string, w, h, scale int) (Banner, bool) {
	var lines []string
	for _, part := range strings.Split(strings.ToUpper(text), "\n") {
		line := ""
		for _, word := range strings.Fields(part) {
			n, ok := lineWidth(word, scale)
			if !ok || n > w {
				return Banner{}, false
			}
			if line != "" {
				if n, _ := lineWidth(line+" "+word, scale); n <= w {
					line += " " + word
					continue
				}
				lines = append(lines, line)
			}
			line = word
		}
		if line != "" {
			lines = append(lines, line)
		}
	}
	b := Banner{H: len(lines)*(glyphHeight+1) - 1}
	if len(lines) == 0 || b.H > h {
		return Banner{}, false
	}
	for _, line := range lines {
		n, _ := lineWidth(line, scale)
		b.W = max(b.W, n)
	}
	for i, line := range lines {
		n, _ := lineWidth(line, scale)
		x := (b.W - n) / 2
		for _, r := range line {
			g := font[r]
			for gy, row := range g {
				for gx := range len(row) * scale {
					if row[gx/scale] == '#' {
						b.Points = append(b.Points, Point{x + gx, i*(glyphHeight+1) + gy, b.Letters})
					}
				}
			}
			x += (len(g[0]) + 1) * scale
			if r != ' ' {
				b.Letters++
			}
		}
	}
	return b, true
}

func lineWidth(s string, scale int) (int, bool) {
	n := 0
	for _, r := range s {
		g, ok := font[r]
		if !ok {
			return 0, false
		}
		n += (len(g[0]) + 1) * scale
	}
	return n - scale, true
}
