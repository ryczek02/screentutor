package capture

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestUnknownMode(t *testing.T) {
	if _, err := Take("nope"); err == nil {
		t.Fatal("expected an error")
	}
}

func TestEncodePNG(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 3, 2))
	img.Set(1, 1, color.RGBA{255, 0, 0, 255})
	b, err := encodePNG(img)
	if err != nil {
		t.Fatal(err)
	}
	back, err := png.Decode(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	if back.Bounds().Dx() != 3 || back.Bounds().Dy() != 2 {
		t.Fatalf("bounds %v", back.Bounds())
	}
}

func TestRunToolCancelled(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("uses a POSIX shell")
	}
	path := filepath.Join(t.TempDir(), "shot.png")
	// The tool succeeds but writes nothing, like Esc in screencapture -i.
	if _, err := runTool(path, "sh", "-c", "true"); err != ErrCancelled {
		t.Fatalf("err = %v, want ErrCancelled", err)
	}
}

func TestRunToolReadsFile(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("uses a POSIX shell")
	}
	path := filepath.Join(t.TempDir(), "shot.png")
	b, err := runTool(path, "sh", "-c", "printf png > \"$0\"", path)
	if err != nil || string(b) != "png" {
		t.Fatalf("b=%q err=%v", b, err)
	}
}

func TestRunToolFailure(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("uses a POSIX shell")
	}
	path := filepath.Join(t.TempDir(), "shot.png")
	if _, err := runTool(path, "sh", "-c", "echo denied >&2; exit 1"); err == nil || err == ErrCancelled {
		t.Fatalf("err = %v, want a tool error", err)
	}
}

func TestTempFile(t *testing.T) {
	p, cleanup, err := tempFile()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	cleanup()
	if _, err := os.Stat(filepath.Dir(p)); !os.IsNotExist(err) {
		t.Fatal("temp dir not removed")
	}
}

// TestTakeLive takes a real screenshot. It needs a display and, on macOS,
// the Screen Recording permission, so it only runs when asked.
func TestTakeLive(t *testing.T) {
	if os.Getenv("SCREENTUTOR_LIVE") == "" {
		t.Skip("set SCREENTUTOR_LIVE=1 to take a real screenshot")
	}
	b, err := Take(Full)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := png.Decode(bytes.NewReader(b)); err != nil {
		t.Fatalf("not a PNG: %v", err)
	}
}
