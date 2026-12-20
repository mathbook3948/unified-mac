package macos

import (
	"os"
	"runtime"
	"testing"
)

func init() {
	runtime.LockOSThread()
}

var mainThread = make(chan func())

func TestMain(m *testing.M) {
	exit := make(chan int)
	go func() { exit <- m.Run() }()
	for {
		select {
		case fn := <-mainThread:
			fn()
		case code := <-exit:
			os.Exit(code)
		}
	}
}

func onMain(fn func()) {
	done := make(chan struct{})
	mainThread <- func() {
		defer close(done)
		withPool(fn)
	}
	<-done
}

func TestStringRoundTrip(t *testing.T) {
	onMain(func() {
		for _, s := range []string{"", "UnifiedMac", "한/영 전환", "emoji 🔋"} {
			if got := goString(nsString(s)); got != s {
				t.Errorf("goString(nsString(%q)) = %q", s, got)
			}
		}
	})
}
