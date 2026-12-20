package clipboard

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestDisplayShowsSpecialSymbols(t *testing.T) {
	cases := map[string]string{
		"a\nb":     "a⏎b",
		"a\tb":     "a⇥b",
		"  x ":     "··x·",
		"line\r\n": "line⏎",
		"한글 그대로":   "한글 그대로",
	}
	for in, want := range cases {
		if got := Display(in); got != want {
			t.Errorf("Display(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestDisplayCutsLongTitles(t *testing.T) {
	if n := utf8.RuneCountInString(Display(strings.Repeat("가", 5000))); n != displayLimit {
		t.Errorf("Display of 5000 runes has %d runes, want %d", n, displayLimit)
	}
}
