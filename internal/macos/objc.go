// Package macos calls AppKit and Foundation from pure Go through purego.
// Every exported function must run on the main thread, inside fyne.Do or a
// Fyne lifecycle callback. Each one drains its own autorelease pool, because
// Fyne calls back outside any pool and the main thread never drains its own.
package macos

import (
	"runtime"
	"sync"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

type id = objc.ID

const (
	activationPolicyAccessory = 1
	utf8Encoding              = 4
)

var (
	autoreleasePoolPush func() uintptr
	autoreleasePoolPop  func(uintptr)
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
	libobjc, err := purego.Dlopen("/usr/lib/libobjc.A.dylib", purego.RTLD_GLOBAL|purego.RTLD_NOW)
	if err != nil {
		panic("macos: load libobjc: " + err.Error())
	}
	purego.RegisterLibFunc(&autoreleasePoolPush, libobjc, "objc_autoreleasePoolPush")
	purego.RegisterLibFunc(&autoreleasePoolPop, libobjc, "objc_autoreleasePoolPop")
})

func withPool(fn func()) {
	loadFrameworks()
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	pool := autoreleasePoolPush()
	defer autoreleasePoolPop(pool)
	fn()
}

var selectors sync.Map

func sel(name string) objc.SEL {
	if s, ok := selectors.Load(name); ok {
		return s.(objc.SEL)
	}
	s := objc.RegisterName(name)
	selectors.Store(name, s)
	return s
}

func class(name string) id {
	return id(objc.GetClass(name))
}

func nsString(s string) id {
	return class("NSString").Send(sel("stringWithUTF8String:"), s)
}

func goString(ns id) string {
	return string(goBytes(ns.Send(sel("dataUsingEncoding:"), utf8Encoding)))
}

func goBytes(data id) []byte {
	n := objc.Send[uint](data, sel("length"))
	if n == 0 {
		return []byte{}
	}
	buf := make([]byte, n)
	data.Send(sel("getBytes:length:"), &buf[0], n)
	return buf
}

func sendBool(obj id, name string, args ...any) bool {
	return objc.Send[bool](obj, sel(name), args...)
}

// SetAccessory runs the app as a menu bar app, with no Dock icon.
func SetAccessory() {
	withPool(func() {
		class("NSApplication").Send(sel("sharedApplication")).Send(sel("setActivationPolicy:"), activationPolicyAccessory)
	})
}
