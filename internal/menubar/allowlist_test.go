package menubar

import (
	"errors"
	"reflect"
	"testing"
	"time"

	"howett.net/plist"
)

func bundle(id string) map[string]any {
	return map[string]any{"bundle": map[string]any{"_0": id}}
}

func entry(id string, allowed bool, helpers ...string) map[string]any {
	locations := []any{bundle(id)}
	for _, h := range helpers {
		locations = append(locations, bundle(h))
	}
	return map[string]any{
		"isAllowed":         allowed,
		"location":          bundle(id),
		"menuItemLocations": locations,
	}
}

func fixture(t *testing.T, items ...any) []byte {
	t.Helper()
	data, err := plist.Marshal(items, plist.BinaryFormat)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func parse(t *testing.T, data []byte) *AllowList {
	t.Helper()
	l, err := ParseAllowList(data)
	if err != nil {
		t.Fatal(err)
	}
	return l
}

func TestAppsListsOwnEntries(t *testing.T) {
	l := parse(t, fixture(t,
		bundle("com.b"), entry("com.b", true),
		bundle("com.a"), entry("com.a", false, "com.a.helper"),
	))
	if got, want := l.Apps(), []string{"com.a", "com.b"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Apps() = %v, want %v", got, want)
	}
}

func TestSetAllowedFlipsOnlyThatApp(t *testing.T) {
	l := parse(t, fixture(t,
		bundle("com.a"), entry("com.a", true),
		bundle("com.b"), entry("com.b", true),
	))
	if changed, found := l.SetAllowed("com.a", false); !changed || !found {
		t.Fatalf("SetAllowed = %v, %v", changed, found)
	}
	if changed, _ := l.SetAllowed("com.a", false); changed {
		t.Error("switching off again reported a change")
	}
	l = parse(t, mustEncode(t, l))
	if allowed, _ := l.Allowed("com.a"); allowed {
		t.Error("com.a still allowed after round trip")
	}
	if allowed, _ := l.Allowed("com.b"); !allowed {
		t.Error("com.b was switched off too")
	}
}

func TestHelperWithoutEntryUsesTheEntryListingIt(t *testing.T) {
	l := parse(t, fixture(t,
		bundle("com.app"), entry("com.app", true, "com.app.helper"),
		bundle("com.other"), entry("com.other", true),
	))
	if changed, found := l.SetAllowed("com.app.helper", false); !changed || !found {
		t.Fatalf("SetAllowed(helper) = %v, %v", changed, found)
	}
	if allowed, _ := l.Allowed("com.app"); allowed {
		t.Error("helper's app entry was not switched off")
	}
	if allowed, _ := l.Allowed("com.other"); !allowed {
		t.Error("unrelated entry switched off")
	}
}

func TestAppWithOwnEntryIgnoresOtherListings(t *testing.T) {
	l := parse(t, fixture(t,
		bundle("com.terminal"), entry("com.terminal", true, "com.tool"),
		bundle("com.tool"), entry("com.tool", true),
	))
	l.SetAllowed("com.tool", false)
	if allowed, _ := l.Allowed("com.terminal"); !allowed {
		t.Error("switching com.tool switched the terminal that lists it")
	}
}

func TestUnlistedAppIsNotFound(t *testing.T) {
	l := parse(t, fixture(t, bundle("com.a"), entry("com.a", true)))
	if _, found := l.Allowed("com.missing"); found {
		t.Error("Allowed found an unlisted app")
	}
	if changed, found := l.SetAllowed("com.missing", false); changed || found {
		t.Error("SetAllowed changed an unlisted app")
	}
}

func TestOtherFieldsSurviveARoundTrip(t *testing.T) {
	e := entry("com.a", true)
	e["lastSeen"] = time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC)
	e["count"] = uint64(7)
	e["blob"] = []byte{1, 2, 3}
	adhoc := map[string]any{"adhocBinary": map[string]any{"_0": map[string]any{"relative": "file:///tmp/App"}}}
	l := parse(t, fixture(t, bundle("com.a"), e, adhoc, entry("x", false)))
	l.SetAllowed("com.a", false)

	var items []any
	if _, err := plist.Unmarshal(mustEncode(t, l), &items); err != nil {
		t.Fatal(err)
	}
	got := items[1].(map[string]any)
	if !got["lastSeen"].(time.Time).Equal(e["lastSeen"].(time.Time)) || got["count"] != uint64(7) || !reflect.DeepEqual(got["blob"], []byte{1, 2, 3}) {
		t.Errorf("fields changed: %v", got)
	}
	if !reflect.DeepEqual(items[2], adhoc) {
		t.Errorf("ad-hoc key changed: %v", items[2])
	}
}

func TestMalformedListsAreRefused(t *testing.T) {
	cases := map[string][]byte{
		"not a plist":            []byte("nope"),
		"odd length":             fixture(t, bundle("com.a")),
		"no isAllowed":           fixture(t, bundle("com.a"), map[string]any{"location": bundle("com.a")}),
		"entry not a dictionary": fixture(t, bundle("com.a"), "x"),
	}
	for name, data := range cases {
		if _, err := ParseAllowList(data); !errors.Is(err, ErrFormat) {
			t.Errorf("%s: err = %v, want ErrFormat", name, err)
		}
	}
}

func mustEncode(t *testing.T, l *AllowList) []byte {
	t.Helper()
	data, err := l.Encode()
	if err != nil {
		t.Fatal(err)
	}
	return data
}
