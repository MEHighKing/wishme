package scene

import (
	"strings"

	"github.com/MEHighKing/wishme/internal/canvas"
)

// sprite is a moving character. Blank cells inside its outline are solid.
type sprite struct {
	w, h   int
	frames [][]string
	base   canvas.Style
	accent map[byte]canvas.Style
}

func newSprite(base canvas.Style, accent map[byte]canvas.Style, frames ...string) *sprite {
	s := &sprite{base: base, accent: accent}
	for _, f := range frames {
		rows := strings.Split(strings.Trim(f, "\n"), "\n")
		s.frames = append(s.frames, rows)
		s.h = max(s.h, len(rows))
		for _, r := range rows {
			s.w = max(s.w, len(r))
		}
	}
	return s
}

func (s *sprite) draw(c *canvas.Canvas, x, y int, t float64) {
	frame := s.frames[int(t*4)%len(s.frames)]
	for dy, row := range frame {
		start := len(row) - len(strings.TrimLeft(row, " "))
		for dx := start; dx < len(row); dx++ {
			style, ok := s.accent[row[dx]]
			if !ok {
				style = s.base
			}
			c.Set(x+dx, y+dy, row[dx], style)
		}
	}
}

type accents = map[byte]canvas.Style

var sleigh = newSprite(brown, accents{'@': red, '%': gold, '*': red, 'O': white, '#': red, '=': gold, '-': faint}, `
   ___   O_            \|/         \|/
  /%%%\ /@@\           _/"*        _/"*
 _\%%%/_|@@|_/-----,__/ /----,__/ /
 \##########/      (____)     (____)
 ='=='=='=='        / /  \     / /  \
`, `
   ___   O_            \|/         \|/
  /%%%\ /@@\           _/"*        _/"*
 _\%%%/_|@@|_/-----,__/ /----,__/ /
 \##########/      (____)     (____)
 ='=='=='=='        \ \  /     \ \  /
`)

var snowman = newSprite(white, accents{'#': blue, '>': orange, '~': red, ':': faint}, `
   _##_
   (">)
 \_(~~)_/
  ( :  )
  (_:__)
`, `
   _##_
   (">)
  _(~~)_
 /( :  )\
  (_:__)
`)

var reindeer = newSprite(brown, accents{'*': red, '"': white, 'Y': cream}, `
        YvY
  ,____/ "*
 /(    )~
  /|  |\
`, `
        YvY
  ,____/ "*
 /(    )~
   |\/|
`)

var gingerbread = newSprite(orange, accents{'"': white, ':': red, '~': white}, `
   ___
  ("_")
 \_|:|_/
   |:|
  _/ \_
`, `
   ___
  ("_")
  _|:|_
 / |:| \
   /_\
`)

var gift = newSprite(red, accents{'%': gold, '=': gold, 'H': gold}, `
   %%
 .-HH-.
 |=HH=|
 '-HH-'
`)

var bells = newSprite(gold, accents{'%': red, 'o': orange}, `
   %%%
  / \ \
 /___\_\
   o  o
`, `
   %%%
  / / \
 /_/___\
  o  o
`)

var balloons = newSprite(red, accents{'(': blue, ')': blue, '|': faint, '/': faint, '\\': faint}, `
  .-. .-.
 (   Y   )
  '-' '-'
   \   /
    \ /
`, `
  .-. .-.
 (   Y   )
  '-' '-'
    \   \
    /  /
`)

var rocket = newSprite(red, accents{'~': gold, '-': orange, '*': gold}, `
 * ~~--=[####>
`, `
  *~-~-=[####>
`)

var glasses = newSprite(blue, accents{'o': gold, '.': gold, '~': gold, '*': white}, `
     *
 \~~/ \~~/
  \o/ \./
   |   |
  _|_ _|_
`, `
   * . *
 \~~/ \~~/
  \./ \o/
   |   |
  _|_ _|_
`)

var partyHat = newSprite(violet, accents{'*': gold, 'o': pink, '"': white, 'u': white}, `
    *
   /o\
  /o o\
 (" u ")
  '---'
`, `
   \*/
   /o\
  / o \
 (" u ")
  '---'
`)
