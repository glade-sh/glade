package apextest

import (
	"path/filepath"
	"reflect"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestProjectGroupSourceHydration(t *testing.T) {
	for _, present := range []bool{false, true} {
		name := "absent group metadata control"
		if present {
			name = "declared group after role"
		}
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"67.0","packageDirectories":[{"path":"force-app","default":true}]}`)
			writeFile(t, filepath.Join(root, "force-app/main/default/classes/GroupSourceMarker.cls"), `public class GroupSourceMarker {}`)
			writeFile(t, filepath.Join(root, "force-app/main/default/roles/OwnedRole.role-meta.xml"), `<Role><name>Owned Role Label</name></Role>`)
			writeFile(t, filepath.Join(root, "force-app/main/default/objects/Shield__c/Shield__c.object-meta.xml"), `<CustomObject><label>Shield</label><pluralLabel>Shields</pluralLabel><nameField><type>Text</type><label>Name</label></nameField><sharingModel>Private</sharingModel></CustomObject>`)
			// Owner-rule source is present, but this test neither materializes nor
			// asserts a grant. Rule evaluation remains a distinct runtime boundary.
			writeFile(t, filepath.Join(root, "force-app/main/default/sharingRules/Shield__c.sharingRules-meta.xml"), `<SharingRules><sharingOwnerRules><fullName>OwnedRule</fullName><accessLevel>Read</accessLevel><label>Owned Rule</label><sharedFrom><group>OwnedOrigin</group></sharedFrom><sharedTo><group>OwnedTarget</group></sharedTo></sharingOwnerRules></SharingRules>`)
			if present {
				writeFile(t, filepath.Join(root, "force-app/main/default/groups/OwnedOrigin.group-meta.xml"), `<Group><name>Owned Origin</name><doesIncludeBosses>true</doesIncludeBosses></Group>`)
				writeFile(t, filepath.Join(root, "force-app/main/default/groups/OwnedTarget.group-meta.xml"), `<Group><name>Owned Target</name><doesIncludeBosses>false</doesIncludeBosses></Group>`)
			}
			index := loadTestIndex(t, root)
			org := orgFromIndex(index)
			var roleID storage.ID
			for _, r := range org.Objects["UserRole"].Records {
				if r.Fields["DeveloperName"].String == "OwnedRole" {
					roleID = r.ID
				}
			}
			if roleID == "" {
				t.Fatal("existing role prerequisite was lost")
			}
			// Native plain Developer orgs (API 62.0 and 67.0) already hold exactly one
			// Group, AllInternalUsers with Type Organization:
			// testdata/conformance/setup_object_read/groups.tsv:2-3
			// (provenance: GROUPS-RUN.txt, ORG-RUN.txt). The role adds the pair
			// from user_role_generated_groups RG01-RG03 alongside declared groups.
			groups := org.Objects["Group"].Records
			want := map[string]bool{"AllInternalUsers": true}
			if present {
				want["OwnedOrigin"] = true
				want["OwnedTarget"] = true
			}
			generated := map[string]string{"Role": "Owned Role Label", "RoleAndSubordinatesInternal": ""}
			seen := map[string]bool{}
			for _, r := range groups {
				n := r.Fields["DeveloperName"].String
				if n == "" {
					kind := r.Fields["Type"].String
					if label, ok := generated[kind]; !ok || r.Fields["RelatedId"].ID != roleID || r.Fields["Name"].String != label {
						t.Fatalf("unexpected generated group: %+v", r)
					}
					delete(generated, kind)
					continue
				}
				if seen[n] {
					t.Fatalf("duplicate group %s", n)
				}
				seen[n] = true
				if n == "AllInternalUsers" {
					if r.Fields["Type"].String != "Organization" {
						t.Fatalf("native group shape: %+v", r)
					}
					continue
				}
				if r.Fields["Type"].String != "Regular" || r.Fields["Name"].String != "Owned "+map[string]string{"OwnedOrigin": "Origin", "OwnedTarget": "Target"}[n] || r.Fields["DoesIncludeBosses"].Boolean != (n == "OwnedOrigin") {
					t.Fatalf("source group shape: %+v", r)
				}
			}
			if len(generated) != 0 {
				t.Fatalf("missing generated groups: %v", generated)
			}
			if !reflect.DeepEqual(seen, want) {
				t.Fatalf("group developer names=%v, want %v", seen, want)
			}
			if len(org.Objects["GroupMember"].Records) != 0 {
				t.Fatal("metadata fabricated membership")
			}
			if org.Objects["Shield__c"].Definition.SharingModel != "Private" {
				t.Fatal("group metadata changed private sharing")
			}
			if org.Objects["User"].Records[storage.DefaultUserID].Fields["UserRoleId"].Kind != storage.ValueNull {
				t.Fatal("group metadata changed default user's role")
			}
			second := orgFromIndex(index)
			if !reflect.DeepEqual(org.Objects["Group"].Records, second.Objects["Group"].Records) || !reflect.DeepEqual(org.IDSequences, second.IDSequences) {
				t.Fatal("group metadata IDs/counters are not deterministic")
			}
		})
	}
}
