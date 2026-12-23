package storage

import (
	_ "embed"
	"maps"
	"slices"
	"strconv"
	"strings"
	"sync"
)

// The permission fields that the Profile and PermissionSet describe maps of a
// plain Developer org hold, with their source API versions.
// NATIVE permission-fields-by-shape internal/apextest/testdata/conformance/permission_fields_by_shape/org.tsv anonymous 50.0-68.0
//
//go:embed seeddata/developer_apex_permission_fields.tsv
var developerApexPermissionFieldRows string

// The fields that other org shapes hold in addition (+) or do not hold (-),
// with the shapes, the first and last source API version and the label of an
// added field. A shape without rows has the plain Developer fields.
//
//go:embed seeddata/shape_permission_fields.tsv
var shapePermissionFieldRows string

type permissionInventoryKey struct {
	profile, object string
	api             int
}

var permissionInventoryNames = sync.OnceValue(func() map[permissionInventoryKey]map[string]string {
	all := make(map[permissionInventoryKey]map[string]string)
	for _, row := range strings.Split(strings.TrimSpace(developerApexPermissionFieldRows), "\n") {
		name, apis, _ := strings.Cut(row, "\t")
		for _, version := range strings.Split(apis, ",") {
			api, _ := strconv.Atoi(version)
			key := permissionInventoryKey{profile: "P0", api: api}
			if all[key] == nil {
				all[key] = make(map[string]string)
			}
			all[key][strings.ToLower(name)] = name
		}
	}
	for _, row := range strings.Split(strings.TrimRight(shapePermissionFieldRows, "\n"), "\n") {
		columns := strings.Split(row, "\t")
		name := columns[0]
		first, _ := strconv.Atoi(columns[3])
		last, _ := strconv.Atoi(columns[4])
		for _, profile := range strings.Split(columns[2], ",") {
			for api := 50; api <= 68; api++ {
				key := permissionInventoryKey{profile: profile, api: api}
				if all[key] == nil {
					all[key] = maps.Clone(all[permissionInventoryKey{profile: "P0", api: api}])
				}
				if api < first || api > last {
					continue
				}
				if columns[1] == "-" {
					delete(all[key], strings.ToLower(name))
				} else {
					all[key][strings.ToLower(name)] = name
				}
			}
		}
	}
	// Without the networks setting this org has all but the community fields.
	for api := 50; api <= 68; api++ {
		names := maps.Clone(all[permissionInventoryKey{profile: "PU", api: api}])
		plain := all[permissionInventoryKey{profile: "P0", api: api}]
		for name := range all[permissionInventoryKey{profile: "P4", api: api}] {
			if _, ok := plain[name]; !ok {
				delete(names, name)
			}
		}
		all[permissionInventoryKey{profile: "PU" + withoutNetworks, api: api}] = names
	}
	return all
})

// withoutNetworks marks a shape whose org has the networks setting off.
const withoutNetworks = "/without-networks"

// shapePermissionFieldLabels gives the captured labels of the fields that only
// some org shapes have.
var shapePermissionFieldLabels = sync.OnceValue(func() map[string]string {
	labels := make(map[string]string)
	for _, row := range strings.Split(strings.TrimRight(shapePermissionFieldRows, "\n"), "\n") {
		if columns := strings.Split(row, "\t"); columns[5] != "" {
			labels[columns[0]] = columns[5]
		}
	}
	return labels
})

// permissionInventoryProfile names the shape whose permission rows apply. A
// shape outside the captures has none.
// NATIVE license-only-permissions internal/apextest/testdata/conformance/permission_fields_by_shape/org.tsv anonymous 50.0-68.0
func permissionInventoryProfile(profile string) string {
	switch profile {
	case "P0", "P1", "P2", "P3", "P5", "P6", "P7", "P9":
		return "P0"
	case "P4", "P8", "P10", "P11", "PU", "PU" + withoutNetworks:
		return profile
	case "P10/license-only":
		return "P4"
	}
	return ""
}

