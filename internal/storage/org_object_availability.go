package storage

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"maps"
	"math"
	"reflect"
	"slices"
	"sort"
	"strings"
	"sync"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/project"
)

//go:generate python3 ../../scripts/generate_order_management_objects.py
//go:generate gofmt -w order_management_objects_generated.go b2bavailable_objects_generated.go b2bunavailable_objects_generated.go network_setting_objects_generated.go plain_developer_objects_generated.go

const businessLicenseApplicationObject = "BusinessLicenseApplication"

// Only feature transitions backed by native A/B rows belong here. Other
// catalog objects retain their existing policy until native captures establish
// their feature or setting trigger.
var standardObjectFeatures = []struct{ object, feature string }{
	{"AccountContactRelation", "ContactsToMultipleAccounts"},
	{"Knowledge__ka", "Knowledge"},
	{"Knowledge__kav", "Knowledge"},
	{"CurrencyType", "MultiCurrency"},
	{"DatedConversionRate", "MultiCurrency"},
	{"Territory2", "Territory2"},
	{"Territory2Model", "Territory2"},
	{"Territory2Type", "Territory2"},
	{"UserTerritory2Association", "Territory2"},
	{"ObjectTerritory2Association", "Territory2"},
	{"AccountTeamMember", "AccountTeams"},
	{"ForecastingItem", "Forecasts"},
	{"ForecastingQuota", "Forecasts"},
	{"ForecastingType", "Forecasts"},
	{"OpportunityTeamMember", "OpportunityTeam"},
	{"OpportunitySplit", "OpportunitySplits"},
	{"ServiceChannel", "OmniChannel"},
	{"Survey", "Surveys"},
	{"Quote", "Quotes"},
	{"QuoteLineItem", "Quotes"},
	{"QuoteDocument", "Quotes"},
	{"QuoteFeed", "Quotes"},
	{"QuoteHistory", "Quotes"},
	{"QuoteLineItemHistory", "Quotes"},
	{"QuoteShare", "Quotes"},
	{"WebStore", "OrderManagement"},
	{"GiftTransaction", "FundraisingEnabled"},
	{"GiftCommitment", "FundraisingEnabled"},
	{"GiftCommitmentSchedule", "FundraisingEnabled"},
	{"OutreachSourceCode", "FundraisingEnabled"},
	{"PaymentInstrument", "FundraisingEnabled"},
	{"DocumentGenerationProcess", "DocGen"},
	{"DocumentTemplateContentDoc", "DocGen"},
	{"DocumentTemplate", "DocGen"},
	{"DocumentTemplateSection", "DocGen"},
	{"DocumentTemplateToken", "DocGen"},
	{"RegulatoryCode", "PublicSectorAccess"},
	// Native captures (org_split_influence_source): the objects are absent in
	// a plain Developer org at API 62.0 and 67.0. OpportunitySplit and
	// OpportunitySplitType appear after the Opportunity Splits Setup wizard;
	// no deployable setting does that, so only org.features names it.
	// CampaignInfluenceModel appears with campaignSettings.enableCampaignInfluence2.
	{"OpportunitySplitType", "OpportunitySplits"},
	{"CampaignInfluenceModel", "CampaignInfluence2Enabled"},
	{"PickTicket", "OrderManagement"},
	{"PickTicketAssignment", "OrderManagement"},
	{"PickTicketFeed", "OrderManagement"},
	{"PickTicketProduct", "OrderManagement"},
	{"PickTicketProductFeed", "OrderManagement"},
	{"PickTicketShare", "OrderManagement"},
	{"UserLocationAssignment", "OrderManagement"},
	{"PaymentCredit", "OrderManagement"},
	{"PaymentCreditLinePayment", "OrderManagement"},
	{"PaymentCreditTransaction", "OrderManagement"},
	{"WebCartCredit", "OrderManagement"},
	{"PendingOrderSummary", "OrderManagement"},
}

// StandardFeatureObjectUnavailableAtAPI reports the object boundary observed
// in the API 50 DocGen and Fundraising scratch profiles.
func StandardFeatureObjectUnavailableAtAPI(name, api string) bool {
	if !apexversion.Before(api, 51) {
		return false
	}
	switch strings.ToLower(name) {
	case "documentgenerationprocess", "documenttemplatecontentdoc", "documenttemplate",
		"documenttemplatesection", "documenttemplatetoken",
		"gifttransaction", "giftcommitment", "giftcommitmentschedule", "outreachsourcecode", "paymentinstrument":
		return true
	}
	return false
}

// HasCapturedB2BCommerceShape identifies the exact native-probed combination.
func (o *OrgState) HasCapturedB2BCommerceShape() bool {
	return o != nil && o.HasFeature("B2BCommerce") && o.HasFeature("Communities") && o.HasFeature("NetworksEnabled") && o.HasFeature("CommerceEnabled")
}

