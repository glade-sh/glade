package storage

import (
	"bytes"
	"compress/gzip"
	_ "embed"
	"encoding/json"
	"reflect"
	"slices"
	"sort"
	"strings"
	"sync"

	"github.com/glade-sh/glade/internal/project"
)

//go:embed standard_api68_describe.json.gz
var standardAPI68DescribeData []byte

// The new-object name set is generated from the sidecar so the membership
// test below never decodes the whole bundle (2.97 MB of JSON per process).
//
//go:generate python3 ../../scripts/generate-standard-api68-new-objects.py

type standardAPI68Field struct {
	Field      standardDescribeField `json:"field"`
	Anonymous  bool                  `json:"anonymous"`
	Named      bool                  `json:"named"`
	AccessRule string                `json:"access_rule"`
}

type standardAPI68Object struct {
	Status          int                                `json:"status"`
	Object          standardDescribeObject             `json:"object"`
	Fields          []standardDescribeField            `json:"fields"`
	Anonymous       bool                               `json:"anonymous"`
	Named           bool                               `json:"named"`
	FieldVisibility map[string]standardAPI68Visibility `json:"field_visibility"`
}

type standardAPI68Visibility struct {
	Anonymous bool `json:"anonymous"`
	Named     bool `json:"named"`
}

type standardAPI68Profile struct {
	Features []string                                 `json:"features"`
	Fields   map[string]map[string]standardAPI68Field `json:"fields"`
	Objects  map[string]standardAPI68Object           `json:"objects"`
}

type standardAPI68Bundle struct {
	Version  int                             `json:"version"`
	Profiles map[string]standardAPI68Profile `json:"profiles"`
}

var standardAPI68Once sync.Once
var standardAPI68Profiles map[string]standardAPI68Profile
var standardAPI68RawProfiles map[string]json.RawMessage
var standardAPI68Mu sync.Mutex

var standardAPI68ProfileSignatures map[string]string

var standardAPI68SignatureCache struct {
	once       sync.Once
	signatures map[string]string
}

// standardAPI68GeneratedSignatures maps each captured profile's canonical
// feature signature to its name from the generated feature lists, so the
// profile lookup never decodes the describe bundle.
func standardAPI68GeneratedSignatures() map[string]string {
	standardAPI68SignatureCache.once.Do(func() {
		signatures := make(map[string]string, len(standardAPI68ProfileFeatures))
		for name, features := range standardAPI68ProfileFeatures {
			signature := canonicalFeatureSignature(features)
			if _, exists := signatures[signature]; exists {
				panic("duplicate API68 profile signature")
			}
			signatures[signature] = name
		}
		standardAPI68SignatureCache.signatures = signatures
	})
	return standardAPI68SignatureCache.signatures
}

// StandardAPI68DescribeProfile selects only an exactly captured shape. A
// missing edition or an unobserved combination has no inferred profile.
func StandardAPI68DescribeProfile(features []string) (string, bool) {
	shape := standardDescribeProfileFeatures(features)
	signatures := standardAPI68GeneratedSignatures()
	signature := canonicalFeatureSignature(shape)
	if profile, ok := signatures[signature]; ok {
		return profile, true
	}
	if !featureSignatureHas(signature, "OrdersEnabled") {
		return "", false
	}
	// P5 and PU enabled orders before the project loader recorded the
	// setting in the feature signature.
	shape = slices.DeleteFunc(shape, func(feature string) bool { return canonicalFeatureName(feature) == "OrdersEnabled" })
	profile := signatures[canonicalFeatureSignature(shape)]
	if profile == "P5" || profile == "PU" {
		return profile, true
	}
	return "", false
}

// Project provenance distinguishes saved Apex routes without adding a license
// or feature to the existing standard describe profile.
func standardDescribeProfileFeatures(features []string) []string {
	features = project.WithoutDeveloperOrdersShape(features)
	shape := make([]string, 0, len(features))
	for _, feature := range features {
		switch feature {
		case project.PlainDeveloperObjectShape, project.PlainDeveloperDescribeShape:
		default:
			shape = append(shape, feature)
		}
	}
	return shape
}

