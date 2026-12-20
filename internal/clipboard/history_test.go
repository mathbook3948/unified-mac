package clipboard

import (
	"slices"
	"testing"
	"time"
)

var t0 = time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)

func text(s string) []Content {
	return []Content{{Type: TypeString, Data: []byte(s)}}
}

func firstFree(free []byte) byte { return free[0] }

func titles(items []*Item) []string {
	var out []string
	for _, it := range items {
		out = append(out, it.Title)
	}
	return out
}

func TestNewestCopyComesFirst(t *testing.T) {
	h := NewHistory(200, nil, firstFree)
	h.Add(text("a"), "a", "", t0)
	h.Add(text("b"), "b", "", t0.Add(time.Second))
	if got := titles(h.Items()); !slices.Equal(got, []string{"b", "a"}) {
		t.Errorf("Items = %v, want [b a]", got)
	}
}

func TestSameCopyMergesAndMovesToTop(t *testing.T) {
	h := NewHistory(200, nil, firstFree)
	first, _ := h.Add(text("a"), "a", "com.apple.Safari", t0)
	h.Add(text("b"), "b", "", t0.Add(time.Second))
	again, _ := h.Add(text("a"), "a", "com.apple.Terminal", t0.Add(2*time.Second))
	if again != first {
		t.Fatal("copying the same text again made a new item")
	}
	if again.Copies != 2 || !again.LastCopied.Equal(t0.Add(2*time.Second)) || !again.FirstCopied.Equal(t0) {
		t.Errorf("merged item = %+v, want 2 copies, first at t0, last at t0+2s", again)
	}
	if again.App != "com.apple.Safari" {
		t.Errorf("merged item app = %q, want the first source", again.App)
	}
	if got := titles(h.Items()); !slices.Equal(got, []string{"a", "b"}) {
		t.Errorf("Items = %v, want [a b]", got)
	}
}

func TestSizeDropsOldestUnpinned(t *testing.T) {
	h := NewHistory(2, nil, firstFree)
	old, _ := h.Add(text("old"), "old", "", t0)
	h.TogglePin(old.ID)
	h.Add(text("a"), "a", "", t0.Add(time.Second))
	h.Add(text("b"), "b", "", t0.Add(2*time.Second))
	_, dropped := h.Add(text("c"), "c", "", t0.Add(3*time.Second))
	if got := titles(dropped); !slices.Equal(got, []string{"a"}) {
		t.Errorf("dropped = %v, want [a]", got)
	}
	if got := titles(h.Items()); !slices.Equal(got, []string{"old", "c", "b"}) {
		t.Errorf("Items = %v, want [old c b]", got)
	}
}

func TestPinsStayOnTopWithDistinctKeys(t *testing.T) {
	h := NewHistory(200, nil, firstFree)
	a, _ := h.Add(text("a"), "a", "", t0)
	b, _ := h.Add(text("b"), "b", "", t0.Add(time.Second))
	h.Add(text("c"), "c", "", t0.Add(2*time.Second))
	h.TogglePin(a.ID)
	h.TogglePin(b.ID)
	if a.Pin == "" || b.Pin == "" || a.Pin == b.Pin {
		t.Fatalf("pins = %q, %q, want two different keys", a.Pin, b.Pin)
	}
	if got := titles(h.Items()); !slices.Equal(got, []string{"b", "a", "c"}) {
		t.Errorf("Items = %v, want [b a c]", got)
	}
	if h.ByPin(a.Pin) != a {
		t.Errorf("ByPin(%q) did not find a", a.Pin)
	}
	h.TogglePin(a.ID)
	if a.Pin != "" {
		t.Errorf("toggling a pinned item left pin %q", a.Pin)
	}
}

