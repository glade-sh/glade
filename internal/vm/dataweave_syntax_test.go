package vm

import (
	"errors"
	"testing"

	"github.com/glade-sh/glade/internal/dataweave"
)

func TestDataWeaveUnsupportedSyntaxReachesApex(t *testing.T) {
	const detail = "DataWeave namespace selectors are unsupported"
	err := dataWeaveExecutionError(&dataweave.HostError{Kind: "unsupported-feature", Detail: detail})
	var runtime *RuntimeError
	if !errors.As(err, &runtime) || runtime.Type != "UnsupportedFeature" || runtime.Message != detail {
		t.Fatalf("expected UnsupportedFeature with engine detail, got %v", err)
	}
}
