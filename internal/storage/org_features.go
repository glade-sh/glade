package storage

import (
	"strings"

	"github.com/glade-sh/glade/internal/project"
)

// HasFeature reads the resolved org profile without exposing implementation
// flags as fields on the Salesforce Organization object.
func (o *OrgState) HasFeature(feature string) bool {
	if o == nil {
		return false
	}
	o.ensureFeatureProfile()
	return hasCanonicalFeature(o.Features, canonicalFeatureName(feature))
}

// HasDeveloperOrdersShape checks the effective org as well as the project
// declaration. A loaded org may have acquired additional capabilities.
func (o *OrgState) HasDeveloperOrdersShape() bool {
	if !o.HasFeature(project.DeveloperOrdersShape) || !o.HasFeature(project.StandardFieldEditionDeveloper) {
		return false
	}
	return len(o.Features) == 2 || len(o.Features) == 3 && o.HasFeature("OrdersEnabled")
}

func (o *OrgState) setFeatureProfile(features []string) {
	signature := canonicalFeatureSignature(features)
	o.Features = []string{}
	if signature != "" {
		o.Features = strings.Split(signature, ",")
	}
}

func (o *OrgState) enableFeature(feature string) {
	if !o.HasFeature(feature) {
		o.Features = append(append([]string(nil), o.Features...), canonicalFeatureName(feature))
	}
}

var organizationFeatureFlagFields = []string{
	"IsMultiCurrencyEnabled", "IsChatterEnabled", "IsLightningExperienceEnabled",
	"IsSetPasswordInApiEnabled", "IsHealthCloudEnabled", "HasAnalyticsAdminPerms",
}

// Restore profiles written before org capabilities had their own storage field.
// Legacy overlay markers and synthetic flags are internal persistence formats.
func (o *OrgState) ensureFeatureProfile() {
	if o.Features == nil {
		// Only the value receiving the profile can consume the saved flags.
		// With no saved flag on a row or in the held definition there is
		// nothing to repair, so the caller keeps its own object states.
		if organizationRecordsHoldFeatureFlags(o) || organizationDefinitionHoldsFeatureFlags(o) {
			*o = o.CloneObjectsShallow(0)
		}
		o.restoreLegacyFeatureProfile()
	}
}

// HasFeatureReadOnly answers HasFeature without ever initializing the feature
// profile, so callers holding only a read lock cannot race on Organization state.
func (o *OrgState) HasFeatureReadOnly(feature string) bool {
	if o == nil {
		return false
	}
	features := o.Features
	if features == nil {
		features = o.legacyFeatureList()
	}
	return hasCanonicalFeature(features, canonicalFeatureName(feature))
}

// ResolvedFeaturesReadOnly returns the feature profile HasFeatureReadOnly
// answers from: the stored profile, or the one a legacy org's overlay markers
// and Organization flags imply. It never initializes the profile. Callers that
// admit a request with HasFeatureReadOnly must build from this same list.
func (o *OrgState) ResolvedFeaturesReadOnly() []string {
	if o == nil {
		return nil
	}
	if o.Features != nil {
		return o.Features
	}
	return o.legacyFeatureList()
}

// legacyFeatureList only reads. Resolving a name through the source-backed
// spread would install Organization, and installation asks for the feature
// profile this function is still computing.
func (o *OrgState) legacyFeatureList() []string {
	features := append([]string(nil), o.Features...)
	for _, object := range o.Objects {
		for _, feature := range strings.Split(object.Definition.Metadata[standardFieldsOverlayMarker], ",") {
			if feature != "" {
				features = append(features, feature)
			}
		}
	}
	legacyFeatures := []string{"MultiCurrency", "Chatter", "LightningExperience", "EnableSetPasswordInApi", "HealthCloud", "AnalyticsAdminPerms"}
	if name, exists := resolveObjectName(*o, "Organization"); exists {
		for _, record := range o.Objects[name].Records {
			for i, field := range organizationFeatureFlagFields {
				if value, ok := record.GetField(field); ok && value.Kind == ValueBoolean && value.Boolean {
					features = append(features, legacyFeatures[i])
				}
			}
		}
	}
	return features
}

