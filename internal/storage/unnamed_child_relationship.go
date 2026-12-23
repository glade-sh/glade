package storage

import "strings"

// UnnamedStandardChildField reports a standard lookup that Salesforce gives no
// child relationship name, so none may be derived from the child label.
// NATIVE TimeSheetEntry.ReferenceRecordId internal/apextest/testdata/conformance/standard_catalog_additions/org.tsv
// NATIVE AccountPartner.ReversePartnerId internal/apextest/testdata/conformance/opportunity_partner/org.tsv
func UnnamedStandardChildField(childObject, field string) bool {
	return strings.EqualFold(childObject, "TimeSheetEntry") && strings.EqualFold(field, "ReferenceRecordId") ||
		strings.EqualFold(childObject, "AccountPartner") && strings.EqualFold(field, "ReversePartnerId")
}
