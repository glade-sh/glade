package resource

import (
	"slices"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestLoadStatusValuesOfTheProject(t *testing.T) {
	files := map[string]string{
		"x/OpportunityStage.standardValueSet-meta.xml": `<StandardValueSet><standardValue><fullName>Signed %26 Paid</fullName><closed>true</closed><won>true</won></standardValue><standardValue><fullName>Lost</fullName><closed>true</closed></standardValue></StandardValueSet>`,
		"x/TaskStatus.standardValueSet-meta.xml":       `<StandardValueSet><standardValue><fullName>Parked</fullName></standardValue></StandardValueSet>`,
		"x/CaseStatus.standardValueSet-meta.xml":       `<StandardValueSet><standardValue><fullName>Resolved</fullName><closed>true</closed></standardValue></StandardValueSet>`,
	}
	read := func(path string) ([]byte, error) { return []byte(files[path]), nil }
	paths := []string{"x/CaseStatus.standardValueSet-meta.xml", "x/OpportunityStage.standardValueSet-meta.xml", "x/TaskStatus.standardValueSet-meta.xml"}
	got, err := loadStatusValues(paths, read)
	want := []storage.StatusValue{{Set: "OpportunityStage", Value: "Signed & Paid", Closed: true, Won: true}, {Set: "OpportunityStage", Value: "Lost", Closed: true}, {Set: "TaskStatus", Value: "Parked"}}
	if err != nil || !slices.Equal(got, want) {
		t.Fatalf("got %+v, %v", got, err)
	}
	org := storage.NewOrgState()
	org.Metadata.StatusValues = got
	if closed, won, known := storage.OpportunityStageFlags(org, "signed & paid"); !closed || !won || !known {
		t.Errorf("won stage: %t %t %t", closed, won, known)
	}
	if closed, known := storage.TaskStatusClosed(org, "Parked"); closed || !known {
		t.Errorf("task status: %t %t", closed, known)
	}
}
