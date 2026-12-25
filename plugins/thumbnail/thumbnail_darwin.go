//go:build darwin && !ios

package thumbnail

import (
	"context"
	"errors"
	"fmt"
	"image"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"structs"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

// cgSize is CGSize and cgRect CGRect, which are passed by value.
type cgSize struct {
	_    structs.HostLayout
	W, H float64
}

type cgRect struct {
	_          structs.HostLayout
	X, Y, W, H float64
}

// What Quick Look calls them.
const (
	wantThumbnail   = 1 << 2 // QLThumbnailGenerationRequestRepresentationTypeThumbnail
	isThumbnail     = 2      // QLThumbnailRepresentationTypeThumbnail
	errorDomain     = "QLThumbnailErrorDomain"
	errorCancelled  = 5 // QLThumbnailErrorRequestCancelled
	premultipliedBE = 1 | 4<<12
	cropBox         = 1 // kCGPDFCropBox
	srgb            = "kCGColorSpaceSRGB"
	stringUTF8      = 4
)

// lib holds the system's functions, once resolved.
var lib struct {
	once sync.Once
	err  error

	poolPush, poolPop uintptr

	release     func(object uintptr)
	number      func(number uintptr, kind int, value unsafe.Pointer) bool
	value       func(dictionary, key uintptr) uintptr
	namedSpace  func(name uintptr) uintptr
	bitmap      func(data unsafe.Pointer, width, height, bits, stride, space uintptr, info uint32) uintptr
	draw        func(context uintptr, r cgRect, img uintptr)
	imageWidth  func(img uintptr) uintptr
	imageHeight func(img uintptr) uintptr

	source     func(url, options uintptr) uintptr
	primary    func(source uintptr) uintptr
	properties func(source, index, options uintptr) uintptr

	document func(url uintptr) uintptr
	page     func(document, number uintptr) uintptr
	box      func(page uintptr, box int32) cgRect
	rotation func(page uintptr) int32
	unlocked func(document uintptr) bool

	sRGB, width, height, orientation uintptr
}

var errAbsent = errors.New("thumbnail: Quick Look is not available")

func load() error {
	lib.once.Do(func() {
		lib.err = errAbsent
		open := func(path string) uintptr {
			h, err := purego.Dlopen(path, purego.RTLD_NOW|purego.RTLD_GLOBAL)
			if err != nil {
				return 0
			}
			return h
		}
		const frameworks = "/System/Library/Frameworks/"
		cf := open(frameworks + "CoreFoundation.framework/CoreFoundation")
		cg := open(frameworks + "CoreGraphics.framework/CoreGraphics")
		io := open(frameworks + "ImageIO.framework/ImageIO")
		fn := open(frameworks + "Foundation.framework/Foundation")
		ql := open(frameworks + "QuickLookThumbnailing.framework/QuickLookThumbnailing")
		libobjc := open("/usr/lib/libobjc.A.dylib")
		if cf == 0 || cg == 0 || io == 0 || fn == 0 || ql == 0 || libobjc == 0 {
			return
		}
		var err error
		if lib.poolPush, err = purego.Dlsym(libobjc, "objc_autoreleasePoolPush"); err != nil {
			return
		}
		if lib.poolPop, err = purego.Dlsym(libobjc, "objc_autoreleasePoolPop"); err != nil {
			return
		}
		purego.RegisterLibFunc(&lib.release, cf, "CFRelease")
		purego.RegisterLibFunc(&lib.number, cf, "CFNumberGetValue")
		purego.RegisterLibFunc(&lib.value, cf, "CFDictionaryGetValue")
		purego.RegisterLibFunc(&lib.namedSpace, cg, "CGColorSpaceCreateWithName")
		purego.RegisterLibFunc(&lib.bitmap, cg, "CGBitmapContextCreate")
		purego.RegisterLibFunc(&lib.draw, cg, "CGContextDrawImage")
		purego.RegisterLibFunc(&lib.imageWidth, cg, "CGImageGetWidth")
		purego.RegisterLibFunc(&lib.imageHeight, cg, "CGImageGetHeight")
		purego.RegisterLibFunc(&lib.source, io, "CGImageSourceCreateWithURL")
		purego.RegisterLibFunc(&lib.primary, io, "CGImageSourceGetPrimaryImageIndex")
		purego.RegisterLibFunc(&lib.properties, io, "CGImageSourceCopyPropertiesAtIndex")
		purego.RegisterLibFunc(&lib.document, cg, "CGPDFDocumentCreateWithURL")
		purego.RegisterLibFunc(&lib.page, cg, "CGPDFDocumentGetPage")
		purego.RegisterLibFunc(&lib.box, cg, "CGPDFPageGetBoxRect")
		purego.RegisterLibFunc(&lib.rotation, cg, "CGPDFPageGetRotationAngle")
		purego.RegisterLibFunc(&lib.unlocked, cg, "CGPDFDocumentIsUnlocked")
		for p, at := range map[*uintptr]struct {
			lib  uintptr
			name string
		}{
			&lib.sRGB: {cg, srgb}, &lib.width: {io, "kCGImagePropertyPixelWidth"},
			&lib.height: {io, "kCGImagePropertyPixelHeight"}, &lib.orientation: {io, "kCGImagePropertyOrientation"},
		} {
			v, err := purego.Dlsym(at.lib, at.name)
			if err != nil {
				return
			}
			*p = **(**uintptr)(unsafe.Pointer(&v))
		}
		if objc.GetClass("QLThumbnailGenerator") == 0 {
			return
		}
		lib.err = nil
	})
	return lib.err
}

func class(name string) objc.ID { return objc.ID(objc.GetClass(name)) }

func send(o objc.ID, selector string, args ...any) objc.ID {
	return objc.Send[objc.ID](o, objc.RegisterName(selector), args...)
}

// inPool runs fn in an autorelease pool of a locked thread: a pool belongs
// to its thread.
func inPool(fn func()) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	pool, _, _ := purego.SyscallN(lib.poolPush)
	defer purego.SyscallN(lib.poolPop, pool)
	fn()
}