// OrderManagementObjectMinimumAPI returns the introduction observed for the
// Order Management feature. A zero leaves the caller's existing visibility intact.
func OrderManagementObjectMinimumAPI(name string) int {
	return orderManagementObjectLookup[strings.ToLower(name)]
}

// AllowsStandardObject checks availability for the declared shape. The
// physical presence of a catalog definition alone does not establish availability.
func (o *OrgState) AllowsStandardObject(objectName string) bool {
	return o.AllowsStandardObjectWithSchema(objectName, false)
}

// AllowsStandardObjectWithSchema also considers schema supplied by a caller
// that has project metadata but has not materialized an org from it yet.
func (o *OrgState) AllowsStandardObjectWithSchema(objectName string, projectSchema bool) bool {
	if !o.allowsPlainDeveloperObject(objectName) {
		return false
	}
	if stringsEqualFold(objectName, businessLicenseApplicationObject) {
		if o == nil {
			return false
		}
		if o.HasFeature("PublicSectorAccess") || o.HasFeature(project.UnspecifiedStandardFieldShape) || projectSchema {
			return true
		}
		// A standalone database can carry application schema materialized
		// by a fixture. Additive fixture features do not declare a project shape.
		fixtureOnly := o.Metadata.ProjectFlowRootID == "" && slices.Equal(o.Features, o.Metadata.FixtureFeatures)
		object, exists := o.Objects[businessLicenseApplicationObject]
		if len(o.Features) == 0 || fixtureOnly {
			return exists
		}
		return exists && o.isInstalledBusinessLicenseApplicationDefinition(object.Definition)
	}
	return o.allowsStandardObjectFeatures(objectName)
}

func (o *OrgState) allowsPlainDeveloperObject(objectName string) bool {
	if !o.HasFeature(project.PlainDeveloperObjectShape) || PlainDeveloperObjectPresent(objectName, PlainDeveloperAnyRoute) {
		return true
	}
	// A fixture can enable Networks while retaining the project's plain
	// Developer marker. The captured Networks setting controls these objects.
	return (stringsEqualFold(objectName, "Network") || stringsEqualFold(objectName, "NetworkMember")) &&
		o.HasFeature("NetworksEnabled")
}

// Route visibility alone does not remove a definition from the physical spread.
func (o *OrgState) allowsSpreadInventory(objectName string) bool {
	preservePlainInventory := o != nil && o.StandardSpreadCapturedPlain && !o.prunesPlainDeveloperObject(objectName)
	if !preservePlainInventory && !o.allowsPlainDeveloperObject(objectName) {
		return false
	}
	if stringsEqualFold(objectName, businessLicenseApplicationObject) && o.HasFeature("HealthCloud") {
		return o.AllowsStandardObject(objectName)
	}
	return o.allowsStandardObjectFeatures(objectName)
}

