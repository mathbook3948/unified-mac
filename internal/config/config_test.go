package config

import (
	"os"
	"path/filepath"
	"reflect"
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
