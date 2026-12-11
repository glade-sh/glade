package dataweave

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// EngineVersion identifies the native engine generation understood by this host.
const EngineVersion = "go-2"

// ReleaseURL and ReleaseSHA256 are set together by the platform release build.
// The verified base executable authorizes the exact optional helper bytes.
var ReleaseURL, ReleaseSHA256 string

func ExecutableName() string {
	if runtime.GOOS == "windows" {
		return "glade-dataweave.exe"
	}
	return "glade-dataweave"
}

// ExecutableSHA256 hashes a native helper with a bounded read.
func ExecutableSHA256(path string) (string, error) {
	if !filepath.IsAbs(path) {
		return "", errors.New("DataWeave executable path must be absolute")
	}
	info, err := os.Lstat(path)
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() || info.Size() == 0 || info.Size() > 64<<20 ||
		(runtime.GOOS != "windows" && info.Mode().Perm()&0o111 == 0) {
		return "", errors.New("invalid DataWeave executable file")
	}
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()
	opened, err := file.Stat()
	if err != nil {
		return "", err
	}
	if !os.SameFile(info, opened) {
		return "", errors.New("DataWeave executable was replaced during verification")
	}
	hash := sha256.New()
	read, err := io.Copy(hash, io.LimitReader(file, opened.Size()+1))
	if err != nil {
		return "", err
	}
	if read != opened.Size() {
		return "", errors.New("DataWeave executable changed during verification")
	}
	return hex.EncodeToString(hash.Sum(nil)), nil
}

func VerifyExecutable(path, expectedSHA string) error {
	if len(expectedSHA) != sha256.Size*2 {
		return errors.New("invalid DataWeave executable checksum")
	}
	actual, err := ExecutableSHA256(path)
	if err != nil {
		return err
	}
	if !strings.EqualFold(actual, expectedSHA) {
		return errors.New("DataWeave executable checksum mismatch")
	}
	return nil
}
