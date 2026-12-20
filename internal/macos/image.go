package macos

import (
	"sync"

	"github.com/ebitengine/purego"
)

const (
	bitmapFileTypePNG           = 4
	thumbnailMaxPixelSizeKey    = "kCGImageSourceThumbnailMaxPixelSize"
	thumbnailFromImageAlwaysKey = "kCGImageSourceCreateThumbnailFromImageAlways"
	thumbnailTransformKey       = "kCGImageSourceCreateThumbnailWithTransform"
)

var imageIO struct {
	source    func(data id, options id) uintptr
	thumbnail func(source uintptr, index uint, options id) uintptr
	release   func(cf uintptr)
}

var loadImageIO = sync.OnceFunc(func() {
	lib, err := purego.Dlopen("/System/Library/Frameworks/ImageIO.framework/ImageIO", purego.RTLD_GLOBAL|purego.RTLD_NOW)
	if err != nil {
		panic("macos: load ImageIO: " + err.Error())
	}
	purego.RegisterLibFunc(&imageIO.source, lib, "CGImageSourceCreateWithData")
	purego.RegisterLibFunc(&imageIO.thumbnail, lib, "CGImageSourceCreateThumbnailAtIndex")
	purego.RegisterLibFunc(&imageIO.release, lib, "CFRelease")
})

// ThumbnailPNG scales an image in any format macOS reads so its longer side
// is at most maxPixels, and returns it as PNG. It returns nil for data that
// is not an image.
func ThumbnailPNG(data []byte, maxPixels int) []byte {
	loadImageIO()
	var png []byte
	withPool(func() {
		source := imageIO.source(nsData(data), 0)
		if source == 0 {
			return
		}
		defer imageIO.release(source)
		options := class("NSMutableDictionary").Send(sel("dictionary"))
		options.Send(sel("setObject:forKey:"), class("NSNumber").Send(sel("numberWithInt:"), int32(maxPixels)), nsString(thumbnailMaxPixelSizeKey))
		options.Send(sel("setObject:forKey:"), class("NSNumber").Send(sel("numberWithBool:"), true), nsString(thumbnailFromImageAlwaysKey))
		options.Send(sel("setObject:forKey:"), class("NSNumber").Send(sel("numberWithBool:"), true), nsString(thumbnailTransformKey))
		image := imageIO.thumbnail(source, 0, options)
		if image == 0 {
			return
		}
		defer imageIO.release(image)
		rep := class("NSBitmapImageRep").Send(sel("alloc")).Send(sel("initWithCGImage:"), image).Send(sel("autorelease"))
		encoded := rep.Send(sel("representationUsingType:properties:"), uint(bitmapFileTypePNG), class("NSDictionary").Send(sel("dictionary")))
		if encoded != 0 {
			png = goBytes(encoded)
		}
	})
	return png
}
