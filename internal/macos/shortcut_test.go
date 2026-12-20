package macos

import "testing"

func TestParseShortcut(t *testing.T) {
	code, mods, err := ParseShortcut("shift+command+c")
	if err != nil || code != 0x08 || mods != ModShift|ModCommand {
		t.Errorf("ParseShortcut(shift+command+c) = %#x, %#x, %v", code, mods, err)
	}
	if _, _, err := ParseShortcut("hyper+c"); err == nil {
		t.Error("accepted an unknown modifier")
	}
	if _, _, err := ParseShortcut("command+f19"); err == nil {
		t.Error("accepted an unknown key")
	}
}
