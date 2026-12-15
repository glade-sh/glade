package storage

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"maps"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
)

// Include FinanceTransaction.CurrencyIsoCode and the amount and date fields as stored.
// The MultiCurrency describe includes all four (testdata/whole_org_digest_facets/org.tsv:32-37).
// Only the separately pinned historical comparison omits them.
func marshalSpreadBaseline(t *testing.T, org OrgState) ([]byte, error) {
	t.Helper()
	const field = "ReferenceEntityType"
	finance := org.Objects["FinanceTransaction"]
	if got := finance.Definition.Fields[field]; got.Type != FieldPicklist || len(got.PicklistValues) != 27 {
		t.Fatalf("FinanceTransaction.%s is missing its captured picklist", field)
	}
	const creationMode = "CreationMode"
	if got := finance.Definition.Fields[creationMode]; got.Type != FieldPicklist || FieldFlagValue(got.Createable, true) {
		t.Fatalf("FinanceTransaction.%s is missing its captured read-only picklist", creationMode)
	}
	// The remaining captured facets (TotalAmountWithTax, TransactionDate,
	// EffectiveDate) are checked by TestFinanceTransactionSupplementedDescribeFacets.
	for _, name := range []string{"TotalAmountWithTax", "TransactionDate", "EffectiveDate"} {
		if got := finance.Definition.Fields[name]; FieldFlagValue(got.Nillable, true) || FieldFlagValue(got.Updateable, true) {
			t.Fatalf("FinanceTransaction.%s is missing its captured describe facets", name)
		}
	}
	return json.Marshal(org)
}

// Check the complete digest before returning the separately pinned historical bytes
// from before FinanceTransaction's six fields were included. Keeping both
// comparisons catches changes outside the captured fields during migration.
//
// These whole-org pins include the RecordType.IsPersonType Person Accounts gate
// (15b99dddf829) and the FeedItem.Body filterability fix (c6df64cd9cc4).
// NATIVE RecordType.IsPersonType absent internal/apextest/testdata/conformance/person_account_without_feature/org.tsv:22 anonymous 67.0
// NATIVE FeedItem.Body rejects filtering internal/apextest/testdata/conformance/g2p_runas_query_feed/org.tsv:4 saved Apex 67.0
func marshalHistoricalSpreadBaseline(t *testing.T, org OrgState, completeSHA string) ([]byte, error) {
	t.Helper()
	// Both original digests predate the captured Quantity facets. Check the
	// three changed attributes exactly before comparing every historical byte.
	// NATIVE Quantity internal/apextest/testdata/conformance/g2p_line_prices/org.tsv:4 REST-describe 62.0
	// NATIVE Quantity internal/apextest/testdata/conformance/g2p_line_prices/org.tsv:8 REST-describe 67.0
	item := org.Objects["OpportunityLineItem"]
	quantity := item.Definition.Fields["Quantity"]
	if quantity.Precision != 12 || quantity.Scale != 2 || !quantity.ScaleSpecified {
		t.Fatalf("OpportunityLineItem.Quantity precision=%d scale=%d specified=%t", quantity.Precision, quantity.Scale, quantity.ScaleSpecified)
	}
	org.Objects = maps.Clone(org.Objects)
	item.Definition.Fields = maps.Clone(item.Definition.Fields)
	quantity.Precision, quantity.Scale, quantity.ScaleSpecified = 0, 0, false
	item.Definition.Fields["Quantity"] = quantity
	org.Objects["OpportunityLineItem"] = item

	// The pins also predate the REST facet provenance marker. Check that it is
	// recorded exactly on the installed objects with captured REST field facets,
	// then compare every other byte against the original pins.
	stripRESTFacetProvenance(t, org)

	complete, err := marshalSpreadBaseline(t, org)
	if err != nil {
		return nil, err
	}
	if got := fmt.Sprintf("%x", sha256.Sum256(complete)); got != completeSHA {
		t.Fatalf("whole-org digest %s, want %s", got, completeSHA)
	}

	finance := org.Objects["FinanceTransaction"]
	finance.Definition.Fields = maps.Clone(finance.Definition.Fields)
	for _, name := range []string{"ReferenceEntityType", "CreationMode", "TotalAmountWithTax", "TransactionDate", "EffectiveDate", "CurrencyIsoCode"} {
		delete(finance.Definition.Fields, name)
	}
	org.Objects["FinanceTransaction"] = finance
	return json.Marshal(org)
}

