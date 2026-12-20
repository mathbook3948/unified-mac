package awake

import (
	"os/exec"
	"strings"
	"testing"
)

func assertionListed(t *testing.T) bool {
	t.Helper()
	out, err := exec.Command("pmset", "-g", "assertions").Output()
	if err != nil {
		t.Fatalf("pmset -g assertions: %v", err)
	}
	return strings.Contains(string(out), AssertionName)
}

func TestSessionHoldsAssertionUntilStop(t *testing.T) {
	s, err := Start()
	if err != nil {
		t.Fatal(err)
	}
	if !assertionListed(t) {
		t.Errorf("pmset does not list %q after Start", AssertionName)
	}
	if err := s.Stop(); err != nil {
		t.Fatal(err)
	}
	if assertionListed(t) {
		t.Errorf("pmset still lists %q after Stop", AssertionName)
	}
}
