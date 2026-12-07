package apextest

import "testing"

func TestL1CatalogNativeConformance(t *testing.T) {
	runL1CommerceCases(t, "l1_catalog", nil)
}
