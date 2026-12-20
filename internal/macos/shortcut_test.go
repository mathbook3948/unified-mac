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

func TestShortcutFromKeyRoundTrips(t *testing.T) {
	s, ok := ShortcutFromKey(0x04, flagCommand|flagOption)
	if !ok || s != "option+command+h" {
		t.Fatalf("ShortcutFromKey = %q, %v", s, ok)
	}
	code, mods, err := ParseShortcut(s)
	if err != nil || code != 0x04 || mods != ModCommand|ModOption {
		t.Errorf("ParseShortcut(%q) = %d, %#x, %v", s, code, mods, err)
	}
	if got := ShortcutLabel(s); got != "⌥⌘H" {
		t.Errorf("label = %q", got)
	}
}

func TestShortcutFromKeyNeedsAModifier(t *testing.T) {
	if _, ok := ShortcutFromKey(0x04, flagShift); ok {
		t.Error("Shift+H accepted as a shortcut")
	}
	if _, ok := ShortcutFromKey(0x7a, flagCommand); ok {
		t.Error("an unknown key accepted")
	}
	if got := ShortcutLabel("control+shift+space"); got != "⌃⇧Space" {
		t.Errorf("label = %q", got)
	}
}
