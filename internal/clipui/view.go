package clipui

import (
	"bytes"
	"image"
	_ "image/png"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/mathbook3948/unified-mac/internal/clipboard"
	"github.com/mathbook3948/unified-mac/internal/macos"
)

const (
	popupWidth     = 450
	popupMaxHeight = 800
	thumbHeight    = 40
	quickKeys      = 9
)

type action int

const (
	actionCopy action = iota
	actionPaste
)

type view struct {
	win      fyne.Window
	search   *searchEntry
	list     *widget.List
	clear    *widget.Button
	items    []*clipboard.Item
	selected int

	query      func(string) []*clipboard.Item
	onActivate func(it *clipboard.Item, a action, plain bool)
	onDelete   func(it *clipboard.Item)
	onPin      func(it *clipboard.Item)
	onClear    func(all bool)
	onClose    func()
}

func (v *view) build(win fyne.Window) {
	v.win = win
	v.search = newSearchEntry(v.command, v.optionChanged)
	v.search.OnChanged = func(string) { v.reload() }
	v.list = widget.NewList(func() int { return len(v.items) }, newRow, v.updateRow)
	v.list.OnSelected = func(id widget.ListItemID) {
		v.list.Unselect(id)
		if id < len(v.items) {
			v.activate(v.items[id], modifiersNow())
		}
	}
	v.clear = widget.NewButton("", func() { v.onClear(modifiersNow().option) })
	v.clear.Importance = widget.LowImportance
	v.optionChanged(false)
	footer := container.NewHBox(v.clear, layout.NewSpacer())
	win.SetContent(container.NewBorder(container.NewPadded(v.search), footer, nil, nil, v.list))
}

func (v *view) reload() {
	v.items = v.query(v.search.Text)
	v.selected = 0
	for i, it := range v.items {
		if it.Thumbnail != nil {
			v.list.SetItemHeight(i, thumbHeight+theme.Padding()*2)
		}
	}
	v.list.Refresh()
	v.list.ScrollToTop()
}

func (v *view) height() float32 {
	row := widget.NewLabel("").MinSize().Height + theme.Padding()
	h := v.search.MinSize().Height + v.clear.MinSize().Height + theme.Padding()*4
	for _, it := range v.items {
		if it.Thumbnail != nil {
			h += thumbHeight + theme.Padding()*3
		} else {
			h += row
		}
	}
	return min(h, popupMaxHeight)
}

func (v *view) optionChanged(down bool) {
	if down {
		v.clear.SetText("모두 지우기  ⇧⌥⌘⌫")
	} else {
		v.clear.SetText("기록 지우기  ⌥⌘⌫")
	}
}

func newRow() fyne.CanvasObject {
	bg := canvas.NewRectangle(theme.Color(theme.ColorNameSelection))
	bg.CornerRadius = theme.InputRadiusSize()
	bg.Hide()
	title := widget.NewLabel("")
	title.Truncation = fyne.TextTruncateEllipsis
	thumb := canvas.NewImageFromImage(nil)
	thumb.FillMode = canvas.ImageFillContain
	key := widget.NewLabel("")
	key.Importance = widget.LowImportance
	content := container.New(layout.NewStackLayout(), title, container.NewHBox(thumb))
	return container.NewStack(bg, container.New(layout.NewBorderLayout(nil, nil, nil, key), key, content))
}