// The source spread digests predate VoiceCall in the spread core, the
// OutboundEngmtContentRsrc catalog capture and the WorkType insert defaults.
// Check those supplements separately. The source digests include the two
// catalog-marked Name.Type Knowledge entries (knowledge_entity_picklists/
// catalog-baseline.tsv) and the captured currency scale for OpportunityLineItem
// UnitPrice and TotalPrice (TestOpportunityLineItemPriceScaleNativeConformance).
func marshalHistoricalSourceSpreadBaseline(t *testing.T, org OrgState, completeSHA string) ([]byte, error) {
	t.Helper()
	org.Objects = maps.Clone(org.Objects)
	delete(org.Objects, "VoiceCall")

	// The outbound_user_child_gate capture reports the new object from API 63.
	// Build its native-backed definition directly under the final shape, and
	// compare the entire source object state, including its empty record set.
	const outbound = "OutboundEngmtContentRsrc"
	outboundState, exists := org.Objects[outbound]
	if !exists || len(outboundState.Records) != 0 {
		t.Fatalf("want %s with an empty record set", outbound)
	}
	catalog := NewOrgState()
	EnsureStandardObject(&catalog, outbound)
	ApplyProjectOrgShape(&catalog, org.Features)
	checkSpreadSupplement(t, outbound, outboundState, catalog.Objects[outbound])
	delete(org.Objects, outbound)

	// The standard_insert_validation/work-type-defaults captures show false
	// and Hours on insert. Keep every other DurationType facet in the digest.
	const checkbox = "ShouldAutoCreateSvcAppt"
	workType := org.Objects["WorkType"]
	workType.Definition.Fields = maps.Clone(workType.Definition.Fields)
	checkSpreadSupplement(t, "WorkType."+checkbox, workType.Definition.Fields[checkbox], Field{
		APIName: checkbox, Label: "Auto-Create Service Appointment",
		Type: FieldBoolean, DisplayType: "BOOLEAN", DefaultValue: "false",
		DefaultedOnCreate: BoolFlag(true), Createable: BoolFlag(true), Updateable: BoolFlag(true),
	})
	delete(workType.Definition.Fields, checkbox)

	duration := workType.Definition.Fields["DurationType"]
	if duration.DefaultValue != "Hours" {
		t.Fatalf("WorkType.DurationType default = %q, want Hours", duration.DefaultValue)
	}
	duration.DefaultValue = ""
	workType.Definition.Fields["DurationType"] = duration
	org.Objects["WorkType"] = workType

	return marshalHistoricalSpreadBaseline(t, org, completeSHA)
}

// stripRESTFacetProvenance removes the REST field facet provenance marker in
// place. org.Objects must already be a clone owned by the caller. Each spread
// object is installed by the standard overlay, so the snapshot must be empty
// (the overlay supplied every field). Generated REST describes replay facets
// only through StandardRESTGeneratedFieldFacets, which this marker gates.
func stripRESTFacetProvenance(t *testing.T, org OrgState) {
	t.Helper()
	facets := loadStandardFeatureDescribes().RESTFieldFacets
	for name, object := range org.Objects {
		value, recorded := object.Definition.Metadata[standardRESTConfiguredFields]
		_, captured := facets[strings.ToLower(name)]
		_, overlaid := object.Definition.Metadata[standardFieldsOverlayMarker]
		if recorded != (captured && overlaid) {
			t.Fatalf("%s REST facet marker recorded=%t, want %t", name, recorded, captured && overlaid)
		}
		if !recorded {
			continue
		}
		if value != "" {
			t.Fatalf("%s REST facet marker = %q, want the empty overlay snapshot", name, value)
		}
		object.Definition.Metadata = maps.Clone(object.Definition.Metadata)
		delete(object.Definition.Metadata, standardRESTConfiguredFields)
		org.Objects[name] = object
	}
}

