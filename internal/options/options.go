// Package options parses and sanitizes the command line.
package options

import (
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// Theme selects what is drawn.
type Theme int

const (
	Holiday Theme = iota
	Xmas
	NewYear
	Birthday
)

// MaxText is the longest wish or name accepted, in characters.
const MaxText = 120

// Usage is the text printed by -help.
const Usage = `wishme - animated ASCII greetings for your terminal

Usage:
  wishme [options]

Greetings (choose one):
  -xmas               "Merry Christmas" with the current year
  -newyear            "Happy New Year" with the year being welcomed
  -birthday [NAME]    a cake with lit candles instead of the snow scene

Options:
  -wish TEXT          your own text; with a greeting, shown below it
  -snow on|off        falling snow and snow on the ground (default on)
  -characters on|off  moving celebration characters (default on)
  -version            print the version
  -help               print this help

Press q, Esc or Ctrl+C to quit. Set NO_COLOR=1 to turn colors off.

Examples:
  wishme -wish "Happy Holidays, team!"
  wishme -xmas -wish "Love from all of us"
  wishme -newyear -snow off
  wishme -birthday Alex
`

// Options is the validated command line. All text in it is safe to print.
type Options struct {
	Theme      Theme
	Heading    string // main greeting
	Name       string // birthday name, may be empty
	Note       string // extra wish shown below a greeting, may be empty
	Snow       bool
	Characters bool
	Help       bool
	Version    bool
}

// Parse reads the arguments. It accepts -flag, --flag and -flag=value.
func Parse(args []string, now time.Time) (Options, error) {
	o := Options{Snow: true, Characters: true}
	wish := ""
	seen := map[string]bool{}

	setTheme := func(t Theme) error {
		if o.Theme != Holiday {
			return errors.New("use only one of -xmas, -newyear and -birthday")
		}
		o.Theme = t
		return nil
	}

	for i := 0; i < len(args); {
		arg := args[i]
		i++
		if len(arg) < 2 || arg[0] != '-' {
			return o, fmt.Errorf("unexpected argument %q", arg)
		}
		name, value, hasValue := strings.Cut(strings.TrimPrefix(arg[1:], "-"), "=")
		if seen[name] {
			return o, fmt.Errorf("-%s is given more than once", clean(name))
		}
		seen[name] = true

		// Text and switches take the words up to the next option, so that
		// names with spaces work without quotes.
		if !hasValue && (name == "wish" || name == "birthday" || name == "snow" || name == "characters") {
			start := i
			for i < len(args) && !strings.HasPrefix(args[i], "-") {
				i++
			}
			value = strings.Join(args[start:i], " ")
			hasValue = i > start
		} else if hasValue && (name == "xmas" || name == "newyear" || name == "help" || name == "h" || name == "version") {
			return o, fmt.Errorf("-%s does not take a value", name)
		}

		var err error
		switch name {
		case "help", "h":
			o.Help = true
		case "version":
			o.Version = true
		case "xmas":
			err = setTheme(Xmas)
		case "newyear":
			err = setTheme(NewYear)
		case "birthday":
			if err = setTheme(Birthday); err == nil && hasValue {
				o.Name, err = text(name, value)
			}
		case "wish":
			wish, err = text(name, value)
		case "snow":
			o.Snow, err = onOff(name, value)
		case "characters":
			o.Characters, err = onOff(name, value)
		default:
			err = fmt.Errorf("unknown option %q", arg)
		}
		if err != nil {
			return o, err
		}
	}

	switch o.Theme {
	case Xmas:
		o.Heading = fmt.Sprintf("Merry Christmas %d", now.Year())
	case NewYear:
		o.Heading = fmt.Sprintf("Happy New Year %d", welcomedYear(now))
	case Birthday:
		o.Heading = "Happy Birthday"
	default:
		o.Heading = "Happy Holidays"
		if wish != "" {
			o.Heading, wish = wish, ""
		}
	}
	o.Note = wish
	return o, nil
}

// welcomedYear is the coming year in the second half of a year, and the
// current one for wishes sent after New Year's Day.
func welcomedYear(now time.Time) int {
	if now.Month() >= time.July {
		return now.Year() + 1
	}
	return now.Year()
}

func onOff(name, value string) (bool, error) {
	switch value {
	case "on":
		return true, nil
	case "off":
		return false, nil
	}
	return false, fmt.Errorf("-%s must be on or off", name)
}

func text(name, value string) (string, error) {
	s := clean(value)
	if s == "" {
		return "", fmt.Errorf("-%s needs some text", name)
	}
	if utf8.RuneCountInString(s) > MaxText {
		return "", fmt.Errorf("-%s is too long, the limit is %d characters", name, MaxText)
	}
	return s, nil
}

// clean removes everything that could make a terminal do more than show
// text: escape and other control characters, invisible formatting such as
// bidirectional overrides, private-use characters and invalid UTF-8.
func clean(s string) string {
	s = strings.Map(func(r rune) rune {
		switch {
		case r == utf8.RuneError:
			return -1
		case unicode.IsSpace(r):
			return ' '
		case r == '\u2019': // typographic apostrophe
			return '\''
		case r == '\u200c' || r == '\u200d': // joiners, needed by some scripts and emoji
			return r
		case !unicode.IsGraphic(r):
			return -1
		}
		return r
	}, s)
	return strings.Join(strings.Fields(s), " ")
}
