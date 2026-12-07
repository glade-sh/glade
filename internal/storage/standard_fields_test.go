package storage

import (
	"sync"
	"testing"

	"github.com/glade-sh/glade/internal/project"
)

func TestKnownStandardObjectNamesDoesNotHydrateDescribeCatalog(t *testing.T) {
	resetKnownStandardObjectCacheForTest()
	defer resetKnownStandardObjectCacheForTest()

	names := KnownStandardObjectNames()
	if len(names) == 0 {
		t.Fatalf("KnownStandardObjectNames returned no names")
	}
	if standardObjectCatalogLookupCache.describeByLC != nil {
		t.Fatalf("KnownStandardObjectNames hydrated %d catalog entries", len(standardObjectCatalogLookupCache.describeByLC))
	}
	if !stringSliceContains(names, "CareProgram") {
		t.Fatalf("KnownStandardObjectNames missing describe-only object CareProgram")
	}
}

func TestUnknownStandardObjectNameCheckDoesNotHydrateDescribeCatalog(t *testing.T) {
	resetKnownStandardObjectCacheForTest()
	defer resetKnownStandardObjectCacheForTest()

	if IsKnownStandardObject("Util") {
		t.Fatalf("Util should not be a known standard object")
	}
	if standardObjectCatalogLookupCache.describeByLC != nil {
		t.Fatalf("unknown name check hydrated %d catalog entries", len(standardObjectCatalogLookupCache.describeByLC))
	}
}

func TestStandardDescribeCatalogObjectNamesStayInSync(t *testing.T) {
	catalog := loadEmbeddedStandardDescribeCatalog()
	for name := range catalog {
		if !stringSliceContains(standardDescribeCatalogObjectNames, name) {
			t.Fatalf("standardDescribeCatalogObjectNames missing %s", name)
		}
	}
}

func TestUserRoleOpportunityAccessDefaultsToEdit(t *testing.T) {
	definition, ok := StandardObjectDefinition("UserRole")
	if !ok {
		t.Fatal("UserRole standard definition not found")
	}
	field, ok := definition.Fields["OpportunityAccessForAccountOwner"]
	if !ok {
		t.Fatal("UserRole.OpportunityAccessForAccountOwner not found")
	}
	if !field.Required {
		t.Fatal("UserRole.OpportunityAccessForAccountOwner must remain required")
	}
	if field.DefaultValue != "Edit" {
		t.Fatalf("UserRole.OpportunityAccessForAccountOwner default = %q, want Edit", field.DefaultValue)
	}
	value, ok := DefaultValueForField(field)
	if !ok || value.String != "Edit" {
		t.Fatalf("default value = %#v, %v; want Edit, true", value, ok)
	}
}

func TestKnownStandardObjectNamesIncludeV2DescribeIndex(t *testing.T) {
	resetKnownStandardObjectCacheForTest()
	defer resetKnownStandardObjectCacheForTest()

	names := KnownStandardObjectNames()
	for _, entry := range standardDescribeCatalogV2Index {
		if !stringSliceContains(names, entry.Name) {
			t.Fatalf("KnownStandardObjectNames missing V2 describe object %s", entry.Name)
		}
	}
	for _, name := range []string{
		"AIMetric",
		"ActionPlanItemDependency",
		"ActionPlnTmplItmDependency",
		"DataAssetSemanticGraphEdge",
		"FinanceBalanceSnapshot",
		"FinanceTransaction",
	} {
		if !stringSliceContains(names, name) {
			t.Fatalf("KnownStandardObjectNames missing Webhook2Flow target %s", name)
		}
	}
}