func checkSpreadSupplement(t *testing.T, name string, got, want any) {
	t.Helper()
	actual, err := json.Marshal(got)
	if err != nil {
		t.Fatal(err)
	}
	expected, err := json.Marshal(want)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(actual, expected) {
		t.Fatalf("%s does not match its expected spread state", name)
	}
}

// Digests that touch standard objects with a native relationship order include
// those orders (relationship_order_standard/org.tsv), and whole-org digests
// include the captured MessagingSession.CampaignId supplement
// (messaging_campaign_presence/facets.tsv), FinanceTransaction fields and
// currency metadata (whole_org_digest_facets/org.tsv). The eager unmarked
// and source restoration digests also include the captured MessagingChannel,
// MessagingEndUser and MessagingSession field facets and the Field Service
// access fields on Profile and PermissionSet. Their evidence is in
// messaging-session-required-fields/org.tsv, messaging_message_type/org.tsv
// and profile_permissions_system_administrator/tier2/fieldservice.tsv.
// The baseline also includes the 153 fields of
// testdata/standard_feature_fields (rows with the "-" group). A plain
// Developer-edition capture (every API 50.0 to 68.0) describes 148 of them, so
// every shape holds those and the per-API gate hides them below their first
// version. The other five (PermissionsViewProductLimits on five objects) are
// Enterprise-only and stay out of the plain Developer shape;
// TestStandardRelationshipOrderIsTheOnlySpreadDifference
// checks the order entries.
func TestStandardSpreadUncapturedShapeSnapshot(t *testing.T) {
	org := sourceSpreadEagerOrg([]string{project.UnspecifiedStandardFieldShape})
	data, err := marshalHistoricalSpreadBaseline(t, org, "7e7efb0fe765b54000eed09a4d74b9a422ec1645b4b5ae41d367687c6b2b8a5d")
	if err != nil {
		t.Fatal(err)
	}
	// Includes the independently checked Messaging and permission field facets
	// and the catalog's Name.Type Knowledge__ka and Knowledge__kav entries
	// (knowledge_entity_picklists/catalog-baseline.tsv), which the REST and Apex
	// routes project per shape. Those two entries carry the catalogSynthesized
	// provenance marker. The eager baselines also include precision 18 and
	// scale 2 for OpportunityLineItem.UnitPrice and TotalPrice.
	const base = "38deb76c1e2dd07a453705ae2ae774f12cccd001deab59adc280ea3059fe4984"
	if got := fmt.Sprintf("%x", sha256.Sum256(data)); got != base {
		t.Fatalf("uncaptured shape sha256 %s, want captured baseline %s", got, base)
	}
}

func TestPlainDeveloperUncapturedNeighborMatchesBaseline(t *testing.T) {
	org := sourceSpreadEagerOrg([]string{project.StandardFieldEditionDeveloper, project.PlainDeveloperObjectShape, project.PlainDeveloperDescribeShape})
	object, ok := org.Objects["CareProgram"]
	if !ok {
		t.Fatal("neighbor missing")
	}
	data, err := json.Marshal(object)
	if err != nil {
		t.Fatal(err)
	}
	// Object serialized from origin/main with the same eager plain Developer shape.
	const baseline = "87c49a5c0609dc4add0f7d87a7a5484623b80fc99a0ba63e05ff5831877e7fe6"
	if got := fmt.Sprintf("%x", sha256.Sum256(data)); got != baseline {
		t.Fatalf("neighbor digest %s, want origin/main %s", got, baseline)
	}
}