func TestPinFailsWhenKeysRunOut(t *testing.T) {
	h := NewHistory(200, nil, firstFree)
	var last *Item
	for i := range len(PinKeys) + 1 {
		last, _ = h.Add(text(string(rune('A'+i))), "", "", t0.Add(time.Duration(i)*time.Second))
		ok := h.TogglePin(last.ID)
		if want := i < len(PinKeys); ok != want {
			t.Fatalf("pin %d = %v, want %v", i, ok, want)
		}
	}
	if last.Pin != "" {
		t.Errorf("item past the last key got pin %q", last.Pin)
	}
}

func TestClearKeepsPinsAndClearAllDoesNot(t *testing.T) {
	h := NewHistory(200, nil, firstFree)
	a, _ := h.Add(text("a"), "a", "", t0)
	h.Add(text("b"), "b", "", t0.Add(time.Second))
	h.TogglePin(a.ID)
	if got := titles(h.Clear()); !slices.Equal(got, []string{"b"}) {
		t.Errorf("Clear dropped %v, want [b]", got)
	}
	if got := titles(h.ClearAll()); !slices.Equal(got, []string{"a"}) {
		t.Errorf("ClearAll dropped %v, want [a]", got)
	}
	if len(h.Items()) != 0 {
		t.Errorf("Items after ClearAll = %v", titles(h.Items()))
	}
}

func TestSearchIgnoresCase(t *testing.T) {
	h := NewHistory(200, nil, firstFree)
	h.Add(text("Hello World"), "Hello World", "", t0)
	h.Add(text("한글 메모"), "한글 메모", "", t0.Add(time.Second))
	h.Add(text("other"), "other", "", t0.Add(2*time.Second))
	if got := titles(h.Search("WORLD")); !slices.Equal(got, []string{"Hello World"}) {
		t.Errorf("Search(WORLD) = %v", got)
	}
	if got := titles(h.Search("메모")); !slices.Equal(got, []string{"한글 메모"}) {
		t.Errorf("Search(메모) = %v", got)
	}
	if got := len(h.Search("")); got != 3 {
		t.Errorf("Search(\"\") returned %d items, want 3", got)
	}
}

func TestWithoutFormattingKeepsTextAndFiles(t *testing.T) {
	it := &Item{Contents: []Content{
		{Type: TypeRTF, Data: []byte("{\\rtf1 x}")},
		{Type: TypeString, Data: []byte("x")},
		{Type: TypeHTML, Data: []byte("<b>x</b>")},
	}}
	got := it.WithoutFormatting()
	if len(got) != 1 || got[0].Type != TypeString {
		t.Errorf("WithoutFormatting = %v, want only the plain text", got)
	}
	img := &Item{Contents: []Content{{Type: TypePNG, Data: []byte{1}}}}
	if got := img.WithoutFormatting(); len(got) != 1 {
		t.Errorf("an item without text lost contents: %v", got)
	}
}

func TestTouchMovesItemToTop(t *testing.T) {
	h := NewHistory(200, nil, firstFree)
	a, _ := h.Add(text("a"), "a", "", t0)
	h.Add(text("b"), "b", "", t0.Add(time.Second))
	h.Touch(a.ID, t0.Add(2*time.Second))
	if got := titles(h.Items()); !slices.Equal(got, []string{"a", "b"}) || a.Copies != 2 {
		t.Errorf("Items = %v, copies = %d; want [a b] and 2", got, a.Copies)
	}
}

func TestSetSizeDropsWhatNoLongerFits(t *testing.T) {
	h := NewHistory(3, nil, firstFree)
	pinned, _ := h.Add(text("pinned"), "pinned", "", t0)
	h.TogglePin(pinned.ID)
	for i, s := range []string{"a", "b", "c"} {
		h.Add(text(s), s, "", t0.Add(time.Duration(i+1)*time.Second))
	}
	if got := titles(h.SetSize(1)); !slices.Equal(got, []string{"b", "a"}) {
		t.Errorf("dropped = %v, want [b a]", got)
	}
	if got := titles(h.Items()); !slices.Equal(got, []string{"pinned", "c"}) {
		t.Errorf("Items = %v, want [pinned c]", got)
	}
}
