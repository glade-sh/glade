package apextest

import "testing"

func TestProductCampaignItemParentValidationNativeConformance(t *testing.T) {
	replayTier2LookupCapture(t, "nulls_order_product_diagnostics_lookup", "product-campaign-item-parent-validation", "force-app/main/default/classes", "NullCore67")
}