func TestPlainDeveloperUncapturedFeatureRetainsInventory(t *testing.T) {
	org := sourceSpreadEagerOrg([]string{project.StandardFieldEditionDeveloper, project.PlainDeveloperObjectShape, "EnableSetPasswordInApi"})
	object, ok := org.Objects["AIFeatureExtractor"]
	if !ok {
		t.Fatal("uncaptured feature shape removed baseline object")
	}
	data, err := json.Marshal(object)
	if err != nil {
		t.Fatal(err)
	}
	// Serialized object from origin/main under the same uncaptured feature shape.
	const baseline = "aaa91bc763df14a858f38c8f52457661ece5bea9d1f3acf0e9ddf37797d578d3"
	if got := fmt.Sprintf("%x", sha256.Sum256(data)); got != baseline {
		t.Fatalf("object digest %s, want origin/main %s", got, baseline)
	}
}

func TestPlainDeveloperShapeTransitionRestoresUncapturedFeatureInventory(t *testing.T) {
	org := sourceSpreadEagerOrg([]string{project.StandardFieldEditionDeveloper, project.PlainDeveloperObjectShape, project.PlainDeveloperDescribeShape})
	if _, ok := org.Objects["AIFeatureExtractor"]; ok {
		t.Fatal("captured default object unexpectedly present")
	}
	storageShape := []string{project.StandardFieldEditionDeveloper, project.PlainDeveloperObjectShape, "EnableSetPasswordInApi"}
	ApplyProjectOrgShape(&org, storageShape)
	object, ok := org.Objects["AIFeatureExtractor"]
	if !ok {
		t.Fatal("uncaptured feature shape did not restore baseline object")
	}
	data, err := json.Marshal(object)
	if err != nil {
		t.Fatal(err)
	}
	const baseline = "c0483914b506fbf4fcd04767e8253fb1a5f1884ced2a4f1c566d79070dc1e407"
	if got := fmt.Sprintf("%x", sha256.Sum256(data)); got != baseline {
		t.Fatalf("object digest %s, want origin/main %s", got, baseline)
	}
}

func TestPlainDeveloperAdditiveShapeRestoresUncapturedFeatureInventory(t *testing.T) {
	org := sourceSpreadEagerOrg([]string{project.StandardFieldEditionDeveloper, project.PlainDeveloperObjectShape, project.PlainDeveloperDescribeShape})
	if _, ok := org.Objects["AIFeatureExtractor"]; ok {
		t.Fatal("captured default object unexpectedly present")
	}
	ApplyOrgShape(&org, []string{"EnableSetPasswordInApi"})
	object, ok := org.Objects["AIFeatureExtractor"]
	if !ok {
		t.Fatal("additive feature did not restore baseline object")
	}
	data, err := json.Marshal(object)
	if err != nil {
		t.Fatal(err)
	}
	// Serialized object from origin/main after the same additive transition.
	const baseline = "c0483914b506fbf4fcd04767e8253fb1a5f1884ced2a4f1c566d79070dc1e407"
	if got := fmt.Sprintf("%x", sha256.Sum256(data)); got != baseline {
		t.Fatalf("object digest %s, want origin/main %s", got, baseline)
	}
}

func TestPlainDeveloperUnmarkedShapeTransitionMatchesBaseline(t *testing.T) {
	org := sourceSpreadEagerOrg([]string{project.StandardFieldEditionDeveloper, project.PlainDeveloperObjectShape, project.PlainDeveloperDescribeShape})
	ApplyProjectOrgShape(&org, []string{project.StandardFieldEditionDeveloper, project.PlainDeveloperObjectShape})
	object, ok := org.Objects["AIFeatureExtractor"]
	if !ok {
		t.Fatal("unmarked shape did not restore baseline object")
	}
	data, err := json.Marshal(object)
	if err != nil {
		t.Fatal(err)
	}
	// Serialized object from origin/main after the same transition.
	const baseline = "2fb31d1636fcf45af25141d6f23c2e1bbbf1550846de52cda02135998d36d80c"
	if got := fmt.Sprintf("%x", sha256.Sum256(data)); got != baseline {
		t.Fatalf("object digest %s, want origin/main %s", got, baseline)
	}
}

