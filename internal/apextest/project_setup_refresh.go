package apextest

import (
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/resource"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
)

// RefreshProjectSetup adds the roles, queues, permission sets and grants of a
// reloaded project to an org that keeps its records. The loaders look a setup
// row up by its name, so existing rows keep their IDs and assignments. A grant
// or a row that the project no longer has stays.
func RefreshProjectSetup(org *storage.OrgState, p project.Project, index typesys.Index) error {
	if org == nil {
		return nil
	}
	for _, apply := range []func(*storage.OrgState, project.Project) error{
		resource.ApplyProjectRoles, resource.ApplyProjectGroups, resource.ApplyProjectQueues,
	} {
		// A fresh org also goes on without a role, group or queue it cannot load.
		_ = apply(org, p)
	}
	cache := make(map[string]permissionSetMetadataCacheEntry)
	if err := applyProjectProfileMetadata(org, p, cache, p.ReadFile); err != nil {
		return err
	}
	applyProjectPermissionSetRecords(org, p, cache, p.ReadFile)
	applyManagedDependencyPermissionSetRecords(org, p, cache, p.ReadFile)
	storage.EnsureDeterministicPlatformData(org)
	applyProjectAdminSecurityDefaults(org, index.Objects, p.ProfileFiles)
	applyProjectPermissionSetGroupRecords(org, p, p.ReadFile)
	if err := applyProjectPermissionSetGroupComponents(org, p, p.ReadFile); err != nil {
		return err
	}
	applyProjectPermissionSetGroupGrants(org)
	storage.RebuildIndexes(org)
	org.ClearRuntimeSchemaStamp()
	return nil
}
