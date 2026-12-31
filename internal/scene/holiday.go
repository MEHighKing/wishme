package scene

import (
	"math"
	"math/rand/v2"

	"github.com/MEHighKing/wishme/internal/canvas"
	"github.com/MEHighKing/wishme/internal/options"
)

const (
	minTree   = 7 // half width of the smallest side tree
	maxTree   = 16
	skyHeight = 4 // rows kept free above the message
)

type flake struct {
	x, y, speed, phase float64
	ch                 byte
	style              canvas.Style
}

// lane is a path on which one character after another crosses the screen.
type lane struct {
	sprites []*sprite
	next    int
	x       float64
	speed   float64 // cells per second, always to the right
	ground  bool
}

type holiday struct {
	w, h       int
	t          float64
	rng        *rand.Rand
	snow       bool
	flakes     []flake
	drift      []float64 // height of the snow on the ground, per column
	maxDrift   float64
	lanes      []lane
	trees      []tree
	msg        message
	msgX, msgY int
}

func newHoliday(o options.Options, w, h int, rng *rand.Rand) *holiday {
	s := &holiday{w: w, h: h, rng: rng, snow: o.Snow}
	s.maxDrift = float64(max(1, h/7))
	floor := h - 1 // first row covered by the ground
	if s.snow {
		s.drift = make([]float64, w)
		a, b := rng.Float64()*6, rng.Float64()*6
		for x := range s.drift {
			hill := math.Sin(float64(x)/9+a) + math.Sin(float64(x)/23+b)
			s.drift[x] = math.Min(1.5+hill*0.4, s.maxDrift)
		}
		for range w * h / 40 {
			f := s.newFlake()
			f.y = rng.Float64() * float64(h)
			s.flakes = append(s.flakes, f)
		}
		floor = h - max(1, min(3, h/8))
	}

	if o.Characters && w >= 40 && h >= 16 {
		sky, ground := []*sprite{sleigh, bells}, []*sprite{snowman, gift, reindeer, gingerbread}
		if o.Theme == options.NewYear {
			sky, ground = []*sprite{balloons, rocket}, []*sprite{glasses, partyHat, gift, snowman}
		}
		s.lanes = []lane{
			{sprites: sky, speed: 11, x: float64(w) / 8},
			{sprites: ground, speed: 6, x: float64(w) / 5, ground: true},
			{sprites: ground, speed: 6, x: float64(w) * 0.7, next: 2, ground: true},
		}
	}

	colors := []canvas.Style{red, white, green}
	if o.Theme == options.NewYear {
		colors = []canvas.Style{gold, white, blue, pink}
	}

	// Two trees with the message between them, or one tree below the
	// message when the terminal is narrow.
	space := w - 2*(2*minTree+1) - 8
	if space >= 24 && h >= 16 {
		sky := 1
		if o.Characters {
			sky = skyHeight
		}
		s.msg = newMessage(o.Heading, "", o.Note, space, floor-sky, colors)
		tr := newTree(min(maxTree, ((w-s.msg.w)/2-4)/2), floor-1)
		side := (w - s.msg.w) / 2
		left := tr
		left.x, left.y = side/2, floor-tr.height()+1
		right := tr
		right.x, right.y = w-1-side/2, left.y
		s.trees = []tree{left, right}
		s.msgY = sky + (floor-sky-s.msg.h)/2
	} else {
		s.msg = newMessage(o.Heading, "", o.Note, w-4, max(1, h/2-1), colors)
		s.msgY = 1
		if room := floor - s.msg.h - 2; room >= 6 {
			tr := newTree(min(maxTree, w/2-2), room)
			tr.x, tr.y = w/2, floor-tr.height()+1
			s.trees = []tree{tr}
			s.msgY = max(1, (tr.y-s.msg.h)/2)
		} else {
			s.msgY = max(0, (floor-s.msg.h)/2)
		}
	}
	s.msgX = (w - s.msg.w) / 2
	return s
}

func (s *holiday) newFlake() flake {
	f := flake{
		x:     s.rng.Float64() * float64(s.w),
		speed: 2 + s.rng.Float64()*5,
		phase: s.rng.Float64() * 2 * math.Pi,
		style: faint,
	}
	switch {
	case f.speed > 5.5:
		f.ch, f.style = '*', white
	case f.speed > 4:
		f.ch, f.style = '+', snow
	case f.speed > 3:
		f.ch = 'o'
	default:
		f.ch = '.'
	}
	return f
}

