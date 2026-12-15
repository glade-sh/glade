package apextest

import "testing"

func TestSavedLookupMapOrderAfterThrowNative(t *testing.T) {
	checkCapturedApexObservations(t, "testdata/conformance/lookup_exception_map_order")
}

func TestSavedLookupInsertNative(t *testing.T) {
	testHistoricalLookupTraces(t, "lookup-insert.tsv", []string{
		"Account_ParentId",
		"AssetAttribute_AttributePicklistValueId",
		"AssetWarranty_Pricebook2Id",
		"Asset_AccountId",
		"AssignedResource_ServiceCrewId",
		"Contact_AccountId",
		"ContentDistribution_RelatedRecordId",
		"OpportunityLineItem_Product2Id",
		"OrderItem_Product2Id",
		"Order_AccountId",
		"Order_OriginalOrderId",
		"Partner_AccountFromId",
		"Partner_OpportunityId",
		"PermissionSet_LicenseId",
		"ProductServiceCampaignItem_AssetId",
		"ProductServiceCampaignItem_Product2Id",
		"ProductWarrantyTerm_CoveredProductId",
		"ReturnOrderLineItem_AssetId",
		"ReturnOrderLineItem_Product2Id",
		"SerializedProduct_AssetId",
		"ServiceAppointment_ContactId",
		"ServiceAppointment_ParentRecordId",
		"ServiceResource_AccountId",
		"ServiceResource_RelatedRecordId",
		"ServiceResource_SchedulingConstraintId",
		"ServiceResource_ServiceCrewId",
		"ServiceTerritoryMember_TravelModeId",
		"UserRole_PortalAccountId",
		"WorkOrderLineItem_Product2Id",
	})
}

func TestSavedPricebookEntryLookupNative(t *testing.T) {
	testHistoricalLookupTraces(t, "pricebook-lookup.tsv", []string{"OpportunityLineItem_PricebookEntryId"})
}