func (o *OrgState) allowsStandardObjectFeatures(objectName string) bool {
	if o.HasCapturedB2BCommerceShape() && !o.HasFeature(project.UnspecifiedStandardFieldShape) {
		name := strings.ToLower(objectName)
		if _, ok := b2bAvailableObjectLookup[name]; ok {
			return true
		}
		if name == "pendingordersummary" || name == "webcartcredit" {
			return true
		}
		if _, ok := b2bUnavailableObjectLookup[name]; ok && !o.HasFeature("OrderManagement") {
			return false
		}
	}
	if _, captured := orderManagementObjectLookup[strings.ToLower(objectName)]; captured {
		if o == nil {
			return false
		}
		if o.HasFeature(project.UnspecifiedStandardFieldShape) || o.HasFeature("OrderManagement") {
			return true
		}
		// The saved outbound target probes also see Promotion with B2C
		// Loyalty Management provisioned independently of Order Management.
		if stringsEqualFold(objectName, "Promotion") && o.HasFeature("B2CLoyaltyManagement") {
			return true
		}
		// Captured rows cover the order-management and exact B2B shapes only.
		// A shape the policy already admitted (for example B2BCommerce,
		// Communities and CommerceEnabled without the Networks setting) has no
		// native row, so it keeps the policy answer it had before.
		if policy := standardFieldPolicyFor(objectName); policy != nil &&
			(len(policy.RequiredFeatures) > 0 || len(policy.RequiredFeaturesAnyOf) > 0) {
			return StandardObjectConstructorAvailableForFeatures(objectName, o.Features)
		}
		return false
	}
	if _, captured := networkSettingObjectLookup[strings.ToLower(objectName)]; captured {
		if o == nil {
			return false
		}
		if stringsEqualFold(objectName, "Network") || stringsEqualFold(objectName, "NetworkMember") {
			return o.HasFeature("NetworksEnabled")
		}
		return o.HasFeature(project.UnspecifiedStandardFieldShape) || o.HasFeature("NetworksEnabled")
	}
	// The captured capture-revision-010093106582497266713559480549844075860237667873875753689875218990361047144977 shapes lack the CRM User license. Glade
	// has no licensed shape yet; keep unspecified projects as the fallback.
	if stringsEqualFold(objectName, "CampaignInfluence") {
		return o != nil && o.HasFeature(project.UnspecifiedStandardFieldShape)
	}
	for _, gate := range standardObjectFeatures {
		if stringsEqualFold(objectName, gate.object) {
			if o == nil {
				return false
			}
			if o.HasFeature(project.UnspecifiedStandardFieldShape) {
				return true
			}
			if (stringsEqualFold(objectName, "OpportunitySplit") || stringsEqualFold(objectName, "OpportunitySplitType")) && !o.HasFeature("OpportunityTeam") {
				return false
			}
			if (strings.HasPrefix(gate.object, "PickTicket") || gate.object == "UserLocationAssignment") && !o.HasFeature("OrderManagementEnabled") {
				return false
			}
			if policy := standardFieldPolicyFor(objectName); policy != nil &&
				(len(policy.RequiredFeatures) > 0 || len(policy.RequiredFeaturesAnyOf) > 0) {
				return StandardObjectConstructorAvailableForFeatures(objectName, o.Features)
			}
			if gate.feature == "FundraisingEnabled" && !o.HasFeature("Fundraising") {
				return false
			}
			// Knowledge objects follow the scratch setting (KnowledgeEnabled);
			// the license feature "Knowledge" alone yields no objects, and an
			// unspecified shape is ungated (captured shape rule).
			if gate.feature == "Knowledge" {
				return o.HasFeature("KnowledgeEnabled")
			}
			return o.HasFeature(gate.feature)
		}
	}
	return true
}

const installedProjectSchemaMarker = "gladeInstalledProjectSchema"

// ProjectObjectState installs a definition supplied by project metadata
// under its canonical key. An application declaration proves installation
// even when its fields match the catalog exactly. Keep that evidence through
// schema refresh and reload.
func ProjectObjectState(definition ObjectDefinition) ObjectState {
	definition.APIName = CanonicalObjectKey(definition.APIName)
	if definition.APIName == businessLicenseApplicationObject {
		definition, _ = definition.withProjectSchemaDeclaration(true)
	}
	return ObjectState{Definition: definition, Records: make(map[ID]Record)}
}

// WithProjectSchemaProvenance reconciles an installed definition's explicit
// declaration with its current project source. Structural schema is unchanged.
func (d ObjectDefinition) WithProjectSchemaProvenance(source ObjectDefinition) (ObjectDefinition, bool) {
	return d.withProjectSchemaDeclaration(source.Metadata[installedProjectSchemaMarker] == "true")
}

func (d ObjectDefinition) withProjectSchemaDeclaration(declared bool) (ObjectDefinition, bool) {
	if (d.Metadata[installedProjectSchemaMarker] == "true") == declared {
		return d, false
	}
	d.Metadata = maps.Clone(d.Metadata)
	if declared {
		if d.Metadata == nil {
			d.Metadata = make(map[string]string)
		}
		d.Metadata[installedProjectSchemaMarker] = "true"
	} else {
		delete(d.Metadata, installedProjectSchemaMarker)
		if len(d.Metadata) == 0 {
			d.Metadata = nil
		}
	}
	return d, true
}

func (o *OrgState) isInstalledBusinessLicenseApplicationDefinition(definition ObjectDefinition) bool {
	if definition.Metadata[installedProjectSchemaMarker] == "true" {
		return true
	}
	// Older databases stored project overrides without declaration provenance.
	// Compare persisted definitions so a JSON round trip, a local ID prefix,
	// or a feature overlay cannot turn catalog schema into a declaration.
	profile := strings.Split(definition.Metadata[standardFieldsOverlayMarker], ",")
	baseline := NewOrgState()
	ensureStandardObjectWithProfile(&baseline, businessLicenseApplicationObject, profile)
	catalog := baseline.Objects[businessLicenseApplicationObject].Definition
	if o.HasFeatureReadOnly("MultiCurrency") || hasCanonicalFeature(profile, "MultiCurrency") {
		// Fixtures can hydrate the catalog before or after the currency
		// overlay runs. Compare both definitions with the overlay applied.
		choices := currencyTypeChoices(o)
		addMultiCurrencyField(&definition, choices)
		addMultiCurrencyField(&catalog, choices)
	}
	catalog.KeyPrefix = definition.KeyPrefix
	catalog.APIName = definition.APIName
	// Rules can be attached to a catalog definition without a declaration
	// of the object or its fields.
	definition = withoutAttachedObjectRules(definition)
	catalog = withoutAttachedObjectRules(catalog)
	if reflect.DeepEqual(definition, catalog) {
		return false
	}
	have, err := json.Marshal(definition)
	want, catalogErr := json.Marshal(catalog)
	return err == nil && catalogErr == nil && !bytes.Equal(have, want)
}

