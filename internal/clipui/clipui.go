// Package clipui runs the clipboard: it records copies as Maccy does and
// shows them in a popup at the mouse.
package clipui

import (
	"log"
	"math/rand/v2"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/driver"
	"fyne.io/fyne/v2/driver/desktop"

	"github.com/mathbook3948/unified-mac/internal/clipboard"
	"github.com/mathbook3948/unified-mac/internal/macos"
)

const (
	checkInterval  = 500 * time.Millisecond
	pasteDelay     = 100 * time.Millisecond
	thumbnailPixel = thumbHeight * 2
)

// Clipboard records copies and shows the history popup.
type Clipboard struct {
	app        fyne.App
	settings   clipboard.Settings
	rules      clipboard.Rules
	history    *clipboard.History
	store      clipboard.Store
	lastChange int
	view       *view
	popup      *macos.Popup
	previous   *macos.RunningApp
	hotkey     *macos.Hotkey
}

// New loads the history from store.
func New(app fyne.App, settings clipboard.Settings, store clipboard.Store) (*Clipboard, error) {
	rules, err := settings.Rules()
	if err != nil {
		return nil, err
	}
	items, err := store.Load()
	if err != nil {
		return nil, err
	}
	pick := func(free []byte) byte { return free[rand.IntN(len(free))] }
	return &Clipboard{
		app:      app,
		settings: settings,
		rules:    rules,
		history:  clipboard.NewHistory(settings.Size, items, pick),
		store:    store,
	}, nil
}

// Start registers the hotkey and starts watching the pasteboard. It runs on
// the main thread.
func (c *Clipboard) Start() error {
	code, mods, err := macos.ParseShortcut(c.settings.Hotkey)
	if err != nil {
		return err
	}
	if c.hotkey, err = macos.RegisterHotkey(code, mods, c.Open); err != nil {
		return err
	}
	c.lastChange = macos.PasteboardChangeCount()
	go func() {
		for range time.Tick(checkInterval) {
			fyne.Do(c.check)
		}
	}()
	return nil
}

// Stop clears the history if the settings ask for it on quit.
func (c *Clipboard) Stop() {
	if c.settings.ClearOnQuit {
		c.drop(c.history.ClearAll())
	}
}

func (c *Clipboard) check() {
	n := macos.PasteboardChangeCount()
	if n == c.lastChange {
		return
	}
	c.lastChange = n
	var raw []clipboard.Content
	for _, p := range macos.ReadPasteboard() {
		raw = append(raw, clipboard.Content{Type: p.Type, Data: p.Data})
	}
	app := ""
	if front := macos.FrontmostApp(); front != nil {
		app = front.BundleID()
		front.Release()
	}
	contents, title, ok := clipboard.Capture(raw, app, c.rules)
	if !ok {
		return
	}
	it, dropped := c.history.Add(contents, title, app, time.Now())
	if it.Contents != nil {
		it.Thumbnail = thumbnail(it.Contents)
		if err := c.store.SaveContents(it); err != nil {
			log.Printf("clipboard: save item: %v", err)
		}
		it.Contents = nil
	}
	c.drop(dropped)
}

func thumbnail(contents []clipboard.Content) []byte {
	for _, ct := range contents {
		switch ct.Type {
		case clipboard.TypePNG, clipboard.TypeTIFF, clipboard.TypeJPEG, clipboard.TypeHEIC:
			return macos.ThumbnailPNG(ct.Data, thumbnailPixel)
		}
	}
	return nil
}

func (c *Clipboard) drop(dropped []*clipboard.Item) {
	if err := c.store.Delete(dropped); err != nil {
		log.Printf("clipboard: delete items: %v", err)
	}
	c.saveIndex()
}

func (c *Clipboard) saveIndex() {
	if err := c.store.SaveIndex(c.history.Items()); err != nil {
		log.Printf("clipboard: save index: %v", err)
	}
	if c.view != nil && c.view.win != nil {
		c.view.reload()
	}
}

// Open shows the popup at the mouse. It runs on the main thread.
func (c *Clipboard) Open() {
	if c.previous != nil {
		c.previous.Release()
	}
	c.previous = macos.FrontmostApp()
	if c.view == nil {
		c.view = &view{
			query:      c.history.Search,
			onActivate: c.activate,
			onDelete:   c.remove,
			onPin:      c.togglePin,
			onClear:    c.confirmClear,
			onClose:    c.close,
		}
		win := c.app.Driver().(desktop.Driver).CreateSplashWindow()
		win.SetCloseIntercept(c.close)
		c.view.build(win)
	}
	c.view.search.SetText("")
	c.view.reload()
	c.view.win.Resize(fyne.NewSize(popupWidth, c.view.height()))
	c.view.win.Show()
	c.view.win.(driver.NativeWindow).RunNative(func(ctx any) {
		if c.popup == nil {
			c.popup = macos.NewPopup(ctx.(driver.MacWindowContext).NSWindow, c.close)
		}
		c.popup.ShowAtMouse()
	})
	c.view.win.Canvas().Focus(c.view.search)
}

func (c *Clipboard) close() {
	if c.view == nil || c.view.win == nil {
		return
	}
	c.view.win.Hide()
	if c.previous != nil {
		c.previous.Activate()
	}
}

func (c *Clipboard) activate(it *clipboard.Item, a action, plain bool) {
	paste := (a == actionPaste) != c.settings.PasteByDefault
	plain = plain != c.settings.RemoveFormattingByDefault
	contents := it.Contents
	if contents == nil {
		var err error
		if contents, err = c.store.Contents(it.ID); err != nil {
			log.Printf("clipboard: read item: %v", err)
			return
		}
	}
	if plain {
		contents = (&clipboard.Item{Contents: contents}).WithoutFormatting()
	}
	var out []macos.PasteboardContent
	for _, ct := range contents {
		out = append(out, macos.PasteboardContent{Type: ct.Type, Data: ct.Data})
	}
	c.lastChange = macos.WritePasteboard(out)
	c.history.Touch(it.ID, time.Now())
	c.close()
	c.saveIndex()
	if paste && macos.AccessibilityTrusted(true) {
		time.AfterFunc(pasteDelay, macos.PostPaste)
	}
}

func (c *Clipboard) remove(it *clipboard.Item) {
	c.history.Remove(it.ID)
	c.drop([]*clipboard.Item{it})
}

func (c *Clipboard) togglePin(it *clipboard.Item) {
	c.history.TogglePin(it.ID)
	c.saveIndex()
}

func (c *Clipboard) confirmClear(all bool) {
	message := "고정하지 않은 기록을 모두 지웁니다. 되돌릴 수 없습니다."
	if all {
		message = "고정한 항목까지 모든 기록을 지웁니다. 되돌릴 수 없습니다."
	}
	dialog.ShowConfirm("기록을 지울까요?", message, func(ok bool) {
		if !ok {
			return
		}
		if all {
			c.drop(c.history.ClearAll())
		} else {
			c.drop(c.history.Clear())
		}
	}, c.view.win)
}
