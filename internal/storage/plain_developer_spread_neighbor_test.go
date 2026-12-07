package storage

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"maps"
	"testing"

	"github.com/glade-sh/glade/internal/project"
)

// Include the FinanceTransaction fields present in the shaped org in the snapshot.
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
func marshalHistoricalSpreadBaseline(t *testing.T, org OrgState, completeSHA string) ([]byte, error) {
	t.Helper()
	complete, err := marshalSpreadBaseline(t, org)
	if err != nil {
		return nil, err
	}
	if got := fmt.Sprintf("%x", sha256.Sum256(complete)); got != completeSHA {
		t.Fatalf("whole-org digest %s, want %s", got, completeSHA)
	}

	org.Objects = maps.Clone(org.Objects)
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
	data, err := marshalHistoricalSpreadBaseline(t, org, "d700a693b187c46fedc31b85bd172dfa5f24c2337c5e384ae9a62e2ba4e65f12")
	if err != nil {
		t.Fatal(err)
	}
	// Includes the independently checked Messaging and permission field facets
	// and the catalog's Name.Type Knowledge__ka and Knowledge__kav entries
	// (knowledge_entity_picklists/catalog-baseline.tsv), which the REST and Apex
	// routes project per shape. Those two entries carry the catalogSynthesized
	// provenance marker. The eager baselines also include precision 18 and
	// scale 2 for OpportunityLineItem.UnitPrice and TotalPrice.
	const base = "c31e3257d6948bf219fe6b628450cedd844e2f8c6489ab38bc0c7ac245de3096"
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
		{"direct", "de5fae2580f09b85adb6a366e390e955b7e7a06f4985e1611e16e4eb838a0d8a", "cb5536203ee7bda5f2bacb8a78a149a539a55f35da42cde423202278b7fd0972", func() OrgState {
			return sourceSpreadEagerOrg([]string{project.StandardFieldEditionDeveloper, project.PlainDeveloperObjectShape, "EnableSetPasswordInApi"})
		}},
		{"project-transition", "e0f06a348bde79e8874edb772041bfae8b13703fb52e2c31e715e8b21957145e", "8f8aad9ab9a5cab50d7e5a4af997fe69aa2819eea1caa9f599d443b51c79aafc", func() OrgState {
			org := sourceSpreadEagerOrg(initial)
			ApplyProjectOrgShape(&org, []string{project.StandardFieldEditionDeveloper, project.PlainDeveloperObjectShape, "EnableSetPasswordInApi"})
			return org
		}},
		{"additive-transition", "e0f06a348bde79e8874edb772041bfae8b13703fb52e2c31e715e8b21957145e", "8f8aad9ab9a5cab50d7e5a4af997fe69aa2819eea1caa9f599d443b51c79aafc", func() OrgState {
			org := sourceSpreadEagerOrg(initial)
			ApplyOrgShape(&org, []string{"EnableSetPasswordInApi"})
			return org
		}},
		{"unmarked-transition", "1130fde64ebf77f07969402ad1d96e81685e51fcdb5661cbd2ce2a5d0704df5c", "308272359f00c9b7425aaaece70e2f840b58ee0ec07aa5c4b33adc4e502e3bca", func() OrgState {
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
		{"project", "690d53761a298f35c2a626258ddcb8b67e0081809eff8c42d54470d94f08cb74", "9ac7042b834b76600f418ae1c27f454419e57271bae72929e0cd664db6b8f58d", func(org *OrgState) {
			ApplyProjectOrgShape(org, []string{project.StandardFieldEditionDeveloper, project.PlainDeveloperObjectShape, "EnableSetPasswordInApi"})
		}},
		{"additive", "690d53761a298f35c2a626258ddcb8b67e0081809eff8c42d54470d94f08cb74", "9ac7042b834b76600f418ae1c27f454419e57271bae72929e0cd664db6b8f58d", func(org *OrgState) { ApplyOrgShape(org, []string{"EnableSetPasswordInApi"}) }},
		{"unmarked", "4fe7033d7430f49ba9c56b061470d22a04dd97f420513efa49b7ba5366ed2a86", "0e2bde570f07f02dcc7303c0f1ff0c387ec7d3e829f1bdb239e46985e5948ba3", func(org *OrgState) {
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
	data, err := marshalHistoricalSourceSpreadBaseline(t, org, "341003933a6d8d047466a08e67ba6c42abcd423818e4c881353c963c7916cc5a")
	if err != nil {
		t.Fatal(err)
	}
	const baseline = "f6d934860ac3204ec4c1ab2ad868fcf0c056dac571990198a92be659d94a2afe"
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
	data, err = marshalHistoricalSourceSpreadBaseline(t, restored, "341003933a6d8d047466a08e67ba6c42abcd423818e4c881353c963c7916cc5a")
	if err != nil {
		t.Fatal(err)
	}
	const baseline = "f6d934860ac3204ec4c1ab2ad868fcf0c056dac571990198a92be659d94a2afe"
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
