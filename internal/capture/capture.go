// Package capture takes screenshots on macOS, Windows and Linux.
package capture

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
)

// Mode says what to capture.
type Mode string

const (
	// Full captures the whole main screen.
	Full Mode = "full"
	// Window captures one window: on macOS and Linux you click the window,
	// on Windows it is the window that has focus.
	Window Mode = "window"
)

// ErrCancelled means the user aborted an interactive selection.
var ErrCancelled = errors.New("capture cancelled")

// Take returns a PNG screenshot.
func Take(m Mode) ([]byte, error) {
	switch m {
	case Full, Window:
		return take(m)
	default:
		return nil, fmt.Errorf("unknown capture mode %q", m)
	}
}

// encodePNG encodes an image as PNG.
func encodePNG(img image.Image) ([]byte, error) {
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// tempFile returns a path for a tool that writes its screenshot to disk,
// and a cleanup function.
func tempFile() (string, func(), error) {
	dir, err := os.MkdirTemp("", "screentutor-")
	if err != nil {
		return "", nil, err
	}
	return filepath.Join(dir, "shot.png"), func() { os.RemoveAll(dir) }, nil
}

// runTool runs a command that writes a PNG to path and returns its bytes.
// A missing or empty file after a successful run counts as a cancelled
// selection (for example, Esc pressed during an interactive capture).
func runTool(path string, name string, args ...string) ([]byte, error) {
	out, err := exec.Command(name, args...).CombinedOutput()
	if err != nil {
		if b, rerr := os.ReadFile(path); rerr == nil && len(b) > 0 {
			return b, nil
		}
		if len(bytes.TrimSpace(out)) == 0 {
			// Interactive tools exit non-zero without output on Esc.
			return nil, ErrCancelled
		}
		return nil, fmt.Errorf("%s: %v: %s", name, err, bytes.TrimSpace(out))
	}
	b, err := os.ReadFile(path)
	if err != nil || len(b) == 0 {
		return nil, ErrCancelled
	}
	return b, nil
}
