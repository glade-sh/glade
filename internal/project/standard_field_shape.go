package project

import (
	"encoding/json"
	"errors"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/config"
	"github.com/glade-sh/glade/internal/inputview"
)

// UnspecifiedStandardFieldShape is an internal overlay-policy token, not an org
// capability. It keeps absence in a partial source tree distinct from absence
// in an explicitly declared org. It travels with feature signatures so schema,
// semantic and persisted-runtime caches cannot mix the two interpretations.
const UnspecifiedStandardFieldShape = "__glade_unspecified_standard_field_shape"

// Edition markers are internal schema identity, not Salesforce features.
const (
	StandardFieldEditionDeveloper  = "__glade_edition_developer"
	StandardFieldEditionEnterprise = "__glade_edition_enterprise"
	StandardFieldEditionOther      = "__glade_edition_other"
)

// OrdersDisabled marks an explicit setting in the consuming project's org definition.
const OrdersDisabled = "__glade_orders_disabled"

// QuotesDisabled tells an existing org shape to apply a deployed Quotes
// disable when it merges the consuming project's capabilities.
const QuotesDisabled = "__glade_quotes_disabled"

// PlainDeveloperObjectShape marks a consuming project whose every declaration
// is a captured plain Developer shape (plain_global_describe org P and org S).
// Only then does the native plain object inventory establish object absence.
const PlainDeveloperObjectShape = "__glade_plain_developer_objects"

// DeveloperOrdersShape identifies the Developer capture with only the Orders setting enabled.
const DeveloperOrdersShape = "__glade_developer_orders"

// DeveloperWithoutPortalFieldsShape marks a consuming project whose every
// declaration is a Developer definition captured without the portal fields of
// User and UserRole. It says nothing else about the org.
const DeveloperWithoutPortalFieldsShape = "__glade_developer_without_portal_fields"

// WithoutPortalFieldsShape returns the feature profile without that marker, for
// comparisons with a whole captured profile.
func WithoutPortalFieldsShape(features []string) []string {
	if !slices.Contains(features, DeveloperWithoutPortalFieldsShape) {
		return features
	}
	return slices.DeleteFunc(slices.Clone(features), func(feature string) bool { return feature == DeveloperWithoutPortalFieldsShape })
}

// portalFieldsAbsentDefinitions holds the captured definitions, besides the
// plain one, whose org has no User.IsPortalEnabled, User.PortalRole or
// UserRole.PortalRole: the sorted features, then the settings.
// NATIVE developer_portal_fields_by_shape/org.tsv anonymous 50.0-68.0
var portalFieldsAbsentDefinitions = map[string]bool{
	`communities {}`:             true,
	`multicurrency {}`:           true,
	`personaccounts {}`:          true,
	`stateandcountrypicklist {}`: true,
	` {"orderSettings":{"enableOrders":true},"quoteSettings":{"enableQuote":true}}`:                         true,
	`productsandschedules {"productSettings":{"enableQuantitySchedule":true,"enableRevenueSchedule":true}}`: true,
	`entitlements {"entitlementSettings":{"enableEntitlements":true}}`:                                      true,
	`ordermanagement {"orderManagementSettings":{"enableOrderManagement":true}}`:                            true,
	`communities,entitlements,multicurrency,ordermanagement,personaccounts,productsandschedules,salesuser,servicecloud,stateandcountrypicklist ` +
		`{"entitlementSettings":{"enableEntitlements":true},"orderManagementSettings":{"enableOrderManagement":true},` +
		`"orderSettings":{"enableOrders":true},"productSettings":{"enableQuantitySchedule":true,"enableRevenueSchedule":true},` +
		`"quoteSettings":{"enableQuote":true}}`: true,
}

// portalFieldsAbsentDefinition reports exactly one of those definitions. Any
// other key, feature or setting makes it a shape no capture shows.
func portalFieldsAbsentDefinition(data []byte) bool {
	var definition map[string]json.RawMessage
	if json.Unmarshal(data, &definition) != nil {
		return false
	}
	var features scratchFeatureNames
	settings := map[string]any{}
	for key, raw := range definition {
		switch key {
		case "orgName", "description", "edition":
		case "features":
			if json.Unmarshal(raw, &features) != nil {
				return false
			}
		case "settings":
			if json.Unmarshal(raw, &settings) != nil {
				return false
			}
		default:
			return false
		}
	}
	names := make([]string, 0, len(features))
	for _, feature := range features {
		names = append(names, strings.ToLower(strings.TrimSpace(feature)))
	}
	slices.Sort(names)
	canonical, err := json.Marshal(settings)
	return err == nil && portalFieldsAbsentDefinitions[strings.Join(slices.Compact(names), ",")+" "+string(canonical)]
}

