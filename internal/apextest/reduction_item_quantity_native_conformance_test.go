package apextest

import (
	"os"
	"testing"
)

func TestReductionItemQuantityNativeConformance(t *testing.T) {
	scratchDefinition, err := os.ReadFile("testdata/conformance/nulls_order_reduction_item_lookup/scratch-def.json")
	if err != nil {
		t.Fatal(err)
	}
	runStandardObjectValidationNativeConformance(t, "reduction-item-quantity",
		nativeBoundaryMetadata{scratchDefinition: string(scratchDefinition)})
}
