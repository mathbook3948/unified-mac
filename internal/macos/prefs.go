package macos

import (
	"errors"
	"fmt"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
)

// ErrNoPref means the preference is missing or could not be read, as when
// the file sits in a protected folder this app has no access to.
var ErrNoPref = errors.New("preference not readable")

var cf struct {
	currentUser, anyHost uintptr
	stringCreate         func(alloc uintptr, bytes string, length int, encoding uint32, external bool) uintptr
	dataCreate           func(alloc uintptr, bytes *byte, length int) uintptr
	dataLength           func(data uintptr) int
	dataBytes            func(data uintptr) *byte
	dataTypeID           func() uintptr
	typeID               func(cf uintptr) uintptr
	release              func(cf uintptr)
	synchronize          func(app, user, host uintptr) bool
	copyValue            func(key, app, user, host uintptr) uintptr
	setValue             func(key, value, app, user, host uintptr)
}

var loadCF = sync.OnceValue(func() error {
	lib, err := purego.Dlopen("/System/Library/Frameworks/CoreFoundation.framework/CoreFoundation", purego.RTLD_GLOBAL|purego.RTLD_NOW)
	if err != nil {
		return fmt.Errorf("load CoreFoundation: %w", err)
	}
	for name, dst := range map[string]*uintptr{"kCFPreferencesCurrentUser": &cf.currentUser, "kCFPreferencesAnyHost": &cf.anyHost} {
		sym, err := purego.Dlsym(lib, name)
		if err != nil {
			return err
		}
		*dst = **(**uintptr)(unsafe.Pointer(&sym))
	}
	purego.RegisterLibFunc(&cf.stringCreate, lib, "CFStringCreateWithBytes")
	purego.RegisterLibFunc(&cf.dataCreate, lib, "CFDataCreate")
	purego.RegisterLibFunc(&cf.dataLength, lib, "CFDataGetLength")
	purego.RegisterLibFunc(&cf.dataBytes, lib, "CFDataGetBytePtr")
	purego.RegisterLibFunc(&cf.dataTypeID, lib, "CFDataGetTypeID")
	purego.RegisterLibFunc(&cf.typeID, lib, "CFGetTypeID")
	purego.RegisterLibFunc(&cf.release, lib, "CFRelease")
	purego.RegisterLibFunc(&cf.synchronize, lib, "CFPreferencesSynchronize")
	purego.RegisterLibFunc(&cf.copyValue, lib, "CFPreferencesCopyValue")
	purego.RegisterLibFunc(&cf.setValue, lib, "CFPreferencesSetValue")
	return nil
})

func cfStr(s string) uintptr {
	return cf.stringCreate(0, s, len(s), 0x08000100, false)
}

// PrefData reads a data value from the preferences file at domain, given
// as an absolute path without ".plist". It reads the file again first,
// since other processes write it.
func PrefData(domain, key string) ([]byte, error) {
	if err := loadCF(); err != nil {
		return nil, err
	}
	app, k := cfStr(domain), cfStr(key)
	defer cf.release(app)
	defer cf.release(k)
	cf.synchronize(app, cf.currentUser, cf.anyHost)
	v := cf.copyValue(k, app, cf.currentUser, cf.anyHost)
	if v == 0 {
		return nil, fmt.Errorf("%s %s: %w", domain, key, ErrNoPref)
	}
	defer cf.release(v)
	if cf.typeID(v) != cf.dataTypeID() {
		return nil, fmt.Errorf("%s %s: not data", domain, key)
	}
	n := cf.dataLength(v)
	return append([]byte(nil), unsafe.Slice(cf.dataBytes(v), n)...), nil
}

// SetPrefData writes a data value to the preferences file at domain and
// flushes it to disk, where other processes pick it up.
func SetPrefData(domain, key string, data []byte) error {
	if err := loadCF(); err != nil {
		return err
	}
	app, k := cfStr(domain), cfStr(key)
	defer cf.release(app)
	defer cf.release(k)
	var p *byte
	if len(data) > 0 {
		p = &data[0]
	}
	v := cf.dataCreate(0, p, len(data))
	defer cf.release(v)
	cf.setValue(k, v, app, cf.currentUser, cf.anyHost)
	if !cf.synchronize(app, cf.currentUser, cf.anyHost) {
		return fmt.Errorf("%s %s: write failed", domain, key)
	}
	return nil
}
