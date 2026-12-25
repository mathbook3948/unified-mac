package keymap

import (
	"encoding/json"
	"slices"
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
	if !slices.Equal(args, want) {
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
	if !slices.Equal(args, want) {
		t.Errorf("hidutilArgs =\n%q\nwant\n%q", args, want)
	}
}

func TestHidutilArgsRejectInvalidKeyboardMatchers(t *testing.T) {
	cases := []Keyboard{
		{Name: "missing-ids"},
		{Name: "missing-product", VendorID: 0xae24},
		{Name: "missing-vendor", ProductID: 0x8918},
		{Name: "negative-vendor", VendorID: -1, ProductID: 0x8918},
		{Name: "both-builtin-and-ids", BuiltIn: true, VendorID: 0xae24, ProductID: 0x8918},
		{Name: "both-builtin-and-vendor", BuiltIn: true, VendorID: 0xae24},
	}
	for _, kb := range cases {
		if args, err := hidutilArgs(kb, []hidMapping{}); err == nil {
			t.Errorf("%s: hidutilArgs succeeded with %q, want error", kb.Name, args)
		}
	}
}

func TestUnmarshalJSONUpgradesLegacyBuiltInOnly(t *testing.T) {
	cases := []struct {
		name string
		raw  string
		want Keyboard
	}{
		{
			name: "legacy-builtin",
			raw:  `{"name":"Apple Internal Keyboard","vendor_id":1452,"product_id":641,"remaps":[{"from":"right_command","to":"f19"}],"off":true}`,
			want: Keyboard{Name: "Apple Internal Keyboard", BuiltIn: true, Remaps: []Remap{{From: "right_command", To: "f19"}}, Off: true},
		},
		{
			name: "legacy-builtin-already-marked",
			raw:  `{"name":"Apple Internal Keyboard","built_in":true,"vendor_id":1452,"product_id":641}`,
			want: Keyboard{Name: "Apple Internal Keyboard", BuiltIn: true},
		},
		{
			name: "apple-external-keyboard",
			raw:  `{"name":"Magic Keyboard","vendor_id":1452,"product_id":615}`,
			want: Keyboard{Name: "Magic Keyboard", VendorID: 0x5ac, ProductID: 0x267},
		},
	}
	for _, tc := range cases {
		var got Keyboard
		if err := json.Unmarshal([]byte(tc.raw), &got); err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		if !slices.Equal(got.Remaps, tc.want.Remaps) || got.Name != tc.want.Name || got.BuiltIn != tc.want.BuiltIn || got.VendorID != tc.want.VendorID || got.ProductID != tc.want.ProductID || got.Off != tc.want.Off {
			t.Errorf("%s: got %+v, want %+v", tc.name, got, tc.want)
		}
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