func (o *OrgState) restoreLegacyFeatureProfile() {
	o.resolveLegacyFeatureProfile()
	clearOrganizationFeatureFlagRecords(o)
}

func (o *OrgState) resolveLegacyFeatureProfile() {
	features := o.legacyFeatureList()
	initialized := o.Features != nil
	if !initialized {
		// Installing Organization queries the profile, so publish it before
		// resolution to prevent recursive restoration.
		o.setFeatureProfile(features)
	}
	if name, exists := ResolveObjectName(*o, "Organization"); exists {
		object := o.Objects[name]
		if organizationFeatureFlagsNeedRepair(object.Definition) {
			definition, _ := EnsureMutableObjectDefinition(o, name)
			removeOrganizationFeatureFlagFields(definition)
		}
	}
	if initialized {
		// A legacy fixture import installs Organization with the destination's
		// existing profile, then merges the recovered features.
		o.setFeatureProfile(features)
	}
}

// CapturedDeveloperShapeWithoutKnowledge reports a declared Developer shape
// that the Knowledge captures cover and that has Knowledge off. Enterprise,
// unspecified and undeclared shapes cannot establish that absence. It only
// reads the profile.
func (o *OrgState) CapturedDeveloperShapeWithoutKnowledge() bool {
	if o == nil {
		return false
	}
	signature := canonicalFeatureSignature(o.ResolvedFeaturesReadOnly())
	return featureSignatureHas(signature, project.StandardFieldEditionDeveloper) &&
		standardFeaturePicklistValuesApply(signature) && !standardFeaturePicklistValuesEnabled(signature)
}

func organizationFeatureFlagsNeedRepair(definition ObjectDefinition) bool {
	if !stringsEqualFold(definition.APIName, "Organization") {
		return false
	}
	for _, field := range organizationFeatureFlagFields {
		if _, exists := ResolveFieldName(definition, "", field); exists {
			return true
		}
	}
	return false
}

func removeOrganizationFeatureFlagFields(definition *ObjectDefinition) {
	if !stringsEqualFold(definition.APIName, "Organization") {
		return
	}
	for _, field := range organizationFeatureFlagFields {
		if name, exists := ResolveFieldName(*definition, "", field); exists {
			delete(definition.Fields, name)
		}
	}
}

// organizationDefinitionHoldsFeatureFlags reports whether the held
// Organization definition still declares a saved feature flag field, which
// resolveLegacyFeatureProfile repairs in place. It only reads.
func organizationDefinitionHoldsFeatureFlags(org *OrgState) bool {
	name, exists := resolveObjectName(*org, "Organization")
	return exists && organizationFeatureFlagsNeedRepair(org.Objects[name].Definition)
}

// organizationRecordsHoldFeatureFlags reports whether an Organization row
// still carries a saved feature flag field. It only reads.
func organizationRecordsHoldFeatureFlags(org *OrgState) bool {
	name, exists := resolveObjectName(*org, "Organization")
	if !exists {
		return false
	}
	for _, record := range org.Objects[name].Records {
		for field := range record.Fields {
			for _, flag := range organizationFeatureFlagFields {
				if stringsEqualFold(field, flag) {
					return true
				}
			}
		}
	}
	return false
}

func clearOrganizationFeatureFlagRecords(org *OrgState) {
	if !organizationRecordsHoldFeatureFlags(org) {
		return
	}
	object, _ := EnsureMutableObjectRecords(org, "Organization")
	if object == nil {
		return
	}
	for id, record := range object.Records {
		record = record.Clone()
		for field := range record.Fields {
			for _, flag := range organizationFeatureFlagFields {
				if stringsEqualFold(field, flag) {
					delete(record.Fields, field)
					break
				}
			}
		}
		object.PutRecord(id, record)
	}
}
