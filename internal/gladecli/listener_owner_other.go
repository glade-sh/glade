//go:build !darwin && !linux && !windows

package gladecli

import (
	"errors"
	"os"
)

func privateListenerDirectory(create bool) (string, error) {
	if !create {
		return "", os.ErrNotExist
	}
	return "", errors.New("owner-only listener credentials are unavailable on this platform")
}

func listenerReadDirectories() ([]string, error) {
	dir, err := privateListenerDirectory(false)
	if err != nil {
		return nil, err
	}
	return []string{dir}, nil
}
