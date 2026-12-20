package clipboard

import (
	"fmt"
	"regexp"
	"slices"
)

// Settings are the clipboard options.
type Settings struct {
	Size                      int      `json:"size"`
	Hotkey                    string   `json:"hotkey"`
	PasteByDefault            bool     `json:"paste_by_default"`
	RemoveFormattingByDefault bool     `json:"remove_formatting_by_default"`
	ClearOnQuit               bool     `json:"clear_on_quit"`
	IgnoredApps               []string `json:"ignored_apps"`
	IgnoredTypes              []string `json:"ignored_types"`
	IgnoreRegexps             []string `json:"ignore_regexps"`
}

// DefaultSettings are the clipboard options a new install starts with.
func DefaultSettings() Settings {
	return Settings{
		Size:          200,
		Hotkey:        "shift+command+c",
		IgnoredApps:   []string{},
		IgnoredTypes:  slices.Clone(DefaultIgnoredTypes),
		IgnoreRegexps: []string{},
	}
}

// Rules compiles the settings into capture rules.
func (s Settings) Rules() (Rules, error) {
	r := Rules{IgnoredTypes: s.IgnoredTypes, IgnoredApps: s.IgnoredApps}
	for _, pattern := range s.IgnoreRegexps {
		re, err := regexp.Compile(pattern)
		if err != nil {
			return Rules{}, fmt.Errorf("ignore_regexps %q: %w", pattern, err)
		}
		r.IgnoreRegexps = append(r.IgnoreRegexps, re)
	}
	return r, nil
}
