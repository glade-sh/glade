package automation

import (
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

// ruleCriteriaItems reads the criteria of a rule for object. A criterion names
// the field with its object; one on the running user or on a parent keeps that.
func ruleCriteriaItems(object string, items []workflowCriteriaItemXML) []storage.WorkflowCriteriaItem {
	var out []storage.WorkflowCriteriaItem
	for _, item := range items {
		field := strings.TrimSpace(item.Field)
		if owner, name, ok := strings.Cut(field, "."); ok && strings.EqualFold(owner, object) {
			field = name
		} else if ok && strings.EqualFold(owner, "User") {
			field = storage.RuleUserPrefix + name
		}
		out = append(out, storage.WorkflowCriteriaItem{Field: field, Operation: strings.TrimSpace(item.Operation), Value: strings.TrimSpace(item.Value)})
	}
	return out
}
