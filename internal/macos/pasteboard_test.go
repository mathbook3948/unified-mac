package macos

import (
	"reflect"
	"testing"

	"github.com/ebitengine/purego/objc"
)

func TestPasteboardRoundTripKeepsEveryFile(t *testing.T) {
	want := []PasteboardContent{
		{Type: "public.utf8-plain-text", Data: []byte("한/영 test")},
		{Type: "public.html", Data: []byte("<b>x</b>")},
		{Type: pasteboardTypeFileURL, Data: []byte("file:///tmp/a.txt")},
		{Type: pasteboardTypeFileURL, Data: []byte("file:///tmp/b.txt")},
	}
	var before, after int
	var got []PasteboardContent
	onMain(func() {
		pb := class("NSPasteboard").Send(sel("pasteboardWithUniqueName"))
		defer pb.Send(sel("releaseGlobally"))
		before = objc.Send[int](pb, sel("changeCount"))
		after = writePasteboard(pb, want)
		got = readPasteboard(pb)
	})
	if after == before {
		t.Errorf("change count did not move: %d", after)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("readPasteboard =\n%q\nwant\n%q", got, want)
	}
}
