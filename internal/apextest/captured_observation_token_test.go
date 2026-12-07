package apextest

import (
	"fmt"
	"strings"
	"testing"
)

func capturedObservationToken(envelope string) (string, error) {
	_, encoded, found := strings.Cut(envelope, "OBSERVED|")
	if !found {
		return "", fmt.Errorf("missing observation transport: %q", envelope)
	}
	fields := strings.Fields(encoded)
	if len(fields) == 0 {
		return "", fmt.Errorf("missing observation payload: %q", envelope)
	}
	return fields[0], nil
}

func TestCapturedObservationToken(t *testing.T) {
	for _, tt := range []struct {
		name     string
		envelope string
		want     string
	}{
		{name: "missing marker", envelope: "no observation"},
		{name: "marker only", envelope: "Assertion Failed: OBSERVED|"},
		{name: "whitespace only", envelope: "DEBUG|OBSERVED| 	 "},
		{name: "payload", envelope: "DEBUG|OBSERVED|e30= trailing text", want: "e30="},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := capturedObservationToken(tt.envelope)
			if got != tt.want || (err == nil) != (tt.want != "") {
				t.Fatalf("token = %q, error = %v, want %q", got, err, tt.want)
			}
		})
	}
}
