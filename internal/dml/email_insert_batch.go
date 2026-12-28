package dml

import (
	"strings"
	"unicode/utf8"

	"github.com/glade-sh/glade/internal/storage"
)

// EmailMessageSubjectLengthFailure checks the row-local Subject limit before
// the saved-Apex ToIds check or the batch-wide relationship checks.
func EmailMessageSubjectLengthFailure(record storage.Record) (Result, bool) {
	const maxLength = 3000
	subject, _ := record.GetField("Subject")
	if subject.Kind == storage.ValueString && len(subject.String) > maxLength && utf8.RuneCountInString(subject.String) > maxLength {
		err := dmlErrorf("STRING_TOO_LONG", []string{"Subject"}, "Subject: data value too large: %s (max length=%d)", subject.String, maxLength)
		return resultFromError(record.ID, err), true
	}
	return Result{}, false
}

type emailMessageGroupError struct {
	error
	missingCase bool
}

func (failure *emailMessageGroupError) Unwrap() error { return failure.error }

func (e *Engine) emailMessageMissingCase(message storage.Record) bool {
	parent, _ := message.GetField("ParentId")
	id := idFromStorageValue(parent)
	if !strings.HasPrefix(string(id), storage.StandardKeyPrefix("Case")) || storage.ValidateID(id) != nil {
		return false
	}
	_, _, exists := storage.LookupRecordByID(e.Org.Objects["Case"].Records, id)
	return !exists
}

// The normal path only needs per-row rollback. Keep a statement checkpoint
// when input length or a before-save Flow can produce an oversized relation.
func (e *Engine) emailMessageBatchNeedsRollback(rows []storage.Record) bool {
	if len(rows) < 2 {
		return false
	}
	if !e.DeferAutomation && len(e.Org.Objects["EmailMessage"].Definition.FlowRules) > 0 {
		return true
	}
	for _, row := range rows {
		if e.emailMessageMissingCase(row) {
			return true
		}
		for _, role := range emailAddressRoles {
			input, _ := row.GetField(role)
			if len(input.String) > emailRelationAddressLimit {
				return true
			}
		}
	}
	return false
}

func (e *Engine) insertEmailMessageBatch(rows []storage.Record, results []Result, stamp *string, statement insertStatement) {
	// Native performs row validation first. Only a length failure reached
	// while inserting relations invalidates the otherwise successful rows.
	snapshot := !storage.StandardObjectPrepared(e.Org, "EmailMessageRelation") ||
		(!e.DeferAutomation && hasObjectAutomation(e.Org.Objects["EmailMessage"].Definition))
	// Buffer first. The transaction then only marks this buffer, so the two
	// cannot release it out of order.
	publish := e.bufferChanges()
	finish := e.beginDMLTransaction(snapshot, true)
	failure := e.insertRows(rows, results, stamp, statement)
	if failure == nil {
		finish(nil)
		publish(true)
		return
	}
	err := finish(failure)
	publish(false)
	for i, result := range results {
		// Missing parent relationships reject the group before its recipient
		// inserts. Preserve earlier row-local errors such as an invalid Subject.
		relationLength := result.StatusCode == "STRING_TOO_LONG" && len(result.Fields) == 1 && result.Fields[0] == "RelationAddress"
		if err != failure || result.Success || relationLength {
			results[i] = resultFromError(rows[i].ID, err)
		}
	}
}