func TestUncapturedPlainDeveloperShapesMatchBaseline(t *testing.T) {
	initial := []string{project.StandardFieldEditionDeveloper, project.PlainDeveloperObjectShape, project.PlainDeveloperDescribeShape}
	tests := []struct {
		name, digest, completeSHA string
		build                     func() OrgState
	}{
		{"direct", "303018047d28c6ade361fe625dcd1450f325f8449b4922df28e506807d327fce", "6ca4f58ab62afa8698462b6707ce5d23100992bdbea6d6f7cc191d8e93f7513f", func() OrgState {
			return sourceSpreadEagerOrg([]string{project.StandardFieldEditionDeveloper, project.PlainDeveloperObjectShape, "EnableSetPasswordInApi"})
		}},
		{"project-transition", "7b8016b7f2bd39fcbe427aa3b7579c728221a82f9f1fc36323097ea1ddc8f06c", "7b97264dc64bbce8283b452a17509ef212974f0775c0a1d5a370df7687942258", func() OrgState {
			org := sourceSpreadEagerOrg(initial)
			ApplyProjectOrgShape(&org, []string{project.StandardFieldEditionDeveloper, project.PlainDeveloperObjectShape, "EnableSetPasswordInApi"})
			return org
		}},
		{"additive-transition", "7b8016b7f2bd39fcbe427aa3b7579c728221a82f9f1fc36323097ea1ddc8f06c", "7b97264dc64bbce8283b452a17509ef212974f0775c0a1d5a370df7687942258", func() OrgState {
			org := sourceSpreadEagerOrg(initial)
			ApplyOrgShape(&org, []string{"EnableSetPasswordInApi"})
			return org
		}},
		{"unmarked-transition", "4e364013a6f3b7ed1a0bfdbe4968a93fcba5744b903395696480a00cfa9046e2", "79959bc4227024f71bbd4f2a2490c957a56aac09d7306d95b3d8ab69764b18e1", func() OrgState {
			org := sourceSpreadEagerOrg(initial)
			ApplyProjectOrgShape(&org, []string{project.StandardFieldEditionDeveloper, project.PlainDeveloperObjectShape})
			return org
		}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			org := tc.build()
			data, err := marshalHistoricalSpreadBaseline(t, org, tc.completeSHA)
			if err != nil {
				t.Fatal(err)
			}
			if got := fmt.Sprintf("%x", sha256.Sum256(data)); got != tc.digest {
				t.Fatalf("org digest %s, want captured baseline %s", got, tc.digest)
			}
		})
	}
}