func withoutAttachedObjectRules(definition ObjectDefinition) ObjectDefinition {
	definition.OwnerSharingRules = nil
	definition.CriteriaSharingRules = nil
	definition.ValidationRules = nil
	definition.AutoResponseRules = nil
	definition.AssignmentRules = nil
	definition.DuplicateRules = nil
	definition.WorkflowRules = nil
	definition.FlowRules = nil
	return definition
}

// adoptAttachedObjectRules fills each rule list the definition lacks from source.
func adoptAttachedObjectRules(definition *ObjectDefinition, source ObjectDefinition) {
	if len(definition.OwnerSharingRules) == 0 {
		definition.OwnerSharingRules = source.OwnerSharingRules
	}
	if len(definition.CriteriaSharingRules) == 0 {
		definition.CriteriaSharingRules = source.CriteriaSharingRules
	}
	if len(definition.ValidationRules) == 0 {
		definition.ValidationRules = source.ValidationRules
	}
	if len(definition.AutoResponseRules) == 0 {
		definition.AutoResponseRules = source.AutoResponseRules
	}
	if len(definition.AssignmentRules) == 0 {
		definition.AssignmentRules = source.AssignmentRules
	}
	if len(definition.DuplicateRules) == 0 {
		definition.DuplicateRules = source.DuplicateRules
	}
	if len(definition.WorkflowRules) == 0 {
		definition.WorkflowRules = source.WorkflowRules
	}
	if len(definition.FlowRules) == 0 {
		definition.FlowRules = source.FlowRules
	}
}

func hasAttachedObjectRules(definition ObjectDefinition) bool {
	return len(definition.OwnerSharingRules)+len(definition.CriteriaSharingRules)+len(definition.ValidationRules)+
		len(definition.AutoResponseRules)+len(definition.AssignmentRules)+len(definition.DuplicateRules)+
		len(definition.WorkflowRules)+len(definition.FlowRules) != 0
}

func refreshOrgFeatureObjects(org *OrgState) {
	// The plain Developer inventory is a union of the captured API and route
	// lists. Preserve non-catalog project objects when applying this profile.
	if defaultDeveloperInventoryFeatures(org.Features) && (org.eagerStandardSpread || org.lazyStandardSpread || org.StandardSpread != "") {
		var hidden []hiddenSpreadDefinition
		for _, name := range plainDeveloperPrunedObjects() {
			if !org.prunesPlainDeveloperObject(name) || (!org.StandardSpreadCapturedPlain && !hasNamespaceToken(name)) {
				continue
			}
			if object, exists := org.Objects[name]; exists {
				// Only remove untouched catalog entries, retaining project schema
				// and data that were installed before the shape was applied.
				if len(object.Records) != 0 || !isUnmodifiedSpreadObject(org, name, object) {
					continue
				}
				hidden = append(hidden, hiddenSpreadDefinition{name, object.Definition})
				DeleteObject(org, name)
				if org.eagerStandardSpread {
					org.StandardSpreadPruned = true
				} else {
					removed := append([]string(nil), org.StandardSpreadRemoved...)
					org.StandardSpreadRemoved = append(removed, name)
				}
			}
		}
		if len(hidden) != 0 {
			recordSpreadHiddenAccessBatch(org, hidden)
		}
	}
	if org.HasCapturedB2BCommerceShape() && !org.HasFeature(project.UnspecifiedStandardFieldShape) {
		for _, names := range [][]string{b2bAvailableObjectNames, b2bUnavailableObjectNames} {
			for _, name := range names {
				if !org.AllowsStandardObject(name) {
					DeleteObject(org, name)
				} else if _, exists := org.Objects[name]; !exists {
					EnsureStandardObject(org, name)
				}
			}
		}
	}
	for _, name := range orderManagementObjectNames {
		if !org.AllowsStandardObject(name) {
			DeleteObject(org, name)
		} else if _, exists := org.Objects[name]; !exists {
			EnsureStandardObject(org, name)
		}
	}
	for _, name := range networkSettingObjectNames {
		if !org.AllowsStandardObject(name) {
			DeleteObject(org, name)
		} else if _, exists := org.Objects[name]; !exists {
			EnsureStandardObject(org, name)
		}
	}
	if !org.AllowsStandardObject("CampaignInfluence") {
		DeleteObject(org, "CampaignInfluence")
	}
	for _, gate := range standardObjectFeatures {
		if !org.AllowsStandardObject(gate.object) {
			DeleteObject(org, gate.object)
		} else if _, exists := org.Objects[gate.object]; !exists {
			EnsureStandardObject(org, gate.object)
		}
	}

	// Public Sector provisions the application. Health Cloud alone omits the
	// catalog definition. Other feature refreshes retain the spread inventory.
	if org.HasFeature("PublicSectorAccess") && org.AllowsStandardObject(businessLicenseApplicationObject) {
		if _, exists := org.Objects[businessLicenseApplicationObject]; !exists {
			EnsureStandardObject(org, businessLicenseApplicationObject)
		}
	} else if org.HasFeature("HealthCloud") && !org.AllowsStandardObject(businessLicenseApplicationObject) {
		object, exists := org.Objects[businessLicenseApplicationObject]
		if exists && len(object.Records) == 0 && object.OccupiedIDSequence == 0 && !hasAttachedObjectRules(object.Definition) {
			DeleteObject(org, businessLicenseApplicationObject)
		}
	}
}

