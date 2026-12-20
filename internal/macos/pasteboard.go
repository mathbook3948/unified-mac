package macos

import (
	"github.com/ebitengine/purego/objc"
)

const (
	pasteboardTypeFileURL = "public.file-url"
	utf8Encoding          = 4
)

// PasteboardContent is one type of data on the pasteboard.
type PasteboardContent struct {
	Type string
	Data []byte
}

func generalPasteboard() id {
	return class("NSPasteboard").Send(sel("generalPasteboard"))
}

// PasteboardChangeCount returns a number that changes whenever anything
// writes to the general pasteboard.
func PasteboardChangeCount() int {
	var n int
	withPool(func() {
		n = objc.Send[int](generalPasteboard(), sel("changeCount"))
	})
	return n
}

// ReadPasteboard returns every type and its data on the general pasteboard,
// across all of its items, so a copy of several files keeps every file.
func ReadPasteboard() []PasteboardContent {
	var contents []PasteboardContent
	withPool(func() { contents = readPasteboard(generalPasteboard()) })
	return contents
}

func readPasteboard(pb id) []PasteboardContent {
	var contents []PasteboardContent
	items := pb.Send(sel("pasteboardItems"))
	for i := range objc.Send[uint](items, sel("count")) {
		item := items.Send(sel("objectAtIndex:"), i)
		types := item.Send(sel("types"))
		for j := range objc.Send[uint](types, sel("count")) {
			typ := types.Send(sel("objectAtIndex:"), j)
			data := item.Send(sel("dataForType:"), typ)
			if data == 0 {
				continue
			}
			contents = append(contents, PasteboardContent{Type: goString(typ), Data: goBytes(data)})
		}
	}
	return contents
}

// WritePasteboard replaces the general pasteboard with contents. Each file
// URL goes in its own pasteboard item, as Finder writes them. It returns the
// new change count.
func WritePasteboard(contents []PasteboardContent) int {
	var n int
	withPool(func() { n = writePasteboard(generalPasteboard(), contents) })
	return n
}

func writePasteboard(pb id, contents []PasteboardContent) int {
	pb.Send(sel("clearContents"))
	items := class("NSMutableArray").Send(sel("array"))
	first := newPasteboardItem()
	items.Send(sel("addObject:"), first)
	for _, c := range contents {
		target := first
		if c.Type == pasteboardTypeFileURL {
			target = newPasteboardItem()
			items.Send(sel("addObject:"), target)
		}
		target.Send(sel("setData:forType:"), nsData(c.Data), nsString(c.Type))
	}
	if objc.Send[uint](first.Send(sel("types")), sel("count")) == 0 {
		items.Send(sel("removeObjectAtIndex:"), 0)
	}
	pb.Send(sel("writeObjects:"), items)
	return objc.Send[int](pb, sel("changeCount"))
}

func newPasteboardItem() id {
	return class("NSPasteboardItem").Send(sel("alloc")).Send(sel("init")).Send(sel("autorelease"))
}

func goString(ns id) string {
	return string(goBytes(ns.Send(sel("dataUsingEncoding:"), utf8Encoding)))
}

func goBytes(data id) []byte {
	n := objc.Send[uint](data, sel("length"))
	if n == 0 {
		return []byte{}
	}
	buf := make([]byte, n)
	data.Send(sel("getBytes:length:"), &buf[0], n)
	return buf
}

func nsData(b []byte) id {
	if len(b) == 0 {
		return class("NSData").Send(sel("data"))
	}
	return class("NSData").Send(sel("dataWithBytes:length:"), &b[0], uint(len(b)))
}
