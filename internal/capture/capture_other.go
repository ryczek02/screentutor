//go:build !darwin && !windows && !linux

package capture

import "errors"

func take(Mode) ([]byte, error) {
	return nil, errors.New("screenshots are not supported on this platform")
}