// standardDescribeDefinitionFeatures holds the effective features of the
// checked-in scratch definitions behind the API 62.0 and 67.0 describe
// captures whose settings add tokens that the API 68 signatures omit.
var standardDescribeDefinitionFeatures = map[string][]string{
	"P4":               {project.StandardFieldEditionDeveloper, "Communities", "NetworksEnabled"},
	"P8":               {project.StandardFieldEditionDeveloper, "OrderManagement", "OrderManagementEnabled"},
	"P10":              {project.StandardFieldEditionDeveloper, "B2BCommerce", "Communities", "CommerceEnabled", "NetworksEnabled"},
	"P10/license-only": {project.StandardFieldEditionDeveloper, "B2BCommerce", "Communities", "NetworksEnabled"},
	"PU": {
		project.StandardFieldEditionDeveloper, "Communities", "Entitlements", "MultiCurrency", "NetworksEnabled",
		"OrderManagement", "OrderManagementEnabled", "PersonAccounts", "ProductsAndSchedules", "Quotes",
		"SalesUser", "ServiceCloud", "StateAndCountryPicklist",
	},
}

// StandardDescribeCaptureProfile selects the captured describe profile for an
// exact API 68 signature or for the effective features of a checked-in
// capture definition. Any other combination has no inferred profile.
func StandardDescribeCaptureProfile(features []string) (string, bool) {
	if profile, ok := StandardAPI68DescribeProfile(features); ok {
		return profile, true
	}
	signature := canonicalFeatureSignature(standardDescribeProfileFeatures(features))
	for name, definition := range standardDescribeDefinitionFeatures {
		if canonicalFeatureSignature(definition) == signature ||
			name == "PU" && featureSignatureHas(signature, "OrdersEnabled") &&
				canonicalFeatureSignature(append(slices.Clip(definition), "OrdersEnabled")) == signature {
			return name, true
		}
	}
	return "", false
}

func loadStandardAPI68Profile(name string) (standardAPI68Profile, bool) {
	standardAPI68Once.Do(func() {
		stream, err := gzip.NewReader(bytes.NewReader(standardAPI68DescribeData))
		if err != nil {
			panic(err)
		}
		defer stream.Close()
		var bundle struct {
			Version  int                        `json:"version"`
			Profiles map[string]json.RawMessage `json:"profiles"`
		}
		if err := json.NewDecoder(stream).Decode(&bundle); err != nil {
			panic(err)
		}
		if bundle.Version != 1 {
			panic("unsupported API68 describe sidecar version")
		}
		standardAPI68RawProfiles = bundle.Profiles
		standardAPI68Profiles = make(map[string]standardAPI68Profile)
		standardAPI68GeneratedSignatures()
	})
	standardAPI68Mu.Lock()
	defer standardAPI68Mu.Unlock()
	if profile, ok := standardAPI68Profiles[name]; ok {
		return profile, true
	}
	raw, ok := standardAPI68RawProfiles[name]
	if !ok {
		return standardAPI68Profile{}, false
	}
	var profile standardAPI68Profile
	if err := json.Unmarshal(raw, &profile); err != nil {
		panic(err)
	}
	standardAPI68Profiles[name] = profile
	return profile, true
}

// loadStandardAPI68Profiles supports validation of the complete generated catalog.
func loadStandardAPI68Profiles() map[string]standardAPI68Profile {
	loadStandardAPI68Profile("")
	profiles := make(map[string]standardAPI68Profile, len(standardAPI68RawProfiles))
	signatures := make(map[string]string, len(standardAPI68RawProfiles))
	for name := range standardAPI68RawProfiles {
		profile, _ := loadStandardAPI68Profile(name)
		signature := canonicalFeatureSignature(profile.Features)
		if _, exists := signatures[signature]; exists {
			panic("duplicate API68 profile signature")
		}
		signatures[signature] = name
		profiles[name] = profile
	}
	standardAPI68ProfileSignatures = signatures
	return profiles
}

// standardAPI68CapturedNewObject identifies objects for which a profile has a
// captured 68-only describe shape. It is used only to preserve project origin,
// not to infer object visibility in another profile. It reads the generated
// name set; only API 68 projects pay for decoding the bundle itself.
func standardAPI68CapturedNewObject(object string) bool {
	_, ok := standardAPI68NewObjectNames[strings.ToLower(strings.TrimSpace(object))]
	return ok
}

// standardAPI68BundleProfileFeatures decodes the sidecar and returns each
// profile's feature list, for the test that keeps the generated copy in step.
func standardAPI68BundleProfileFeatures() map[string][]string {
	out := map[string][]string{}
	for name, profile := range loadStandardAPI68Profiles() {
		out[name] = append([]string(nil), profile.Features...)
	}
	return out
}