func cloneSpreadHiddenAccess(source map[string][]string) map[string][]string {
	if source == nil {
		return nil
	}
	clone := make(map[string][]string, len(source))
	for name, fields := range source {
		clone[name] = slices.Clone(fields)
	}
	return clone
}

func recordSuppressedSpreadObject(org *OrgState, name string, batch map[string]string) {
	if org == nil || !org.StandardSpreadCapturedPlain || org.AllowsStandardObject(name) {
		return
	}
	object, exists := org.Objects[name]
	if !exists {
		return
	}
	fingerprint := spreadDefinitionFingerprint(object.Definition)
	if batch != nil {
		batch[name] = hex.EncodeToString(fingerprint[:])
		return
	}
	org.ensureSpreadSuppression()
	org.StandardSpreadSuppressed.put(name, hex.EncodeToString(fingerprint[:]))
}

// SuppressesSpreadObject preserves the source route's previous visibility for
// untouched inventory additions. Explicit, edited and record-bearing objects
// remain visible.
func (o *OrgState) SuppressesSpreadObject(name string) bool {
	if o == nil || !o.StandardSpreadCapturedPlain {
		return false
	}
	if prefix, rest, ok := strings.Cut(strings.TrimSpace(name), "."); ok && strings.EqualFold(prefix, "Schema") {
		name = rest
	}
	canonical, known := ResolveKnownStandardObjectName(name)
	if !known {
		return false
	}
	object, exists := o.Objects[canonical]
	if fingerprint, marked := o.StandardSpreadSuppressed.lookup(canonical); marked {
		if !exists {
			return true
		}
		if len(object.Records) != 0 {
			return false
		}
		return matchesSpreadSuppressionFingerprint(object.Definition, fingerprint)
	}
	return !exists && (o.StandardSpread != "" || o.lazyStandardSpread) && !spreadReadView(o).AllowsStandardObject(canonical)
}

// SuppressedSpreadVisibilityStamp tracks every input that can change whether
// a recorded inventory object contributes to a virtual schema view.
func (o *OrgState) SuppressedSpreadVisibilityStamp() string {
	if o == nil || !o.StandardSpreadCapturedPlain {
		return ""
	}
	entries := o.StandardSpreadSuppressed.snapshot()
	if len(entries) == 0 {
		return ""
	}
	names := make([]string, 0, len(entries))
	for name := range entries {
		names = append(names, name)
	}
	sort.Strings(names)
	h := sha256.New()
	write := func(s string) {
		var size [8]byte
		binary.LittleEndian.PutUint64(size[:], uint64(len(s)))
		h.Write(size[:])
		h.Write([]byte(s))
	}
	for _, name := range names {
		write(name)
		write(entries[name])
		if object, exists := o.Objects[name]; exists {
			h.Write([]byte{1})
			fingerprint := spreadDefinitionFingerprint(object.Definition)
			h.Write(fingerprint[:])
			var count [8]byte
			binary.LittleEndian.PutUint64(count[:], uint64(len(object.Records)))
			h.Write(count[:])
		} else {
			h.Write([]byte{0})
		}
	}
	return hex.EncodeToString(h.Sum(nil))
}

type hiddenSpreadDefinition struct {
	name       string
	definition ObjectDefinition
}

func recordSpreadHiddenAccess(org *OrgState, name string, definition ObjectDefinition) {
	recordSpreadHiddenAccessBatch(org, []hiddenSpreadDefinition{{name, definition}})
}

