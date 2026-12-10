//go:build !windows

package gladecli

import (
	"errors"
	"os"
	"testing"
)

func TestLoginSpillUnlinkFailureLeavesNoTranscript(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("TMPDIR", dir)
	for _, pair := range []bool{false, true} {
		refused := errors.New("unlink refused")
		a, b, err := openPrivateHelperFile(pair, func(name string) error {
			data, err := os.ReadFile(name)
			if err != nil || len(data) != 0 {
				t.Fatal("named spill already contains helper output")
			}
			return refused
		})
		if !errors.Is(err, refused) || a != nil || b != nil {
			t.Fatal("a writable spill escaped after unlink failed")
		}
		if entries, err := os.ReadDir(dir); err != nil || len(entries) != 0 {
			t.Fatal("failed spill left a named transcript")
		}
	}
}
