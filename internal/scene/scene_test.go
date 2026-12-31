package scene

import (
	"strings"
	"testing"
	"time"

	"github.com/MEHighKing/wishme/internal/canvas"
	"github.com/MEHighKing/wishme/internal/options"
)

func parse(t testing.TB, args ...string) options.Options {
	t.Helper()
	o, err := options.Parse(args, time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	return o
}

func frame(o options.Options, w, h, steps int) string {
	s := New(o, w, h)
	for range steps {
		s.Update(0.1)
	}
	c := canvas.New(w, h)
	s.Draw(c)
	var lines []string
	for y := range h {
		lines = append(lines, c.Line(y))
	}
	return strings.Join(lines, "\n")
}

// Every scene must survive every terminal size.
func TestAllSizes(t *testing.T) {
	long := strings.Repeat("long wish ", 11)
	for _, args := range [][]string{
		{}, {"-xmas", "-wish", long}, {"-newyear"}, {"-wish", long}, {"-wish", "日本語 🎄"},
		{"-birthday"}, {"-birthday", "Alex", "-wish", long}, {"-birthday", long},
		{"-snow", "off", "-characters", "off"},
	} {
		o := parse(t, args...)
		for w := 1; w <= 210; w += 1 + w/12 {
			for h := 1; h <= 70; h += 1 + h/12 {
				s := New(o, w, h)
				for range 30 {
					s.Update(0.2)
					s.Draw(canvas.New(w, h))
				}
			}
		}
	}
}

// Text must be visible in full on a common small terminal.
func TestPlainTextIsShown(t *testing.T) {
	for _, tt := range []struct {
		args []string
		want string
	}{
		{[]string{"-wish", "日本語"}, "日本語"},
		{[]string{"-xmas", "-wish", "From us"}, "From us"},
		{[]string{"-birthday", "日本語", "-wish", "Have fun"}, "日本語"},
		{[]string{"-birthday", "日本語", "-wish", "Have fun"}, "Have fun"},
	} {
		if got := frame(parse(t, tt.args...), 80, 24, 5); !strings.Contains(got, tt.want) {
			t.Errorf("%q: %q is missing in\n%s", tt.args, tt.want, got)
		}
	}
}

func TestSwitchesRemoveThings(t *testing.T) {
	s := newHoliday(parse(t, "-snow", "off", "-characters", "off"), 100, 30, nil)
	if len(s.flakes) != 0 || s.drift != nil || len(s.lanes) != 0 {
		t.Error("snow or characters are still there")
	}
	if len(s.trees) == 0 {
		t.Error("the tree should stay")
	}
}

func TestBirthdayReplacesTheScene(t *testing.T) {
	b, ok := New(parse(t, "-birthday"), 80, 24).(*birthday)
	if !ok || b.cake == nil || len(b.cake.candles) == 0 {
		t.Fatal("expected a cake with candles")
	}
	if b.msg.h+b.cake.h > 24 {
		t.Errorf("message (%d) and cake (%d) do not fit in 24 rows", b.msg.h, b.cake.h)
	}
}

func TestSnowPilesUpToALimit(t *testing.T) {
	s := New(parse(t), 60, 20).(*holiday)
	for range 5000 {
		s.Update(0.1)
	}
	for x, d := range s.drift {
		if d > s.maxDrift {
			t.Fatalf("column %d is %f high", x, d)
		}
	}
}
