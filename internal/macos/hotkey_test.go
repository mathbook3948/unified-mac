package macos

import "testing"

const keyCodeF13 = 105

func TestHotkeyRegistersOnceAndFreesOnUnregister(t *testing.T) {
	var first, second, third *Hotkey
	var err1, err2, err3 error
	onMain(func() {
		class("NSApplication").Send(sel("sharedApplication"))
		first, err1 = RegisterHotkey(keyCodeF13, ModControl|ModOption|ModShift, func() {})
		second, err2 = RegisterHotkey(keyCodeF13, ModControl|ModOption|ModShift, func() {})
		if first != nil {
			first.Unregister()
		}
		third, err3 = RegisterHotkey(keyCodeF13, ModControl|ModOption|ModShift, func() {})
		if third != nil {
			third.Unregister()
		}
	})
	if err1 != nil {
		t.Fatalf("first register: %v", err1)
	}
	if err2 == nil || second != nil {
		t.Errorf("registering the same shortcut twice succeeded")
	}
	if err3 != nil {
		t.Errorf("register after Unregister: %v", err3)
	}
}
