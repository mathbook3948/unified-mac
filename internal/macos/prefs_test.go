package macos

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestPrefDataRoundTripsThroughAFile(t *testing.T) {
	domain := filepath.Join(t.TempDir(), "io.github.mathbook3948.unifiedmac.test")
	want := []byte{0, 1, 2, 'x', 0xff}
	if err := SetPrefData(domain, "blob", want); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(domain + ".plist"); err != nil {
		t.Fatalf("no file written: %v", err)
	}
	got, err := PrefData(domain, "blob")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Errorf("PrefData = %v, want %v", got, want)
	}
}

func TestMissingPrefIsErrNoPref(t *testing.T) {
	domain := filepath.Join(t.TempDir(), "missing")
	if _, err := PrefData(domain, "blob"); !errors.Is(err, ErrNoPref) {
		t.Errorf("err = %v, want ErrNoPref", err)
	}
}

func TestHostPrefIntRoundTrip(t *testing.T) {
	app := "io.github.mathbook3948.unifiedmac.test-host-pref"
	if err := SetHostPrefInt(app, "Probe", 7, false); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		SetHostPrefInt(app, "Probe", 0, true)
		home, _ := os.UserHomeDir()
		files, _ := filepath.Glob(filepath.Join(home, "Library/Preferences/ByHost", app+".*.plist"))
		for _, f := range files {
			os.Remove(f)
		}
	})
	if v, ok := HostPrefInt(app, "Probe"); !ok || v != 7 {
		t.Errorf("read %d, %v", v, ok)
	}
	if err := SetHostPrefInt(app, "Probe", 0, true); err != nil {
		t.Fatal(err)
	}
	if _, ok := HostPrefInt(app, "Probe"); ok {
		t.Error("removed value still reads")
	}
}
