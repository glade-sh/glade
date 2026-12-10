package vm

import (
	"strings"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/dml"
	"github.com/glade-sh/glade/internal/storage"
)

// Saved Apex checks ToIds in user mode. API 67 makes that mode the default,
// including for saved async work. Direct anonymous DML accepts the list.
func (vm *VM) emailRecipientInsertFailures(op, resolvedMode string, records []storage.Record, allowFieldTruncation, validateRecipientIDs bool) ([]dml.Result, error) {
	major, known := apexversion.Major(vm.currentSourceExecutionPolicy().APIVersion)
	if !known || resolvedMode != "USER_MODE" || vm.inTopLevelAnonymousSource() {
		return nil, nil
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
		// In an API 68 all-or-none insert, malformed recipient IDs surface
		// before the list of per-row DML validation errors is returned.
		if major == 68 && validateRecipientIDs {
			for _, recipient := range recipients.List {
				if recipient.Kind == storage.ValueString {
					if _, err := vm.coerceStringToID(String(recipient.String)); err != nil {
						return nil, err
					}
				}
			}
		}
		if failures == nil {
			failures = make([]dml.Result, len(records))
			for j := range failures {
				failures[j].Success = true
			}
		}
		failures[i] = vm.emailRecipientInsertFailure(record, major, allowFieldTruncation)
		failures[i].UpsertCreated = op == "upsert"
	}
	return failures, nil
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
