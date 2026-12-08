package server

import (
	"bytes"
	"log"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

func TestEventSubscriberReloadTransitions(t *testing.T) {
	root := t.TempDir()
	trigger := filepath.Join(root, "SyntheticEventTrigger.trigger")
	org := storage.NewOrgState()
	org.Objects["SyntheticEvent__e"] = storage.ObjectState{Definition: storage.ObjectDefinition{APIName: "SyntheticEvent__e"}}
	s := New(&org)
	index := typesys.Index{Triggers: []typesys.TriggerSymbol{{Name: "SyntheticEventTrigger", ObjectName: "SyntheticEvent__e", File: trigger}}}
	for _, step := range []struct {
		status string
		count  int
	}{{"Active", 1}, {"Inactive", 0}, {"Active", 1}} {
		meta := `<ApexTrigger xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>62.0</apiVersion><status>` + step.status + `</status></ApexTrigger>`
		if err := os.WriteFile(trigger+"-meta.xml", []byte(meta), 0600); err != nil {
			t.Fatal(err)
		}
		s.ReloadProjectState(SourceMetadata{}, index, nil, nil)
		if s.runtimeErr != nil {
			t.Fatal(s.runtimeErr)
		}
		if got := len(org.Objects["EventBusSubscriber"].Records); got != step.count {
			t.Fatalf("status %s: got %d rows, want %d", step.status, got, step.count)
		}
		for _, row := range org.Objects["EventBusSubscriber"].Records {
			if !strings.HasPrefix(row.MetadataSourceUnit, "glade:event-subscriber:01q") {
				t.Fatal("subscriber did not retain the trigger URL identity")
			}
		}
	}
}

func TestReloadProjectStateKeepsRuntimeOnMalformedTriggerMetadata(t *testing.T) {
	root := t.TempDir()
	trigger := filepath.Join(root, "SyntheticEventTrigger.trigger")
	metaPath := trigger + "-meta.xml"
	org := storage.NewOrgState()
	org.Objects["SyntheticEvent__e"] = storage.ObjectState{Definition: storage.ObjectDefinition{APIName: "SyntheticEvent__e"}}
	s := New(&org)
	index := typesys.Index{Triggers: []typesys.TriggerSymbol{{Name: "SyntheticEventTrigger", ObjectName: "SyntheticEvent__e", File: trigger}}}
	source := SourceMetadata{Project: project.Project{Root: root}}
	machine := vm.New(nil)

	if err := os.WriteFile(metaPath, []byte("<ApexTrigger><status>Active</status></ApexTrigger>"), 0600); err != nil {
		t.Fatal(err)
	}
	s.ReloadProjectState(source, index, machine, nil)
	workingIndex := s.Index
	if s.runtimeErr != nil || len(org.Objects["EventBusSubscriber"].Records) != 1 {
		t.Fatalf("initial reload did not install the trigger subscriber: %v", s.runtimeErr)
	}

	if err := os.WriteFile(metaPath, []byte("<ApexTrigger><status>"), 0600); err != nil {
		t.Fatal(err)
	}
	var reported bytes.Buffer
	previousLogOutput := log.Writer()
	log.SetOutput(&reported)
	t.Cleanup(func() { log.SetOutput(previousLogOutput) })
	s.ReloadProjectState(SourceMetadata{}, index, vm.New(nil), nil)

	if s.runtime != machine || s.Index != workingIndex || s.Source.Project.Root != root || s.runtimeErr != nil {
		t.Errorf("failed reload replaced the working project state: %v", s.runtimeErr)
	}
	if len(org.Objects["EventBusSubscriber"].Records) != 1 {
		t.Error("failed reload changed the subscriber rows")
	}
	if !strings.Contains(reported.String(), "invalid trigger metadata") {
		t.Error("failed reload did not report the trigger metadata error")
	}
}
