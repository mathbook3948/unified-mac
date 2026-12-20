package menubar

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// Journal is the one file where Hider and SystemHider remember what they
// hid, so a crash or force quit is undone at the next launch. It reads the
// two files earlier versions kept, a list of apps and a "-system" file
// beside it, and removes the second once it has written both into one.
type Journal struct {
	path   string
	loaded bool
	apps   map[string]bool
	system map[string]*int
}

type journalFile struct {
	Apps   []string        `json:"apps,omitempty"`
	System map[string]*int `json:"system,omitempty"`
}

// NewJournal keeps the journal at path.
func NewJournal(path string) *Journal {
	return &Journal{path: path, apps: map[string]bool{}, system: map[string]*int{}}
}

func (j *Journal) separateSystemPath() string {
	return strings.TrimSuffix(j.path, ".json") + "-system.json"
}

func (j *Journal) load() error {
	if j.loaded {
		return nil
	}
	data, err := readIfPresent(j.path)
	if err != nil {
		return err
	}
	var f journalFile
	if data != nil {
		if err := json.Unmarshal(data, &f.Apps); err != nil {
			f.Apps = nil
			if err := json.Unmarshal(data, &f); err != nil {
				return err
			}
		}
	}
	separate, err := readIfPresent(j.separateSystemPath())
	if err != nil {
		return err
	}
	if separate != nil && f.System == nil {
		if err := json.Unmarshal(separate, &f.System); err != nil {
			return err
		}
	}
	for _, id := range f.Apps {
		j.apps[id] = true
	}
	for id, v := range f.System {
		j.system[id] = v
	}
	j.loaded = true
	return nil
}

func (j *Journal) save() error {
	f := journalFile{System: j.system}
	for id := range j.apps {
		f.Apps = append(f.Apps, id)
	}
	slices.Sort(f.Apps)
	data, err := json.Marshal(f)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(j.path), 0o755); err != nil {
		return err
	}
	tmp := j.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	if err := os.Rename(tmp, j.path); err != nil {
		return err
	}
	if err := os.Remove(j.separateSystemPath()); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}

func readIfPresent(path string) ([]byte, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	return data, err
}
