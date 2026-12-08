package apextest

import (
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
)

// A permission set applied to an org copy grants the Lightning application in
// that copy only; the source and later copies keep their own grants.
func TestApplicationMenuGrantStaysInPermissionSetClone(t *testing.T) {
	appID := storage.ID("02u000000000001")
	source := storage.NewOrgState()
	apps := storage.ObjectState{}
	apps.PutRecord(appID, storage.Record{ID: appID, Object: "CustomApplication", Fields: map[string]storage.Value{
		"DeveloperName": storage.StringValue("Sales_Desk"),
	}})
	source.Objects["CustomApplication"] = apps
	key := storage.IDIdentityKey(appID)
	source.Metadata.ApplicationMenuGrants = map[storage.ID][]storage.ID{key: nil}
	metadata := permissionSetMetadata{ApplicationVisibilities: []applicationVisibilityXML{{Application: "Sales_Desk", Visible: true}}}
	parent := storage.ID("0PS000000000001")

	for name, clone := range map[string]func() storage.OrgState{
		"Clone":        source.Clone,
		"CloneRuntime": source.CloneRuntime,
	} {
		t.Run(name, func(t *testing.T) {
			org := clone()
			generator := storage.NewStandardIDGenerator()
			applyProjectSecurityEntityGrants(&org, project.Project{}, parent, metadata, &generator)
			if got := len(org.Metadata.ApplicationMenuGrants[key]); got != 1 {
				t.Fatalf("clone grants = %d, want 1", got)
			}
			if got := len(source.Metadata.ApplicationMenuGrants[key]); got != 0 {
				t.Fatalf("source grants = %d after clone grant, want 0", got)
			}
			if got := len(clone().Metadata.ApplicationMenuGrants[key]); got != 0 {
				t.Fatalf("later clone grants = %d, want 0", got)
			}
		})
	}
}
