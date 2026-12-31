package cliui

import (
	"errors"
	"testing"
)

func TestVirtualTerminal(t *testing.T) {
	refused := errors.New("refused")
	for _, tc := range []struct {
		name           string
		mode           uint32
		getErr, setErr error
		set            uint32
		want           bool
	}{
		{name: "already on", mode: 7, want: true},
		{name: "turned on", mode: 3, set: 7, want: true},
		{name: "old console", mode: 3, setErr: refused, set: 7},
		{name: "not a console", getErr: refused},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var set uint32
			got := virtualTerminal(func() (uint32, error) { return tc.mode, tc.getErr }, func(mode uint32) error {
				set = mode
				return tc.setErr
			})
			if got != tc.want || set != tc.set {
				t.Fatalf("virtualTerminal = %t, set %d; want %t, %d", got, set, tc.want, tc.set)
			}
		})
	}
}
