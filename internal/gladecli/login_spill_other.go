//go:build !windows

package gladecli

import "os"

func openLoginSpill() (*os.File, error) {
	f, _, err := openPrivateHelperFile(false, os.Remove)
	return f, err
}

func openHelperFilePair() (*os.File, *os.File, error) {
	return openPrivateHelperFile(true, os.Remove)
}

func openPrivateHelperFile(pair bool, unlink func(string) error) (*os.File, *os.File, error) {
	first, err := os.CreateTemp("", "glade-login-*")
	if err != nil {
		return nil, nil, err
	}
	var second *os.File
	if pair {
		second, err = os.OpenFile(first.Name(), os.O_RDWR, 0)
	}
	if err == nil {
		err = unlink(first.Name())
	}
	if err != nil {
		first.Close()
		if second != nil {
			second.Close()
		}
		os.Remove(first.Name())
		return nil, nil, err
	}
	return first, second, nil
}
