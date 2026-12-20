package macos

import (
	"testing"

	"github.com/ebitengine/purego/objc"
)

const utf8Encoding = 4

func goString(ns id) string {
	n := objc.Send[uint](ns, sel("lengthOfBytesUsingEncoding:"), utf8Encoding)
	buf := make([]byte, n+1)
	objc.Send[bool](ns, sel("getCString:maxLength:encoding:"), &buf[0], uint(len(buf)), utf8Encoding)
	return string(buf[:n])
}

func retainCount(obj id) uint {
	return objc.Send[uint](obj, sel("retainCount"))
}

func TestStringRoundTrip(t *testing.T) {
	withPool(func() {
		for _, s := range []string{"", "UnifiedMac", "한/영 전환", "emoji 🔋"} {
			if got := goString(nsString(s)); got != s {
				t.Errorf("goString(nsString(%q)) = %q", s, got)
			}
		}
	})
}

func TestMenuRowsAreOwnedOnlyByTheMenu(t *testing.T) {
	var m *menu
	withPool(func() {
		m = newMenu([]MenuItem{{Title: "행", OnClick: func() {}}, {Title: "정보"}})
	})
	defer withPool(m.release)

	for i := range 2 {
		var row id
		withPool(func() { row = m.id.Send(sel("itemAtIndex:"), i) })
		if got := retainCount(row); got != 1 {
			t.Errorf("row %d retainCount = %d after the pool drained, want 1", i, got)
		}
	}
}

func TestRowWithoutActionIsDisabled(t *testing.T) {
	withPool(func() {
		m := newMenu([]MenuItem{{Title: "행", OnClick: func() {}}, {Title: "정보"}})
		defer m.release()
		for i, want := range []bool{true, false} {
			row := m.id.Send(sel("itemAtIndex:"), i)
			if got := objc.Send[bool](row, sel("isEnabled")); got != want {
				t.Errorf("row %d isEnabled = %v, want %v", i, got, want)
			}
		}
	})
}
