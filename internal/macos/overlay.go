package macos

import (
	"github.com/ebitengine/purego/objc"
)

const (
	windowStyleBorderless    = 0
	windowStyleNonactivating = 1 << 7
	backingBuffered          = 2
	windowBelow              = -1
	mainMenuLevel            = 24
	joinAllSpaces            = 1 << 0
	stationary               = 1 << 4
	ignoresCycle             = 1 << 6
	fullScreenNone           = 1 << 9
	roundedInsetX            = 4.0
	roundedInsetY            = 2.0
	menuBarAgentName         = "MenuBarAgent"
)

// RGBA is a color whose parts run from 0 to 1.
type RGBA struct{ R, G, B, A float64 }

// BarLook is how the menu bar is tinted. One color tints it solidly, two
// blend from left to right, and none leaves it alone. Rounded draws the
// tint as a capsule inside the bar. A BorderWidth above 0 outlines it.
type BarLook struct {
	Colors      []RGBA
	Rounded     bool
	BorderWidth float64
	Border      RGBA
}

func (l BarLook) empty() bool {
	return len(l.Colors) == 0 && l.BorderWidth <= 0
}

// MenuBarOverlay tints the menu bar of every screen with a click-through
// window placed just behind the windows MenuBarAgent draws the items in,
// so the items stay on top.
type MenuBarOverlay struct {
	look   BarLook
	panels []id
	frames []rect
}

// SetLook draws look on every screen, or removes the tint when look is
// empty. It must run on the main thread.
func (o *MenuBarOverlay) SetLook(look BarLook) {
	o.look = look
	if look.empty() || len(o.panels) == 0 {
		withPool(func() { o.rebuild(nil) })
		o.Refresh()
		return
	}
	withPool(func() {
		for i, p := range o.panels {
			layers := class("NSArray").Send(sel("arrayWithObject:"), lookLayer(look, o.frames[i].W, o.frames[i].H))
			p.Send(sel("contentView")).Send(sel("layer")).Send(sel("setSublayers:"), layers)
		}
	})
}

// Refresh follows screen changes and puts the tint back behind the items,
// which MenuBarAgent may have reordered. It must run on the main thread.
func (o *MenuBarOverlay) Refresh() {
	withPool(func() {
		var frames []rect
		if !o.look.empty() {
			frames = menuBarFrames()
		}
		if !equalFrames(frames, o.frames) {
			o.rebuild(frames)
		}
		if len(o.panels) == 0 {
			return
		}
		agent := menuBarAgentWindows()
		for i, panel := range o.panels {
			if w, ok := agent[o.frames[i].X]; ok {
				panel.Send(sel("orderWindow:relativeTo:"), windowBelow, w)
			}
		}
	})
}

func (o *MenuBarOverlay) rebuild(frames []rect) {
	for _, p := range o.panels {
		p.Send(sel("orderOut:"), id(0))
		p.Send(sel("release"))
	}
	o.panels = nil
	o.frames = frames
	for _, f := range frames {
		o.panels = append(o.panels, o.panel(f))
	}
}

func (o *MenuBarOverlay) panel(f rect) id {
	p := class("NSPanel").Send(sel("alloc")).Send(sel("initWithContentRect:styleMask:backing:defer:"), f, uint(windowStyleBorderless|windowStyleNonactivating), uint(backingBuffered), false)
	p.Send(sel("setReleasedWhenClosed:"), false)
	p.Send(sel("setOpaque:"), false)
	p.Send(sel("setBackgroundColor:"), class("NSColor").Send(sel("clearColor")))
	p.Send(sel("setHasShadow:"), false)
	p.Send(sel("setIgnoresMouseEvents:"), true)
	p.Send(sel("setHidesOnDeactivate:"), false)
	p.Send(sel("setLevel:"), mainMenuLevel)
	p.Send(sel("setCollectionBehavior:"), uint(joinAllSpaces|stationary|ignoresCycle|fullScreenNone))
	p.Send(sel("setAnimationBehavior:"), 2)
	content := p.Send(sel("contentView"))
	content.Send(sel("setWantsLayer:"), true)
	content.Send(sel("layer")).Send(sel("addSublayer:"), lookLayer(o.look, f.W, f.H))
	p.Send(sel("orderFrontRegardless"))
	return p
}

func lookLayer(look BarLook, w, h float64) id {
	layer := class("CAGradientLayer").Send(sel("layer"))
	frame := rect{W: w, H: h}
	if look.Rounded {
		frame = rect{X: roundedInsetX, Y: roundedInsetY, W: w - 2*roundedInsetX, H: h - 2*roundedInsetY}
		layer.Send(sel("setCornerRadius:"), frame.H/2)
	}
	layer.Send(sel("setFrame:"), frame)
	colors := class("NSMutableArray").Send(sel("array"))
	for _, c := range look.Colors {
		colors.Send(sel("addObject:"), cgColor(c))
	}
	if len(look.Colors) == 1 {
		colors.Send(sel("addObject:"), cgColor(look.Colors[0]))
	}
	layer.Send(sel("setColors:"), colors)
	layer.Send(sel("setStartPoint:"), point{0, 0.5})
	layer.Send(sel("setEndPoint:"), point{1, 0.5})
	if look.BorderWidth > 0 {
		layer.Send(sel("setBorderWidth:"), look.BorderWidth)
		layer.Send(sel("setBorderColor:"), cgColor(look.Border))
	}
	return layer
}

func cgColor(c RGBA) id {
	return class("NSColor").Send(sel("colorWithSRGBRed:green:blue:alpha:"), c.R, c.G, c.B, c.A).Send(sel("CGColor"))
}

func menuBarFrames() []rect {
	var frames []rect
	screens := class("NSScreen").Send(sel("screens"))
	thickness := objc.Send[float64](class("NSStatusBar").Send(sel("systemStatusBar")), sel("thickness"))
	for i := range objc.Send[uint](screens, sel("count")) {
		screen := screens.Send(sel("objectAtIndex:"), i)
		f := objc.Send[rect](screen, sel("frame"))
		v := objc.Send[rect](screen, sel("visibleFrame"))
		bar := f.Y + f.H - v.Y - v.H
		if bar <= 0 {
			bar = thickness
		}
		frames = append(frames, rect{X: f.X, Y: f.Y + f.H - bar, W: f.W, H: bar})
	}
	return frames
}

func equalFrames(a, b []rect) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func menuBarAgentWindows() map[float64]int {
	windows := map[float64]int{}
	if loadWindowList() != nil {
		return windows
	}
	list := windowListCopy(windowListOnScreen, 0)
	if list == 0 {
		return windows
	}
	defer list.Send(sel("release"))
	for i := range objc.Send[uint](list, sel("count")) {
		w := list.Send(sel("objectAtIndex:"), i)
		if goString(w.Send(sel("objectForKey:"), nsString("kCGWindowOwnerName"))) != menuBarAgentName {
			continue
		}
		b := w.Send(sel("objectForKey:"), nsString("kCGWindowBounds"))
		x := objc.Send[float64](b.Send(sel("objectForKey:"), nsString("X")), sel("doubleValue"))
		windows[x] = objc.Send[int](w.Send(sel("objectForKey:"), nsString("kCGWindowNumber")), sel("intValue"))
	}
	return windows
}