// standardAPI68BundleNewObjects decodes the sidecar and returns the same set
// the generator derives, for the test that keeps the two in step.
func standardAPI68BundleNewObjects() map[string]struct{} {
	out := map[string]struct{}{}
	for _, profile := range loadStandardAPI68Profiles() {
		for object, captured := range profile.Objects {
			if captured.Status == 200 {
				out[strings.ToLower(object)] = struct{}{}
			}
		}
	}
	return out
}

// StandardAPI68ConfiguredField reports whether a pre-overlay snapshot proves
// a field was configured. A missing snapshot leaves the field's origin unknown.
func StandardAPI68ConfiguredField(definition ObjectDefinition, field string) (configured, recorded bool) {
	_, recorded = definition.Metadata[standardConfiguredPolicyFields]
	if !recorded {
		return false, false
	}
	configured = standardFieldPolicyPreservesConfiguredField(definition, field)
	// The old lean platform seed wrote this bare field before the configured
	// snapshot. A project field has a label and display type even when its XML
	// omits a label. Recognize the legacy seed without changing saved schema.
	if configured && stringsEqualFold(definition.APIName, "PermissionSet") && stringsEqualFold(field, manageProfilesAndPermsField) &&
		reflect.DeepEqual(definition.Fields[manageProfilesAndPermsField], fixtureManageProfilesAndPermsField) {
		return false, true
	}
	return configured, true
}

// StandardAPI68DescribeObject returns an owned object shape observed for the
// exact profile. A missing profile or object is not evidence of absence.
func StandardAPI68DescribeObject(profile, object string) (ObjectDefinition, bool) {
	return StandardAPI68DescribeObjectForRoute(profile, object, false)
}

// StandardAPI68DescribeObjectForRoute projects only fields observed in the
// captured source route; named-only members remain separate from REST.
func StandardAPI68DescribeObjectForRoute(profile, object string, named bool) (ObjectDefinition, bool) {
	captured, ok := loadStandardAPI68Profile(profile)
	if !ok {
		return ObjectDefinition{}, false
	}
	for name, value := range captured.Objects {
		if !strings.EqualFold(name, object) || value.Status != 200 || (named && !value.Named) || (!named && !value.Anonymous) {
			continue
		}
		def := ObjectDefinition{APIName: value.Object.Name, Label: value.Object.Label, PluralLabel: value.Object.LabelPlural, Fields: catalogFieldMap(value.Object.Name, value.Fields)}
		for field := range def.Fields {
			visible := value.FieldVisibility[field]
			if (named && !visible.Named) || (!named && !visible.Anonymous) {
				delete(def.Fields, field)
			}
		}
		for field, extra := range StandardAPI68DescribeFields(profile, name, named) {
			if _, exists := def.Fields[field]; !exists {
				def.Fields[field] = extra
			}
		}
		if value.Object.KeyPrefix != nil {
			def.KeyPrefix = *value.Object.KeyPrefix
		}
		return def, true
	}
	return ObjectDefinition{}, false
}

// StandardAPI68DescribeObjectNames returns only objects observed on the
// selected route of the exact captured profile.
func StandardAPI68DescribeObjectNames(profile string, named bool) []string {
	captured, ok := loadStandardAPI68Profile(profile)
	if !ok {
		return nil
	}
	var names []string
	for name, value := range captured.Objects {
		if value.Status == 200 && ((named && value.Named) || (!named && value.Anonymous)) {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	return names
}

// StandardAPI68DescribeFields returns owned field definitions observed for the
// exact profile and source route. It does not infer visibility in other shapes.
func StandardAPI68DescribeFields(profile, object string, named bool) map[string]Field {
	captured, ok := loadStandardAPI68Profile(profile)
	if !ok {
		return nil
	}
	out := map[string]Field{}
	for name, fields := range captured.Fields {
		if !strings.EqualFold(name, object) {
			continue
		}
		for fieldName, value := range fields {
			if (named && value.Named) || (!named && value.Anonymous) {
				out[fieldName] = describeField(value.Field)
			}
		}
		break
	}
	return out
}

// StandardAPI68DescribeAccessRule reports an explicitly captured access
// boundary for a field. Empty means this sidecar installs no special rule.
func StandardAPI68DescribeAccessRule(profile, object, field string) string {
	captured, ok := loadStandardAPI68Profile(profile)
	if !ok {
		return ""
	}
	for name, fields := range captured.Fields {
		if !strings.EqualFold(name, object) {
			continue
		}
		for fieldName, value := range fields {
			if strings.EqualFold(fieldName, field) {
				return value.AccessRule
			}
		}
	}
	return ""
}
