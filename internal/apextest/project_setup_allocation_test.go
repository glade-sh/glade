package apextest

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
)

// Imported fixtures can occupy IDs past the saved counters of setup objects.
// Each setup loader must allocate around them rather than overwrite them.
func TestProjectSetupLoadersSkipOccupiedIDs(t *testing.T) {
	const start = 50_000
	dir := t.TempDir()
	files := map[string]string{
		"sfdx-project.json": `{"packageDirectories": [{"path": "force-app", "default": true}], "namespace": "", "sourceApiVersion": "62.0"}`,
		"force-app/main/default/permissionsets/Guest_Access.permissionset-meta.xml": `<?xml version="1.0" encoding="UTF-8"?>
<PermissionSet xmlns="http://soap.sforce.com/2006/04/metadata"><label>Guest Access</label></PermissionSet>`,
		"force-app/main/default/permissionsetgroups/Access_Group.permissionsetgroup-meta.xml": `<?xml version="1.0" encoding="UTF-8"?>
<PermissionSetGroup xmlns="http://soap.sforce.com/2006/04/metadata"><label>Access Group</label></PermissionSetGroup>`,
		"force-app/main/default/customPermissions/Use_Feature.customPermission-meta.xml": `<?xml version="1.0" encoding="UTF-8"?>
<CustomPermission xmlns="http://soap.sforce.com/2006/04/metadata"><label>Use Feature</label></CustomPermission>`,
		"force-app/main/default/mutingpermissionsets/Mute_Set.mutingpermissionset-meta.xml": `<?xml version="1.0" encoding="UTF-8"?>
<MutingPermissionSet xmlns="http://soap.sforce.com/2006/04/metadata"><label>Mute Set</label></MutingPermissionSet>`,
	}
	for name, content := range files {
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	p, err := project.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	grants := permissionSetMetadata{
		ObjectPermission: []permissionSetObjectPermission{{Object: "Account", AllowRead: true}},
		FieldPermissions: []permissionSetFieldPermission{{Field: "Account.Industry", Readable: true}},
	}
	for _, tc := range []struct {
		name    string
		objects []string
		load    func(*storage.OrgState, *storage.IDGenerator)
	}{
		{"CustomPermission", []string{"CustomPermission"}, func(org *storage.OrgState, _ *storage.IDGenerator) {
			applyProjectCustomPermissionRecords(org, p)
		}},
		{"PermissionSet", []string{"PermissionSet"}, func(org *storage.OrgState, _ *storage.IDGenerator) {
			seedProjectPermissionSetRecords(org, p, make(map[string]permissionSetMetadataCacheEntry), false, p.ReadFile)
		}},
		{"dependency PermissionSet", []string{"PermissionSet"}, func(org *storage.OrgState, _ *storage.IDGenerator) {
			seedDependencyPermissionSets(org, p, "dep", make(map[string]permissionSetMetadataCacheEntry), p.ReadFile)
		}},
		{"PermissionSetGroup", []string{"PermissionSetGroup", "PermissionSet"}, func(org *storage.OrgState, _ *storage.IDGenerator) {
			applyProjectPermissionSetGroupRecords(org, p, p.ReadFile)
		}},
		{"MutingPermissionSet", []string{"MutingPermissionSet"}, func(org *storage.OrgState, _ *storage.IDGenerator) {
			if _, ok := seedProjectMutingPermissionSet(org, p, "Mute_Set"); !ok {
				t.Error("muting permission set not seeded")
			}
		}},
		{"PermissionSetAssignment", []string{"PermissionSetAssignment"}, func(org *storage.OrgState, generator *storage.IDGenerator) {
			applyProjectGuestPermissionSetAssignment(org, "Guest_Access", "0PS000000000G01", generator)
		}},
		{"license ObjectPermissions", []string{"ObjectPermissions"}, func(org *storage.OrgState, generator *storage.IDGenerator) {
			applyProjectProfileLicenseObjectPermissions(org, "00e000000000G01", "salesforce", generator, make(map[string]bool))
		}},
		{"ObjectPermissions and FieldPermissions", []string{"ObjectPermissions", "FieldPermissions"}, func(org *storage.OrgState, generator *storage.IDGenerator) {
			applyPermissionSetObjectFieldGrants(org, grants, "0PS000000000G01", generator, make(map[string]bool), make(map[string]bool), nil)
		}},
		{"UserLicense", []string{"UserLicense"}, func(org *storage.OrgState, generator *storage.IDGenerator) {
			storage.EnsureStandardObject(org, "Profile")
			profiles := org.Objects["Profile"]
			profiles.PutRecord("00e000000000G01", storage.Record{ID: "00e000000000G01", Object: "Profile", Fields: map[string]storage.Value{
				"Name": storage.StringValue("Project Profile"),
			}})
			org.Objects["Profile"] = profiles
			applyProjectProfileLicense(org, "00e000000000G01", "Customer Community Plus", generator)
		}},
		{"Profile", []string{"Profile"}, func(org *storage.OrgState, generator *storage.IDGenerator) {
			storage.EnsureStandardObject(org, "Profile")
			state := org.Objects["Profile"]
			addProjectProfileRecord(org, &state, generator, "Project Profile")
			org.Objects["Profile"] = state
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			org := storage.NewOrgState()
			counts := make(map[string]int)
			var occupants []storage.ID
			for _, objectName := range tc.objects {
				storage.EnsureStandardObject(&org, objectName)
				org.IDSequences[objectName] = start
				positions := storage.NewStandardIDGenerator()
				positions.Sequences[objectName] = start
				state := org.Objects[objectName]
				for _, long := range []bool{false, true} {
					id, err := positions.Next(objectName)
					if err != nil {
						t.Fatal(err)
					}
					if long {
						id = storage.ID(storage.ID18(string(id)))
					}
					occupants = append(occupants, id)
					state.PutRecord(id, storage.Record{ID: id, Object: objectName, Fields: map[string]storage.Value{
						"Description": storage.StringValue("Fixture occupant"),
					}})
				}
				org.Objects[objectName] = state
				counts[objectName] = len(state.Records)
			}
			generator := storage.NewStandardIDGenerator()
			generator.Sequences = org.IDSequences
			tc.load(&org, &generator)
			for _, objectName := range tc.objects {
				records := org.Objects[objectName].Records
				if len(records) <= counts[objectName] {
					t.Errorf("%s loader added no rows", objectName)
				}
				for _, id := range occupants {
					if string(id[:3]) != storage.StandardKeyPrefix(objectName) {
						continue
					}
					record := records[id]
					if got := record.Fields["Description"].String; got != "Fixture occupant" || len(record.Fields) != 1 {
						t.Errorf("%s occupant %q overwritten: %v", objectName, id, record.Fields)
					}
				}
			}
		})
	}
}
