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
