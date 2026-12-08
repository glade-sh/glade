package gladecli

import (
	"path/filepath"
	"testing"
)

func TestNeighborOverrideRoutePositionsNativeConformance(t *testing.T) {
	testNeighborOverrides(t, filepath.Join(overrideVisibilityEvidence, "neighbor-g2-30"), 30, map[string]string{
		"30_anonymous": "30-anonymous.apex", "30_override": "30-override.cls",
	})
}
