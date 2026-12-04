package capture

import (
	"errors"
	"os"
	"os/exec"
)

// tool is one external screenshot program and how to call it.
type tool struct {
	name    string
	full    func(path string) []string
	window  func(path string) []string // nil if the tool cannot pick a window
	wayland bool
}

// Linux has no single screenshot API that works everywhere, so screentutor
// tries common tools in order. Wayland sessions need grim (+ slurp) or
// gnome-screenshot; X11 sessions can use ImageMagick's import, scrot or maim.
var tools = []tool{
	{name: "grim", wayland: true,
		full:   func(p string) []string { return []string{p} },
		window: nil},
	{name: "gnome-screenshot",
		full:   func(p string) []string { return []string{"-f", p} },
		window: func(p string) []string { return []string{"-w", "-f", p} }},
	{name: "spectacle",
		full:   func(p string) []string { return []string{"-b", "-n", "-f", "-o", p} },
		window: func(p string) []string { return []string{"-b", "-n", "-a", "-o", p} }},
	{name: "maim",
		full:   func(p string) []string { return []string{p} },
		window: func(p string) []string { return []string{"-s", p} }},
	{name: "scrot",
		full:   func(p string) []string { return []string{"-o", p} },
		window: func(p string) []string { return []string{"-o", "-s", p} }},
	{name: "import",
		full:   func(p string) []string { return []string{"-window", "root", p} },
		window: func(p string) []string { return []string{p} }},
}

func take(m Mode) ([]byte, error) {
	path, cleanup, err := tempFile()
	if err != nil {
		return nil, err
	}
	defer cleanup()
	wayland := os.Getenv("WAYLAND_DISPLAY") != ""
	for _, t := range tools {
		if t.wayland && !wayland {
			continue
		}
		if _, err := exec.LookPath(t.name); err != nil {
			continue
		}
		args := t.full
		if m == Window {
			if t.window == nil {
				continue
			}
			args = t.window
		}
		return runTool(path, t.name, args(path)...)
	}
	return nil, errors.New("no screenshot tool found: install gnome-screenshot, grim, maim, scrot or imagemagick")
}
