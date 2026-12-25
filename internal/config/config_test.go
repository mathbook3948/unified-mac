package config

import (
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/mathbook3948/unified-mac/internal/clipboard"
	"github.com/mathbook3948/unified-mac/internal/keymap"
)

func TestLoadWritesDefaultWhenMissing(t *testing.T) {
	path := filepath.Join(t.TempDir(), "UnifiedMac", "config.json")
	c, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(c, Default()) {
		t.Errorf("Load = %+v, want Default", c)
	}
	if _, err := os.Stat(path); err != nil {
		t.Errorf("Load did not write the default file: %v", err)
	}
}

func TestSaveThenLoadKeepsExternalKeyboard(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	want := Config{Clipboard: clipboard.DefaultSettings(), Keyboards: []keymap.Keyboard{
		keymap.BuiltIn,
		{Name: "External", VendorID: 0xae24, ProductID: 0x8918, Remaps: []keymap.Remap{
			{From: "left_control", To: "left_command"},
			{From: "right_option", To: "f19"},
		}},
	}}
	if err := Save(path, want); err != nil {
		t.Fatal(err)
	}
	got, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Load after Save = %+v, want %+v", got, want)
	}
}

func TestLoadKeepsDefaultsForMissingSettings(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte(`{"keyboards": [], "clipboard": {"paste_by_default": true}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	c, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(c.Keyboards) != 0 {
		t.Errorf("keyboards = %v, want the file's empty list", c.Keyboards)
	}
	if !c.Clipboard.PasteByDefault || c.Clipboard.Size != 200 || c.Clipboard.Hotkey != "shift+command+c" {
		t.Errorf("clipboard = %+v, want paste_by_default from the file and the rest default", c.Clipboard)
	}
}

func TestLoadReplacesDefaultKeyboardsWhole(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte(`{"keyboards": [{"name": "Ext"}]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	c, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	want := []keymap.Keyboard{{Name: "Ext"}}
	if !reflect.DeepEqual(c.Keyboards, want) {
		t.Errorf("keyboards = %+v, want %+v with nothing left from the built-in keyboard", c.Keyboards, want)
	}
}

func TestLoadLeavesDefaultsUntouched(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte(`{"clipboard": {"ignored_types": ["x"]}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	want := slices.Clone(Default().Clipboard.IgnoredTypes)
	c, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(c.Clipboard.IgnoredTypes, []string{"x"}) {
		t.Errorf("ignored_types = %v, want [x]", c.Clipboard.IgnoredTypes)
	}
	if got := Default().Clipboard.IgnoredTypes; !reflect.DeepEqual(got, want) {
		t.Errorf("default ignored_types after Load = %v, want %v", got, want)
	}
}

func TestLoadKeepsMenuBarDefaultsForMissingSettings(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte(`{"menuBar": {"hidden": ["com.a"]}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	c, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(c.MenuBar.Hidden) != 1 || c.MenuBar.RehideAfter != 15 {
		t.Errorf("menuBar = %+v, want hidden from the file and rehide 15 by default", c.MenuBar)
	}
	if len(c.Keyboards) != 1 {
		t.Errorf("keyboards = %v, want the built-in default", c.Keyboards)
	}
}

func TestLoadMigratesLegacyBuiltInKeyboard(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	raw := `{"keyboards": [
		{"name": "Apple Internal Keyboard", "vendor_id": 1452, "product_id": 641, "remaps": [{"from": "right_command", "to": "f19"}], "off": true},
		{"name": "Magic Keyboard", "vendor_id": 1452, "product_id": 615, "remaps": [{"from": "right_option", "to": "f19"}]},
		{"name": "External", "vendor_id": 44580, "product_id": 35096, "remaps": [{"from": "left_control", "to": "left_command"}]}
	]}`
	if err := os.WriteFile(path, []byte(raw), 0o644); err != nil {
		t.Fatal(err)
	}
	c, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	want := []keymap.Keyboard{
		{
			Name:    "Apple Internal Keyboard",
			BuiltIn: true,
			Remaps:  []keymap.Remap{{From: "right_command", To: "f19"}},
			Off:     true,
		},
		{
			Name:      "Magic Keyboard",
			VendorID:  0x5ac,
			ProductID: 0x267,
			Remaps:    []keymap.Remap{{From: "right_option", To: "f19"}},
		},
		{
			Name:      "External",
			VendorID:  0xae24,
			ProductID: 0x8918,
			Remaps:    []keymap.Remap{{From: "left_control", To: "left_command"}},
		},
	}
	if !reflect.DeepEqual(c.Keyboards, want) {
		t.Errorf("keyboards = %+v, want %+v", c.Keyboards, want)
	}
	if err := Save(path, c); err != nil {
		t.Fatal(err)
	}
	saved, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	text := string(saved)
	if !strings.Contains(text, `"built_in": true`) || strings.Contains(text, `"product_id": 641`) {
		t.Errorf("saved JSON did not replace legacy built-in IDs:\n%s", text)
	}
	if strings.Contains(text, `"built_in": false`) {
		t.Errorf("saved JSON included built_in for external keyboards:\n%s", text)
	}
}
