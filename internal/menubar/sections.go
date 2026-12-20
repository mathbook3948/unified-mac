package menubar

import (
	"slices"
	"time"
)

// Settings are the menu bar sections and when hidden items come back.
type Settings struct {
	Hidden       []string `json:"hidden"`
	AlwaysHidden []string `json:"alwaysHidden"`
	RehideAfter  int      `json:"rehideAfterSeconds"`
	ShowOnHover  bool     `json:"showOnHover"`
	ShowOnScroll bool     `json:"showOnScroll"`
	HiddenKey    string   `json:"hiddenShortcut,omitempty"`
	AllKey       string   `json:"allShortcut,omitempty"`
	Look         Look     `json:"look"`
}

// DefaultSettings hides nothing and hides shown items again after 15
// seconds, like Thaw.
func DefaultSettings() Settings {
	return Settings{RehideAfter: 15}
}

// Section is how much of the menu bar is showing: ShowingVisible shows only
// the visible section, ShowingHidden adds the hidden one and ShowingAll adds
// the always-hidden one too.
type Section int

const (
	ShowingVisible Section = iota
	ShowingHidden
	ShowingAll
)

// Applier hides exactly the given apps.
type Applier interface {
	Apply(hide []string) ([]string, error)
}

// Sections decides which apps are hidden at any moment. Schedule runs a
// function after a delay and returns its cancel, OnChange hears every new
// state and OnError hears when the app list could not be written.
type Sections struct {
	hider    Applier
	settings Settings
	showing  Section
	cancel   func()
	Schedule func(d time.Duration, fn func()) (cancel func())
	OnChange func(Section)
	OnError  func(error)
}

// NewSections starts with everything hidden that settings hide.
func NewSections(hider Applier, settings Settings) *Sections {
	return &Sections{
		hider:    hider,
		settings: settings,
		Schedule: func(d time.Duration, fn func()) func() {
			t := time.AfterFunc(d, fn)
			return func() { t.Stop() }
		},
	}
}

// Settings returns the current settings.
func (s *Sections) Settings() Settings {
	return s.settings
}

// Showing returns what is showing now.
func (s *Sections) Showing() Section {
	return s.showing
}

// SetSettings replaces the settings and applies them.
func (s *Sections) SetSettings(settings Settings) {
	s.settings = settings
	s.Apply()
}

// Hide returns to showing only the visible section.
func (s *Sections) Hide() {
	s.set(ShowingVisible)
}

// Show shows up to section and, if RehideAfter is set, hides it again
// after that many seconds.
func (s *Sections) Show(section Section) {
	s.set(section)
	if section != ShowingVisible && s.settings.RehideAfter > 0 {
		s.cancel = s.Schedule(time.Duration(s.settings.RehideAfter)*time.Second, s.Hide)
	}
}

// Toggle shows the hidden section, or hides everything when anything is
// showing. With all set it shows the always-hidden section too.
func (s *Sections) Toggle(all bool) {
	if s.showing != ShowingVisible {
		s.Hide()
		return
	}
	if all {
		s.Show(ShowingAll)
	} else {
		s.Show(ShowingHidden)
	}
}

func (s *Sections) set(section Section) {
	if s.cancel != nil {
		s.cancel()
		s.cancel = nil
	}
	s.showing = section
	s.Apply()
}

// Apply writes the current state to the app list and tells OnChange.
func (s *Sections) Apply() {
	s.Reapply()
	if s.OnChange != nil {
		s.OnChange(s.showing)
	}
}

// Reapply writes the current state to the app list again without telling
// OnChange. Call it now and then: an app MenuBarAgent lists for the first
// time starts switched on.
func (s *Sections) Reapply() {
	if _, err := s.hider.Apply(s.hiding()); err != nil && s.OnError != nil {
		s.OnError(err)
	}
}

// Hiding lists what is hidden at the moment, sorted.
func (s *Sections) Hiding() []string {
	return s.hiding()
}

func (s *Sections) hiding() []string {
	var ids []string
	if s.showing < ShowingHidden {
		ids = append(ids, s.settings.Hidden...)
	}
	if s.showing < ShowingAll {
		ids = append(ids, s.settings.AlwaysHidden...)
	}
	slices.Sort(ids)
	return slices.Compact(ids)
}

// SectionOf says which section an app is in.
func (st Settings) SectionOf(id string) Section {
	switch {
	case slices.Contains(st.AlwaysHidden, id):
		return ShowingAll
	case slices.Contains(st.Hidden, id):
		return ShowingHidden
	}
	return ShowingVisible
}

// Move puts an app in a section, ShowingVisible meaning the visible one.
func (st Settings) Move(id string, to Section) Settings {
	st.Hidden = slices.DeleteFunc(slices.Clone(st.Hidden), func(x string) bool { return x == id })
	st.AlwaysHidden = slices.DeleteFunc(slices.Clone(st.AlwaysHidden), func(x string) bool { return x == id })
	switch to {
	case ShowingHidden:
		st.Hidden = append(st.Hidden, id)
	case ShowingAll:
		st.AlwaysHidden = append(st.AlwaysHidden, id)
	}
	return st
}
