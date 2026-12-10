package gladecli

import (
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/automation"
	"github.com/glade-sh/glade/internal/inputview"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/startupcache"
	"github.com/glade-sh/glade/internal/storage"
)

func TestDAPRejectsPreGateFlowCache(t *testing.T) {
	root := copyR6FlowProject(t)
	lowerR6FlowPackageAPI(t, root)
	view := inputview.New()
	p, err := project.LoadWithInputs(root, view)
	if err != nil {
		t.Fatal(err)
	}
	_, artifacts := buildProjectIndexWithArtifacts(p)
	proof, err := startupcache.ValidateLoadedInput(root, p, artifacts.SourceDigests)
	if err != nil {
		t.Fatal(err)
	}
	p.SourceAPIVersion = "62.0"
	metadata, err := automation.LoadProject(p)
	if err != nil {
		t.Fatal(err)
	}
	org := storage.NewOrgState()
	storage.EnsureStandardObject(&org, "Opportunity")
	automation.ApplyToOrg(&org, metadata)
	if rules := org.Objects["Opportunity"].Definition.FlowRules; len(rules) != 1 || rules[0].Name != "R6_Permission" {
		t.Fatalf("legacy org is missing R6_Permission: %v", rules)
	}
	entry, err := startupcache.NewEntryWithValidatedInput(proof, org, startupcache.CompiledRuntime{})
	if err != nil {
		t.Fatal(err)
	}
	entry.Inputs = view.Observations()
	for _, version := range []int{28, 34} {
		entry.Version = version
		if !startupcache.Fresh(&entry, root, version) || !dapObservationsHold(root, &entry) {
			t.Fatal("pre-gate DAP payload is not source-fresh")
		}
		if err := startupcache.Write(&entry, startupcache.SubdirDAP); err != nil {
			t.Fatal(err)
		}
		if _, _, _, err := loadDAPStartupState(root); err == nil || !strings.Contains(err.Error(), r6APIGateMessage) {
			t.Fatalf("DAP startup error = %v, want %q", err, r6APIGateMessage)
		}
	}
}
