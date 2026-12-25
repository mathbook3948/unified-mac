package keymap

import (
	"strings"
	"testing"
)

func TestBuiltInMapsRightCommandToF19(t *testing.T) {
	src, err := usage(BuiltIn.Remaps[0].From)
	if err != nil {
		t.Fatal(err)
	}
	dst, err := usage(BuiltIn.Remaps[0].To)
	if err != nil {
		t.Fatal(err)
	}
	if src != 0x7000000e7 || dst != 0x70000006e {
		t.Errorf("right_command -> f19 = %#x -> %#x, want 0x7000000e7 -> 0x70000006e", src, dst)
	}
}

func TestHidutilArgsMatchBuiltInKeyboard(t *testing.T) {
	args, err := hidutilArgs(BuiltIn, []hidMapping{{Src: 0x7000000e7, Dst: 0x70000006e}})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"property",
		"--matching", `{"Built-In":1,"PrimaryUsage":6,"PrimaryUsagePage":1}`,
		"--set", `{"UserKeyMapping":[{"HIDKeyboardModifierMappingSrc":30064771303,"HIDKeyboardModifierMappingDst":30064771182}]}`,
	}
	if strings.Join(args, " ") != strings.Join(want, " ") {
		t.Errorf("hidutilArgs =\n%q\nwant\n%q", args, want)
	}
}

func TestHidutilArgsMatchExternalKeyboardByUSBIDs(t *testing.T) {
	ext := Keyboard{Name: "External", VendorID: 0xae24, ProductID: 0x8918}
	args, err := hidutilArgs(ext, []hidMapping{{Src: 0x7000000e7, Dst: 0x70000006e}})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"property",
		"--matching", `{"PrimaryUsage":6,"PrimaryUsagePage":1,"ProductID":35096,"VendorID":44580}`,
		"--set", `{"UserKeyMapping":[{"HIDKeyboardModifierMappingSrc":30064771303,"HIDKeyboardModifierMappingDst":30064771182}]}`,
	}
	if strings.Join(args, " ") != strings.Join(want, " ") {
		t.Errorf("hidutilArgs =\n%q\nwant\n%q", args, want)
	}
}

func TestApplyRejectsUnknownKey(t *testing.T) {
	err := Apply([]Keyboard{{Name: "test", Remaps: []Remap{{From: "right_cmd", To: "f19"}}}})
	if err == nil || !strings.Contains(err.Error(), `"right_cmd"`) {
		t.Errorf("Apply with an unknown key = %v, want an error naming it", err)
	}
}

func TestAnOffKeyboardRemapsNothing(t *testing.T) {
	kb := BuiltIn
	kb.Off = true
	m, err := mappings(kb)
	if err != nil || len(m) != 0 {
		t.Errorf("mappings of an off keyboard = %v, %v", m, err)
	}
	if m, _ := mappings(BuiltIn); len(m) != 1 {
		t.Errorf("mappings of the built-in keyboard = %v", m)
	}
}

func TestKeyLabels(t *testing.T) {
	for k, want := range map[Key]string{"right_command": "오른쪽 ⌘", "f19": "F19", "caps_lock": "Caps Lock"} {
		if got := k.Label(); got != want {
			t.Errorf("%s.Label() = %q, want %q", k, got, want)
		}
	}
}
