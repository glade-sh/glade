//go:build !linux && !darwin && !windows

package main

import "errors"

func limitWorkerMemory() error {
	return errors.New("unsupported DataWeave worker memory limit")
}
