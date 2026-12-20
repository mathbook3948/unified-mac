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

const (
	flagShift   = 1 << 17
	flagControl = 1 << 18
	flagOption  = 1 << 19
	flagCommand = 1 << 20
)

var keyNames = func() map[uint32]string {
	m := make(map[uint32]string, len(ansiKeyCodes))
	for name, code := range ansiKeyCodes {
		m[code] = name
	}
	return m
}()

// ShortcutFromKey writes a key press, as AppKit reports its key code and
// modifier flags, in the form ParseShortcut reads. ok is false for a key
// ParseShortcut does not know or a press without Command, Option or
// Control.
func ShortcutFromKey(keyCode uint32, flags uint) (string, bool) {
	key, known := keyNames[keyCode]
	if !known || flags&(flagCommand|flagOption|flagControl) == 0 {
		return "", false
	}
	var parts []string
	for _, m := range []struct {
		flag uint
		name string
	}{{flagControl, "control"}, {flagOption, "option"}, {flagShift, "shift"}, {flagCommand, "command"}} {
		if flags&m.flag != 0 {
			parts = append(parts, m.name)
		}
	}
	return strings.Join(append(parts, key), "+"), true
}

// ShortcutLabel shows a shortcut the way macOS menus do, such as ⇧⌘C. It
// returns s unchanged when ParseShortcut cannot read it.
func ShortcutLabel(s string) string {
	code, mods, err := ParseShortcut(s)
	if err != nil {
		return s
	}
	var b strings.Builder
	for _, m := range []struct {
		mod    uint32
		symbol string
	}{{ModControl, "⌃"}, {ModOption, "⌥"}, {ModShift, "⇧"}, {ModCommand, "⌘"}} {
		if mods&m.mod != 0 {
			b.WriteString(m.symbol)
		}
	}
	key := keyNames[code]
	if key == "space" {
		b.WriteString("Space")
	} else {
		b.WriteString(strings.ToUpper(key))
	}
	return b.String()
}
