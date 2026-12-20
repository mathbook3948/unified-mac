package macos

import "testing"

func TestStringRoundTrip(t *testing.T) {
	for _, s := range []string{"", "UnifiedMac", "한/영 전환", "emoji 🔋"} {
		if got := GoString(String(s)); got != s {
			t.Errorf("GoString(String(%q)) = %q", s, got)
		}
	}
}