// fileURL is the file's NSURL, inside a pool.
func fileURL(path string) objc.ID {
	b := []byte(path)
	str := send(send(class("NSString"), "alloc"), "initWithBytes:length:encoding:", unsafe.Pointer(unsafe.SliceData(b)), uintptr(len(b)), uintptr(stringUTF8))
	runtime.KeepAlive(b)
	if str == 0 {
		return 0 // a name that is not UTF-8
	}
	defer send(str, "release")
	return send(class("NSURL"), "fileURLWithPath:", str)
}

// made is what Quick Look answered.
type made struct {
	img *image.RGBA
	err error
}

func generate(ctx context.Context, r Request) (*image.RGBA, error) {
	// Quick Look says of a file that is not there only that it failed.
	f, err := os.Open(r.Path)
	if err != nil {
		return nil, err
	}
	f.Close()
	// It makes the picture of a link's own icon, not of the file's.
	if r.Path, err = filepath.EvalSymlinks(r.Path); err != nil {
		return nil, err
	}
	if err := load(); err != nil {
		return nil, err
	}
	done := make(chan made, 1)
	var generator, request objc.ID
	inPool(func() {
		url := fileURL(r.Path)
		if url == 0 {
			done <- made{err: ErrNone}
			return
		}
		generator = send(class("QLThumbnailGenerator"), "sharedGenerator")
		// Thumbnails alone: asked for icons too, it answers with one for a
		// file it has no thumbnail of.
		request = send(send(class("QLThumbnailGenerationRequest"), "alloc"), "initWithFileAtURL:size:scale:representationTypes:",
			url, cgSize{W: float64(r.Width), H: float64(r.Height)}, float64(r.Scale), uint(wantThumbnail))
		// The handler runs once, on a queue of Quick Look's.
		answer := objc.NewBlock(func(_ objc.Block, thumb, failure objc.ID) { done <- answered(thumb, failure) })
		send(generator, "generateBestRepresentationForRequest:completionHandler:", request, answer)
		answer.Release() // Quick Look keeps its own
	})
	if request != 0 {
		defer send(request, "release")
	}
	select {
	case got := <-done:
		return got.img, got.err
	case <-ctx.Done():
		send(generator, "cancelRequest:", request)
		return nil, ctx.Err()
	}
}

