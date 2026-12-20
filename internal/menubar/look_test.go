package menubar

import "testing"

func TestColorsRoundTrip(t *testing.T) {
	for _, hex := range []string{"#FF3366", "#000000", "#FFFFFF", "#0A7BC4"} {
		r, g, b, err := ParseColor(hex)
		if err != nil {
			t.Fatal(err)
		}
		if got := FormatColor(r, g, b); got != hex {
			t.Errorf("%s came back as %s", hex, got)
		}
	}
	for _, bad := range []string{"", "#FFF", "#GGGGGG", "FF336"} {
		if _, _, _, err := ParseColor(bad); err == nil {
			t.Errorf("%q parsed", bad)
		}
	}
}

func TestFilledKeepsWhatIsSet(t *testing.T) {
	l := Look{Tint: TintSolid, Color: "#000000"}.Filled()
	if l.Color != "#000000" || l.Color2 == "" || l.Opacity != 0.5 || l.BorderColor == "" {
		t.Errorf("filled %+v", l)
	}
}