// WithoutDeveloperOrdersShape returns the feature profile used by captures
// that predate recording the Orders setting as a capability.
func WithoutDeveloperOrdersShape(features []string) []string {
	features = WithoutPortalFieldsShape(features)
	if !slices.Contains(features, DeveloperOrdersShape) {
		return features
	}
	return slices.DeleteFunc(slices.Clone(features), func(feature string) bool {
		return feature == DeveloperOrdersShape || strings.EqualFold(feature, "OrdersEnabled")
	})
}

// PlainDeveloperDescribeShape identifies the narrower definition captured for field describes.
const PlainDeveloperDescribeShape = "__glade_plain_developer_describe"

// StandardFieldPolicyFeatures augments the effective project's positive feature
// evidence with its field-policy certainty. Only the consuming project's own
// declaration establishes its target shape. Dependency development definitions
// supply positive capabilities, never proof that the consumer lacks a field.
func StandardFieldPolicyFeatures(p Project) []string {
	var deployed scratchOrgDefinition
	features := effectiveOrgShapeFeatures(p, &deployed)
	// The consumer's deployed settings apply to the combined org, including dependencies.
	// An excluded copy can mask a deployed enable in the positive evidence scan.
	for _, feature := range scratchSettingsFeatures(deployed.Settings) {
		if (feature == "Quotes" || feature == "OrdersEnabled") && !slices.Contains(features, feature) {
			features = append(features, feature)
		}
	}
	quoteSettings, _ := deployed.Settings["quoteSettings"].(map[string]any)
	if quoteSettings["enableQuote"] == false {
		features = slices.DeleteFunc(features, func(feature string) bool { return strings.EqualFold(feature, "Quotes") })
		features = append(features, QuotesDisabled)
	}
	if rootOrdersDisabled(p, deployed) {
		features = slices.DeleteFunc(features, func(feature string) bool { return strings.EqualFold(feature, "OrdersEnabled") })
		features = append(features, OrdersDisabled)
	}
	if edition := standardFieldRootEdition(p.inputs, p.Root); edition != "" {
		features = append(features, edition)
	}
	if p.Root == "" || declaresStandardFieldShape(p.inputs, p.Root) {
		if shape := capturedDeveloperObjectShape(p); shape != "" {
			features = append(features, shape)
			if shape == PlainDeveloperObjectShape && hasDefaultScratchSettings(p.inputs, p.Root, true) {
				features = append(features, PlainDeveloperDescribeShape)
			}
		}
		return features
	}
	return append(features, UnspecifiedStandardFieldShape)
}

// Only settings in the consuming project's deployable package source override
// the scratch defaults. Policy callers can supply just the project root.
func deployablePolicySettingsFiles(p Project, files []string) []string {
	if len(p.PackageDirectories) == 0 {
		descriptor, _ := readProjectDescriptorFiles(p.Root, p.inputs)
		p.PackageDirectories = descriptor.sfdx.PackageDirectories
	}
	roots := p.PackageRoots()
	ignore := newForceIgnoreSet()
	ignore.inputs = p.inputs
	return slices.DeleteFunc(files, func(file string) bool {
		for _, root := range roots {
			rel, err := filepath.Rel(root, file)
			if err == nil && filepath.IsLocal(rel) && p.IncludesSourcePath(root, rel) {
				return ignore.Ignored(file)
			}
		}
		return true
	})
}

// A missing setting or conflicting scratch definitions do not establish that
// orders are disabled. A deployed source setting overrides the scratch setting.
func rootOrdersDisabled(p Project, deployed scratchOrgDefinition) bool {
	if p.Root == "" {
		return false
	}
	enabled := func(def scratchOrgDefinition) (bool, bool) {
		return nestedBoolBlockFold(def.Settings, "orderSettings", "enableOrders")
	}
	if value, specified := enabled(deployed); specified {
		return !value
	}
	disabled := false
	for _, path := range scratchOrgConfigFiles(p.inputs, p.Root) {
		data, err := p.ReadFile(path)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		var def scratchOrgDefinition
		if err != nil || json.Unmarshal(data, &def) != nil {
			return false
		}
		if value, specified := enabled(def); !specified || value {
			return false
		}
		disabled = true
	}
	return disabled
}

// Only the consuming project's declaration can identify its edition. If the
// root contains conflicting declarations, preserve uncertainty.
func standardFieldRootEdition(v *inputview.View, root string) string {
	if root == "" {
		return ""
	}
	edition := ""
	for _, path := range scratchOrgConfigFiles(v, root) {
		data, err := v.ReadFile(path)
		if err != nil {
			continue
		}
		var definition struct {
			Edition string `json:"edition"`
		}
		if json.Unmarshal(data, &definition) != nil || strings.TrimSpace(definition.Edition) == "" {
			continue
		}
		current := StandardFieldEditionOther
		switch strings.ToLower(strings.TrimSpace(definition.Edition)) {
		case "developer":
			current = StandardFieldEditionDeveloper
		case "enterprise":
			current = StandardFieldEditionEnterprise
		}
		if edition != "" && edition != current {
			return ""
		}
		edition = current
	}
	return edition
}

