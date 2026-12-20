// Package keymap remaps keys per keyboard through hidutil, the remapping
// built into macOS. A mapping lasts until the keyboard is unplugged or the
// Mac restarts, so the app applies it again at every launch. Karabiner
// seizes the keyboards it manages, so it must be off for these to take
// effect.
package keymap

import (
	"encoding/json"
	"fmt"
	"os/exec"
)

const (
	usagePageKeyboard = 0x7
	usagePageDesktop  = 0x1
	usageKeyboard     = 0x6
)

// Key is a key name, spelled as Karabiner spells key_code.
type Key string

var usages = map[Key]uint64{
	"caps_lock":     0x39,
	"f13":           0x68,
	"f14":           0x69,
	"f15":           0x6a,
	"f16":           0x6b,
	"f17":           0x6c,
	"f18":           0x6d,
	"f19":           0x6e,
	"f20":           0x6f,
	"left_control":  0xe0,
	"left_shift":    0xe1,
	"left_option":   0xe2,
	"left_command":  0xe3,
	"right_control": 0xe4,
	"right_shift":   0xe5,
	"right_option":  0xe6,
	"right_command": 0xe7,
}

// Remap makes the key From act as the key To.
type Remap struct {
	From Key `json:"from"`
	To   Key `json:"to"`
}

// Keyboard is one keyboard, found by its USB vendor and product IDs, and
// the keys it remaps.
type Keyboard struct {
	Name      string  `json:"name"`
	VendorID  int     `json:"vendor_id"`
	ProductID int     `json:"product_id"`
	Remaps    []Remap `json:"remaps"`
}

// BuiltIn is the MacBook's own keyboard with right Command as F19, the key
// macOS switches input sources with on this Mac.
var BuiltIn = Keyboard{
	Name:      "Apple Internal Keyboard",
	VendorID:  0x5ac,
	ProductID: 0x281,
	Remaps:    []Remap{{From: "right_command", To: "f19"}},
}

type hidMapping struct {
	Src uint64 `json:"HIDKeyboardModifierMappingSrc"`
	Dst uint64 `json:"HIDKeyboardModifierMappingDst"`
}

// Apply sets every keyboard's remaps, replacing what it had.
func Apply(keyboards []Keyboard) error {
	for _, kb := range keyboards {
		mappings := make([]hidMapping, 0, len(kb.Remaps))
		for _, r := range kb.Remaps {
			src, err := usage(r.From)
			if err != nil {
				return fmt.Errorf("%s: %w", kb.Name, err)
			}
			dst, err := usage(r.To)
			if err != nil {
				return fmt.Errorf("%s: %w", kb.Name, err)
			}
			mappings = append(mappings, hidMapping{Src: src, Dst: dst})
		}
		if err := setMapping(kb, mappings); err != nil {
			return err
		}
	}
	return nil
}

// Clear removes every keyboard's remaps.
func Clear(keyboards []Keyboard) error {
	for _, kb := range keyboards {
		if err := setMapping(kb, []hidMapping{}); err != nil {
			return err
		}
	}
	return nil
}

func usage(k Key) (uint64, error) {
	u, ok := usages[k]
	if !ok {
		return 0, fmt.Errorf("unknown key %q", k)
	}
	return usagePageKeyboard<<32 | u, nil
}

func hidutilArgs(kb Keyboard, mappings []hidMapping) ([]string, error) {
	matching, err := json.Marshal(map[string]int{
		"VendorID":         kb.VendorID,
		"ProductID":        kb.ProductID,
		"PrimaryUsagePage": usagePageDesktop,
		"PrimaryUsage":     usageKeyboard,
	})
	if err != nil {
		return nil, err
	}
	set, err := json.Marshal(map[string][]hidMapping{"UserKeyMapping": mappings})
	if err != nil {
		return nil, err
	}
	return []string{"property", "--matching", string(matching), "--set", string(set)}, nil
}

func setMapping(kb Keyboard, mappings []hidMapping) error {
	args, err := hidutilArgs(kb, mappings)
	if err != nil {
		return err
	}
	if out, err := exec.Command("hidutil", args...).CombinedOutput(); err != nil {
		return fmt.Errorf("%s: hidutil: %w: %s", kb.Name, err, out)
	}
	return nil
}
