package capture

import (
	"errors"
	"image"
	"syscall"
	"unsafe"

	"github.com/kbinani/screenshot"
)

var (
	user32                  = syscall.NewLazyDLL("user32.dll")
	procGetForegroundWindow = user32.NewProc("GetForegroundWindow")
	procGetWindowRect       = user32.NewProc("GetWindowRect")
	procSetProcessDPIAware  = user32.NewProc("SetProcessDPIAware")
)

func init() {
	// Without this, window rectangles are scaled on high-DPI screens and
	// do not match the captured pixels.
	_, _, _ = procSetProcessDPIAware.Call()
}

type rect struct{ Left, Top, Right, Bottom int32 }

func take(m Mode) ([]byte, error) {
	if m == Window {
		r, err := foregroundRect()
		if err != nil {
			return nil, err
		}
		img, err := screenshot.CaptureRect(r)
		if err != nil {
			return nil, err
		}
		return encodePNG(img)
	}
	if screenshot.NumActiveDisplays() == 0 {
		return nil, errors.New("no active display")
	}
	img, err := screenshot.CaptureDisplay(0)
	if err != nil {
		return nil, err
	}
	return encodePNG(img)
}

func foregroundRect() (image.Rectangle, error) {
	hwnd, _, _ := procGetForegroundWindow.Call()
	if hwnd == 0 {
		return image.Rectangle{}, errors.New("no window has focus")
	}
	var r rect
	ok, _, err := procGetWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&r)))
	if ok == 0 {
		return image.Rectangle{}, err
	}
	out := image.Rect(int(r.Left), int(r.Top), int(r.Right), int(r.Bottom))
	if out.Empty() {
		return image.Rectangle{}, errors.New("focused window has no size")
	}
	return out, nil
}
