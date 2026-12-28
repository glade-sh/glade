package storage

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"maps"
	"reflect"
	"slices"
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

	// The pins also predate UserRole.PortalRole, User.IsPortalEnabled and
	// User.PortalRole leaving the plain Developer shape. Check they are absent,
	// then restore the catalog fields so every other byte still compares
	// against the original pins.
	// NATIVE userrole_portal_fields_plain_developer internal/apextest/testdata/conformance/userrole_portal_fields_plain_developer/org.tsv:2-20 anonymous 50.0-68.0
	restoreHistoricalPortalFields(t, org)

	// The pins also predate the captured ExtlRecShrStagedRecord columns.
	stripStagedRecordColumns(t, org)

	// The pins also predate the captured facets of the article version fields.
	restoreHistoricalKnowledgeVersionFields(t, org)

	// The pins also predate two captured TimeSheetEntry fields.
	stripTimeSheetEntryAdditions(t, org)

	// The pins also predate the captured cascades and targets of the partner,
	// process exception and work plan lookups, and two bundle policy defaults.
	restoreHistoricalReferences(t, org)
	restoreHistoricalBundleDefaults(t, org)

	// The pins also predate the required Workload inputs and PayGroup.IsDefault.
	stripCapturedRequiredInputs(t, org)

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

// stripStagedRecordColumns checks and removes the ExtlRecShrStagedRecord
// columns and the required parent reference that
// staged_record_columns/org.tsv captures (istest 67.0 and 68.0), so every other
// byte still compares against the original pins. org.Objects must already be a
// clone owned by the caller.
func stripStagedRecordColumns(t *testing.T, org OrgState) {
	t.Helper()
	const object = "ExtlRecShrStagedRecord"
	staged, ok := org.Objects[object]
	if !ok {
		return
	}
	staged.Definition.Fields = maps.Clone(staged.Definition.Fields)
	for _, column := range platformChildColumns[object] {
		want, ok := column.field(object)
		if !ok {
			t.Fatalf("%s.%s has no saved describe detail", object, column.name)
		}
		if got := staged.Definition.Fields[column.name]; !reflect.DeepEqual(got, want) {
			t.Fatalf("%s.%s = %+v, want %+v", object, column.name, got, want)
		}
		delete(staged.Definition.Fields, column.name)
	}
	for _, edge := range platformChildEdgeFields[object] {
		field := staged.Definition.Fields[edge.name]
		if want := edge.name == "ParentRecordId"; field.Required != want {
			t.Fatalf("%s.%s required=%t, want %t", object, edge.name, field.Required, want)
		}
		field.Required = false
		staged.Definition.Fields[edge.name] = field
	}
	org.Objects[object] = staged
}

// stripTimeSheetEntryAdditions checks and removes TimeSheetEntry.Category and
// ReferenceRecordId, so every other byte still compares against the original
// pins. org.Objects must already be a clone owned by the caller.
//
// NATIVE TimeSheetEntry internal/apextest/testdata/conformance/standard_catalog_additions/org.tsv
func stripTimeSheetEntryAdditions(t *testing.T, org OrgState) {
	t.Helper()
	const object = "TimeSheetEntry"
	entry, ok := org.Objects[object]
	if !ok {
		return
	}
	entry.Definition.Fields = maps.Clone(entry.Definition.Fields)
	if got := entry.Definition.Fields["Category"]; got.Type != FieldPicklist {
		t.Fatalf("%s.Category = %+v, want the captured picklist", object, got)
	}
	reference := entry.Definition.Fields["ReferenceRecordId"]
	targets := slices.Sorted(slices.Values(reference.ReferenceTo))
	if reference.Type != FieldReference || !slices.Equal(targets, []string{"ResourceAbsence", "Shift"}) {
		t.Fatalf("%s.ReferenceRecordId = %+v, want the captured lookup", object, reference)
	}
	delete(entry.Definition.Fields, "Category")
	delete(entry.Definition.Fields, "ReferenceRecordId")
	entry.Definition.Relations = slices.DeleteFunc(slices.Clone(entry.Definition.Relations), func(relation Relationship) bool {
		return relation.Field == "ReferenceRecordId"
	})
	org.Objects[object] = entry
}

