package soql

import (
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// No captured row refuses to group by the Name of a polymorphic lookup because
// one target keeps its name in another field. Glade 0.4.3 answers.
func TestGroupByPolymorphicNameIgnoresTargetNameFields(t *testing.T) {
	org := storage.NewOrgState()
	org.APIVersion = "67.0"
	for _, name := range storage.KnownStandardObjectNames() {
		storage.EnsureStandardObject(&org, name)
	}
	for _, path := range []string{"RecordAction.Record.Name", "RecordActionHistory.ParentRecord.Name", "SurveySubject.Parent.Name", "VoiceCall.RelatedRecord.Name"} {
		object, field, _ := strings.Cut(path, ".")
		if err := validateQueryReferences(org, org.Objects[object].Definition, Query{Object: object, GroupBy: []string{field}}, ""); err != nil {
			t.Errorf("%s: %v", path, err)
		}
	}
	// NATIVE aggregate_default_order/org.tsv rejected_forwardOrder_1_62
	err := validateQueryReferences(org, org.Objects["Account"].Definition, Query{Object: "Account", GroupBy: []string{"Description"}}, "")
	if err == nil || !strings.Contains(err.Error(), "can not be grouped") {
		t.Errorf("Account.Description: %v", err)
	}
}