func (s *holiday) Update(dt float64) {
	s.t += dt
	for i := range s.flakes {
		f := &s.flakes[i]
		f.y += f.speed * dt
		f.x += math.Sin(s.t+f.phase) * 2 * dt
		x := int(f.x)
		if x < 0 || x >= s.w {
			*f = s.newFlake()
			continue
		}
		if f.y >= float64(s.h)-s.drift[x] {
			s.settle(x)
			*f = s.newFlake()
		}
	}
	for i := range s.lanes {
		l := &s.lanes[i]
		l.x += l.speed * dt
		if l.x > float64(s.w) {
			l.next = (l.next + 1) % len(l.sprites)
			l.x = -float64(l.sprites[l.next].w) - s.rng.Float64()*15
		}
	}
}

// settle adds a landed flake to the lowest column nearby.
func (s *holiday) settle(x int) {
	low := x
	for _, n := range []int{x - 1, x + 1} {
		if n >= 0 && n < s.w && s.drift[n] < s.drift[low] {
			low = n
		}
	}
	s.drift[low] = math.Min(s.drift[low]+0.06, s.maxDrift)
}

func (s *holiday) Draw(c *canvas.Canvas) {
	for _, f := range s.flakes {
		c.Set(int(f.x), int(f.y), f.ch, f.style)
	}
	s.drawLanes(c, false)
	for _, tr := range s.trees {
		tr.draw(c, s.t)
	}
	s.drawGround(c)
	s.drawLanes(c, true)
	s.msg.draw(c, s.msgX, s.msgY, s.t)
}

func (s *holiday) drawGround(c *canvas.Canvas) {
	if !s.snow {
		for x := range s.w {
			c.Set(x, s.h-1, '_', faint)
		}
		return
	}
	for x, d := range s.drift {
		full := int(d)
		for i := range full {
			ch := byte('#')
			if pick(x, i)%5 == 0 {
				ch = '%'
			}
			c.Set(x, s.h-1-i, ch, snow)
		}
		switch rest := d - float64(full); {
		case rest > 0.66:
			c.Set(x, s.h-1-full, 'o', snow)
		case rest > 0.33:
			c.Set(x, s.h-1-full, '.', snow)
		}
	}
}

func (s *holiday) drawLanes(c *canvas.Canvas, ground bool) {
	for _, l := range s.lanes {
		if l.ground != ground {
			continue
		}
		sp := l.sprites[l.next]
		x := int(math.Floor(l.x))
		y := int(math.Round(0.5 + 0.5*math.Sin(s.t*1.5)))
		if ground {
			y = s.h - sp.h - 1
			if s.snow {
				middle := min(max(x+sp.w/2, 0), s.w-1)
				y = s.h - sp.h - int(s.drift[middle])
			}
		}
		sp.draw(c, x, y, s.t)
	}
}

// tree is a Christmas tree; x is its center and y its top row.
type tree struct {
	x, y  int
	rows  []int // half width of each row of branches
	trunk int
}

// newTree returns the largest tree within a half width and a height.
func newTree(half, height int) tree {
	for ; half > 2; half-- {
		var rows []int
		for i, end := range []int{half / 2, half * 3 / 4, half} {
			for w := []int{0, half / 4, half / 2}[i]; w <= end; w++ {
				rows = append(rows, w)
			}
		}
		if len(rows)+3 <= height {
			return tree{rows: rows, trunk: half / 4}
		}
	}
	return tree{rows: []int{0, 1, 2}, trunk: 0}
}

func (tr tree) height() int { return len(tr.rows) + 3 }

func (tr tree) draw(c *canvas.Canvas, t float64) {
	star := gold
	if int(t*2)%2 == 0 {
		star = white
	}
	c.Set(tr.x-1, tr.y, '\\', star)
	c.Set(tr.x, tr.y, '*', star)
	c.Set(tr.x+1, tr.y, '/', star)
	for i, half := range tr.rows {
		y := tr.y + 1 + i
		if half == 0 {
			c.Set(tr.x, y, '^', pine)
			continue
		}
		c.Set(tr.x-half, y, '/', pine)
		c.Set(tr.x+half, y, '\\', pine)
		last := i == len(tr.rows)-1 || tr.rows[i+1] < half
		for dx := -half + 1; dx < half; dx++ {
			n := pick(tr.x+dx, i)
			switch {
			case n%6 == 0: // a light that changes color
				c.Set(tr.x+dx, y, "oO@*"[n/6%4], lights[(n/24+int(t*1.5+float64(n%7)/7))%len(lights)])
			case last:
				c.Set(tr.x+dx, y, '_', pine)
			default:
				c.Set(tr.x+dx, y, "~^ ' "[n/6%5], pine)
			}
		}
	}
	for i := range 2 {
		for dx := -tr.trunk; dx <= tr.trunk; dx++ {
			c.Set(tr.x+dx, tr.y+1+len(tr.rows)+i, '|', brown)
		}
	}
}
