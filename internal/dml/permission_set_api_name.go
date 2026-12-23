package dml

import (
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

const permissionSetAPINameMessage = "API Name: The Permission Set API Name can only contain underscores and alphanumeric characters. It must be unique, begin with a letter, not include spaces, not end with an underscore, and not contain two consecutive underscores."

// validatePermissionSetAPIName rejects a PermissionSet insert or update whose
// supplied Name breaks the API name rules. Native PsaLoadedProbe rows
// setNameInserts, setNameUpdates and setNamePairThrow (istest) and
// psa_loaded_anon (anonymous), APIs 50.0, 62.0, 66.0, 67.0 and 68.0, reject a
// space, a hyphen, a leading digit, a trailing underscore and two consecutive
// underscores, and accept letters, digits and single underscores. Native
// PswName nameValues (permission_set_loaded_routes/org.tsv:2-4) and PswNonAscii
// (permission_set_api_name_non_ascii/org.tsv:2-4), istest 50.0, 62.0 and 68.0,
// also reject '.', '$', '#', a quote and every non-ASCII character. Empty and
// over-long names keep their own errors. Uniqueness has no row and keeps the
// earlier behavior. An update checks Name only when the statement supplies it.
func validatePermissionSetAPIName(objectName string, record storage.Record) error {
	if !strings.EqualFold(objectName, "PermissionSet") {
		return nil
	}
	value, supplied := record.GetField("Name")
	if !supplied || value.Kind != storage.ValueString || permissionSetAPINameAccepted(value.String) {
		return nil
	}
	return dmlErrorf("FIELD_INTEGRITY_EXCEPTION", []string{"Name"}, "%s", permissionSetAPINameMessage)
}

func permissionSetAPINameAccepted(name string) bool {
	if name == "" {
		return true
	}
	first := name[0]
	if !(first >= 'a' && first <= 'z' || first >= 'A' && first <= 'Z') {
		return false
	}
	if strings.HasSuffix(name, "_") || strings.Contains(name, "__") {
		return false
	}
	for i := 0; i < len(name); i++ {
		c := name[i]
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '_') {
			return false
		}
	}
	return true
}
