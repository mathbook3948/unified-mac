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

func TestHidutilArgsMatchOnlyTheKeyboard(t *testing.T) {
	args, err := hidutilArgs(BuiltIn, []hidMapping{{Src: 0x7000000e7, Dst: 0x70000006e}})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"property",
		"--matching", `{"PrimaryUsage":6,"PrimaryUsagePage":1,"ProductID":641,"VendorID":1452}`,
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
