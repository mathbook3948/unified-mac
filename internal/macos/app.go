package macos

import (
	"runtime"
	"sync"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

// ast-grep-ignore
// AppKit only runs on the process's first thread, and init runs there.
func init() {
	runtime.LockOSThread()
}

var pending struct {
	sync.Mutex
	fns []func()
}

var dispatchToMain = sync.OnceValue(func() func() {
	lib, err := purego.Dlopen("/usr/lib/libSystem.B.dylib", purego.RTLD_GLOBAL|purego.RTLD_NOW)
	if err != nil {
		panic("macos: load libSystem: " + err.Error())
	}
	mainQueue, err := purego.Dlsym(lib, "_dispatch_main_q")
	if err != nil {
		panic("macos: find the main queue: " + err.Error())
	}
	var asyncF func(queue, context, work uintptr)
	purego.RegisterLibFunc(&asyncF, lib, "dispatch_async_f")
	work := purego.NewCallback(func(uintptr) {
		pending.Lock()
		fn := pending.fns[0]
		pending.fns = pending.fns[1:]
		pending.Unlock()
		withPool(fn)
	})
	return func() { asyncF(mainQueue, 0, work) }
})

// Do runs fn on the main thread on a later turn of the run loop, after
// everything handed to Do before it. It never waits for fn.
func Do(fn func()) {
	pending.Lock()
	pending.fns = append(pending.fns, fn)
	pending.Unlock()
	dispatchToMain()()
}

var stopped func()

var terminateObserver = sync.OnceValue(func() id {
	cls, err := objc.RegisterClass("UMTerminateObserver", objc.GetClass("NSObject"), nil, nil, []objc.MethodDef{{
		Cmd: sel("willTerminate:"),
		Fn: func(id, objc.SEL, id) {
			if stopped != nil {
				stopped()
			}
		},
	}})
	if err != nil {
		panic("macos: register terminate observer: " + err.Error())
	}
	return id(cls).Send(sel("new"))
})

// Run hands the main thread to AppKit and never returns. onStarted runs once
// the run loop is up. onStopped runs as the app quits, whether Quit or macOS
// asked for it.
func Run(onStarted, onStopped func()) {
	stopped = onStopped
	Do(onStarted)
	withPool(func() {
		app := class("NSApplication").Send(sel("sharedApplication"))
		class("NSNotificationCenter").Send(sel("defaultCenter")).Send(
			sel("addObserver:selector:name:object:"),
			terminateObserver(), sel("willTerminate:"), nsString("NSApplicationWillTerminateNotification"), app,
		)
		app.Send(sel("run"))
	})
}

// Quit ends the app. It does not return.
func Quit() {
	withPool(func() {
		class("NSApplication").Send(sel("sharedApplication")).Send(sel("terminate:"), id(0))
	})
}