// PermissionProfile names the shape whose permission rows apply to an org of a
// described shape. The community and store permissions come with the networks
// setting, not with the Communities or commerce feature.
// NATIVE communities-without-networks internal/apextest/testdata/conformance/permission_fields_by_shape/org.tsv anonymous 50.0-68.0
func PermissionProfile(profile string, features []string) string {
	if hasCanonicalFeature(features, "NetworksEnabled") {
		return profile
	}
	switch profile {
	case "P4", "P10", "P10/license-only":
		return "P0"
	case "PU":
		return profile + withoutNetworks
	}
	return profile
}

// PermissionCaptureProfile names the shape whose permission rows apply to an
// org with these features.
func PermissionCaptureProfile(features []string) (string, bool) {
	profile, known := StandardDescribeCaptureProfile(features)
	if !known {
		// The describe captures of some shapes have the networks setting on.
		profile, known = StandardDescribeCaptureProfile(append(slices.Clip(features), "NetworksEnabled"))
	}
	return PermissionProfile(profile, features), known
}

var permissionInventoryFields sync.Map

// HasPermissionInventory reports an object whose permission fields are
// captured for every known org shape.
func HasPermissionInventory(profile, object string) bool {
	return permissionInventoryProfile(profile) != "" && (strings.EqualFold(object, "Profile") || strings.EqualFold(object, "PermissionSet"))
}

// ApexPermissionFields returns the read-only permission inventory of an org
// shape at a source API version, keyed by lower-case field name.
func ApexPermissionFields(profile, object string, api int) map[string]Field {
	if api < 50 || api > 68 || !HasPermissionInventory(profile, object) {
		return nil
	}
	key := permissionInventoryKey{profile: permissionInventoryProfile(profile), object: strings.ToLower(object), api: api}
	if fields, ok := permissionInventoryFields.Load(key); ok {
		return fields.(map[string]Field)
	}
	aliases := []string{"PermissionsInstallMultiforce"}
	objectName := "Profile"
	if key.object == "permissionset" {
		objectName = "PermissionSet"
		aliases = []string{"PermissionsInstallPackaging", "PermissionSetGroupId"}
	}
	names := permissionInventoryNames()[permissionInventoryKey{profile: key.profile, api: api}]
	fields := make(map[string]Field, len(names)+len(aliases))
	for lower, name := range names {
		fields[lower] = apexPermissionField(objectName, name, api)
	}
	for _, name := range aliases {
		fields[strings.ToLower(name)] = apexPermissionField(objectName, name, api)
	}
	stored, _ := permissionInventoryFields.LoadOrStore(key, fields)
	return stored.(map[string]Field)
}

// PermissionFieldWithFlags gives a permission field of Profile or
// PermissionSet the describe flags that all of them have in a source API
// version. PermissionSetGroupId is a lookup, not a permission.
// NATIVE permission-field-flags internal/apextest/testdata/conformance/permission_fields_by_shape/describe_flags/org.tsv anonymous 50.0-68.0
func PermissionFieldWithFlags(field Field, object string, api int) Field {
	if strings.EqualFold(field.APIName, "PermissionSetGroupId") {
		return field
	}
	field.Nillable, field.DefaultedOnCreate = BoolFlag(false), BoolFlag(false)
	field.Createable = BoolFlag(api > 52 || !strings.EqualFold(object, "Profile"))
	field.Updateable, field.Filterable = BoolFlag(true), BoolFlag(true)
	field.Sortable, field.Groupable, field.Permissionable = BoolFlag(false), BoolFlag(false), BoolFlag(false)
	field.Aggregatable = BoolFlag(false)
	return field
}

