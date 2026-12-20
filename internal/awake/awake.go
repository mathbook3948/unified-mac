// Package awake keeps the Mac and its display from sleeping while idle, like
// an Amphetamine session with no time limit.
package awake

import (
	"fmt"
	"sync"
	"time"

	"github.com/ebitengine/purego"
)

const (
	assertionType        = "PreventUserIdleDisplaySleep"
	assertionLevelOn     = 255
	ioReturnSuccess      = 0
	cfStringEncodingUTF8 = 0x08000100
)

// AssertionName is the name macOS lists for a session in `pmset -g assertions`.
const AssertionName = "UnifiedMac keep awake"

var iokit struct {
	createWithName func(kind uintptr, level uint32, name uintptr, id *uint32) int32
	release        func(id uint32) int32
	cfString       func(alloc uintptr, bytes string, length int, encoding uint32, external bool) uintptr
	cfRelease      func(cf uintptr)
}

var loadIOKit = sync.OnceValue(func() error {
	kit, err := purego.Dlopen("/System/Library/Frameworks/IOKit.framework/IOKit", purego.RTLD_GLOBAL|purego.RTLD_NOW)
	if err != nil {
		return fmt.Errorf("load IOKit: %w", err)
	}
	cf, err := purego.Dlopen("/System/Library/Frameworks/CoreFoundation.framework/CoreFoundation", purego.RTLD_GLOBAL|purego.RTLD_NOW)
	if err != nil {
		return fmt.Errorf("load CoreFoundation: %w", err)
	}
	purego.RegisterLibFunc(&iokit.createWithName, kit, "IOPMAssertionCreateWithName")
	purego.RegisterLibFunc(&iokit.release, kit, "IOPMAssertionRelease")
	purego.RegisterLibFunc(&iokit.cfString, cf, "CFStringCreateWithBytes")
	purego.RegisterLibFunc(&iokit.cfRelease, cf, "CFRelease")
	return nil
})

// Session keeps the Mac awake until Stop.
type Session struct {
	Started   time.Time
	assertion uint32
}

// Start begins a session with no time limit.
func Start() (*Session, error) {
	if err := loadIOKit(); err != nil {
		return nil, err
	}
	kind := cfString(assertionType)
	defer iokit.cfRelease(kind)
	name := cfString(AssertionName)
	defer iokit.cfRelease(name)

	s := Session{Started: time.Now()}
	if ret := iokit.createWithName(kind, assertionLevelOn, name, &s.assertion); ret != ioReturnSuccess {
		return nil, fmt.Errorf("IOPMAssertionCreateWithName: IOReturn 0x%x", uint32(ret))
	}
	return &s, nil
}

// Stop ends the session and lets the Mac sleep again.
func (s *Session) Stop() error {
	if ret := iokit.release(s.assertion); ret != ioReturnSuccess {
		return fmt.Errorf("IOPMAssertionRelease: IOReturn 0x%x", uint32(ret))
	}
	return nil
}

func cfString(s string) uintptr {
	return iokit.cfString(0, s, len(s), cfStringEncodingUTF8, false)
}
