package sema

import (
	"strings"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/typesys"
)

// Custom metadata exposes SystemModstamp in saved Apex starting at API 56.
func metadataStampUnavailable(api int, object, field string) bool {
	return api >= 50 && api < 56 && semaHasAPISuffixFold(object, "__mdt") && strings.EqualFold(field, "SystemModstamp")
}

func savedMetadataStampFieldUnavailable(typ typesys.TypeSymbol, object, field string, model *semaTypeMemberView) bool {
	if !strings.EqualFold(field, "SystemModstamp") || !metadataStampUnavailable(savedStandardObjectAPI(typ, model), object, field) {
		return false
	}
	members, _, known := semaLookupTypeMembers(model, object)
	return known && members.sobject
}

func metadataStampFieldDiagnostic(typ typesys.TypeSymbol, field string, start int, source string) diagnostic.Diagnostic {
	message := "Variable does not exist: " + field
	return diagnostic.Diagnostic{
		Severity: diagnostic.Error, Code: historicalApexFieldDiagnostic,
		Message: message, NativeMessage: message, File: typ.File,
		Range: semaRange(source, start, start+len(field)), HasNativeTokenRange: true,
	}
}