func resetKnownStandardObjectCacheForTest() {
	resetKnownStandardObjectMemo()
	knownStandardObjectExactNames.Store(nil)
	knownStandardObjectCache = struct {
		once          sync.Once
		names         []string
		canonicalByLC map[string]string
		catalogByLC   map[string]standardObjectCatalogEntry
	}{}
	standardObjectCatalogLookupCache = struct {
		generatedOnce    sync.Once
		generatedByLC    map[string]standardObjectCatalogEntry
		describeNameOnce sync.Once
		describeNameByLC map[string]string
		describeOnce     sync.Once
		describeByLC     map[string]standardObjectCatalogEntry
	}{}
}

func stringSliceContains(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}

func TestStandardObjectDefinitionLeadEmailIDLookup(t *testing.T) {
	def, ok := StandardObjectDefinition("Lead")
	if !ok {
		t.Fatal("StandardObjectDefinition Lead not found")
	}
	email, ok := def.Fields["Email"]
	if !ok {
		t.Fatal("Lead.Email field not found")
	}
	if !email.IDLookup {
		t.Fatal("Lead.Email IDLookup = false, want true")
	}
}

func TestStandardObjectDefinitionAccountNameIDLookupFalse(t *testing.T) {
	def, ok := StandardObjectDefinition("Account")
	if !ok {
		t.Fatal("StandardObjectDefinition Account not found")
	}
	name, ok := def.Fields["Name"]
	if !ok {
		t.Fatal("Account.Name field not found")
	}
	if name.IDLookup {
		t.Fatal("Account.Name IDLookup = true, want false")
	}
}

func TestMergeStandardFieldsCaseVariantOrderIsDeterministic(t *testing.T) {
	fields := map[string]Field{
		"UserName": {APIName: "UserName", Label: "User Name"},
		"Username": {APIName: "Username", Label: "Username"},
	}
	for i := 0; i < 10; i++ {
		definition := ObjectDefinition{Fields: make(map[string]Field)}
		mergeStandardFields(&definition, fields)
		if _, ok := definition.Fields["UserName"]; !ok {
			t.Fatalf("merge retained %v on run %d, want UserName", definition.Fields, i+1)
		}
		if _, ok := definition.Fields["Username"]; ok {
			t.Fatalf("merge retained case-variant Username on run %d", i+1)
		}
	}
}

func TestStandardObjectDefinitionNoFeatureGatedFieldsFromEnrichment(t *testing.T) {
	def, ok := StandardObjectDefinition("Account")
	if !ok {
		t.Fatal("StandardObjectDefinition Account not found")
	}
	if _, ok := def.Fields["PersonEmail"]; ok {
		t.Fatal("Account should not have PersonEmail without PersonAccounts feature")
	}
	if _, ok := def.Fields["FirstName"]; ok {
		t.Fatal("Account should not have FirstName without PersonAccounts feature")
	}
}

func TestFinanceTransactionReferenceEntityTypeRefreshesLegacyPicklist(t *testing.T) {
	org := NewOrgState()
	EnsureStandardObject(&org, "FinanceTransaction")
	definition := org.Objects["FinanceTransaction"].Definition.Clone()
	const name = "ReferenceEntityType"
	field := definition.Fields[name]
	field.PicklistValues = nil
	definition.Fields[name] = field
	if !RefreshStandardObjectFieldOverlay(&definition) {
		t.Fatal("empty legacy picklist was not refreshed")
	}
	updated := definition.Fields[name]
	if len(updated.PicklistValues) != 27 || updated.RestrictedPicklist {
		t.Fatalf("refreshed field has wrong picklist: %+v", updated)
	}
	if RefreshStandardObjectFieldOverlay(&definition) {
		t.Fatal("refreshed picklist still needs repair")
	}
}