// restoreHistoricalReferences checks the captured references
// (captured_references.go) and puts the earlier catalog values back in place.
func restoreHistoricalReferences(t *testing.T, org OrgState) {
	t.Helper()
	catalogTargets := map[string][]string{
		"ProcessException.AttachedToId": {
			"CreditMemo", "FulfillmentOrder", "Invoice", "Order", "OrderItem", "OrderItemSummary", "OrderPaymentSummary",
			"OrderSummary", "Payment", "PaymentAuthorization", "Refund", "ReturnOrder", "WebCart", "WebStore",
		},
		"WorkPlan.ParentRecordId": {"ChangeRequest", "WorkOrder", "WorkOrderLineItem"},
	}
	for _, object := range []string{"AccountPartner", "OpportunityPartner", "Partner", "ProcessException", "WorkPlan"} {
		state, ok := org.Objects[object]
		if !ok {
			continue
		}
		if capturedReferencesNeedRepair(state.Definition, state.Definition.Metadata[standardFieldsOverlayMarker]) {
			t.Fatalf("%s is missing its captured references", object)
		}
		state.Definition.Fields = maps.Clone(state.Definition.Fields)
		state.Definition.Relations = slices.Clone(state.Definition.Relations)
		for _, reference := range capturedReferencesOf(object) {
			targets := catalogTargets[object+"."+reference.field]
			if field, exists := state.Definition.Fields[reference.field]; exists && targets != nil {
				field.ReferenceTo = targets
				state.Definition.Fields[reference.field] = field
			}
			for i := range state.Definition.Relations {
				relation := &state.Definition.Relations[i]
				if relation.Field != reference.field {
					continue
				}
				relation.CascadeDelete = false
				if targets != nil {
					relation.ParentObjects = targets
				}
			}
		}
		org.Objects[object] = state
	}
}

// restoreHistoricalBundleDefaults checks the two captured ApptBundlePolicy
// defaults (recordset_filter_criteria/org.tsv) and puts the earlier ones back.
func restoreHistoricalBundleDefaults(t *testing.T, org OrgState) {
	t.Helper()
	const object = "ApptBundlePolicy"
	state, ok := org.Objects[object]
	if !ok {
		return
	}
	state.Definition.Fields = maps.Clone(state.Definition.Fields)
	for _, name := range []string{"IsManualBundling", "LimitAmountOfBundleMembers"} {
		field := state.Definition.Fields[name]
		want, earlier := "true", "false"
		if name == "LimitAmountOfBundleMembers" {
			want, earlier = "50", ""
		}
		if field.DefaultValue != want {
			t.Fatalf("%s.%s default = %q, want %q", object, name, field.DefaultValue, want)
		}
		field.DefaultValue = earlier
		state.Definition.Fields[name] = field
	}
	org.Objects[object] = state
}

// stripCapturedRequiredInputs checks the captured Workload inputs and
// PayGroup.IsDefault, then puts the earlier definitions back in place.
//
// NATIVE internal/apextest/testdata/conformance/null_order_setup/org.tsv L2Load and L2Matrix.workload istest 50.0-68.0
// NATIVE internal/apextest/testdata/conformance/null_order_setup/org.tsv L4Pay.PayGroup_desc istest 66.0-68.0
func stripCapturedRequiredInputs(t *testing.T, org OrgState) {
	t.Helper()
	if state, ok := org.Objects["Workload"]; ok {
		state.Definition.Fields = maps.Clone(state.Definition.Fields)
		for _, name := range []string{"Name", "StartDateTime", "EndDateTime"} {
			field := state.Definition.Fields[name]
			if field.Createable == nil || !*field.Createable || field.Nillable == nil || *field.Nillable ||
				field.DefaultedOnCreate == nil || *field.DefaultedOnCreate {
				t.Fatalf("Workload.%s = %+v, want a required input", name, field)
			}
			field.Nillable, field.DefaultedOnCreate = nil, nil
			state.Definition.Fields[name] = field
		}
		org.Objects["Workload"] = state
	}
	if state, ok := org.Objects["PayGroup"]; ok {
		state.Definition.Fields = maps.Clone(state.Definition.Fields)
		checkSpreadSupplement(t, "PayGroup.IsDefault", state.Definition.Fields["IsDefault"], Field{
			APIName: "IsDefault", Type: FieldBoolean, DisplayType: "BOOLEAN",
			Createable: BoolFlag(false), Accessible: BoolFlag(false), Nillable: BoolFlag(false),
			DefaultValue: "false", DefaultedOnCreate: BoolFlag(true),
		})
		delete(state.Definition.Fields, "IsDefault")
		org.Objects["PayGroup"] = state
	}
}

