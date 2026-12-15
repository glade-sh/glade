package storage

import (
	_ "embed"
	"strconv"
	"strings"
	"sync"
)

// The plain Developer Apex describes in the tier2 permission inventory
// capture share this checkbox inventory after accounting for the Install
// aliases. H3 captures fill in the gaps between the tier2 APIs. The API 67
// membership comes from the P0 default Apex field capture
// in standard_describe_profiles/P0/api67 and the grid chunk 10 inventory row.
//
//go:embed seeddata/developer_apex_permission_fields.tsv
var developerApexPermissionFieldRows string

var developerApexPermissionFields = sync.OnceValue(func() map[int]map[string]map[string]Field {
	all := make(map[int]map[string]map[string]Field)
	for _, api := range []int{50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67} {
		all[api] = map[string]map[string]Field{"profile": {}, "permissionset": {}}
	}
	for _, row := range strings.Split(strings.TrimSpace(developerApexPermissionFieldRows), "\n") {
		name, apis, _ := strings.Cut(row, "\t")
		profile := developerApexPermissionField("Profile", name)
		permissionSet := developerApexPermissionField("PermissionSet", name)
		for _, version := range strings.Split(apis, ",") {
			api, _ := strconv.Atoi(version)
			all[api]["profile"][strings.ToLower(name)] = profile
			all[api]["permissionset"][strings.ToLower(name)] = permissionSet
		}
	}
	for _, objects := range all {
		objects["profile"]["permissionsinstallmultiforce"] = developerApexPermissionField("Profile", "PermissionsInstallMultiforce")
		objects["permissionset"]["permissionsinstallpackaging"] = developerApexPermissionField("PermissionSet", "PermissionsInstallPackaging")
		objects["permissionset"]["permissionsetgroupid"] = developerApexPermissionField("PermissionSet", "PermissionSetGroupId")
	}
	return all
})

func developerApexPermissionField(object, name string) Field {
	if captured, known := standardDescribeFieldForName(object, name); known {
		return describeField(captured)
	}
	// The Apex query captures establish a non-null Boolean for fields
	// outside the shared catalog.
	return Field{APIName: name, Type: FieldBoolean, DisplayType: "BOOLEAN", Nillable: BoolFlag(false)}
}

// DeveloperApexPermissionFields returns the read-only permission inventory,
// keyed by lower-case field name, for a captured plain Developer source API.
func DeveloperApexPermissionFields(object string, api int) map[string]Field {
	return developerApexPermissionFields()[api][strings.ToLower(object)]
}

// DeveloperPermissionToken describes the two versioned direct-token families
// in g2p_permission_tokens. Early Apex exposes them as inaccessible Boolean
// tokens even though neither is a member of the describe map.
func DeveloperPermissionToken(object, name string, api int) (field Field, present, observed bool) {
	if api < 50 || api > 68 || (!strings.EqualFold(object, "Profile") && !strings.EqualFold(object, "PermissionSet")) {
		return Field{}, false, false
	}
	var canonical string
	var first int
	switch strings.ToLower(name) {
	case "permissionsacceptinboundbundling":
		canonical, first = "PermissionsAcceptInboundBundling", 67
	case "permissionsheadlessplatforminteractions":
		canonical, first = "PermissionsHeadlessPlatformInteractions", 68
	default:
		return Field{}, false, false
	}
	if api >= 56 && api < first {
		return Field{}, false, true
	}
	field = developerApexPermissionField(object, canonical)
	field.Type, field.DisplayType = FieldBoolean, "BOOLEAN"
	field.Nillable = BoolFlag(false)
	accessible := api >= first
	field.Accessible, field.Createable, field.Updateable = BoolFlag(accessible), BoolFlag(accessible), BoolFlag(accessible)
	return field, true, true
}

// DeveloperPermissionNameKnown checks the standard catalog and captured Apex
// inventories before rejecting an otherwise unresolved direct permission token.
func DeveloperPermissionNameKnown(object, name string) bool {
	if _, ok := standardDescribeFieldForName(object, name); ok {
		return true
	}
	key := strings.ToLower(name)
	for _, inventory := range developerApexPermissionFields() {
		if _, ok := inventory[strings.ToLower(object)][key]; ok {
			return true
		}
	}
	for field := range StandardAPI68DescribeFields("P0", object, true) {
		if strings.EqualFold(name, field) {
			return true
		}
	}
	for field := range developerAPI68PermissionFieldDefinitions()[strings.ToLower(object)] {
		if strings.EqualFold(name, field) {
			return true
		}
	}
	return false
}
