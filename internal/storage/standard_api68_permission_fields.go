package storage

import "strings"

// NATIVE permission-fields-api68 internal/apextest/testdata/conformance/permission_fields_by_shape/facets.tsv anonymous 68.0
var developerAPI68PermissionFieldLabels = map[string]string{
	"PermissionsAllowDirectAgenticWriteMode": "Bypass Agentic Validation",
	"PermissionsCanViewDataCloudQueryPlans":  "View Data 360 Query Plans",
	"PermissionsHeadlessToolkitAccess":       "Access Headless Toolkit",
	"PermissionsManageAgenticIdentity":       "Manage Agent Identity",
	"PermissionsRevAgenticApiAccess":         "Access Revenue Cloud Agentic APIs",
	"PermissionsRevAgenticApiAdminAccess":    "Administer Revenue Cloud Agentic APIs",
	"PermissionsViewAgentObservability":      "View Agent Observability",
}

// AddStandardAPI68PermissionFields extends the caller's describe delta with
// the permission fields observed on the shape's describe maps, and only those.
func AddStandardAPI68PermissionFields(fields map[string]Field, profile, object string) {
	if !HasPermissionInventory(profile, object) {
		return
	}
	for name := range fields {
		if StandardAPI68PermissionFieldHidden(profile, object, name) {
			delete(fields, name)
		}
	}
	for _, field := range ApexPermissionFields(profile, object, 68) {
		if _, supplied := fields[field.APIName]; !supplied {
			fields[field.APIName] = cloneField(field)
		}
	}
}

// StandardAPI68PermissionFieldHidden reports a captured omission on the
// Profile or PermissionSet describe surface.
func StandardAPI68PermissionFieldHidden(profile, object, field string) bool {
	key := strings.ToLower(field)
	if !strings.HasPrefix(key, "permissions") || !HasPermissionInventory(profile, object) {
		return false
	}
	_, present := ApexPermissionFields(profile, object, 68)[key]
	return !present
}
