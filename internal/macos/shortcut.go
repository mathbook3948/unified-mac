package macos

import (
	"fmt"
	"strings"
)

var ansiKeyCodes = map[string]uint32{
	"a": 0x00, "s": 0x01, "d": 0x02, "f": 0x03, "h": 0x04, "g": 0x05, "z": 0x06, "x": 0x07,
	"c": 0x08, "v": 0x09, "b": 0x0b, "q": 0x0c, "w": 0x0d, "e": 0x0e, "r": 0x0f, "y": 0x10,
	"t": 0x11, "1": 0x12, "2": 0x13, "3": 0x14, "4": 0x15, "6": 0x16, "5": 0x17, "9": 0x19,
	"7": 0x1a, "8": 0x1c, "0": 0x1d, "o": 0x1f, "u": 0x20, "i": 0x22, "p": 0x23, "l": 0x25,
	"j": 0x26, "k": 0x28, "n": 0x2d, "m": 0x2e, "space": 0x31,
}

var shortcutModifiers = map[string]uint32{
	"command": ModCommand, "cmd": ModCommand,
	"shift":  ModShift,
	"option": ModOption, "opt": ModOption, "alt": ModOption,
	"control": ModControl, "ctrl": ModControl,
}

// ParseShortcut reads a shortcut such as "shift+command+c" into a virtual
// key code and modifiers for RegisterHotkey.
func ParseShortcut(s string) (uint32, uint32, error) {
	parts := strings.Split(strings.ToLower(s), "+")
	var mods uint32
	for _, p := range parts[:len(parts)-1] {
		m, ok := shortcutModifiers[strings.TrimSpace(p)]
		if !ok {
			return 0, 0, fmt.Errorf("shortcut %q: unknown modifier %q", s, p)
		}
		mods |= m
	}
	key := strings.TrimSpace(parts[len(parts)-1])
	code, ok := ansiKeyCodes[key]
	if !ok {
		return 0, 0, fmt.Errorf("shortcut %q: unknown key %q", s, key)
	}
	return code, mods, nil
}
