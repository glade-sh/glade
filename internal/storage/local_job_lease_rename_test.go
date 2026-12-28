package storage

import (
	"errors"
	"os"
	"testing"
)

// Windows answers "access denied" while a reader holds the lease file.
func TestReplaceJobLeaseWaitsForReader(t *testing.T) {
	denied := &os.LinkError{Op: "rename", Err: os.ErrPermission}
	other := errors.New("disk gone")
	for name, tc := range map[string]struct {
		failures int
		err      error
		want     error
		calls    int
	}{
		"free":   {0, denied, nil, 1},
		"reader": {3, denied, nil, 4},
		"held":   {1000, denied, os.ErrPermission, 11},
		"other":  {1000, other, other, 1},
	} {
		calls := 0
		err := replaceJobLease("a", "b", func(string, string) error {
			calls++
			if calls <= tc.failures {
				return tc.err
			}
			return nil
		})
		if !errors.Is(err, tc.want) || calls != tc.calls {
			t.Errorf("%s: %d calls, %v", name, calls, err)
		}
	}
}
