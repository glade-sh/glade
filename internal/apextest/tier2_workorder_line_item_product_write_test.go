package apextest

import "testing"

func TestWorkOrderLineItemProductWriteNativeConformance(t *testing.T) {
	runTier2DMLNativeConformance(t, "nulls_order_remaining_lookup", "workorder-line-item-product-write",
		"force-app/main/default/classes", 19, "Product2Id", "ProductServiceCampaignItemId", "ServiceReportTemplateId")
}
