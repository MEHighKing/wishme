// Package scene holds the animated greetings.
package scene

import (
	"math/rand/v2"

	"github.com/MEHighKing/wishme/internal/canvas"
	"github.com/MEHighKing/wishme/internal/options"
)

// Scene is an animation laid out for one terminal size.
type Scene interface {
	Update(seconds float64)
	Draw(c *canvas.Canvas)
}

// New builds the scene for the chosen options.
func New(o options.Options, w, h int) Scene {
	rng := rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64()))
	if o.Theme == options.Birthday {
		return newBirthday(o, w, h, rng)
	}
	return newHoliday(o, w, h, rng)
}

var (
	white  = canvas.Style{Color: 231, Bold: true}
	snow   = canvas.Style{Color: 255}
	faint  = canvas.Style{Color: 248}
	red    = canvas.Style{Color: 203, Bold: true}
	green  = canvas.Style{Color: 40}
	pine   = canvas.Style{Color: 34}
	gold   = canvas.Style{Color: 220, Bold: true}
	orange = canvas.Style{Color: 208, Bold: true}
	blue   = canvas.Style{Color: 75, Bold: true}
	pink   = canvas.Style{Color: 212, Bold: true}
	violet = canvas.Style{Color: 141, Bold: true}
	brown  = canvas.Style{Color: 137}
	cream  = canvas.Style{Color: 223}

	lights = []canvas.Style{red, gold, blue, pink, orange, violet}
)

// pick returns a stable pseudo-random number for a position, so that
// decorations stay in place from frame to frame.
func pick(x, y int) int {
	h := uint32(x)*374761393 + uint32(y)*668265263
	h = (h ^ h>>13) * 1274126177
	return int((h ^ h>>16) >> 1)
}
