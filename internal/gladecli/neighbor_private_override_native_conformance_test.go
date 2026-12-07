package gladecli

import "testing"

func TestNeighborPrivateOverrideNativeConformance(t *testing.T) {
	testNeighborOverrides(t, "../sema/testdata/private_superclass_neighbors/neighbor-g2-37", 37, map[string]string{
		"37_private": "37-private.apex", "37_private_virtual": "37-private-virtual.apex",
	})
}