func declaresStandardFieldShape(v *inputview.View, root string) bool {
	if cfg, _, err := config.LoadNearestWithInputs(root, v); err == nil && cfg.Org.Features != nil {
		return true
	}
	for _, path := range scratchOrgConfigFiles(v, root) {
		data, err := v.ReadFile(path)
		if err != nil {
			continue
		}
		var definition struct {
			Edition  string              `json:"edition"`
			Features scratchFeatureNames `json:"features"`
			Settings map[string]any      `json:"settings"`
		}
		if json.Unmarshal(data, &definition) == nil && (definition.Edition != "" || definition.Features != nil || definition.Settings != nil) {
			return true
		}
	}
	return false
}

// Distinguish the captured object inventory from the Orders-enabled capture,
// whose saved field traversal was measured without the full object inventory.
func capturedDeveloperObjectShape(p Project) string {
	if standardFieldRootEdition(p.inputs, p.Root) != StandardFieldEditionDeveloper {
		return ""
	}
	if roots := effectiveOrgShapeRoots(p); len(roots) != 1 {
		return ""
	}
	if cfg, _, err := config.LoadNearestWithInputs(p.Root, p.inputs); err == nil && len(cfg.Org.Features) > 0 {
		return ""
	}
	settings, personAccounts := orgShapeEvidenceScan(p.inputs, p.Root)
	if len(personAccounts) != 0 {
		return ""
	}
	if _, ok := sourceSettingsDefinitionFromFiles(p.inputs, settings); ok {
		return ""
	}
	shape := ""
	for _, path := range scratchOrgConfigFiles(p.inputs, p.Root) {
		data, err := p.ReadFile(path)
		if err != nil {
			continue
		}
		current := developerDefinitionShape(data)
		if current == "" && portalFieldsAbsentDefinition(data) {
			current = DeveloperWithoutPortalFieldsShape
		}
		if current == "" || shape != "" && current != shape {
			return ""
		}
		shape = current
	}
	return shape
}

func developerDefinitionShape(data []byte) string {
	var definition map[string]json.RawMessage
	if json.Unmarshal(data, &definition) != nil {
		return ""
	}
	shape := PlainDeveloperObjectShape
	otherOverrides := false
	for key, raw := range definition {
		switch key {
		case "orgName", "description", "edition":
		case "country", "language":
			otherOverrides = true
		case "features":
			var features scratchFeatureNames
			if json.Unmarshal(raw, &features) != nil {
				return ""
			}
			for _, feature := range features {
				otherOverrides = true
				if !strings.EqualFold(strings.TrimSpace(feature), "EnableSetPasswordInApi") {
					return ""
				}
			}
		case "settings":
			var settings map[string]map[string]any
			if json.Unmarshal(raw, &settings) != nil {
				return ""
			}
			for group, values := range settings {
				if strings.EqualFold(group, "orderSettings") && len(settings) == 1 && len(values) == 1 && values["enableOrders"] == true {
					shape = DeveloperOrdersShape
					continue
				}
				otherOverrides = true
				if group != "lightningExperienceSettings" {
					return ""
				}
				for name, value := range values {
					if name != "enableS1DesktopEnabled" || value != true {
						return ""
					}
				}
			}
		default:
			return ""
		}
	}
	if shape == DeveloperOrdersShape && otherOverrides {
		return ""
	}
	return shape
}

// Both captures used the default Developer settings. The field describe
// capture declared empty features and settings. The DML capture omitted them.
func hasDefaultScratchSettings(v *inputview.View, root string, requireExplicit bool) bool {
	for _, path := range scratchOrgConfigFiles(v, root) {
		data, err := v.ReadFile(path)
		if err != nil {
			continue
		}
		var definition map[string]json.RawMessage
		if json.Unmarshal(data, &definition) != nil {
			return false
		}
		featuresRaw, hasFeatures := definition["features"]
		settingsRaw, hasSettings := definition["settings"]
		if requireExplicit && (!hasFeatures || !hasSettings) {
			return false
		}
		if string(featuresRaw) == "null" || string(settingsRaw) == "null" {
			return false
		}
		for key, raw := range definition {
			switch key {
			case "orgName", "description", "edition":
			case "features":
				var features scratchFeatureNames
				if json.Unmarshal(raw, &features) != nil || len(features) != 0 {
					return false
				}
			case "settings":
				var settings map[string]any
				if json.Unmarshal(raw, &settings) != nil || len(settings) != 0 {
					return false
				}
			default:
				return false
			}
		}
	}
	return true
}
