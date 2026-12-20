package macos

import (
	"errors"
	"fmt"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
)

// Modifiers for RegisterHotkey, as Carbon numbers them.
const (
	ModCommand uint32 = 0x100
	ModShift   uint32 = 0x200
	ModOption  uint32 = 0x800
	ModControl uint32 = 0x1000
)

const (
	eventClassKeyboard     = 0x6b657962
	eventHotKeyPressed     = 5
	eventParamDirectObject = 0x2d2d2d2d
	typeEventHotKeyID      = 0x686b6964
	hotkeySignature        = 0x554d4143
)

var carbon struct {
	appTarget   func() uintptr
	install     func(target, handler uintptr, count uint, specs unsafe.Pointer, userData uintptr, out *uintptr) int32
	register    func(keyCode, mods uint32, hotkeyID uint64, target uintptr, options uint32, out *uintptr) int32
	unregister  func(ref uintptr) int32
	eventParam  func(event uintptr, name, typ uint32, actual uintptr, size uint, actualSize uintptr, out *uint64) int32
	handlerErr  error
	handlerOnce sync.Once
}

var hotkeys = struct {
	sync.Mutex
	fns  map[uint32]func()
	next uint32
}{fns: map[uint32]func(){}, next: 1}

func installHotkeyHandler() error {
	carbon.handlerOnce.Do(func() {
		lib, err := purego.Dlopen("/System/Library/Frameworks/Carbon.framework/Carbon", purego.RTLD_GLOBAL|purego.RTLD_NOW)
		if err != nil {
			carbon.handlerErr = err
			return
		}
		purego.RegisterLibFunc(&carbon.appTarget, lib, "GetApplicationEventTarget")
		purego.RegisterLibFunc(&carbon.install, lib, "InstallEventHandler")
		purego.RegisterLibFunc(&carbon.register, lib, "RegisterEventHotKey")
		purego.RegisterLibFunc(&carbon.unregister, lib, "UnregisterEventHotKey")
		purego.RegisterLibFunc(&carbon.eventParam, lib, "GetEventParameter")
		handler := purego.NewCallback(func(_, event, _ uintptr) uintptr {
			var hotkeyID uint64
			if carbon.eventParam(event, eventParamDirectObject, typeEventHotKeyID, 0, 8, 0, &hotkeyID) != 0 {
				return 0
			}
			hotkeys.Lock()
			fn := hotkeys.fns[uint32(hotkeyID>>32)]
			hotkeys.Unlock()
			if fn != nil {
				withPool(fn)
			}
			return 0
		})
		spec := [2]uint32{eventClassKeyboard, eventHotKeyPressed}
		var ref uintptr
		if status := carbon.install(carbon.appTarget(), handler, 1, unsafe.Pointer(&spec), 0, &ref); status != 0 {
			carbon.handlerErr = fmt.Errorf("InstallEventHandler: OSStatus %d", status)
		}
	})
	return carbon.handlerErr
}

// Hotkey is a keyboard shortcut that works in every app.
type Hotkey struct {
	ref uintptr
	id  uint32
}

// RegisterHotkey calls fn on the main thread whenever keyCode is pressed with
// exactly mods, in any app. keyCode is a virtual key code, such as 8 for C.
func RegisterHotkey(keyCode, mods uint32, fn func()) (*Hotkey, error) {
	if err := installHotkeyHandler(); err != nil {
		return nil, err
	}
	hotkeys.Lock()
	h := &Hotkey{id: hotkeys.next}
	hotkeys.next++
	hotkeys.fns[h.id] = fn
	hotkeys.Unlock()
	if status := carbon.register(keyCode, mods, uint64(h.id)<<32|hotkeySignature, carbon.appTarget(), 0, &h.ref); status != 0 {
		h.forget()
		return nil, errors.New("RegisterEventHotKey: the shortcut is taken or invalid")
	}
	return h, nil
}

// Unregister stops the shortcut.
func (h *Hotkey) Unregister() {
	carbon.unregister(h.ref)
	h.forget()
}

func (h *Hotkey) forget() {
	hotkeys.Lock()
	delete(hotkeys.fns, h.id)
	hotkeys.Unlock()
}