// restoreHistoricalPortalFields puts the unshaped catalog portal fields
// (UserRole.PortalRole, User.IsPortalEnabled and User.PortalRole) back into a
// plain Developer org in place. Any other org shape keeps the fields, so they
// must still be present and are left unchanged. org.Objects must already be a
// clone owned by the caller.
func restoreHistoricalPortalFields(t *testing.T, org OrgState) {
	t.Helper()
	plain := org.HasFeatureReadOnly(project.PlainDeveloperObjectShape)
	for _, portal := range []struct{ object, field string }{
		{"UserRole", "PortalRole"}, {"User", "IsPortalEnabled"}, {"User", "PortalRole"},
	} {
		name := portal.object + "." + portal.field
		state, ok := org.Objects[portal.object]
		if !ok {
			continue
		}
		_, present := state.Definition.Fields[portal.field]
		if !plain {
			if !present {
				t.Fatalf("%s is missing outside the plain Developer shape", name)
			}
			continue
		}
		if present {
			t.Fatalf("plain Developer org still holds %s", name)
		}
		catalog := NewOrgState()
		EnsureStandardObject(&catalog, portal.object)
		field, ok := catalog.Objects[portal.object].Definition.Fields[portal.field]
		if !ok {
			t.Fatalf("unshaped catalog lacks %s", name)
		}
		state.Definition.Fields = maps.Clone(state.Definition.Fields)
		state.Definition.Fields[portal.field] = field
		org.Objects[portal.object] = state
	}
}