func TestWorkTypeDefaultsRefreshStaleOverlay(t *testing.T) {
	for _, missingCheckbox := range []bool{true, false} {
		name := "duration default only"
		if missingCheckbox {
			name = "missing checkbox and duration default"
		}
		t.Run(name, func(t *testing.T) {
			definition, ok := StandardObjectDefinition("WorkType")
			if !ok {
				t.Fatal("missing WorkType standard definition")
			}
			definition = definition.Clone()
			if missingCheckbox {
				delete(definition.Fields, "ShouldAutoCreateSvcAppt")
			}
			duration, ok := definition.Fields["DurationType"]
			if !ok {
				t.Fatal("missing WorkType.DurationType")
			}
			duration.DefaultValue = ""
			definition.Fields["DurationType"] = duration

			if !StandardObjectFieldsNeedWrite(definition) || !RefreshStandardObjectFieldOverlay(&definition) {
				t.Fatal("stale WorkType overlay did not request repair")
			}
			checkbox, ok := definition.Fields["ShouldAutoCreateSvcAppt"]
			if !ok || checkbox.Type != FieldBoolean || checkbox.DefaultValue != "false" || !FieldFlagValue(checkbox.DefaultedOnCreate, false) {
				t.Fatalf("WorkType.ShouldAutoCreateSvcAppt = %+v, want defaulted boolean false", checkbox)
			}
			if got := definition.Fields["DurationType"].DefaultValue; got != "Hours" {
				t.Fatalf("WorkType.DurationType default = %q, want Hours", got)
			}
			if StandardObjectFieldsNeedWrite(definition) || RefreshStandardObjectFieldOverlay(&definition) {
				t.Fatal("repaired WorkType overlay still requests writes")
			}
		})
	}
}

func TestEnsureStandardObjectFieldsRefreshesStalePicklistMetadata(t *testing.T) {
	definition := ObjectDefinition{
		APIName: "Account",
		Fields: map[string]Field{
			"Rating": {APIName: "Rating", Type: FieldPicklist},
		},
		Metadata: map[string]string{standardFieldsOverlayMarker: ""},
	}

	EnsureStandardObjectFields(&definition)

	rating := definition.Fields["Rating"]
	if len(rating.PicklistValues) != 3 {
		t.Fatalf("Account.Rating picklist values = %#v, want Hot/Warm/Cold", rating.PicklistValues)
	}
	for i, want := range []string{"Hot", "Warm", "Cold"} {
		if rating.PicklistValues[i].Value != want {
			t.Fatalf("Account.Rating picklist value %d = %#v, want %q", i, rating.PicklistValues[i], want)
		}
	}
}

func TestEnsureStandardObjectFieldsRefreshesShallowMetadataWhenOverlayMarked(t *testing.T) {
	definition := ObjectDefinition{
		APIName: "Account",
		Fields: map[string]Field{
			"Name":  {APIName: "Name", Type: FieldString, DisplayType: "ANY"},
			"Phone": {APIName: "Phone", Type: FieldString, DisplayType: "ANY"},
		},
		Metadata: map[string]string{standardFieldsOverlayMarker: ""},
	}

	EnsureStandardObjectFields(&definition)

	if got := definition.Fields["Name"].DisplayType; got != "STRING" {
		t.Fatalf("Account.Name display type = %q, want STRING", got)
	}
	if got := definition.Fields["Phone"].DisplayType; got != "PHONE" {
		t.Fatalf("Account.Phone display type = %q, want PHONE", got)
	}
}

func TestEnsureStandardObjectFieldsCorrectsQuickTextChannelMultiPicklist(t *testing.T) {
	definition := ObjectDefinition{APIName: "QuickText"}

	EnsureStandardObjectFields(&definition)

	channel, ok := definition.Fields["Channel"]
	if !ok {
		t.Fatal("QuickText.Channel missing")
	}
	if channel.Type != FieldMultiPicklist || channel.DisplayType != "MULTIPICKLIST" {
		t.Fatalf("QuickText.Channel metadata = %#v, want MULTIPICKLIST", channel)
	}
	name, ok := definition.Fields["Name"]
	if !ok || name.Type != FieldString || name.DisplayType != "STRING" {
		t.Fatalf("QuickText.Name metadata = %#v, %v; unrelated field changed", name, ok)
	}
}