func recordSpreadHiddenAccessBatch(org *OrgState, hidden []hiddenSpreadDefinition) {
	next := cloneSpreadHiddenAccess(org.StandardSpreadHiddenAccess)
	if next == nil {
		next = make(map[string][]string)
	}
	definitions := cloneSpreadHiddenDefinitions(org.StandardSpreadHiddenDefinitions)
	if definitions == nil {
		definitions = make(map[string]ObjectDefinition)
	}
	for _, entry := range hidden {
		fields := make([]string, 0, len(entry.definition.Fields))
		for fieldName, field := range entry.definition.Fields {
			if field.APIName != "" {
				fieldName = field.APIName
			}
			fields = append(fields, fieldName)
		}
		sort.Strings(fields)
		next[entry.name] = fields
		definitions[entry.name] = cloneSpreadHiddenDefinition(entry.definition)
	}
	org.StandardSpreadHiddenAccess = next
	org.StandardSpreadHiddenDefinitions = definitions
}

func cloneSpreadHiddenDefinitions(source map[string]ObjectDefinition) map[string]ObjectDefinition {
	if source == nil {
		return nil
	}
	clone := make(map[string]ObjectDefinition, len(source))
	for name, definition := range source {
		clone[name] = cloneSpreadHiddenDefinition(definition)
	}
	return clone
}

// Hidden definitions outlive the removed object and are copied across runtime
// clones. Copy nested pointers as well as maps and slices to keep them isolated.
func cloneSpreadHiddenDefinition(definition ObjectDefinition) ObjectDefinition {
	return cloneSpreadHiddenValue(reflect.ValueOf(definition)).Interface().(ObjectDefinition)
}

func cloneSpreadHiddenValue(value reflect.Value) reflect.Value {
	switch value.Kind() {
	case reflect.Pointer:
		if value.IsNil() {
			return reflect.Zero(value.Type())
		}
		clone := reflect.New(value.Type().Elem())
		clone.Elem().Set(cloneSpreadHiddenValue(value.Elem()))
		return clone
	case reflect.Interface:
		if value.IsNil() {
			return reflect.Zero(value.Type())
		}
		clone := reflect.New(value.Type()).Elem()
		clone.Set(cloneSpreadHiddenValue(value.Elem()))
		return clone
	case reflect.Struct:
		clone := reflect.New(value.Type()).Elem()
		clone.Set(value)
		for i := 0; i < value.NumField(); i++ {
			if value.Field(i).CanInterface() && clone.Field(i).CanSet() {
				clone.Field(i).Set(cloneSpreadHiddenValue(value.Field(i)))
			}
		}
		return clone
	case reflect.Map:
		if value.IsNil() {
			return reflect.Zero(value.Type())
		}
		clone := reflect.MakeMapWithSize(value.Type(), value.Len())
		iter := value.MapRange()
		for iter.Next() {
			clone.SetMapIndex(iter.Key(), cloneSpreadHiddenValue(iter.Value()))
		}
		return clone
	case reflect.Slice:
		if value.IsNil() {
			return reflect.Zero(value.Type())
		}
		clone := reflect.MakeSlice(value.Type(), value.Len(), value.Len())
		for i := 0; i < value.Len(); i++ {
			clone.Index(i).Set(cloneSpreadHiddenValue(value.Index(i)))
		}
		return clone
	case reflect.Array:
		clone := reflect.New(value.Type()).Elem()
		for i := 0; i < value.Len(); i++ {
			clone.Index(i).Set(cloneSpreadHiddenValue(value.Index(i)))
		}
		return clone
	default:
		return value
	}
}

// plainDeveloperPrunedObjects are the catalog objects the captured default
// Developer shape removes, in catalog spelling. They resolve from folded
// spellings so the spread core scan does not count them as objects code reads
// by literal: a source spread must not install them up front.
var plainDeveloperPrunedObjects = sync.OnceValue(func() []string {
	var names []string
	for _, name := range KnownStandardObjectNames() {
		if plainDeveloperPrunable(name) {
			names = append(names, name)
		}
	}
	return names
})

// The package-template absence was captured in an unmanaged subscriber. A
// namespaced org keeps its existing catalog and owner-side alias resolution.
func (o *OrgState) prunesPlainDeveloperObject(name string) bool {
	return plainDeveloperPrunable(name) && (o.Namespace == "" || !hasNamespaceToken(name))
}

func plainDeveloperPrunable(name string) bool {
	folded := strings.ToLower(name)
	switch folded {
	case "aifeatureextractor", "airesearchpromptresult", "aiscoringstatusevent":
		return true
	}
	// Catalog entries for managed custom objects are templates; only a
	// project or package installation supplies their schema on a plain org.
	return hasNamespaceToken(folded) && strings.HasSuffix(folded, "__c") &&
		!PlainDeveloperObjectPresent(folded, PlainDeveloperAnyRoute)
}

