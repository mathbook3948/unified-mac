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
