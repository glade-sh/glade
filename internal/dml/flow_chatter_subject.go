package dml

import (
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

// flowChatterSubject is the record that Post to Chatter writes to. The action takes an Id,
// or with the type User the user name of a user. Any other text stays as it is, and the
// post fails on it.
func (e *Engine) flowChatterSubject(subject, kind storage.Value) storage.Value {
	name := strings.TrimSpace(workflowValueString(subject))
	if name == "" || !strings.EqualFold(strings.TrimSpace(workflowValueString(kind)), "User") || storage.ValidateID(storage.ID(name)) == nil {
		return subject
	}
	object, ok := storage.ResolveObjectName(*e.Org, "User")
	if !ok {
		return subject
	}
	for id, user := range e.Org.Objects[object].Records {
		if held, ok := sourceRecordFieldValue(user, "Username"); ok && !user.System.IsDeleted && strings.EqualFold(strings.TrimSpace(workflowValueString(held)), name) {
			return storage.IDValue(id)
		}
	}
	return subject
}
