package macos

import (
	"errors"
	"fmt"
	"slices"
	"sync"

	"github.com/ebitengine/purego"
)

// NoChargeLimit is the limit that charges the battery to full.
const NoChargeLimit = 100

var chargeClient = sync.OnceValues(func() (id, error) {
	const path = "/System/Library/PrivateFrameworks/PowerUI.framework/PowerUI"
	if _, err := purego.Dlopen(path, purego.RTLD_GLOBAL|purego.RTLD_NOW); err != nil {
		return 0, fmt.Errorf("load PowerUI: %w", err)
	}
	cls := class("PowerUISmartChargeClient")
	if cls == 0 {
		return 0, errors.New("this macOS has no PowerUISmartChargeClient")
	}
	return cls.Send(sel("alloc")).Send(sel("initWithClientName:"), nsString("UnifiedMac")), nil
})

func nsError(err id) error {
	if err == 0 {
		return errors.New("failed with no error")
	}
	return errors.New(goString(err.Send(sel("localizedDescription"))))
}

// ChargeLimits lists the limits this Mac accepts, in percent, ending with
// NoChargeLimit.
func ChargeLimits() ([]int, error) {
	var limits []int
	var err error
	withPool(func() {
		var client id
		if client, err = chargeClient(); err != nil {
			return
		}
		var nsErr id
		list := client.Send(sel("availableChargeLimitsWithError:"), &nsErr)
		if list == 0 {
			err = fmt.Errorf("available charge limits: %w", nsError(nsErr))
			return
		}
		for i := range list.Send(sel("count")) {
			limits = append(limits, int(list.Send(sel("objectAtIndex:"), i).Send(sel("integerValue"))))
		}
	})
	if err == nil && !slices.Contains(limits, NoChargeLimit) {
		limits = append(limits, NoChargeLimit)
	}
	return limits, err
}

// ChargeLimit returns the percent the battery stops charging at, or
// NoChargeLimit when no limit is on.
func ChargeLimit() (int, error) {
	limit := NoChargeLimit
	var err error
	withPool(func() {
		var client id
		if client, err = chargeClient(); err != nil {
			return
		}
		var nsErr id
		if !sendBool(client, "isMCLCurrentlyEnabled:", &nsErr) {
			if nsErr != 0 {
				err = fmt.Errorf("charge limit state: %w", nsError(nsErr))
			}
			return
		}
		limit = int(client.Send(sel("getMCLLimitWithError:"), &nsErr))
		if nsErr != 0 {
			err = fmt.Errorf("charge limit: %w", nsError(nsErr))
		}
	})
	return limit, err
}

// SetChargeLimit stops charging at percent, which must be one of
// ChargeLimits. NoChargeLimit turns the limit off. macOS keeps it across
// restarts.
func SetChargeLimit(percent int) error {
	limits, err := ChargeLimits()
	if err != nil {
		return err
	}
	if !slices.Contains(limits, percent) {
		return fmt.Errorf("charge limit %d%% is not one of %v", percent, limits)
	}
	withPool(func() {
		client, _ := chargeClient()
		var nsErr id
		if percent == NoChargeLimit {
			if !sendBool(client, "disableMCL:", &nsErr) {
				err = fmt.Errorf("turn off charge limit: %w", nsError(nsErr))
			}
			return
		}
		if !sendBool(client, "enableMCL:", &nsErr) {
			err = fmt.Errorf("turn on charge limit: %w", nsError(nsErr))
			return
		}
		if !sendBool(client, "setMCLLimit:error:", percent, &nsErr) {
			err = fmt.Errorf("set charge limit to %d%%: %w", percent, nsError(nsErr))
		}
	})
	return err
}