func TestV2DescribeIDLookupDecodeRoundTrip(t *testing.T) {
	describe, ok, err := lookupStandardDescribeCatalogV2("Lead")
	if err != nil || !ok {
		t.Fatalf("lookup Lead v2: ok=%v err=%v", ok, err)
	}
	var emailIDLookup bool
	for _, field := range describe.Fields {
		if field.Name == "Email" {
			emailIDLookup = field.IDLookup
			break
		}
	}
	if !emailIDLookup {
		t.Fatal("v2 describe Lead.Email idLookup not decoded")
	}
}

func TestTaskSubtypeOverlayRefreshClearsInsertDefault(t *testing.T) {
	definition := ObjectDefinition{APIName: "Task"}
	EnsureStandardObjectFields(&definition)
	subtype := definition.Fields["TaskSubtype"]
	if subtype.DefaultValue != "" {
		t.Fatalf("fresh TaskSubtype schema default = %q, want empty", subtype.DefaultValue)
	}

	subtype.DefaultValue = "Task"
	definition.Fields["TaskSubtype"] = subtype
	if !RefreshStandardObjectFieldOverlay(&definition) || definition.Fields["TaskSubtype"].DefaultValue != "" {
		t.Fatal("stale TaskSubtype schema default was not removed")
	}

	subtype.DefaultValueFromMetadata = true
	definition.Fields["TaskSubtype"] = subtype
	if RefreshStandardObjectFieldOverlay(&definition) || definition.Fields["TaskSubtype"].DefaultValue != "Task" {
		t.Fatal("configured TaskSubtype schema default was changed")
	}
}

func TestLeadDefaultOverlayPreservesConfiguredFields(t *testing.T) {
	definition := ObjectDefinition{APIName: "Lead"}
	EnsureStandardObjectFields(&definition)
	status := definition.Fields["Status"]
	status.DefaultValue = "Open"
	status.DefaultValueFromMetadata = true
	status.PicklistValues = []PicklistValue{{Value: "Open", Label: "Open", Active: true, Default: true}}
	status.PicklistValuesConfigured = true
	definition.Fields["Status"] = status
	unread := definition.Fields["IsUnreadByOwner"]
	unread.DefaultValue = "false"
	unread.DefaultValueFromMetadata = true
	definition.Fields["IsUnreadByOwner"] = unread

	if RefreshStandardObjectFieldOverlay(&definition) {
		t.Fatal("configured Lead defaults triggered an overlay refresh")
	}
	// Force a refresh for another changed facet to exercise the merge as well.
	id := definition.Fields["Id"]
	id.Label = "Record ID"
	definition.Fields["Id"] = id
	if !RefreshStandardObjectFieldOverlay(&definition) {
		t.Fatal("stale Lead ID label did not trigger an overlay refresh")
	}
	status = definition.Fields["Status"]
	if status.DefaultValue != "Open" || len(status.PicklistValues) != 1 || status.PicklistValues[0].Value != "Open" {
		t.Fatalf("configured Status was replaced: %#v", status)
	}
	if got := definition.Fields["IsUnreadByOwner"].DefaultValue; got != "false" {
		t.Fatalf("configured IsUnreadByOwner default = %q, want false", got)
	}

	// Simulate an older overlay for the unconfigured field while keeping Status
	// configured, so the stale Lead default must itself trigger the refresh.
	unread.DefaultValue = "true"
	unread.DefaultValueFromMetadata = false
	definition.Fields["IsUnreadByOwner"] = unread
	if !RefreshStandardObjectFieldOverlay(&definition) {
		t.Fatal("stale Lead IsUnreadByOwner default did not trigger an overlay refresh")
	}
	if got := definition.Fields["IsUnreadByOwner"].DefaultValue; got != "false" {
		t.Fatalf("refreshed IsUnreadByOwner default = %q, want false", got)
	}
	if RefreshStandardObjectFieldOverlay(&definition) {
		t.Fatal("refreshed Lead overlay still appears stale")
	}
}

