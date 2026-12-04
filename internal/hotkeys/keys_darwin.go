package hotkeys

import "golang.design/x/hotkey"

// macOS virtual key codes (kVK_ANSI_LeftBracket / RightBracket). They are
// physical key positions, so they work with any keyboard layout.
const (
	keyLeftBracket  hotkey.Key = 0x21
	keyRightBracket hotkey.Key = 0x1E
	primaryMod                 = hotkey.ModCmd
	modLabel                   = "Cmd"
	permissionHint             = " (allow your terminal in System Settings > Privacy & Security > Accessibility)"
)
