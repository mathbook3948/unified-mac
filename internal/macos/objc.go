// Package macos calls AppKit and Foundation from pure Go through purego.
// AppKit calls must run on the main thread, so callers use it inside fyne.Do
// or a Fyne lifecycle callback.
package macos

import (
	"sync"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

// ID is an Objective-C object pointer.
type ID = objc.ID

const (
	utf8Encoding              = 4
	activationPolicyAccessory = 1
)

var loadFrameworks = sync.OnceFunc(func() {
	for _, path := range []string{
		"/System/Library/Frameworks/Foundation.framework/Foundation",
		"/System/Library/Frameworks/AppKit.framework/AppKit",
	} {
		if _, err := purego.Dlopen(path, purego.RTLD_GLOBAL|purego.RTLD_NOW); err != nil {
			panic("macos: load " + path + ": " + err.Error())
		}
	}
})

var selectors sync.Map

// Sel returns the selector with this name.
func Sel(name string) objc.SEL {
	if s, ok := selectors.Load(name); ok {
		return s.(objc.SEL)
	}
	s := objc.RegisterName(name)
	selectors.Store(name, s)
	return s
}

// Class returns the class with this name.
func Class(name string) ID {
	loadFrameworks()
	return ID(objc.GetClass(name))
}

// String returns an autoreleased NSString holding s.
func String(s string) ID {
	return Class("NSString").Send(Sel("stringWithUTF8String:"), s+"\x00")
}

// GoString returns the text of an NSString.
func GoString(ns ID) string {
	if ns == 0 {
		return ""
	}
	n := objc.Send[uint](ns, Sel("lengthOfBytesUsingEncoding:"), utf8Encoding)
	buf := make([]byte, n+1)
	objc.Send[bool](ns, Sel("getCString:maxLength:encoding:"), &buf[0], uint(len(buf)), utf8Encoding)
	return string(buf[:n])
}

// SetAccessory runs the app as a menu bar app, with no Dock icon.
func SetAccessory() {
	Class("NSApplication").Send(Sel("sharedApplication")).Send(Sel("setActivationPolicy:"), activationPolicyAccessory)
}
