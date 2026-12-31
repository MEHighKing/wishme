package canvas

import (
	"reflect"
	"strings"
	"testing"
)

func TestWidth(t *testing.T) {
	for in, want := range map[string]int{
		"abc": 3, "": 0, "é": 1, "e\u0301": 1, "日本": 4, "🎄": 2, "👩\u200d🚀": 2, "🇮🇳": 2,
	} {
		if got := Width(in); got != want {
			t.Errorf("Width(%q) = %d, want %d", in, got, want)
		}
	}
}

func TestClustersLimitCombiningMarks(t *testing.T) {
	got := Clusters("a" + strings.Repeat("\u0301", 100))
	if len(got) != 1 || len([]rune(got[0].Text)) != maxCluster {
		t.Errorf("got %d clusters: %v", len(got), got)
	}
}

func TestWrap(t *testing.T) {
	for _, tt := range []struct {
		in   string
		w    int
		want []string
	}{
		{"one two three", 7, []string{"one two", "three"}},
		{"abcdefgh", 3, []string{"abc", "def", "gh"}},
		{"a\nb", 9, []string{"a", "b"}},
		{"日本語", 4, []string{"日本", "語"}},
	} {
		if got := Wrap(tt.in, tt.w); !reflect.DeepEqual(got, tt.want) {
			t.Errorf("Wrap(%q, %d) = %q, want %q", tt.in, tt.w, got, tt.want)
		}
	}
}

func TestWideCharactersAreNeverHalved(t *testing.T) {
	c := New(6, 1)
	c.Text(0, 0, "日本", Style{})
	c.Set(1, 0, 'x', Style{})
	c.Set(2, 0, 'y', Style{})
	if got := c.Line(0); got != " xy   " {
		t.Errorf("got %q", got)
	}
	c.Text(5, 0, "日", Style{}) // does not fit
	if got := c.Line(0); got != " xy   " {
		t.Errorf("got %q", got)
	}
}

func TestRenderOnlyChanges(t *testing.T) {
	a, b := New(5, 2), New(5, 2)
	a.Set(1, 1, 'x', Style{Color: 40})
	b.Set(1, 1, 'x', Style{Color: 40})
	if got := b.Render(a, true); len(got) != 0 {
		t.Errorf("unchanged frame produced %q", got)
	}
	b.Set(2, 1, 'y', Style{})
	if got := string(b.Render(a, false)); got != "\x1b[2;3Hy" {
		t.Errorf("got %q", got)
	}
}

func TestBanner(t *testing.T) {
	b, ok := NewBanner("Hi", 80, 5)
	if !ok || b.W != 14 || b.H != glyphHeight || b.Letters != 2 {
		t.Errorf("got %d x %d, %v", b.W, b.H, ok)
	}
	for _, s := range []string{"日本", "", "a very long line of text"} {
		if _, ok := NewBanner(s, 20, 5); ok {
			t.Errorf("%q should not fit", s)
		}
	}
}

func TestFontRowsHaveEqualWidth(t *testing.T) {
	for r, g := range font {
		for _, row := range g {
			if len(row) != len(g[0]) {
				t.Errorf("glyph %q is ragged", r)
			}
		}
	}
}
