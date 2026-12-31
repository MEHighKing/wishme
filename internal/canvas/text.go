package canvas

import (
	"strings"
	"unicode"
)

// Cluster is what a reader sees as one character.
type Cluster struct {
	Text  string
	Width int
}

const (
	joiner     = '\u200d'
	nonJoiner  = '\u200c'
	maxCluster = 8 // code points; stops stacks of combining marks
)

// Clusters splits text into the characters that share a cell.
func Clusters(s string) []Cluster {
	var out []Cluster
	var prev rune
	count, flags := 0, 0
	for _, r := range s {
		flag := r >= 0x1f1e6 && r <= 0x1f1ff
		if flag {
			flags++
		} else {
			flags = 0
		}
		joins := unicode.Is(unicode.M, r) || r == joiner || r == nonJoiner ||
			(prev == joiner && wide(r)) || (r >= 0x1f3fb && r <= 0x1f3ff) || (flag && flags%2 == 0)
		prev = r
		if joins && len(out) > 0 {
			if count < maxCluster {
				out[len(out)-1].Text += string(r)
				count++
			}
			continue
		}
		if joins && !wide(r) {
			continue // nothing to attach to
		}
		w := 1
		if wide(r) {
			w = 2
		}
		out = append(out, Cluster{string(r), w})
		count = 1
	}
	return out
}

// Width is the number of cells that a line of text takes.
func Width(s string) int {
	w := 0
	for _, cl := range Clusters(s) {
		w += cl.Width
	}
	return w
}

// wide covers the East Asian and emoji blocks that take two cells.
func wide(r rune) bool {
	return r >= 0x1100 && (r <= 0x115f ||
		(r >= 0x2e80 && r <= 0x303e) || (r >= 0x3041 && r <= 0xa4cf) ||
		(r >= 0xac00 && r <= 0xd7a3) || (r >= 0xf900 && r <= 0xfaff) ||
		(r >= 0xfe30 && r <= 0xfe6f) || (r >= 0xff00 && r <= 0xff60) ||
		(r >= 0xffe0 && r <= 0xffe6) || r == 0x2728 || r == 0x2b50 ||
		(r >= 0x1f1e6 && r <= 0x1f1ff) || (r >= 0x1f300 && r <= 0x1f64f) ||
		(r >= 0x1f680 && r <= 0x1f6ff) || (r >= 0x1f900 && r <= 0x1faff) ||
		(r >= 0x20000 && r <= 0x3fffd))
}

// Wrap breaks text into lines of at most width cells, splitting words only
// when they are longer than a line. A newline in s forces a break.
func Wrap(s string, width int) []string {
	width = max(width, 2)
	var lines []string
	for _, part := range strings.Split(s, "\n") {
		line, used := "", 0
		for _, word := range strings.Fields(part) {
			n := Width(word)
			if used > 0 && used+1+n <= width {
				line += " " + word
				used += 1 + n
				continue
			}
			if used > 0 {
				lines = append(lines, line)
				line, used = "", 0
			}
			for _, cl := range Clusters(word) {
				if used+cl.Width > width {
					lines = append(lines, line)
					line, used = "", 0
				}
				line += cl.Text
				used += cl.Width
			}
		}
		if used > 0 {
			lines = append(lines, line)
		}
	}
	return lines
}
