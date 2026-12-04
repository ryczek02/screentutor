package hotkeys

import "golang.design/x/hotkey"

// Windows virtual key codes VK_OEM_4 ([) and VK_OEM_6 (]).
const (
	keyLeftBracket  hotkey.Key = 0xDB
	keyRightBracket hotkey.Key = 0xDD
	primaryMod                 = hotkey.ModCtrl
	modLabel                   = "Ctrl"
	permissionHint             = " (another program may already use this shortcut)"
)