func apexPermissionField(object, name string, api int) Field {
	if captured, known := standardDescribeFieldForName(object, name); known {
		return PermissionFieldWithFlags(describeField(captured), object, api)
	}
	if name == "PermissionSetGroupId" {
		// The lookup shares the permission prefix, not the Boolean type.
		// NATIVE internal/apextest/testdata/conformance/profile_permissions_system_administrator/tier2/org.tsv istest 50.0-68.0
		if entry, ok := standardObjectCatalogEntryForName(object); ok {
			if field, ok := entry.Definition.Fields[name]; ok {
				return cloneField(field)
			}
		}
	}
	// The Apex query captures establish a Boolean for fields outside the
	// shared catalog.
	field := Field{APIName: name, Type: FieldBoolean, DisplayType: "BOOLEAN"}
	label, measured := developerAPI68PermissionFieldLabels[name]
	if !measured {
		label = shapePermissionFieldLabels()[name]
	}
	field.Label = label
	return PermissionFieldWithFlags(field, object, api)
}

var permissionFirstVersions sync.Map

// permissionFieldFirstVersions gives the first source API version whose
// describe map holds each permission field of the shape.
func permissionFieldFirstVersions(profile, object string) map[string]int {
	key := permissionInventoryKey{profile: permissionInventoryProfile(profile), object: strings.ToLower(object)}
	if first, ok := permissionFirstVersions.Load(key); ok {
		return first.(map[string]int)
	}
	first := make(map[string]int)
	for api := 68; api >= 50; api-- {
		for name := range ApexPermissionFields(profile, object, api) {
			first[name] = api
		}
	}
	stored, _ := permissionFirstVersions.LoadOrStore(key, first)
	return stored.(map[string]int)
}

// otherShapePermissionField reports a field that only some org shapes have.
func otherShapePermissionField(key string) bool {
	for _, row := range strings.Split(shapePermissionFieldRows, "\n") {
		if name, _, _ := strings.Cut(row, "\t"); strings.EqualFold(name, key) {
			return true
		}
	}
	return false
}

// PermissionTokenName reports a name that PermissionToken can answer for. Field
// lookups ask for every field of every object, so it must not allocate.
func PermissionTokenName(object, name string) bool {
	const prefix = "permissions"
	return len(name) > len(prefix) && strings.EqualFold(name[:len(prefix)], prefix) &&
		(strings.EqualFold(object, "Profile") || strings.EqualFold(object, "PermissionSet"))
}

// PermissionToken tells whether Apex of a source API version knows a
// permission field of Profile or PermissionSet in an org shape, and how it
// describes it. Apex knows the fields of the describe map. Before API 56 it
// also knows each field that another version has, as an inaccessible Boolean
// outside the map. The answer is not observed for a name that
// no captured inventory holds and for an org shape without one.
// NATIVE permission-token-versions internal/apextest/testdata/conformance/permission_fields_by_shape/tokens.tsv istest 50.0-68.0
func PermissionToken(profile, object, name string, api int) (field Field, present, observed bool) {
	if !PermissionTokenName(object, name) {
		return Field{}, false, false
	}
	key := strings.ToLower(name)
	if api < 50 || api > 68 || !strings.HasPrefix(key, "permissions") || strings.Contains(key, ".") || strings.Contains(key, "__") ||
		!HasPermissionInventory(profile, object) {
		return Field{}, false, false
	}
	field, accessible := ApexPermissionFields(profile, object, api)[key]
	if !accessible {
		first := permissionFieldFirstVersions(profile, object)[key]
		if api >= 56 || first == 0 {
			return Field{}, false, first != 0 || otherShapePermissionField(key)
		}
		field = ApexPermissionFields(profile, object, first)[key]
	}
	field = cloneField(field)
	if key != "permissionsetgroupid" {
		field.Type, field.DisplayType = FieldBoolean, "BOOLEAN"
	}
	field.Accessible = BoolFlag(accessible)
	if !accessible {
		field.Createable, field.Updateable = BoolFlag(false), BoolFlag(false)
	}
	return field, true, true
}

// PermissionNameKnown checks the standard catalog and the captured Apex
// inventories before an otherwise unresolved permission token is rejected.
func PermissionNameKnown(profile, object, name string) bool {
	if _, ok := standardDescribeFieldForName(object, name); ok {
		return true
	}
	_, _, observed := PermissionToken(profile, object, name, 68)
	return observed
}
