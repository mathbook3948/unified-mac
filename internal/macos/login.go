package macos

import (
	"fmt"
	"sync"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

const (
	loginNotRegistered = iota
	loginEnabled
	loginRequiresApproval
)

var loadServiceManagement = sync.OnceValue(func() error {
	const path = "/System/Library/Frameworks/ServiceManagement.framework/ServiceManagement"
	if _, err := purego.Dlopen(path, purego.RTLD_GLOBAL|purego.RTLD_NOW); err != nil {
		return fmt.Errorf("load ServiceManagement: %w", err)
	}
	return nil
})

func loginStatus() (int, error) {
	if err := loadServiceManagement(); err != nil {
		return 0, err
	}
	var status int
	withPool(func() {
		status = objc.Send[int](class("SMAppService").Send(sel("mainAppService")), sel("status"))
	})
	return status, nil
}

// OpensAtLogin reports whether macOS opens this app when the user logs
// in, counting an app the user has yet to approve in System Settings.
func OpensAtLogin() bool {
	status, err := loginStatus()
	return err == nil && (status == loginEnabled || status == loginRequiresApproval)
}

// SetOpensAtLogin adds this app to the user's login items, or takes it
// out. When macOS wants the user to approve the item, it opens the Login
// Items page of System Settings.
func SetOpensAtLogin(on bool) error {
	if err := loadServiceManagement(); err != nil {
		return err
	}
	var err error
	withPool(func() {
		service := class("SMAppService").Send(sel("mainAppService"))
		action := "registerAndReturnError:"
		if !on {
			action = "unregisterAndReturnError:"
		}
		var nsErr id
		if !objc.Send[bool](service, sel(action), &nsErr) {
			err = nsError(nsErr)
			return
		}
		if objc.Send[int](service, sel("status")) == loginRequiresApproval {
			class("SMAppService").Send(sel("openSystemSettingsLoginItems"))
		}
	})
	return err
}