func TestLeadDefaultOverlayKeepsUncapturedDeveloperShapes(t *testing.T) {
	for _, features := range [][]string{
		{project.StandardFieldEditionDeveloper},
		{project.StandardFieldEditionDeveloper, project.PlainDeveloperObjectShape},
		{project.StandardFieldEditionDeveloper, project.PlainDeveloperObjectShape, "EnableSetPasswordInApi"},
	} {
		definition := ObjectDefinition{APIName: "Lead"}
		EnsureStandardObjectFieldsForFeatures(&definition, features)
		if got := definition.Fields["Status"].DefaultValue; got != "Open" {
			t.Errorf("features %v produced Lead.Status default %q, want Open", features, got)
		}
	}
}

func TestLeadDefaultOverlayPreservesConfiguredPicklistWithoutDefault(t *testing.T) {
	definition := ObjectDefinition{APIName: "Lead", Fields: map[string]Field{
		"Status": {
			APIName: "Status", Type: FieldPicklist, PicklistValuesConfigured: true,
			PicklistValues: []PicklistValue{{Value: "Open", Label: "Open", Active: true}},
		},
	}}
	EnsureStandardObjectFields(&definition)
	status := definition.Fields["Status"]
	if status.DefaultValue != "Open" {
		t.Fatalf("insert default = %q, want Open", status.DefaultValue)
	}
	if len(status.PicklistValues) != 1 || status.PicklistValues[0].Value != "Open" {
		t.Fatalf("configured Status picklist was replaced: %#v", status.PicklistValues)
	}
}

func TestFinanceTransactionConfiguredReferenceTypeDoesNotNeedRepair(t *testing.T) {
	definition, ok := StandardObjectDefinition("FinanceTransaction")
	if !ok {
		t.Fatal("missing FinanceTransaction definition")
	}
	definition = definition.Clone()
	field := definition.Fields["ReferenceEntityType"]
	field.PicklistValues = nil
	field.PicklistValuesConfigured = true
	definition.Fields["ReferenceEntityType"] = field
	if capturedDescribeFacetsNeedRepair(definition) {
		t.Error("explicitly empty reference type values request a refresh")
	}

	delete(definition.Fields, "ReferenceEntityType")
	field.PicklistValues = []PicklistValue{{Value: "Other", Active: true}}
	definition.Fields["referenceentitytype"] = field
	if capturedDescribeFacetsNeedRepair(definition) {
		t.Error("case variant of the configured field requests a refresh")
	}
}

