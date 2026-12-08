package apextest

import (
	"strings"
	"testing"
)

func TestStandardSelfLookupInsertNeighborNativeConformance(t *testing.T) {
	runDMLEdgesNeighborNativeConformance(t, dmlWriteEdgesFixture+"/neighbor-g5-10", "", func(_ *testing.T, observations []string) string {
		return maskDMLNeighborID(strings.Join(observations, "; "), "500000000000001AAA")
	})
}