func (v *view) updateRow(id widget.ListItemID, o fyne.CanvasObject) {
	if id >= len(v.items) {
		return
	}
	it := v.items[id]
	stack := o.(*fyne.Container)
	bg := stack.Objects[0].(*canvas.Rectangle)
	row := stack.Objects[1].(*fyne.Container)
	key := row.Objects[0].(*widget.Label)
	content := row.Objects[1].(*fyne.Container)
	title := content.Objects[0].(*widget.Label)
	thumb := content.Objects[1].(*fyne.Container).Objects[0].(*canvas.Image)

	bg.Hidden = id != v.selected
	bg.Refresh()
	key.SetText(v.keyLabel(id))
	if it.Thumbnail != nil {
		img, _, err := image.Decode(bytes.NewReader(it.Thumbnail))
		if err == nil {
			b := img.Bounds()
			thumb.Image = img
			thumb.SetMinSize(fyne.NewSize(float32(thumbHeight*b.Dx())/float32(max(b.Dy(), 1)), thumbHeight))
			thumb.Show()
			thumb.Refresh()
			title.Hide()
			return
		}
	}
	thumb.Hide()
	title.SetText(clipboard.Display(it.Title))
	title.Show()
}

func (v *view) keyLabel(id int) string {
	it := v.items[id]
	if it.Pin != "" {
		return "⌘" + strings.ToUpper(it.Pin)
	}
	n := 0
	for _, other := range v.items[:id] {
		if other.Pin == "" {
			n++
		}
	}
	if n < quickKeys {
		return "⌘" + strconv.Itoa(n+1)
	}
	return ""
}

func (v *view) quickItem(n int) *clipboard.Item {
	for _, it := range v.items {
		if it.Pin != "" {
			continue
		}
		if n == 0 {
			return it
		}
		n--
	}
	return nil
}

func (v *view) pinItem(key fyne.KeyName) *clipboard.Item {
	k := strings.ToLower(string(key))
	for _, it := range v.items {
		if it.Pin == k {
			return it
		}
	}
	return nil
}

func (v *view) current() *clipboard.Item {
	if v.selected < len(v.items) {
		return v.items[v.selected]
	}
	return nil
}

func (v *view) move(delta int) {
	if len(v.items) == 0 {
		return
	}
	old := v.selected
	v.selected = min(max(v.selected+delta, 0), len(v.items)-1)
	v.list.RefreshItem(old)
	v.list.RefreshItem(v.selected)
	v.list.ScrollTo(v.selected)
}

func (v *view) activate(it *clipboard.Item, m modifiers) {
	a := actionCopy
	if m.option {
		a = actionPaste
	}
	v.onActivate(it, a, m.shift)
}

func digit(key fyne.KeyName) (int, bool) {
	if len(key) == 1 && key[0] >= '1' && key[0] <= '9' {
		return int(key[0] - '1'), true
	}
	return 0, false
}

func (v *view) command(key fyne.KeyName, mod fyne.KeyModifier) bool {
	cmd := mod&fyne.KeyModifierSuper != 0
	opt := mod&fyne.KeyModifierAlt != 0
	shift := mod&fyne.KeyModifierShift != 0
	m := modifiersNow()
	switch {
	case key == fyne.KeyUp && mod == 0:
		v.move(-1)
	case key == fyne.KeyDown && mod == 0:
		v.move(1)
	case key == fyne.KeyEscape:
		v.onClose()
	case (key == fyne.KeyReturn || key == fyne.KeyEnter) && !cmd:
		if it := v.current(); it != nil {
			v.activate(it, modifiers{option: opt || m.option, shift: shift || m.shift})
		}
	case key == fyne.KeyBackspace && cmd && opt:
		v.onClear(shift)
	case key == fyne.KeyBackspace && opt:
		if it := v.current(); it != nil {
			v.onDelete(it)
		}
	case key == fyne.KeyP && opt && !cmd:
		if it := v.current(); it != nil {
			v.onPin(it)
		}
	case cmd || opt:
		n, isDigit := digit(key)
		var it *clipboard.Item
		if isDigit {
			it = v.quickItem(n)
		} else if cmd {
			it = v.pinItem(key)
		}
		if it == nil {
			return false
		}
		v.activate(it, modifiers{option: opt, shift: shift})
	default:
		return false
	}
	return true
}

type modifiers struct{ option, shift bool }

func modifiersNow() modifiers {
	m := macos.CurrentModifiers()
	return modifiers{option: m.Option, shift: m.Shift}
}
