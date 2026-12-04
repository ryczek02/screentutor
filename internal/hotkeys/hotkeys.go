// Package hotkeys registers the two global shortcuts:
// Cmd+[ (Ctrl+[ on Windows/Linux) for a full-screen capture and
// Cmd+] (Ctrl+]) to capture one window.
package hotkeys

import (
	"fmt"

	"golang.design/x/hotkey"
)

// Binding ties a shortcut to an action name.
type Binding struct {
	Name  string // "full" or "window"
	Label string // human-readable shortcut, e.g. "Cmd+["
	Mods  []hotkey.Modifier
	Key   hotkey.Key
}

// Default returns the platform's shortcuts.
func Default() []Binding {
	return []Binding{
		{Name: "full", Label: modLabel + "+[", Mods: []hotkey.Modifier{primaryMod}, Key: keyLeftBracket},
		{Name: "window", Label: modLabel + "+]", Mods: []hotkey.Modifier{primaryMod}, Key: keyRightBracket},
	}
}

// Listen registers every binding and calls fire(name) on each key press.
// It blocks until stop is closed. On macOS it must run inside
// mainthread.Init (see main.go).
func Listen(bindings []Binding, fire func(name string), stop <-chan struct{}) error {
	var registered []*hotkey.Hotkey
	defer func() {
		for _, hk := range registered {
			_ = hk.Unregister()
		}
	}()
	type press struct{ name string }
	presses := make(chan press, 8)
	for _, b := range bindings {
		hk := hotkey.New(b.Mods, b.Key)
		if err := hk.Register(); err != nil {
			return fmt.Errorf("register %s: %w%s", b.Label, err, permissionHint)
		}
		registered = append(registered, hk)
		go func(name string, hk *hotkey.Hotkey) {
			for range hk.Keydown() {
				presses <- press{name}
			}
		}(b.Name, hk)
	}
	for {
		select {
		case <-stop:
			return nil
		case p := <-presses:
			fire(p.name)
		}
	}
}
