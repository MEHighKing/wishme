package scene

import (
	"math/rand/v2"

	"github.com/MEHighKing/wishme/internal/canvas"
	"github.com/MEHighKing/wishme/internal/options"
)

const (
	minCake = 10
	maxCake = 26
)

type birthday struct {
	t          float64
	rng        *rand.Rand
	msg        message
	msgX, msgY int
	cake       *cake
}

func newBirthday(o options.Options, w, h int, rng *rand.Rand) *birthday {
	b := &birthday{rng: rng}
	hasCake := w >= 24 && h >= minCake+3
	room := h - 2
	if hasCake {
		room = h - minCake - 2
	}
	b.msg = newMessage(o.Heading, o.Name, o.Note, w-4, room, []canvas.Style{pink, gold, blue, orange, violet})
	b.msgX = (w - b.msg.w) / 2
	if !hasCake {
		b.msgY = max(0, (h-b.msg.h)/2)
		return b
	}
	ch := min(maxCake, h-b.msg.h-2)
	top := (h - b.msg.h - ch) / 3
	b.msgY = max(top, 0)
	b.cake = newCake(min(w-6, ch*5, 100), ch, rng)
	b.cake.x = w / 2
	b.cake.y = h - b.cake.h - max(0, (h-b.msg.h-ch)/3)
	return b
}

func (b *birthday) Update(dt float64) {
	b.t += dt
	if b.cake != nil {
		b.cake.update(dt, b.rng)
	}
}

func (b *birthday) Draw(c *canvas.Canvas) {
	if b.cake != nil {
		b.cake.draw(c)
	}
	b.msg.draw(c, b.msgX, b.msgY, b.t)
}

type candle struct {
	dx, y int // foot of the candle, relative to the cake
	style canvas.Style
	flame int
	wait  float64 // seconds until the flame changes shape
}

// cake has three tiers; x is its center and y the top row of the flames.
type cake struct {
	x, y, h int
	half    [3]int // half width of each tier, top to bottom
	tier    int    // height of a tier
	top     int    // first row of the top tier
	candles []candle
}

const candleHeight = 2

// flames are the tip and body of a flame.
var flames = [][2]string{{".", ")"}, {"'", "("}, {",", "|"}, {"^", ")"}, {"'", "|"}, {".", "("}}

func newCake(width, height int, rng *rand.Rand) *cake {
	k := &cake{tier: 2, top: candleHeight + 1}
	if height > minCake {
		k.top++ // room for the tip of the flames
	}
	k.tier = max(2, (height-k.top-1)/3)
	k.h = k.top + 3*k.tier + 1
	full := width/2 - 2
	k.half = [3]int{full * 45 / 100, full * 72 / 100, full}

	add := func(dx, y int) {
		k.candles = append(k.candles, candle{
			dx: dx, y: y,
			style: lights[len(k.candles)%len(lights)],
			flame: rng.IntN(len(flames)),
			wait:  rng.Float64() * 0.2,
		})
	}
	const gap = 5
	n := (k.half[0] - 1) / gap
	for i := -n; i <= n; i++ {
		add(i*gap, k.top-1)
	}
	for i := 1; i < 3; i++ { // one on each side of the lower tiers
		if k.half[i]-k.half[i-1] >= 4 {
			dx := (k.half[i] + k.half[i-1] + 1) / 2
			add(-dx, k.top+i*k.tier-1)
			add(dx, k.top+i*k.tier-1)
		}
	}
	return k
}

func (k *cake) update(dt float64, rng *rand.Rand) {
	for i := range k.candles {
		cd := &k.candles[i]
		if cd.wait -= dt; cd.wait <= 0 {
			cd.flame = (cd.flame + 1 + rng.IntN(len(flames)-1)) % len(flames)
			cd.wait = 0.08 + rng.Float64()*0.2
		}
	}
}

func (k *cake) draw(c *canvas.Canvas) {
	sponge := [3]canvas.Style{pink, cream, brown}
	for i, half := range k.half {
		y := k.y + k.top + i*k.tier
		for dx := -half; dx <= half; dx++ {
			// Icing on top, with drips of different length.
			c.Set(k.x+dx, y, "@&@%"[pick(dx, i)%4], white)
			for row := 1; row < k.tier; row++ {
				n := pick(dx, i*8+row)
				ch, style := byte(' '), sponge[i]
				switch {
				case dx == -half || dx == half:
					ch = '|'
				case row == 1 && k.tier > 2 && pick(dx/2, i)%3 == 0:
					ch, style = 'U', white
				case row == k.tier-1 && k.tier > 2:
					ch = '='
				case n%7 == 0:
					ch, style = "o*+"[n/7%3], lights[n/21%len(lights)]
				default:
					ch = ':'
				}
				c.Set(k.x+dx, y+row, ch, style)
			}
		}
	}
	full := k.half[2] + 2
	for dx := -full; dx <= full; dx++ {
		ch := byte('_')
		switch dx {
		case -full:
			ch = '\\'
		case full:
			ch = '/'
		}
		c.Set(k.x+dx, k.y+k.h-1, ch, faint)
	}
	for _, cd := range k.candles {
		x, y := k.x+cd.dx, k.y+cd.y
		for i := range candleHeight {
			c.Set(x, y-i, "|H"[(i+cd.dx&1)&1], cd.style)
		}
		f := flames[cd.flame]
		c.Set(x, y-candleHeight, f[1][0], orange)
		if k.top > candleHeight+1 {
			c.Set(x, y-candleHeight-1, f[0][0], gold)
		}
	}
}
