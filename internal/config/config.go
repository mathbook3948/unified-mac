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
)

// Config is everything the app keeps between launches.
type Config struct {
	Keyboards []keymap.Keyboard  `json:"keyboards"`
	Clipboard clipboard.Settings `json:"clipboard"`
}

// Default is the config before the owner changes anything.
func Default() Config {
	return Config{
		Keyboards: []keymap.Keyboard{keymap.BuiltIn},
		Clipboard: clipboard.DefaultSettings(),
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
// keeps its default. When there is no file, it writes Default there so the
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
	c := Default()
	if err := json.Unmarshal(data, &c); err != nil {
		return Config{}, err
	}
	return c, nil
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
