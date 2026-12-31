package options

import (
	"strings"
	"testing"
	"time"
)

var december = time.Date(2026, time.December, 31, 23, 0, 0, 0, time.UTC)

func TestParse(t *testing.T) {
	tests := []struct {
		args                string
		heading, name, note string
		theme               Theme
	}{
		{"", "Happy Holidays", "", "", Holiday},
		{"-wish|Hello there", "Hello there", "", "", Holiday},
		{"-wish|Hello|there|-snow|off", "Hello there", "", "", Holiday},
		{"-xmas", "Merry Christmas 2026", "", "", Xmas},
		{"--xmas|--wish=From us", "Merry Christmas 2026", "", "From us", Xmas},
		{"-newyear", "Happy New Year 2027", "", "", NewYear},
		{"-birthday", "Happy Birthday", "", "", Birthday},
		{"-birthday|Mary|Ann", "Happy Birthday", "Mary Ann", "", Birthday},
		{"-birthday|-wish|Have fun", "Happy Birthday", "", "Have fun", Birthday},
	}
	for _, tt := range tests {
		var args []string
		if tt.args != "" {
			args = strings.Split(tt.args, "|")
		}
		o, err := Parse(args, december)
		if err != nil {
			t.Errorf("%q: %v", tt.args, err)
			continue
		}
		if o.Heading != tt.heading || o.Name != tt.name || o.Note != tt.note || o.Theme != tt.theme {
			t.Errorf("%q: got %+v", tt.args, o)
		}
	}
}

func TestSwitches(t *testing.T) {
	o, err := Parse([]string{"-snow", "off", "-characters=off"}, december)
	if err != nil || o.Snow || o.Characters {
		t.Errorf("got %+v, %v", o, err)
	}
	o, err = Parse(nil, december)
	if err != nil || !o.Snow || !o.Characters {
		t.Errorf("defaults: got %+v, %v", o, err)
	}
}

func TestErrors(t *testing.T) {
	for _, args := range [][]string{
		{"-nope"}, {"stray"}, {"-"}, {"-wish"}, {"-wish="}, {"-wish", "\x1b\x07"},
		{"-snow"}, {"-snow", "maybe"}, {"-xmas", "-newyear"}, {"-xmas=1"},
		{"-wish", "a", "-wish", "b"}, {"-wish", strings.Repeat("x", MaxText+1)},
	} {
		if _, err := Parse(args, december); err == nil {
			t.Errorf("%q: expected an error", args)
		} else if strings.ContainsAny(err.Error(), "\x1b\x07") {
			t.Errorf("%q: error message holds control characters", args)
		}
	}
}

func TestWelcomedYear(t *testing.T) {
	for month, want := range map[time.Month]int{time.January: 2027, time.December: 2028} {
		if got := welcomedYear(time.Date(2027, month, 1, 0, 0, 0, 0, time.UTC)); got != want {
			t.Errorf("%s: got %d, want %d", month, got, want)
		}
	}
}

func TestClean(t *testing.T) {
	for in, want := range map[string]string{
		"\x1b]0;title\x07hi":       "]0;titlehi",
		"\x1b[2Jhi":                "[2Jhi",
		"\u009b2Jhi":               "2Jhi",
		"a\nb\tc":                  "a b c",
		"abc\u202edef\u2066":       "abcdef",
		"bad\xff\xfeutf8":          "badutf8",
		"\u0d28\u0d2e\u0d38\u0d4d": "\u0d28\u0d2e\u0d38\u0d4d",
	} {
		if got := clean(in); got != want {
			t.Errorf("clean(%q) = %q, want %q", in, got, want)
		}
	}
}

func FuzzClean(f *testing.F) {
	f.Add("\x1b[31mred\x1b[0m")
	f.Fuzz(func(t *testing.T, s string) {
		for _, r := range clean(s) {
			if r < 0x20 || (r >= 0x7f && r < 0xa0) {
				t.Fatalf("control character %U left in %q", r, s)
			}
		}
	})
}