func isUnmodifiedSpreadObject(org *OrgState, name string, object ObjectState) bool {
	if org.spreadExplicit[name] {
		return false
	}
	// Definitions change copy-on-write, so a definition that still holds every
	// value and collection the spread installed is the catalog build itself.
	if installed, ok := org.spreadInstalled[name]; ok {
		return spreadDefinitionFingerprint(object.Definition) == installed.fingerprint
	}
	baseline := NewOrgState()
	ensureStandardObjectWithProfile(&baseline, name, nil)
	return reflect.DeepEqual(object.Definition, baseline.Objects[name].Definition)
}

// Plain Developer route masks over plainDeveloperObjectLookup bits.
const (
	PlainDeveloperAnonymous62 uint8 = 1
	PlainDeveloperAnonymous67 uint8 = 2
	PlainDeveloperTestOnly62  uint8 = 4
	PlainDeveloperTestOnly67  uint8 = 8
	PlainDeveloperAnyRoute          = PlainDeveloperAnonymous62 | PlainDeveloperAnonymous67 | PlainDeveloperTestOnly62 | PlainDeveloperTestOnly67
)

// PlainDeveloperObjectPresent reports whether a standard object is in the
// native plain Developer global describe for any route in mask
// (plain_global_describe). Names that are neither catalog objects nor derived
// standard entities (custom and project objects) are always present here.
func PlainDeveloperObjectPresent(objectName string, mask uint8) bool {
	name := strings.ToLower(strings.TrimSpace(objectName))
	if bits, listed := plainDeveloperObjectLookup[name]; listed {
		return bits&mask != 0
	}
	if _, known := ResolveKnownStandardObjectName(name); known {
		return false
	}
	// Derived standard entities outside the catalog follow the same list.
	if !strings.Contains(name, "__") {
		for _, suffix := range []string{"changeevent", "share", "feed", "history"} {
			if strings.HasSuffix(name, suffix) {
				return false
			}
		}
	}
	return true
}

// installedSpreadDefinition is a shallow copy of a definition. A map shares
// its entries with the copy, so the entry counts are kept separately.
type installedSpreadDefinition struct {
	definition       ObjectDefinition
	fields, metadata int
	fingerprint      [32]byte
}

func recordInstalledSpreadDefinition(definition ObjectDefinition) installedSpreadDefinition {
	return installedSpreadDefinition{definition: definition, fields: len(definition.Fields), metadata: len(definition.Metadata), fingerprint: spreadDefinitionFingerprint(definition)}
}

// sameDefinitionInstance reports whether a definition still holds the
// recorded scalar values, and the recorded map and slice instances at their
// recorded lengths.
func sameDefinitionInstance(a ObjectDefinition, recorded installedSpreadDefinition) bool {
	b := recorded.definition
	return spreadDefinitionFingerprint(a) == recorded.fingerprint && a.APIName == b.APIName && a.Label == b.Label && a.PluralLabel == b.PluralLabel &&
		a.KeyPrefix == b.KeyPrefix && a.SharingModel == b.SharingModel && a.EnableSearch == b.EnableSearch &&
		a.ExternalSharingModel == b.ExternalSharingModel &&
		len(a.Fields) == recorded.fields && sameMapInstance(a.Fields, b.Fields) &&
		len(a.Metadata) == recorded.metadata && sameMapInstance(a.Metadata, b.Metadata) &&
		sameSliceInstance(a.OwnerSharingRules, b.OwnerSharingRules) && sameSliceInstance(a.Relations, b.Relations) &&
		sameSliceInstance(a.RecordTypes, b.RecordTypes) && sameSliceInstance(a.ValidationRules, b.ValidationRules) &&
		sameSliceInstance(a.AutoResponseRules, b.AutoResponseRules) && sameSliceInstance(a.AssignmentRules, b.AssignmentRules) &&
		sameSliceInstance(a.DuplicateRules, b.DuplicateRules) && sameSliceInstance(a.WorkflowRules, b.WorkflowRules) &&
		sameSliceInstance(a.FlowRules, b.FlowRules) && sameSliceInstance(a.Indexes, b.Indexes) &&
		sameSliceInstance(a.CriteriaSharingRules, b.CriteriaSharingRules)
}

func sameMapInstance[M ~map[K]V, K comparable, V any](a, b M) bool {
	return reflect.ValueOf(a).UnsafePointer() == reflect.ValueOf(b).UnsafePointer()
}

func sameSliceInstance[T any](a, b []T) bool {
	if len(a) != len(b) || cap(a) != cap(b) || (a == nil) != (b == nil) {
		return false
	}
	return len(a) == 0 || &a[0] == &b[0]
}

