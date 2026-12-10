package apextest

import "testing"

func TestProductItemInventoryLocationNativeConformance(t *testing.T) {
	runTier2DMLNativeConformance(t, "nulls_order_product_diagnostics_lookup", "productitem-inventory-location",
		"force-app/main/default/classes", 57, "ProductItemId", "SourceProductItemId")
}

func TestProductItemInventoryLocationEligibility(t *testing.T) {
	// The retained ProductTransfer probes differ in whether their setup creates
	// an inventory Location for the ProductItem parent.
	cases := []struct {
		name   string
		family string
		want   map[string]any
	}{
		{
			name:   "inventory",
			family: "nulls_order_product_setup_lookup",
			want:   map[string]any{"parentMode": "created", "skip": nil},
		},
		{
			name:   "non-inventory",
			family: "nulls_order_product_diagnostics_lookup",
			want: map[string]any{
				"parentFailure": "ProductItem: System.DmlException: Insert failed. First exception on row 0; first error: INVALID_FIELD, Product Item Location must be an inventory location.: [LocationId]",
				"skip":          "no two parents",
			},
		},
	}
	for _, api := range []string{"62.0", "67.0"} {
		for _, tc := range cases {
			t.Run(api+"/"+tc.name, func(t *testing.T) {
				sourceDir := "testdata/conformance/" + tc.family + "/force-app/main/default/classes"
				problem := runTier2DMLProbe(t, sourceDir, api, "NullProbe67_00", "m08")
				if problem == nil || problem.Type != "System.AssertException" {
					t.Fatalf("missing observation: %+v", problem)
				}
				capture := tier2DMLCapture(t, problem.Message)
				observation, ok := capture["SourceProductItemId"].(map[string]any)
				if !ok {
					t.Fatalf("missing ProductItem observation: %v", capture)
				}
				for field, want := range tc.want {
					if got := observation[field]; got != want {
						t.Errorf("%s = %v, want %v", field, got, want)
					}
				}
			})
		}
	}
}
