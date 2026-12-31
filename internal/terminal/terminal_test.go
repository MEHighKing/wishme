package terminal

import "testing"

func TestIsQuit(t *testing.T) {
	for in, want := range map[string]bool{
		"q": true, "Q": true, "\x03": true, "\x1b": true,
		"": false, "a": false, "\x1b[A": false, "\x1bOQ": false,
	} {
		if got := isQuit([]byte(in)); got != want {
			t.Errorf("isQuit(%q) = %v, want %v", in, got, want)
		}
	}
}
