package capture

// macOS uses the built-in screencapture tool. The terminal (or the app that
// starts screentutor) needs the Screen Recording permission.
func take(m Mode) ([]byte, error) {
	path, cleanup, err := tempFile()
	if err != nil {
		return nil, err
	}
	defer cleanup()
	if m == Window {
		// -i interactive, -W start in window mode (click a window),
		// -o no shadow, -x no sound.
		return runTool(path, "screencapture", "-x", "-o", "-i", "-W", path)
	}
	// -m main monitor only.
	return runTool(path, "screencapture", "-x", "-m", path)
}
