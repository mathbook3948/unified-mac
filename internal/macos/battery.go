package macos

import (
	"fmt"
	"sync"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

// Battery is the built-in battery's state now.
type Battery struct {
	Percent   int
	PluggedIn bool
	Charging  bool
}

var powerSources struct {
	info        func() id
	list        func(blob id) id
	description func(blob, source id) id
}

var loadPowerSources = sync.OnceValue(func() error {
	kit, err := purego.Dlopen("/System/Library/Frameworks/IOKit.framework/IOKit", purego.RTLD_GLOBAL|purego.RTLD_NOW)
	if err != nil {
		return fmt.Errorf("load IOKit: %w", err)
	}
	purego.RegisterLibFunc(&powerSources.info, kit, "IOPSCopyPowerSourcesInfo")
	purego.RegisterLibFunc(&powerSources.list, kit, "IOPSCopyPowerSourcesList")
	purego.RegisterLibFunc(&powerSources.description, kit, "IOPSGetPowerSourceDescription")
	return nil
})

func intValue(dict id, key string) int {
	v := dict.Send(sel("objectForKey:"), nsString(key))
	if v == 0 {
		return 0
	}
	return objc.Send[int](v, sel("integerValue"))
}

// BatteryState reads the built-in battery. ok is false on a Mac without
// one.
func BatteryState() (b Battery, ok bool) {
	if loadPowerSources() != nil {
		return Battery{}, false
	}
	withPool(func() {
		blob := powerSources.info()
		if blob == 0 {
			return
		}
		blob.Send(sel("autorelease"))
		list := powerSources.list(blob)
		if list == 0 {
			return
		}
		list.Send(sel("autorelease"))
		for i := range objc.Send[uint](list, sel("count")) {
			desc := powerSources.description(blob, list.Send(sel("objectAtIndex:"), i))
			if desc == 0 || goString(desc.Send(sel("objectForKey:"), nsString("Type"))) != "InternalBattery" {
				continue
			}
			percent := intValue(desc, "Current Capacity")
			if most := intValue(desc, "Max Capacity"); most > 0 && most != 100 {
				percent = percent * 100 / most
			}
			b = Battery{
				Percent:   percent,
				PluggedIn: goString(desc.Send(sel("objectForKey:"), nsString("Power Source State"))) == "AC Power",
				Charging:  intValue(desc, "Is Charging") != 0,
			}
			ok = true
			return
		}
	})
	return b, ok
}
