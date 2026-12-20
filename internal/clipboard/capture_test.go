package clipboard

import (
	"regexp"
	"testing"
)

var defaultRules = Rules{IgnoredTypes: DefaultIgnoredTypes}

func TestCaptureKeepsTextAndTitlesIt(t *testing.T) {
	raw := []Content{
		{Type: TypeString, Data: []byte("hello")},
		{Type: "dyn.ah62d4rv4gu8yc6durvwwaznwmuuha2pxsvw0e55bsmwca7d3sbwu", Data: []byte("x")},
		{Type: "com.apple.webarchive", Data: []byte("x")},
	}
	kept, title, ok := Capture(raw, "com.apple.Safari", defaultRules)
	if !ok || title != "hello" || len(kept) != 1 || kept[0].Type != TypeString {
		t.Errorf("Capture = %v, %q, %v; want only the text titled hello", kept, title, ok)
	}
}

func TestCaptureSkipsPasswordsAndIgnoredApps(t *testing.T) {
	concealed := []Content{
		{Type: TypeString, Data: []byte("hunter2")},
		{Type: "org.nspasteboard.ConcealedType", Data: []byte{}},
	}
	if _, _, ok := Capture(concealed, "", defaultRules); ok {
		t.Error("kept a concealed copy")
	}
	rules := defaultRules
	rules.IgnoredApps = []string{"com.example.vault"}
	if _, _, ok := Capture([]Content{{Type: TypeString, Data: []byte("x")}}, "com.example.vault", rules); ok {
		t.Error("kept a copy from an ignored app")
	}
}

func TestCaptureSkipsBlankTextButKeepsImages(t *testing.T) {
	if _, _, ok := Capture([]Content{{Type: TypeString, Data: []byte(" \n\t")}}, "", defaultRules); ok {
		t.Error("kept whitespace-only text")
	}
	if _, title, ok := Capture([]Content{{Type: TypePNG, Data: []byte{1}}}, "", defaultRules); !ok || title != "" {
		t.Errorf("image capture = %q, %v; want kept with no title", title, ok)
	}
}

func TestCaptureTitlesFilesByPath(t *testing.T) {
	raw := []Content{
		{Type: TypeFileURL, Data: []byte("file:///Users/me/a%20b.txt")},
		{Type: TypeFileURL, Data: []byte("file:///Users/me/c.png")},
		{Type: TypeString, Data: []byte("a b.txt")},
	}
	if _, title, ok := Capture(raw, "", defaultRules); !ok || title != "/Users/me/a b.txt\n/Users/me/c.png" {
		t.Errorf("file title = %q, %v", title, ok)
	}
}

func TestCaptureSkipsIgnoredPattern(t *testing.T) {
	rules := defaultRules
	rules.IgnoreRegexps = []*regexp.Regexp{regexp.MustCompile(`^sk-`)}
	if _, _, ok := Capture([]Content{{Type: TypeString, Data: []byte("sk-abc")}}, "", rules); ok {
		t.Error("kept text matching an ignore pattern")
	}
}
