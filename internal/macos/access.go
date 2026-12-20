package macos

import (
	"errors"
	"path/filepath"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego/objc"
)

const (
	modalResponseOK                 = 1
	bookmarkCreationWithScope       = 1 << 11
	bookmarkResolutionWithScope     = 1 << 10
	bookmarkResolutionWithoutUIFlag = 1 << 8
)

var pickTarget struct {
	sync.Mutex
	name string
}

var pickDelegate = sync.OnceValue(func() id {
	cls, err := objc.RegisterClass("UMPickOneFile", objc.GetClass("NSObject"), nil, nil, []objc.MethodDef{{
		Cmd: sel("panel:shouldEnableURL:"),
		Fn: func(_ id, _ objc.SEL, _ id, url id) bool {
			if objc.Send[bool](url, sel("hasDirectoryPath")) {
				return true
			}
			pickTarget.Lock()
			defer pickTarget.Unlock()
			return goString(url.Send(sel("lastPathComponent"))) == pickTarget.name
		},
	}})
	if err != nil {
		panic("macos: register pick delegate: " + err.Error())
	}
	return id(cls).Send(sel("new"))
})

// PickFile asks the user to select path in an Open panel that starts in its
// folder and enables only that file. Picking a file in a protected folder,
// such as another app's group container, gives this app that one file. It
// returns a bookmark that renews the access with OpenBookmark, or false
// when the user cancels or picks nothing.
func PickFile(path, message, prompt string) ([]byte, bool) {
	var bookmark []byte
	var ok bool
	withPool(func() {
		pickTarget.Lock()
		pickTarget.name = filepath.Base(path)
		pickTarget.Unlock()

		panel := class("NSOpenPanel").Send(sel("openPanel"))
		panel.Send(sel("setDelegate:"), pickDelegate())
		panel.Send(sel("setCanChooseFiles:"), true)
		panel.Send(sel("setCanChooseDirectories:"), false)
		panel.Send(sel("setAllowsMultipleSelection:"), false)
		panel.Send(sel("setShowsHiddenFiles:"), true)
		panel.Send(sel("setMessage:"), nsString(message))
		panel.Send(sel("setPrompt:"), nsString(prompt))
		panel.Send(sel("setDirectoryURL:"), class("NSURL").Send(sel("fileURLWithPath:isDirectory:"), nsString(filepath.Dir(path)), true))
		class("NSApplication").Send(sel("sharedApplication")).Send(sel("activateIgnoringOtherApps:"), true)
		if objc.Send[int](panel, sel("runModal")) != modalResponseOK {
			return
		}
		url := panel.Send(sel("URL"))
		if url == 0 || goString(url.Send(sel("lastPathComponent"))) != filepath.Base(path) {
			return
		}
		ok = true
		var nsErr id
		data := url.Send(sel("bookmarkDataWithOptions:includingResourceValuesForKeys:relativeToURL:error:"), bookmarkCreationWithScope, id(0), id(0), &nsErr)
		if data != 0 {
			bookmark = goBytes(data)
		}
	})
	return bookmark, ok
}

// OpenBookmark renews access to a file picked with PickFile.
func OpenBookmark(bookmark []byte) error {
	if len(bookmark) == 0 {
		return errors.New("empty bookmark")
	}
	var err error
	withPool(func() {
		data := class("NSData").Send(sel("dataWithBytes:length:"), unsafe.Pointer(&bookmark[0]), len(bookmark))
		var stale bool
		var nsErr id
		url := class("NSURL").Send(sel("URLByResolvingBookmarkData:options:relativeToURL:bookmarkDataIsStale:error:"),
			data, bookmarkResolutionWithScope|bookmarkResolutionWithoutUIFlag, id(0), &stale, &nsErr)
		if url == 0 {
			err = errors.New("bookmark does not resolve")
			return
		}
		if !objc.Send[bool](url, sel("startAccessingSecurityScopedResource")) {
			err = errors.New("bookmark gives no access")
		}
	})
	return err
}

func goBytes(data id) []byte {
	n := objc.Send[int](data, sel("length"))
	if n == 0 {
		return nil
	}
	p := objc.Send[*byte](data, sel("bytes"))
	return append([]byte(nil), unsafe.Slice(p, n)...)
}