func TestUncapturedSourceSpreadTransitionsMatchBaseline(t *testing.T) {
	initial := []string{project.StandardFieldEditionDeveloper, project.PlainDeveloperObjectShape, project.PlainDeveloperDescribeShape}
	tests := []struct {
		name, digest, completeSHA string
		apply                     func(*OrgState)
	}{
		{"project", "977271fa5332787fcd2cc96e8349ac55f8a43aca081f111974677b66d5056343", "4d2e60031baeb7623407481503be3198d8c4ecb068498d8e5f44a08ad5634a02", func(org *OrgState) {
			ApplyProjectOrgShape(org, []string{project.StandardFieldEditionDeveloper, project.PlainDeveloperObjectShape, "EnableSetPasswordInApi"})
		}},
		{"additive", "977271fa5332787fcd2cc96e8349ac55f8a43aca081f111974677b66d5056343", "4d2e60031baeb7623407481503be3198d8c4ecb068498d8e5f44a08ad5634a02", func(org *OrgState) { ApplyOrgShape(org, []string{"EnableSetPasswordInApi"}) }},
		{"unmarked", "0cc299298ffe56706169e9ac51b8e7396ca7a95af491b27e019a97c2c8d2affc", "0e6b7572b7ec66d5b2ea4bf0141c4e3c3e525399dd72a4de8a978751ca356f4a", func(org *OrgState) {
			ApplyProjectOrgShape(org, []string{project.StandardFieldEditionDeveloper, project.PlainDeveloperObjectShape})
		}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			org := sourceSpreadLazyOrg(initial)
			MaterializeStandardObjectSpread(&org)
			tc.apply(&org)
			data, err := marshalHistoricalSourceSpreadBaseline(t, org, tc.completeSHA)
			if err != nil {
				t.Fatal(err)
			}
			if got := fmt.Sprintf("%x", sha256.Sum256(data)); got != tc.digest {
				t.Fatalf("org digest %s, want captured baseline %s", got, tc.digest)
			}
		})
	}
}

func TestSourceSpreadRestoresPreviouslyMaterializedObjectOnShapeTransition(t *testing.T) {
	org := NewOrgState()
	org.EnableStandardSpreadSource()
	if _, ok := EnsureLazyStandardObject(&org, "AIFeatureExtractor"); !ok {
		t.Fatal("source object not installed before shape")
	}
	ApplyProjectOrgShape(&org, []string{project.StandardFieldEditionDeveloper, project.PlainDeveloperObjectShape, project.PlainDeveloperDescribeShape})
	MaterializeStandardObjectSpread(&org)
	ApplyProjectOrgShape(&org, []string{project.StandardFieldEditionDeveloper, project.PlainDeveloperObjectShape, "EnableSetPasswordInApi"})
	data, err := marshalHistoricalSourceSpreadBaseline(t, org, "c2e55c2b89e9c690bd3606084c5fad62170bb85c2db2fb8354f08bb240ac194f")
	if err != nil {
		t.Fatal(err)
	}
	const baseline = "691df81c38b6e523f6f0d18a88a8ac0d0884b4fc3f4f0f4955755fcecaf37b7d"
	if got := fmt.Sprintf("%x", sha256.Sum256(data)); got != baseline {
		t.Fatalf("org digest %s, want captured baseline %s", got, baseline)
	}
}

func TestSourceSpreadRestoresRemovedObjectAfterSerialization(t *testing.T) {
	org := NewOrgState()
	org.EnableStandardSpreadSource()
	if _, ok := EnsureLazyStandardObject(&org, "AIFeatureExtractor"); !ok {
		t.Fatal("source object not installed before shape")
	}
	ApplyProjectOrgShape(&org, []string{project.StandardFieldEditionDeveloper, project.PlainDeveloperObjectShape, project.PlainDeveloperDescribeShape})
	MaterializeStandardObjectSpread(&org)
	data, err := json.Marshal(org)
	if err != nil {
		t.Fatal(err)
	}
	var restored OrgState
	if err := json.Unmarshal(data, &restored); err != nil {
		t.Fatal(err)
	}
	ApplyProjectOrgShape(&restored, []string{project.StandardFieldEditionDeveloper, project.PlainDeveloperObjectShape, "EnableSetPasswordInApi"})
	data, err = marshalHistoricalSourceSpreadBaseline(t, restored, "c2e55c2b89e9c690bd3606084c5fad62170bb85c2db2fb8354f08bb240ac194f")
	if err != nil {
		t.Fatal(err)
	}
	const baseline = "691df81c38b6e523f6f0d18a88a8ac0d0884b4fc3f4f0f4955755fcecaf37b7d"
	if got := fmt.Sprintf("%x", sha256.Sum256(data)); got != baseline {
		t.Fatalf("org digest %s, want captured baseline %s", got, baseline)
	}
}

