package macos

import (
	"errors"
	"fmt"
	"math"
	"sync"
	"time"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

const (
	menuBarWindowTitle = "Menubar"
	menuBarWindowLevel = 24
	captureTimeout     = 5 * time.Second
)

// ErrNoScreenCapture means this app may not record the screen.
var ErrNoScreenCapture = errors.New("screen recording not allowed")

var screenCapture struct {
	preflight func() bool
	request   func() bool
	crop      func(image id, r rect) id
}

var loadScreenCapture = sync.OnceValue(func() error {
	cg, err := purego.Dlopen("/System/Library/Frameworks/CoreGraphics.framework/CoreGraphics", purego.RTLD_GLOBAL|purego.RTLD_NOW)
	if err != nil {
		return err
	}
	if _, err := purego.Dlopen("/System/Library/Frameworks/ScreenCaptureKit.framework/ScreenCaptureKit", purego.RTLD_GLOBAL|purego.RTLD_NOW); err != nil {
		return err
	}
	purego.RegisterLibFunc(&screenCapture.preflight, cg, "CGPreflightScreenCaptureAccess")
	purego.RegisterLibFunc(&screenCapture.request, cg, "CGRequestScreenCaptureAccess")
	purego.RegisterLibFunc(&screenCapture.crop, cg, "CGImageCreateWithImageInRect")
	return nil
})

// ScreenCaptureAllowed reports whether this app may record the screen.
func ScreenCaptureAllowed() bool {
	return loadScreenCapture() == nil && screenCapture.preflight()
}

// AskScreenCapture asks macOS to let this app record the screen. macOS
// asks the user once; after that it only lists the app in System
// Settings, where the user turns it on.
func AskScreenCapture() {
	if loadScreenCapture() == nil {
		screenCapture.request()
	}
}

// Frame is a rectangle on screen in points, from the top left of the main
// screen.
type Frame struct{ X, Y, W, H float64 }

func (f Frame) empty() bool { return f.W <= 0 || f.H <= 0 }

func union(frames []Frame) Frame {
	var u Frame
	for _, f := range frames {
		if f.empty() {
			continue
		}
		if u.empty() {
			u = f
			continue
		}
		left, top := math.Min(u.X, f.X), math.Min(u.Y, f.Y)
		right, bottom := math.Max(u.X+u.W, f.X+f.W), math.Max(u.Y+u.H, f.Y+f.H)
		u = Frame{X: left, Y: top, W: right - left, H: bottom - top}
	}
	return u
}

func pixelRect(f, bar Frame, scale float64) rect {
	return rect{
		X: math.Round((f.X - bar.X) * scale),
		Y: math.Round((f.Y - bar.Y) * scale),
		W: math.Round(f.W * scale),
		H: math.Round(f.H * scale),
	}
}

func await(start func(done func())) bool {
	ch := make(chan struct{})
	var once sync.Once
	start(func() { once.Do(func() { close(ch) }) })
	select {
	case <-ch:
		return true
	case <-time.After(captureTimeout):
		return false
	}
}

func menuBarWindow() (content, window, display id, err error) {
	var block objc.Block
	ok := await(func(done func()) {
		block = objc.NewBlock(func(_ objc.Block, c, e id) {
			if e != 0 {
				err = errors.New(goString(e.Send(sel("localizedDescription"))))
			} else if c != 0 {
				content = c.Send(sel("retain"))
			}
			done()
		})
		withPool(func() {
			class("SCShareableContent").Send(sel("getShareableContentExcludingDesktopWindows:onScreenWindowsOnly:completionHandler:"), true, true, block)
		})
	})
	if !ok {
		return 0, 0, 0, errors.New("shareable content timed out")
	}
	block.Release()
	if err != nil {
		return 0, 0, 0, fmt.Errorf("shareable content: %w", err)
	}
	withPool(func() {
		windows := content.Send(sel("windows"))
		for i := range objc.Send[uint](windows, sel("count")) {
			w := windows.Send(sel("objectAtIndex:"), i)
			f := objc.Send[rect](w, sel("frame"))
			if objc.Send[int](w, sel("windowLayer")) == menuBarWindowLevel && f.X == 0 && f.Y == 0 && goString(w.Send(sel("title"))) == menuBarWindowTitle {
				window = w
				break
			}
		}
		displays := content.Send(sel("displays"))
		for i := range objc.Send[uint](displays, sel("count")) {
			d := displays.Send(sel("objectAtIndex:"), i)
			if f := objc.Send[rect](d, sel("frame")); f.X == 0 && f.Y == 0 {
				display = d
				break
			}
		}
	})
	if window == 0 || display == 0 {
		content.Send(sel("release"))
		return 0, 0, 0, errors.New("no menu bar window on the main screen")
	}
	return content, window, display, nil
}

// CaptureMenuBarItems takes a picture of the menu bar of the main screen,
// its items alone with no desktop or color behind them, and cuts out each
// entry of items: the smallest box around its frames. It calls done from
// another goroutine with a PNG for each entry whose frames are in the
// menu bar. The PNGs know their size in points, so an NSImage made from
// one is as big as the items on screen.
func CaptureMenuBarItems(items map[string][]Frame, done func(map[string][]byte, error)) {
	go func() { done(captureMenuBarItems(items)) }()
}

func captureMenuBarItems(items map[string][]Frame) (map[string][]byte, error) {
	if !ScreenCaptureAllowed() {
		return nil, ErrNoScreenCapture
	}
	content, window, display, err := menuBarWindow()
	if err != nil {
		return nil, err
	}
	defer withPool(func() { content.Send(sel("release")) })
	var bar Frame
	var scale float64
	var image id
	var block objc.Block
	ok := await(func(finished func()) {
		block = objc.NewBlock(func(_ objc.Block, img, e id) {
			if e != 0 {
				err = errors.New(goString(e.Send(sel("localizedDescription"))))
			} else if img != 0 {
				image = img.Send(sel("retain"))
			}
			finished()
		})
		withPool(func() {
			f := objc.Send[rect](window, sel("frame"))
			bar = Frame{X: f.X, Y: f.Y, W: f.W, H: f.H}
			scale = objc.Send[float64](class("NSScreen").Send(sel("screens")).Send(sel("firstObject")), sel("backingScaleFactor"))
			filter := class("SCContentFilter").Send(sel("alloc")).Send(sel("initWithDisplay:includingWindows:"), display, class("NSArray").Send(sel("arrayWithObject:"), window)).Send(sel("autorelease"))
			cfg := class("SCStreamConfiguration").Send(sel("new")).Send(sel("autorelease"))
			cfg.Send(sel("setSourceRect:"), rect{W: bar.W, H: bar.H})
			cfg.Send(sel("setWidth:"), int(bar.W*scale))
			cfg.Send(sel("setHeight:"), int(bar.H*scale))
			cfg.Send(sel("setShowsCursor:"), false)
			class("SCScreenshotManager").Send(sel("captureImageWithFilter:configuration:completionHandler:"), filter, cfg, block)
		})
	})
	if !ok {
		return nil, errors.New("menu bar capture timed out")
	}
	block.Release()
	if err != nil {
		return nil, fmt.Errorf("capture menu bar: %w", err)
	}
	pngs := map[string][]byte{}
	withPool(func() {
		defer image.Send(sel("release"))
		for key, frames := range items {
			f := union(frames)
			if f.empty() || f.X < bar.X || f.X+f.W > bar.X+bar.W || f.Y < bar.Y || f.Y+f.H > bar.Y+bar.H {
				continue
			}
			part := screenCapture.crop(image, pixelRect(f, bar, scale))
			if part == 0 {
				continue
			}
			rep := class("NSBitmapImageRep").Send(sel("alloc")).Send(sel("initWithCGImage:"), part).Send(sel("autorelease"))
			part.Send(sel("release"))
			rep.Send(sel("setSize:"), size{f.W, f.H})
			if png := rep.Send(sel("representationUsingType:properties:"), imageFilePNG, class("NSDictionary").Send(sel("dictionary"))); png != 0 {
				pngs[key] = goBytes(png)
			}
		}
	})
	return pngs, nil
}

// OpenPrivacySettings opens System Settings at one list of Privacy and
// Security, such as "Privacy_ScreenCapture" or "Privacy_Accessibility".
func OpenPrivacySettings(anchor string) {
	withPool(func() {
		url := class("NSURL").Send(sel("URLWithString:"), nsString("x-apple.systempreferences:com.apple.preference.security?"+anchor))
		class("NSWorkspace").Send(sel("sharedWorkspace")).Send(sel("openURL:"), url)
	})
}
