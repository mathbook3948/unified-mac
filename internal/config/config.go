// Package config reads and writes the settings file,
// ~/Library/Application Support/UnifiedMac/config.json.
package config

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/mathbook3948/unified-mac/internal/clipboard"
	"github.com/mathbook3948/unified-mac/internal/keymap"
	"github.com/mathbook3948/unified-mac/internal/menubar"
)

const (
	legacyBuiltInVendorID  = 0x5ac
	legacyBuiltInProductID = 0x281
)

// Config is everything the app keeps between launches.
type Config struct {
	Keyboards       []keymap.Keyboard  `json:"keyboards"`
	Clipboard       clipboard.Settings `json:"clipboard"`
	MenuBar         menubar.Settings   `json:"menuBar"`
	AllowListAccess []byte             `json:"allowListAccess,omitempty"`
}

// Default is the config before the owner changes anything.
func Default() Config {
	return Config{
		Keyboards: []keymap.Keyboard{keymap.BuiltIn},
		Clipboard: clipboard.DefaultSettings(),
		MenuBar:   menubar.DefaultSettings(),
	}
}

// Path is where the settings file lives.
func Path() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "UnifiedMac", "config.json"), nil
}

// Load reads the file at path over Default, so a setting the file lacks
// keeps its default and a setting it has replaces the default whole: objects
// merge key by key, and a list in the file replaces the default list. The
// result is decoded into a fresh Config, so no default's memory is reused. When there is no file, it writes Default there so the
// owner has a file to edit, and returns it.
func Load(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		c := Default()
		return c, Save(path, c)
	}
	if err != nil {
		return Config{}, err
	}
	defaults, err := json.Marshal(Default())
	if err != nil {
		return Config{}, err
	}
	var c Config
	if err := json.Unmarshal(overlayJSON(defaults, data), &c); err != nil {
		return Config{}, err
	}
	migrateLegacyBuiltIn(c.Keyboards)
	return c, nil
}

func migrateLegacyBuiltIn(keyboards []keymap.Keyboard) {
	for i := range keyboards {
		kb := &keyboards[i]
		if !kb.BuiltIn && kb.VendorID == legacyBuiltInVendorID && kb.ProductID == legacyBuiltInProductID {
			kb.BuiltIn = true
			kb.VendorID = 0
			kb.ProductID = 0
		}
	}
}

func overlayJSON(base, over []byte) []byte {
	var b, o map[string]json.RawMessage
	if json.Unmarshal(base, &b) != nil || json.Unmarshal(over, &o) != nil || b == nil || o == nil {
		return over
	}
	for k, v := range o {
		b[k] = overlayJSON(b[k], v)
	}
	merged, err := json.Marshal(b)
	if err != nil {
		return over
	}
	return merged
}

// Save writes c to path, replacing the file in one step.
func Save(path string, c Config) error {
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, append(data, '\n'), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
