package vm

import (
	"strings"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/dml"
	"github.com/glade-sh/glade/internal/storage"
)

// The API version of the DML source controls the ToIds check. Saved Apex
// rejects lists from API 67 onward, including when called from anonymous
// Apex. Direct anonymous DML accepts them through API 68.
func (vm *VM) emailRecipientInsertFailures(records []storage.Record, allowFieldTruncation bool) []dml.Result {
	major, known := apexversion.Major(vm.currentSourceExecutionPolicy().APIVersion)
	if !known || (major != 67 && major != 68) || (vm.currentClass == "" && vm.currentMethod.ClassName == "" && !vm.currentTrigger && vm.testContext == nil) {
		return nil
	}
	var failures []dml.Result
	for i, record := range records {
		if record.ID != "" || !strings.EqualFold(record.Object, "EmailMessage") {
			continue
		}
		recipients, present := record.GetField("ToIds")
		if !present || recipients.Kind != storage.ValueList {
			continue
		}
		if failures == nil {
			failures = make([]dml.Result, len(records))
			for j := range failures {
				failures[j].Success = true
			}
		}
		failures[i] = vm.emailRecipientInsertFailure(record, major, allowFieldTruncation)
	}
	return failures
}

func (vm *VM) emailRecipientInsertFailure(record storage.Record, api int, allowFieldTruncation bool) dml.Result {
	// In the API 68 mixed-invalid capture, a wrongly typed parent precedes
	// Subject length, then ToIds. Missing and deleted Case IDs reach ToIds.
	if api == 68 {
		parent, _ := record.GetField("ParentId")
		if id := storageValueIDText(parent); len(id) >= 3 {
			if object, known := vm.sObjectNameForIDPrefix(id[:3]); known && object != "Case" {
				return dmlFailure("", "Case ID: id value of incorrect type: "+storage.ID18(id),
					"FIELD_INTEGRITY_EXCEPTION", []string{"ParentId"})
			}
		}
	}
	if !allowFieldTruncation {
		if failure, tooLong := dml.EmailMessageSubjectLengthFailure(record); tooLong {
			return failure
		}
	}
	return dmlFailure("", "invalid junction id-list: Must use a String[] or List<String> value to update ToIds.",
		"FIELD_INTEGRITY_EXCEPTION", []string{"ToIds"})
}
