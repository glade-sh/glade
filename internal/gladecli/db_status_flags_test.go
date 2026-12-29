package gladecli

import (
	"slices"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// An older database gets the project's closed case statuses where it reloads flows.
func TestRefreshDBProjectLoadsCaseClosedStatuses(t *testing.T) {
	org, project := storage.NewOrgState(), storage.NewOrgState()
	project.Metadata.CaseClosedStatuses = []string{"Closed", "Resolved"}
	refreshed, changed, _ := refreshDBProjectFlows(org, project)
	if !changed || !slices.Equal(refreshed.Metadata.CaseClosedStatuses, project.Metadata.CaseClosedStatuses) {
		t.Fatalf("changed %t, statuses %v", changed, refreshed.Metadata.CaseClosedStatuses)
	}
}