// answered reads what the completion handler was given.
func answered(thumb, failure objc.ID) made {
	if thumb == 0 {
		why := send(failure, "localizedDescription")
		if failure == 0 || text(send(failure, "domain")) == errorDomain && objc.Send[int](failure, objc.RegisterName("code")) != errorCancelled {
			return made{err: ErrNone}
		}
		return made{err: fmt.Errorf("thumbnail: %s", text(why))}
	}
	if objc.Send[int](thumb, objc.RegisterName("type")) != isThumbnail {
		return made{err: ErrNone}
	}
	img := uintptr(send(thumb, "CGImage"))
	if img == 0 {
		return made{err: ErrNone}
	}
	out, ok := pixels(img)
	if !ok {
		return made{err: ErrNone}
	}
	return made{img: out}
}

// pixels copies a CGImage out, in sRGB.
func pixels(img uintptr) (*image.RGBA, bool) {
	w, h := lib.imageWidth(img), lib.imageHeight(img)
	if w == 0 || h == 0 {
		return nil, false
	}
	out := image.NewRGBA(image.Rect(0, 0, int(w), int(h)))
	space := lib.namedSpace(lib.sRGB)
	ctx := lib.bitmap(unsafe.Pointer(&out.Pix[0]), w, h, 8, w*4, space, premultipliedBE)
	lib.release(space)
	if ctx == 0 {
		return nil, false
	}
	lib.draw(ctx, cgRect{W: float64(w), H: float64(h)}, img)
	lib.release(ctx)
	runtime.KeepAlive(out)
	return out, true
}

func text(str objc.ID) string {
	if str == 0 {
		return ""
	}
	p := objc.Send[*byte](str, objc.RegisterName("UTF8String"))
	if p == nil {
		return ""
	}
	return strings.Clone(unsafe.String(p, int(objc.Send[uint](str, objc.RegisterName("lengthOfBytesUsingEncoding:"), uint(stringUTF8)))))
}

func measure(path string) (width, height float64, ok bool) {
	if load() != nil {
		return 0, 0, false
	}
	inPool(func() {
		url := uintptr(fileURL(path))
		if url == 0 {
			return
		}
		if strings.EqualFold(filepath.Ext(path), ".pdf") {
			width, height, ok = firstPage(url)
			return
		}
		width, height, ok = head(url)
	})
	return width, height, ok
}

// head reads the size of a picture from its head, the way up it shows.
func head(url uintptr) (width, height float64, ok bool) {
	src := lib.source(url, 0)
	if src == 0 {
		return 0, 0, false
	}
	defer lib.release(src)
	props := lib.properties(src, lib.primary(src), 0)
	if props == 0 {
		return 0, 0, false
	}
	defer lib.release(props)
	read := func(key uintptr) (v float64) {
		const float64Type = 13 // kCFNumberDoubleType
		if n := lib.value(props, key); n != 0 {
			lib.number(n, float64Type, unsafe.Pointer(&v))
		}
		return v
	}
	width, height = read(lib.width), read(lib.height)
	if read(lib.orientation) >= 5 { // the camera was held on its side
		width, height = height, width
	}
	return width, height, width > 0 && height > 0
}

// firstPage is the size of the first page of a PDF.
func firstPage(url uintptr) (width, height float64, ok bool) {
	doc := lib.document(url)
	if doc == 0 {
		return 0, 0, false
	}
	defer lib.release(doc)
	if !lib.unlocked(doc) {
		return 0, 0, false
	}
	page := lib.page(doc, 1)
	if page == 0 {
		return 0, 0, false
	}
	b := lib.box(page, cropBox)
	width, height = b.W, b.H
	if lib.rotation(page)%180 != 0 {
		width, height = height, width
	}
	return width, height, width > 0 && height > 0
}
