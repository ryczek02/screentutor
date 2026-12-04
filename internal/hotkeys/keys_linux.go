package hotkeys

import "golang.design/x/hotkey"

// X11 keysyms XK_bracketleft and XK_bracketright. Global hotkeys need an
// X11 session (XWayland apps do not receive them under pure Wayland).
const (
	keyLeftBracket  hotkey.Key = 0x5b
	keyRightBracket hotkey.Key = 0x5d
	primaryMod                 = hotkey.ModCtrl
	modLabel                   = "Ctrl"
	permissionHint             = " (global shortcuts need an X11 session and DISPLAY set)"
)
