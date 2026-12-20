package clipboard

import (
	"reflect"
	"testing"
	"time"
)

func TestStoreRoundTripKeepsContentsApart(t *testing.T) {
	s := Store{Dir: t.TempDir()}
	h := NewHistory(200, nil, firstFree)
	img := []Content{{Type: TypePNG, Data: []byte{0x89, 'P', 'N', 'G'}}}
	a, _ := h.Add(text("a"), "a", "com.apple.Safari", t0)
	b, _ := h.Add(img, "", "", t0.Add(time.Second))
	b.Thumbnail = []byte{1, 2}
	h.TogglePin(a.ID)
	for _, it := range h.Items() {
		if err := s.SaveContents(it); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.SaveIndex(h.Items()); err != nil {
		t.Fatal(err)
	}

	loaded, err := s.Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded) != 2 || loaded[0].ID != a.ID || loaded[0].Pin != a.Pin || loaded[1].ID != b.ID {
		t.Fatalf("Load = %+v, want a (pinned) then b", loaded)
	}
	if loaded[1].Contents != nil {
		t.Errorf("Load read contents eagerly")
	}
	if !reflect.DeepEqual(loaded[1].Thumbnail, []byte{1, 2}) {
		t.Errorf("thumbnail = %v", loaded[1].Thumbnail)
	}
	got, err := s.Contents(b.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, img) {
		t.Errorf("Contents = %v, want %v", got, img)
	}

	if err := s.Delete([]*Item{b}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Contents(b.ID); err == nil {
		t.Errorf("contents still readable after Delete")
	}
}

func TestLoadWithoutIndexIsEmpty(t *testing.T) {
	items, err := Store{Dir: t.TempDir()}.Load()
	if err != nil || items != nil {
		t.Errorf("Load = %v, %v, want nil, nil", items, err)
	}
}