// restoreHistoricalKnowledgeVersionFields checks the captured describe facets of
// Knowledge__kav.Title, UrlName, Language and OwnerId in place, then puts the
// earlier facets back, so every other byte still compares against the original
// pins. It also checks the key prefixes of the article and its versions and puts
// back the generated prefix both shared before.
// org.Objects must already be a clone owned by the caller.
// NATIVE article version field facets internal/apextest/testdata/conformance/knowledge_access_by_user/org.tsv istest N1KbUnDml, N1K13Un 50.0-68.0
func restoreHistoricalKnowledgeVersionFields(t *testing.T, org OrgState) {
	t.Helper()
	for name, prefix := range map[string]string{"Knowledge__ka": "kA0", "Knowledge__kav": "ka0"} {
		state, ok := org.Objects[name]
		if !ok {
			continue
		}
		if state.Definition.KeyPrefix != prefix {
			t.Fatalf("%s key prefix = %q, want %q", name, state.Definition.KeyPrefix, prefix)
		}
		state.Definition.KeyPrefix = "a00"
		org.Objects[name] = state
	}
	const object = "Knowledge__kav"
	state, ok := org.Objects[object]
	if !ok {
		return
	}
	state.Definition.Fields = maps.Clone(state.Definition.Fields)
	for _, want := range []struct {
		name                string
		required, defaulted bool
	}{
		{name: "Title", required: true, defaulted: true},
		{name: "UrlName", required: true},
		{name: "Language"},
		{name: "OwnerId"},
	} {
		field, ok := state.Definition.Fields[want.name]
		if !ok {
			t.Fatalf("%s.%s is missing", object, want.name)
		}
		if field.Required != want.required || field.Nillable == nil || *field.Nillable ||
			(field.DefaultedOnCreate != nil) != want.defaulted || (want.defaulted && !*field.DefaultedOnCreate) {
			t.Fatalf("%s.%s facets = %+v", object, want.name, field)
		}
		field.Required, field.Nillable, field.DefaultedOnCreate = false, nil, nil
		state.Definition.Fields[want.name] = field
	}
	org.Objects[object] = state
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
// The cascade deletes of work order lines, work steps and contact roles are
// included too (cascade_undelete/org.tsv).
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
	data, err := marshalHistoricalSpreadBaseline(t, org, "b3cb47f21f7c425cdca3b720db345de4a758d5528297d0d22c36f38f478e3f6a")
	if err != nil {
		t.Fatal(err)
	}
	// Includes the independently checked Messaging and permission field facets
	// and the catalog's Name.Type Knowledge__ka and Knowledge__kav entries
	// (knowledge_entity_picklists/catalog-baseline.tsv), which the REST and Apex
	// routes project per shape. Those two entries carry the catalogSynthesized
	// provenance marker. The eager baselines also include precision 18 and
	// scale 2 for OpportunityLineItem.UnitPrice and TotalPrice.
	const base = "6521f7e96d87df80b5e6c6ffb2c8ad231bc156236dc80f830dd933d7544a577c"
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
		{"direct", "487000e096c8583553a771acb16690081e5683e8f21213f16274f5b526e549d1", "a0bdca767538d7396fc30b897821c1f9a5c23b9faaf3ff5e7aeaff2812c7d17e", func() OrgState {
			return sourceSpreadEagerOrg([]string{project.StandardFieldEditionDeveloper, project.PlainDeveloperObjectShape, "EnableSetPasswordInApi"})
		}},
		{"project-transition", "3dae65a9f8df516099040f90011f515a006d667bec92881c69f2eb01a327a20f", "d08c5f963cd670d55ecffa4d212a2062cf87cb0103a7825f6e66a6b00bf7ac13", func() OrgState {
			org := sourceSpreadEagerOrg(initial)
			ApplyProjectOrgShape(&org, []string{project.StandardFieldEditionDeveloper, project.PlainDeveloperObjectShape, "EnableSetPasswordInApi"})
			return org
		}},
		{"additive-transition", "3dae65a9f8df516099040f90011f515a006d667bec92881c69f2eb01a327a20f", "d08c5f963cd670d55ecffa4d212a2062cf87cb0103a7825f6e66a6b00bf7ac13", func() OrgState {
			org := sourceSpreadEagerOrg(initial)
			ApplyOrgShape(&org, []string{"EnableSetPasswordInApi"})
			return org
		}},
		{"unmarked-transition", "d39d897b576fd55a37fe62791c6ca5a7708e126971a838acd1b26837e045c41b", "f03932c029346f84564860b10aab5f4fb8805ed82bcc3f870197389e71e7ca01", func() OrgState {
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
		{"project", "a6b99540a6ebb44c961c11cc51c37150c86723e266b1826d56216db4ec588ade", "3ed121a004375c4e305be147b6d16d0a75ae11e49d4e8c691921e9e635d24ad2", func(org *OrgState) {
			ApplyProjectOrgShape(org, []string{project.StandardFieldEditionDeveloper, project.PlainDeveloperObjectShape, "EnableSetPasswordInApi"})
		}},
		{"additive", "a6b99540a6ebb44c961c11cc51c37150c86723e266b1826d56216db4ec588ade", "3ed121a004375c4e305be147b6d16d0a75ae11e49d4e8c691921e9e635d24ad2", func(org *OrgState) { ApplyOrgShape(org, []string{"EnableSetPasswordInApi"}) }},
		{"unmarked", "569758778fb67b3c80bb65e4ba2a812f5a5726e2fc57899a0348954749c09bf1", "8f93d498d950968eeebbfde24e07c95472caf50fec51da537ad2fccd47f44dd7", func(org *OrgState) {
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
	data, err := marshalHistoricalSourceSpreadBaseline(t, org, "33f8439f0fcf43269f1bc3c9464fd4df1028c063de6edcfdab39942837e75013")
	if err != nil {
		t.Fatal(err)
	}
	const baseline = "76986474d8abc64db8b2a2cfb5b12fd82df999bca52c98cb859b38c0387947f9"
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
	data, err = marshalHistoricalSourceSpreadBaseline(t, restored, "33f8439f0fcf43269f1bc3c9464fd4df1028c063de6edcfdab39942837e75013")
	if err != nil {
		t.Fatal(err)
	}
	const baseline = "76986474d8abc64db8b2a2cfb5b12fd82df999bca52c98cb859b38c0387947f9"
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