var completeFieldSnapshotFingerprintIndex = func() int {
	field, _ := reflect.TypeFor[ObjectDefinition]().FieldByName("CompleteFieldSnapshot")
	return field.Index[0]
}()

var deploymentOrdinalFingerprintIndex = func() int {
	field, _ := reflect.TypeFor[ObjectDefinition]().FieldByName("DeploymentOrdinal")
	return field.Index[0]
}()

var picklistGroupingFingerprintIndex = func() int {
	field, _ := reflect.TypeFor[PicklistValue]().FieldByName("GroupingString")
	return field.Index[0]
}()

var picklistCatalogFingerprintIndex = func() int {
	field, _ := reflect.TypeFor[PicklistValue]().FieldByName("CatalogSynthesized")
	return field.Index[0]
}()

// Persisted picklist snapshots straddle the additions of grouping and catalog
// provenance. Only a field's old default can be absent from an older encoding.
type spreadFingerprintFormat struct {
	includeEmptyGrouping   bool
	omitFalseCatalogMarker bool
}

// spreadDefinitionFingerprint snapshots values, including nested collection entries.
func spreadDefinitionFingerprint(d ObjectDefinition) [32]byte {
	return fingerprintSpreadDefinition(d, spreadFingerprintFormat{})
}

func fingerprintSpreadDefinition(d ObjectDefinition, format spreadFingerprintFormat) [32]byte {
	var data bytes.Buffer
	definition := reflect.ValueOf(d)
	data.WriteByte(byte(definition.Kind()))
	for i := range definition.NumField() {
		// Older persisted fingerprints have no entry for an unmarked field
		// inventory. A complete inventory still participates in invalidation.
		if i == completeFieldSnapshotFingerprintIndex && !d.CompleteFieldSnapshot {
			continue
		}
		// Standard definitions have no deployment ordinal. Preserve the
		// fingerprints stored by releases before the ordinal was added.
		if i == deploymentOrdinalFingerprintIndex && d.DeploymentOrdinal == 0 {
			continue
		}
		hashSpreadValue(&data, definition.Field(i), format)
	}
	return sha256.Sum256(data.Bytes())
}

// hashSpreadValue includes nil markers and all nested struct fields. Maps are
// ordered so the fingerprint is stable.
func hashSpreadValue(h *bytes.Buffer, v reflect.Value, format spreadFingerprintFormat) {
	h.WriteByte(byte(v.Kind()))
	writeNumber := func(n uint64) { var b [8]byte; binary.LittleEndian.PutUint64(b[:], n); h.Write(b[:]) }
	switch v.Kind() {
	case reflect.Pointer, reflect.Interface:
		if v.IsNil() {
			h.WriteByte(0)
			return
		}
		h.WriteByte(1)
		hashSpreadValue(h, v.Elem(), format)
	case reflect.Struct:
		isPicklistValue := v.Type() == reflect.TypeFor[PicklistValue]()
		for i := range v.NumField() {
			field := v.Field(i)
			// Legacy picklist fingerprints omit the grouping string.
			if isPicklistValue && i == picklistGroupingFingerprintIndex && !format.includeEmptyGrouping && field.Len() == 0 {
				continue
			}
			if isPicklistValue && i == picklistCatalogFingerprintIndex && format.omitFalseCatalogMarker && !field.Bool() {
				continue
			}
			hashSpreadValue(h, field, format)
		}
	case reflect.Map:
		if v.IsNil() {
			h.WriteByte(0)
			return
		}
		h.WriteByte(1)
		writeNumber(uint64(v.Len()))
		keys := v.MapKeys()
		sort.Slice(keys, func(i, j int) bool { return keys[i].String() < keys[j].String() })
		for _, k := range keys {
			hashSpreadValue(h, k, format)
			hashSpreadValue(h, v.MapIndex(k), format)
		}
	case reflect.Slice:
		if v.IsNil() {
			h.WriteByte(0)
			return
		}
		h.WriteByte(1)
		writeNumber(uint64(v.Len()))
		for i := 0; i < v.Len(); i++ {
			hashSpreadValue(h, v.Index(i), format)
		}
	case reflect.Array:
		writeNumber(uint64(v.Len()))
		for i := 0; i < v.Len(); i++ {
			hashSpreadValue(h, v.Index(i), format)
		}
	case reflect.String:
		value := v.String()
		writeNumber(uint64(len(value)))
		h.WriteString(value)
	case reflect.Bool:
		if v.Bool() {
			h.WriteByte(1)
		} else {
			h.WriteByte(0)
		}
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		writeNumber(uint64(v.Int()))
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		writeNumber(v.Uint())
	case reflect.Float32, reflect.Float64:
		writeNumber(math.Float64bits(v.Float()))
	default:
		panic("unsupported spread definition field: " + v.Kind().String())
	}
}
