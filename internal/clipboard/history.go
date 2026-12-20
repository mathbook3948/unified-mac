// Package clipboard keeps the clipboard history the way Maccy does: newest
// first, pins on top, the same copy merged into one item, and at most Size
// unpinned items.
package clipboard

import (
	"crypto/sha256"
	"encoding/hex"
	"slices"
	"strings"
	"time"
)

// Pasteboard types the history reads and writes.
const (
	TypeString  = "public.utf8-plain-text"
	TypeRTF     = "public.rtf"
	TypeHTML    = "public.html"
	TypeFileURL = "public.file-url"
	TypePNG     = "public.png"
	TypeTIFF    = "public.tiff"
	TypeJPEG    = "public.jpeg"
	TypeHEIC    = "public.heic"
)

// PinKeys are the letters a pin can take, used with Command. Letters that
// already mean something with Command (select all, copy, quit, paste, close,
// cut, undo) are left out.
const PinKeys = "bdefghijklmnoprstuy"

// Content is one representation of a copy, such as its plain text or its PNG.
type Content struct {
	Type string `json:"type"`
	Data []byte `json:"data"`
}

// Item is one copy in the history. Contents is nil for an item loaded from
// disk until Store.Contents reads it. Thumbnail is a small PNG of an image
// copy.
type Item struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	App         string    `json:"app"`
	Pin         string    `json:"pin,omitempty"`
	FirstCopied time.Time `json:"first_copied"`
	LastCopied  time.Time `json:"last_copied"`
	Copies      int       `json:"copies"`
	Thumbnail   []byte    `json:"thumbnail,omitempty"`
	Contents    []Content `json:"-"`
}

// Text returns the item's plain text, or "" when it has none.
func (it *Item) Text() string {
	return string(it.content(TypeString))
}

func (it *Item) content(typ string) []byte {
	for _, c := range it.Contents {
		if c.Type == typ {
			return c.Data
		}
	}
	return nil
}

// WithoutFormatting returns the contents to paste as plain text: the text
// and any file URLs. An item with no text keeps all its contents.
func (it *Item) WithoutFormatting() []Content {
	if it.content(TypeString) == nil {
		return it.Contents
	}
	var plain []Content
	for _, c := range it.Contents {
		if c.Type == TypeString || c.Type == TypeFileURL {
			plain = append(plain, c)
		}
	}
	return plain
}

// ContentID identifies a copy by what it holds, so copying the same thing
// again finds the same item.
func ContentID(contents []Content) string {
	h := sha256.New()
	for _, c := range contents {
		h.Write([]byte(c.Type))
		h.Write([]byte{0})
		h.Write(c.Data)
		h.Write([]byte{0})
	}
	return hex.EncodeToString(h.Sum(nil)[:16])
}

// History is the list of copies.
type History struct {
	Size    int
	items   []*Item
	pickPin func(free []byte) byte
}

// NewHistory returns a history holding items that keeps size unpinned items.
// pickPin chooses a pin key among the free ones; Maccy picks at random.
func NewHistory(size int, items []*Item, pickPin func(free []byte) byte) *History {
	h := &History{Size: size, items: items, pickPin: pickPin}
	h.sort()
	return h
}

// SetSize keeps size unpinned items from now on and returns the items
// dropped to fit.
func (h *History) SetSize(size int) []*Item {
	h.Size = size
	return h.trim()
}

// Items returns every item in display order.
func (h *History) Items() []*Item {
	return h.items
}

// Add records a copy. The same contents copied again update the existing
// item instead of adding one. It returns the item and the items dropped to
// stay within Size.
func (h *History) Add(contents []Content, title, app string, now time.Time) (*Item, []*Item) {
	id := ContentID(contents)
	if it := h.find(id); it != nil {
		it.LastCopied = now
		it.Copies++
		h.sort()
		return it, nil
	}
	it := &Item{ID: id, Title: title, App: app, FirstCopied: now, LastCopied: now, Copies: 1, Contents: contents}
	h.items = append(h.items, it)
	h.sort()
	return it, h.trim()
}

// Touch records that an item was copied again from the history: it moves
// to the top as if copied now.
func (h *History) Touch(id string, now time.Time) {
	if it := h.find(id); it != nil {
		it.LastCopied = now
		it.Copies++
		h.sort()
	}
}

// Remove deletes one item.
func (h *History) Remove(id string) {
	h.items = slices.DeleteFunc(h.items, func(it *Item) bool { return it.ID == id })
}

// TogglePin pins an unpinned item to a free key, or unpins a pinned one.
// It returns false when every pin key is taken.
func (h *History) TogglePin(id string) bool {
	it := h.find(id)
	if it == nil {
		return false
	}
	if it.Pin != "" {
		it.Pin = ""
		h.sort()
		return true
	}
	var free []byte
	for _, k := range []byte(PinKeys) {
		if h.pinned(string(k)) == nil {
			free = append(free, k)
		}
	}
	if len(free) == 0 {
		return false
	}
	it.Pin = string(h.pickPin(free))
	h.sort()
	return true
}

// Clear deletes every unpinned item and returns them.
func (h *History) Clear() []*Item {
	var dropped []*Item
	h.items = slices.DeleteFunc(h.items, func(it *Item) bool {
		if it.Pin == "" {
			dropped = append(dropped, it)
			return true
		}
		return false
	})
	return dropped
}

// ClearAll deletes every item, pinned ones too, and returns them.
func (h *History) ClearAll() []*Item {
	dropped := h.items
	h.items = nil
	return dropped
}

// Search returns the items whose title holds query, ignoring case, in
// display order. An empty query returns every item.
func (h *History) Search(query string) []*Item {
	if query == "" {
		return h.items
	}
	q := strings.ToLower(query)
	var found []*Item
	for _, it := range h.items {
		if strings.Contains(strings.ToLower(it.Title), q) {
			found = append(found, it)
		}
	}
	return found
}

// ByPin returns the item pinned to key, or nil.
func (h *History) ByPin(key string) *Item {
	return h.pinned(key)
}

func (h *History) find(id string) *Item {
	for _, it := range h.items {
		if it.ID == id {
			return it
		}
	}
	return nil
}

func (h *History) pinned(key string) *Item {
	for _, it := range h.items {
		if it.Pin == key {
			return it
		}
	}
	return nil
}

func (h *History) sort() {
	slices.SortStableFunc(h.items, func(a, b *Item) int {
		if (a.Pin != "") != (b.Pin != "") {
			if a.Pin != "" {
				return -1
			}
			return 1
		}
		return b.LastCopied.Compare(a.LastCopied)
	})
}

func (h *History) trim() []*Item {
	var dropped []*Item
	unpinned := 0
	h.items = slices.DeleteFunc(h.items, func(it *Item) bool {
		if it.Pin != "" {
			return false
		}
		unpinned++
		if unpinned > h.Size {
			dropped = append(dropped, it)
			return true
		}
		return false
	})
	return dropped
}
