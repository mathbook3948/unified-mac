package macos

import (
	"fmt"
	"sync"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

// LoginItem is the state of this app's login item, as SMAppServiceStatus
// reports it.
type LoginItem int

const (
	LoginItemOff LoginItem = iota
	LoginItemOn
	LoginItemNeedsApproval
)

var loadServiceManagement = sync.OnceValue(func() error {
	const path = "/System/Library/Frameworks/ServiceManagement.framework/ServiceManagement"
	if _, err := purego.Dlopen(path, purego.RTLD_GLOBAL|purego.RTLD_NOW); err != nil {
		return fmt.Errorf("load ServiceManagement: %w", err)
	}
	return nil
})

// LoginItemStatus reports whether macOS opens this app when the user logs
// in. An app run outside its bundle reports LoginItemOff.
func LoginItemStatus() LoginItem {
	if loadServiceManagement() != nil {
		return LoginItemOff
	}
	var status LoginItem
	withPool(func() {
		status = objc.Send[LoginItem](class("SMAppService").Send(sel("mainAppService")), sel("status"))
	})
	if status > LoginItemNeedsApproval {
		return LoginItemOff
	}
	return status
}

// OpenLoginItemsSettings opens the Login Items page of System Settings.
func OpenLoginItemsSettings() {
	withPool(func() {
		class("SMAppService").Send(sel("openSystemSettingsLoginItems"))
	})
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
		if objc.Send[LoginItem](service, sel("status")) == LoginItemNeedsApproval {
			class("SMAppService").Send(sel("openSystemSettingsLoginItems"))
		}
	})
	return err
}
