package clipboard

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
)

// Store keeps the history on disk: index.json holds every item without its
// contents, and items/<id>.json holds one item's contents.
type Store struct {
	Dir string
}

func (s Store) indexPath() string {
	return filepath.Join(s.Dir, "index.json")
}

func (s Store) contentsPath(id string) string {
	return filepath.Join(s.Dir, "items", id+".json")
}

// Load reads the index. Items come back without contents. A missing index
// is an empty history.
func (s Store) Load() ([]*Item, error) {
	data, err := os.ReadFile(s.indexPath())
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var items []*Item
	return items, json.Unmarshal(data, &items)
}

// SaveIndex writes the index for items.
func (s Store) SaveIndex(items []*Item) error {
	data, err := json.Marshal(items)
	if err != nil {
		return err
	}
	return writeAtomic(s.indexPath(), data)
}

// SaveContents writes the item's contents.
func (s Store) SaveContents(it *Item) error {
	data, err := json.Marshal(it.Contents)
	if err != nil {
		return err
	}
	return writeAtomic(s.contentsPath(it.ID), data)
}

// Contents reads the contents of the item with id.
func (s Store) Contents(id string) ([]Content, error) {
	data, err := os.ReadFile(s.contentsPath(id))
	if err != nil {
		return nil, err
	}
	var contents []Content
	return contents, json.Unmarshal(data, &contents)
}

// Delete removes the contents of items.
func (s Store) Delete(items []*Item) error {
	var errs []error
	for _, it := range items {
		if err := os.Remove(s.contentsPath(it.ID)); err != nil && !errors.Is(err, fs.ErrNotExist) {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

func writeAtomic(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