// Native field describes agree across API 50–68 in anonymous and saved Apex.
func TestFinanceTransactionSupplementedDescribeFacets(t *testing.T) {
	definition, ok := StandardObjectDefinition("FinanceTransaction")
	if !ok {
		t.Fatal("missing FinanceTransaction definition")
	}
	fields := []struct {
		name        string
		kind        FieldType
		displayType string
		nillable    bool
	}{
		{"ReferenceEntityType", FieldPicklist, "PICKLIST", true},
		{"TotalAmountWithTax", FieldDecimal, "CURRENCY", false},
		{"TransactionDate", FieldDateTime, "DATETIME", false},
		{"EffectiveDate", FieldDateTime, "DATETIME", false},
	}
	check := func(t *testing.T, definition ObjectDefinition) {
		t.Helper()
		for _, expected := range fields {
			field := definition.Fields[expected.name]
			if field.Type != expected.kind || field.DisplayType != expected.displayType ||
				field.Nillable == nil || *field.Nillable != expected.nillable ||
				field.Createable == nil || !*field.Createable ||
				field.Updateable == nil || *field.Updateable {
				t.Errorf("%s has incorrect describe facets", expected.name)
			}
		}
	}

	t.Run("fresh", func(t *testing.T) {
		check(t, definition)
	})
	t.Run("persisted", func(t *testing.T) {
		stale := definition.Clone()
		for _, expected := range fields {
			field := stale.Fields[expected.name]
			field.Updateable = nil
			field.Nillable = nil
			if expected.kind == FieldDateTime {
				field.Type = FieldDate
				field.DisplayType = "DATE"
			}
			stale.Fields[expected.name] = field
		}
		referenceType := stale.Fields["ReferenceEntityType"]
		referenceType.PicklistValues = []PicklistValue{{Value: "Other", Active: true}}
		referenceType.PicklistValuesConfigured = true
		stale.Fields["ReferenceEntityType"] = referenceType
		if !RefreshStandardObjectFieldOverlay(&stale) {
			t.Fatal("stale facets did not trigger refresh")
		}
		check(t, stale)
		referenceType = stale.Fields["ReferenceEntityType"]
		if !referenceType.PicklistValuesConfigured || len(referenceType.PicklistValues) != 1 ||
			referenceType.PicklistValues[0].Value != "Other" {
			t.Fatalf("refresh replaced configured picklist: %#v", referenceType.PicklistValues)
		}
		if RefreshStandardObjectFieldOverlay(&stale) {
			t.Fatal("corrected facets triggered another refresh")
		}
	})
}

func TestFinanceTransactionRefreshMissingCreationMode(t *testing.T) {
	definition, ok := StandardObjectDefinition("FinanceTransaction")
	if !ok {
		t.Fatal("missing FinanceTransaction definition")
	}
	stale := definition.Clone()
	delete(stale.Fields, "CreationMode")
	if !RefreshStandardObjectFieldOverlay(&stale) {
		t.Fatal("missing CreationMode did not trigger a refresh")
	}
	field := stale.Fields["CreationMode"]
	if field.Type != FieldPicklist || field.DisplayType != "PICKLIST" || !field.RestrictedPicklist ||
		FieldFlagValue(field.Nillable, true) || FieldFlagValue(field.Createable, true) || FieldFlagValue(field.Updateable, true) {
		t.Fatalf("incorrect refreshed CreationMode facets: %#v", field)
	}
	if len(field.PicklistValues) != 2 || field.PicklistValues[0].Value != "Salesforce" ||
		field.PicklistValues[1].Value != "External" || !field.PicklistValues[0].Active || !field.PicklistValues[1].Active {
		t.Fatalf("refreshed CreationMode picklist: %#v", field.PicklistValues)
	}
	if RefreshStandardObjectFieldOverlay(&stale) {
		t.Fatal("corrected CreationMode triggered another refresh")
	}
}

// A multi-currency org describes FinanceTransaction.CurrencyIsoCode, eager or
// lazy. The plain org and its spread digest both omit the field.
func TestFinanceTransactionMultiCurrencyIsoCode(t *testing.T) {
	builders := map[string]func([]string) OrgState{"eager": sourceSpreadEagerOrg, "lazy": sourceSpreadLazyOrg}
	for name, build := range builders {
		t.Run(name, func(t *testing.T) {
			multi := build([]string{"MultiCurrency"})
			object, ok := multi.Objects["FinanceTransaction"]
			if !ok {
				t.Fatal("FinanceTransaction missing in MultiCurrency org")
			}
			field, ok := object.Definition.Fields["CurrencyIsoCode"]
			if !ok || field.Type != FieldPicklist || field.DisplayType != "PICKLIST" {
				t.Fatalf("FinanceTransaction.CurrencyIsoCode = %#v, %v", field, ok)
			}
			plain := build(nil)
			if object, ok := plain.Objects["FinanceTransaction"]; ok {
				if _, has := object.Definition.Fields["CurrencyIsoCode"]; has {
					t.Fatal("plain org must not describe FinanceTransaction.CurrencyIsoCode")
				}
			}
		})
	}
}
