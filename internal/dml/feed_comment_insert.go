package dml

import (
	"fmt"
	"math/rand/v2"
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

// saveRoute describes the statement that saves a row: how many consecutive
// rows of the row's type it holds, and whether it is a partial save. The
// platform's internal error codes depend on both.
type saveRoute struct {
	rows    int
	partial bool
}

// saveRouteFrom describes the run of rows of one type that starts at index.
func (e *Engine) saveRouteFrom(records []storage.Record, index int) saveRoute {
	last := index + 1
	for last < len(records) && strings.EqualFold(records[last].Object, records[index].Object) {
		last++
	}
	return saveRoute{rows: last - index, partial: e.Options.PartialSave}
}

// internalSaveFault is an uncatchable platform error that ends the statement.
func internalSaveFault(code int) error {
	return dmlError{
		code:          "UNKNOWN_EXCEPTION",
		message:       fmt.Sprintf("Internal Salesforce Error: %d-%d (%d) (%d)", rand.Int32(), 1+rand.Int32N(9_999_999), code, code),
		platformFault: true, platformFaultMessageOnly: true,
	}
}

// OutgoingEmailObject reports an object only the send-email quick action
// creates.
func OutgoingEmailObject(object string) bool {
	return strings.EqualFold(object, "OutgoingEmail") || strings.EqualFold(object, "OutgoingEmailRelation")
}

// outgoingEmailInsertFailure refuses every Apex insert of the send-email
// quick action's own objects. One row reports the refusal; a run of two or
// more rows of one type is an internal error on either save form.
//
// NATIVE null_order_setup/org.tsv L4Oer istest 50.0-68.0.
func outgoingEmailInsertFailure(object string, route saveRoute) error {
	if !OutgoingEmailObject(object) {
		return nil
	}
	switch {
	case route.rows == 1:
		return dmlErrorf("INVALID_OPERATION", nil, "Only creating Outgoing Email entities via the SendEmail Quick Action is supported.")
	case route.partial:
		return internalSaveFault(-1631003020)
	}
	return internalSaveFault(-1182835851)
}

// validateFeedCommentInsert checks a new comment's references in the
// platform's order: the post, the related record, then the edit fields,
// which must be null on a first revision. A row without a post or a body
// goes on to the required-field check.
//
// NATIVE null_order_setup/org.tsv L4Fc istest 50.0-68.0.
func (e *Engine) validateFeedCommentInsert(record storage.Record, route saveRoute) error {
	post := fieldServiceReference(record, "FeedItemId")
	if post == "" || missingInsertField(record, "CommentBody") {
		return nil
	}
	if !e.feedCommentPostResolves(record) {
		if storage.ValidateID(post) == nil && !strings.HasPrefix(string(post), storage.StandardKeyPrefix("FeedItem")) {
			return dmlErrorf("FIELD_INTEGRITY_EXCEPTION", []string{"FeedItemId"}, "Feed Item ID: id value of incorrect type: %s", storage.ID18(string(post)))
		}
		return nil
	}
	if related := fieldServiceReference(record, "RelatedRecordId"); related != "" && storage.ValidateID(related) == nil {
		switch {
		case strings.HasPrefix(string(related), storage.StandardKeyPrefix("ContentVersion")):
		case strings.HasPrefix(string(related), storage.StandardKeyPrefix("WorkThanks")):
			return internalSaveFault(feedCommentThanksCode(route))
		default:
			return dmlErrorf("FIELD_INTEGRITY_EXCEPTION", []string{"RelatedRecordId"}, "Related Record ID: id value of incorrect type: %s", storage.ID18(string(related)))
		}
	}
	for _, edit := range []struct{ field, code, label string }{
		{"LastEditById", "bff", "LastEditBy"},
		{"LastEditDate", "cff", "LastEditDate"},
	} {
		if value, ok := record.GetField(edit.field); ok && value.Kind != storage.ValueNull {
			return dmlErrorf("UNKNOWN_EXCEPTION", []string{edit.field}, "U#21b.%s (FeedComment.%s), for the first revision, this field must be null", edit.code, edit.label)
		}
	}
	return nil
}

func feedCommentThanksCode(route saveRoute) int {
	switch {
	case route.rows == 1 && route.partial:
		return -769778803
	case route.rows == 1:
		return 1806724657
	case route.partial:
		return -1783372585
	}
	return 1972953046
}
