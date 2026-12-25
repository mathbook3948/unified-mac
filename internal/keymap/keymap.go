// Package keymap remaps keys per keyboard through hidutil, the remapping
// built into macOS. A mapping lasts until the keyboard is unplugged or the
// Mac restarts, so the app applies it again at every launch. A remapping
// app that seizes the keyboards it manages must be off for these to take
// effect.
package keymap

import (
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
)

const (
	usagePageKeyboard      = 0x7
	usagePageDesktop       = 0x1
	usageKeyboard          = 0x6
	legacyBuiltInVendorID  = 0x5ac
	legacyBuiltInProductID = 0x281
)

// Key is a key name in lower snake_case, such as caps_lock or f19.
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

var labels = map[Key]string{
	"caps_lock":     "Caps Lock",
	"left_control":  "왼쪽 ⌃",
	"left_shift":    "왼쪽 ⇧",
	"left_option":   "왼쪽 ⌥",
	"left_command":  "왼쪽 ⌘",
	"right_control": "오른쪽 ⌃",
	"right_shift":   "오른쪽 ⇧",
	"right_option":  "오른쪽 ⌥",
	"right_command": "오른쪽 ⌘",
}

// Label is how the key is written on screen, such as "오른쪽 ⌘" or "F19".
func (k Key) Label() string {
	if l, ok := labels[k]; ok {
		return l
	}
	return strings.ToUpper(string(k))
}

// Remap makes the key From act as the key To.
type Remap struct {
	From Key `json:"from"`
	To   Key `json:"to"`
}

// Keyboard is one keyboard, matched either as the Mac's built-in keyboard
// or by its USB vendor and product IDs, and the keys it remaps. An Off
// keyboard remaps nothing.
type Keyboard struct {
	Name      string  `json:"name"`
	BuiltIn   bool    `json:"built_in,omitempty"`
	VendorID  int     `json:"vendor_id,omitempty"`
	ProductID int     `json:"product_id,omitempty"`
	Remaps    []Remap `json:"remaps"`
	Off       bool    `json:"off,omitempty"`
}

// UnmarshalJSON decodes a keyboard and upgrades legacy Apple M1 internal
// keyboard IDs (0x5ac and 0x281) to BuiltIn.
func (k *Keyboard) UnmarshalJSON(data []byte) error {
	type rawKeyboard Keyboard
	var raw rawKeyboard
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	if raw.VendorID == legacyBuiltInVendorID && raw.ProductID == legacyBuiltInProductID {
		raw.BuiltIn = true
		raw.VendorID = 0
		raw.ProductID = 0
	}
	*k = Keyboard(raw)
	return nil
}

// BuiltIn is the MacBook's own keyboard with right Command as F19, the key
// macOS switches input sources with on this Mac.
var BuiltIn = Keyboard{
	Name:    "Apple Internal Keyboard",
	BuiltIn: true,
	Remaps:  []Remap{{From: "right_command", To: "f19"}},
}

type hidMapping struct {
	Src uint64 `json:"HIDKeyboardModifierMappingSrc"`
	Dst uint64 `json:"HIDKeyboardModifierMappingDst"`
}

// Apply sets every keyboard's remaps, replacing what it had. An Off
// keyboard gets none.
func Apply(keyboards []Keyboard) error {
	for _, kb := range keyboards {
		m, err := mappings(kb)
		if err != nil {
			return err
		}
		if err := setMapping(kb, m); err != nil {
			return err
		}
	}
	return nil
}

func mappings(kb Keyboard) ([]hidMapping, error) {
	out := []hidMapping{}
	if kb.Off {
		return out, nil
	}
	for _, r := range kb.Remaps {
		src, err := usage(r.From)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", kb.Name, err)
		}
		dst, err := usage(r.To)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", kb.Name, err)
		}
		out = append(out, hidMapping{Src: src, Dst: dst})
	}
	return out, nil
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
	match := map[string]int{
		"PrimaryUsagePage": usagePageDesktop,
		"PrimaryUsage":     usageKeyboard,
	}
	if kb.BuiltIn {
		if kb.VendorID != 0 || kb.ProductID != 0 {
			return nil, fmt.Errorf("%s: built_in keyboard must not set vendor_id or product_id", kb.Name)
		}
		match["Built-In"] = 1
	} else {
		if kb.VendorID <= 0 || kb.ProductID <= 0 {
			return nil, fmt.Errorf("%s: external keyboard requires positive vendor_id and product_id", kb.Name)
		}
		match["VendorID"] = kb.VendorID
		match["ProductID"] = kb.ProductID
	}
	matching, err := json.Marshal(match)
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