func TestSourceSpreadTransitionDropsUntouchedAddedInventory(t *testing.T) {
	org := sourceSpreadLazyOrg([]string{project.StandardFieldEditionDeveloper, project.PlainDeveloperObjectShape, project.PlainDeveloperDescribeShape})
	if _, ok := EnsureLazyStandardObject(&org, "CareProgram"); !ok {
		t.Fatal("inventory object was not materialized")
	}
	ApplyProjectOrgShape(&org, []string{project.StandardFieldEditionDeveloper, project.PlainDeveloperObjectShape, "EnableSetPasswordInApi"})
	if _, exists := org.Objects["CareProgram"]; exists {
		t.Fatal("uncaptured shape retained a source-only inventory addition")
	}
}

func TestSourceSpreadTransitionDropsUntouchedAddedInventoryAfterSerialization(t *testing.T) {
	org := sourceSpreadLazyOrg([]string{project.StandardFieldEditionDeveloper, project.PlainDeveloperObjectShape, project.PlainDeveloperDescribeShape})
	if _, ok := EnsureLazyStandardObject(&org, "CareProgram"); !ok {
		t.Fatal("inventory object was not materialized")
	}
	data, err := json.Marshal(org)
	if err != nil {
		t.Fatal(err)
	}
	var restored OrgState
	if err := json.Unmarshal(data, &restored); err != nil {
		t.Fatal(err)
	}
	ApplyProjectOrgShape(&restored, []string{project.StandardFieldEditionDeveloper, project.PlainDeveloperObjectShape, "EnableSetPasswordInApi"})
	if _, exists := restored.Objects["CareProgram"]; exists {
		t.Fatal("serialized uncaptured shape retained a source-only inventory addition")
	}
}

func TestSourceSpreadTransitionRetainsEditedInventory(t *testing.T) {
	org := sourceSpreadLazyOrg([]string{project.StandardFieldEditionDeveloper, project.PlainDeveloperObjectShape, project.PlainDeveloperDescribeShape})
	if _, ok := EnsureLazyStandardObject(&org, "CareProgram"); !ok {
		t.Fatal("inventory object was not materialized")
	}
	object := org.Objects["CareProgram"]
	original := object.Definition.Fields["Id"]
	defer func() { object.Definition.Fields["Id"] = original }()
	edited := original
	edited.Label = "edited"
	object.Definition.Fields["Id"] = edited
	ApplyProjectOrgShape(&org, []string{project.StandardFieldEditionDeveloper, project.PlainDeveloperObjectShape, "EnableSetPasswordInApi"})
	if retained, exists := org.Objects["CareProgram"]; !exists || retained.Definition.Fields["Id"].Label != "edited" {
		t.Fatal("edited inventory definition was removed")
	}
}

func TestSourceSpreadTransitionRetainsInventoryRecords(t *testing.T) {
	org := sourceSpreadLazyOrg([]string{project.StandardFieldEditionDeveloper, project.PlainDeveloperObjectShape, project.PlainDeveloperDescribeShape})
	if _, ok := EnsureLazyStandardObject(&org, "CareProgram"); !ok {
		t.Fatal("inventory object was not materialized")
	}
	object := org.Objects["CareProgram"]
	if object.Records == nil {
		object.SetRecords(make(map[ID]Record))
	}
	id := ID("a00000000000001")
	object.PutRecord(id, Record{ID: id, Object: "CareProgram"})
	org.Objects["CareProgram"] = object
	ApplyProjectOrgShape(&org, []string{project.StandardFieldEditionDeveloper, project.PlainDeveloperObjectShape, "EnableSetPasswordInApi"})
	retained, exists := org.Objects["CareProgram"]
	if !exists || len(retained.Records) != 1 {
		t.Fatal("record-bearing inventory was removed")
	}
}
