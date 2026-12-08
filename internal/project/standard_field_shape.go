package project

import (
	"encoding/json"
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

// PlainDeveloperObjectShape marks a consuming project whose every declaration
// is a captured plain Developer shape (plain_global_describe org P and org S).
// Only then does the native plain object inventory establish object absence.
const PlainDeveloperObjectShape = "__glade_plain_developer_objects"

// DeveloperOrdersShape identifies the Developer capture with only the Orders setting enabled.
const DeveloperOrdersShape = "__glade_developer_orders"

// WithoutDeveloperOrdersShape returns the feature profile used before Orders
// provenance was recorded. Other policy markers keep their existing meaning.
func WithoutDeveloperOrdersShape(features []string) []string {
	if !slices.Contains(features, DeveloperOrdersShape) {
		return features
	}
	return slices.DeleteFunc(slices.Clone(features), func(feature string) bool { return feature == DeveloperOrdersShape })
}

// PlainDeveloperDescribeShape identifies the narrower definition captured for field describes.
const PlainDeveloperDescribeShape = "__glade_plain_developer_describe"

// StandardFieldPolicyFeatures augments the effective project's positive feature
// evidence with its field-policy certainty. Only the consuming project's own
// declaration establishes its target shape. Dependency development definitions
// supply positive capabilities, never proof that the consumer lacks a field.
func StandardFieldPolicyFeatures(p Project) []string {
	features := EffectiveOrgShapeFeatures(p)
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
