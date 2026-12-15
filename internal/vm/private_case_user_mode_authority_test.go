package vm

import (
	"encoding/csv"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestPrivateCaseUserModeTransferNativeConformance(t *testing.T) {
	replayPrivateCaseUserModeAuthority(t, "transfer")
}

func TestPrivateCaseUserModeShareNativeConformance(t *testing.T) {
	replayPrivateCaseUserModeAuthority(t, "share")
}

func replayPrivateCaseUserModeAuthority(t *testing.T, scenario string) {
	t.Helper()
	dir := "testdata/conformance/private_case_user_mode_authority"
	body, err := os.ReadFile(filepath.Join(dir, scenario+".apex"))
	if err != nil {
		t.Fatal(err)
	}
	oracle, err := os.Open(filepath.Join(dir, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer oracle.Close()
	reader := csv.NewReader(oracle)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}

	replays := 0
	for _, row := range rows[1:] {
		api, route, name, want := row[0], row[1], row[2], row[3]
		if name != scenario {
			continue
		}
		replays++
		t.Run(api+"/"+route, func(t *testing.T) {
			got := runPrivateCaseUserModeAuthority(t, api, route, scenario, string(body))
			if got != want {
				t.Errorf("got  %s\nwant %s", got, want)
			}
		})
	}
	if replays != 19*2 {
		t.Fatalf("expected %d native rows for %s, got %d", 19*2, scenario, replays)
	}
}

func runPrivateCaseUserModeAuthority(t *testing.T, api, route, scenario, body string) string {
	t.Helper()
	machine := newPrivateCaseShareProbeVM(api, false)
	const admin, editor, recipient = "005000000000001", "005000000000002", "005000000000003"
	const unshared, edited, owned = "500000000000001", "500000000000002", "500000000000003"
	cases := machine.Org.Objects["Case"]
	for id, owner := range map[storage.ID]storage.ID{unshared: admin, edited: admin, owned: editor} {
		cases.PutRecord(id, storage.Record{ID: id, Object: "Case", System: storage.SystemFields{OwnerID: owner},
			Fields: map[string]storage.Value{"Subject": storage.StringValue("R5G6"), "Status": storage.StringValue("New"), "Origin": storage.StringValue("Phone")}})
	}
	machine.Org.Objects["Case"] = cases
	shares := machine.Org.Objects["CaseShare"]
	const editorShareID, otherShareID = "01n000000000091", "01n000000000092"
	seedShare := func(id, user storage.ID, level string) {
		shares.PutRecord(id, storage.Record{ID: id, Object: "CaseShare", Fields: map[string]storage.Value{
			"CaseId": storage.IDValue(edited), "UserOrGroupId": storage.IDValue(user),
			"RowCause": storage.StringValue("Manual"), "CaseAccessLevel": storage.StringValue(level),
		}})
	}
	seedShare(editorShareID, editor, "Edit")
	if scenario == "transfer" {
		seedShare(otherShareID, recipient, "Read")
	}
	machine.Org.Objects["CaseShare"] = shares

	newOwner, grantRecipient := recipient, recipient
	if route == "anonymous" {
		newOwner = editor
		if scenario == "share" {
			const groupID = "00G000000000001"
			storage.EnsureStandardObject(machine.Org, "Group")
			groups := machine.Org.Objects["Group"]
			groups.PutRecord(groupID, storage.Record{ID: groupID, Object: "Group", Fields: map[string]storage.Value{
				"Name": storage.StringValue("Review Case Share Recipient"), "Type": storage.StringValue("Regular"),
			}})
			machine.Org.Objects["Group"] = groups
			grantRecipient = groupID
		}
	}
	variables := fmt.Sprintf("Id oldOwner='%s', newOwner='%s', unsharedId='%s', editId='%s', ownedId='%s', grantRecipient='%s';\n",
		admin, newOwner, unshared, edited, owned, grantRecipient)
	const className = "PrivateCaseUserModeAuthorityTest"
	if route == "isTest" {
		machine.EnableTestContext()
		if err := machine.RegisterClass(Class{Name: className, APIVersion: api, Modifiers: []string{"isTest"}}); err != nil {
			t.Fatal(err)
		}
		variables += fmt.Sprintf("System.runAs(new User(Id='%s')) {\n", editor)
		body += "\n}"
	} else {
		machine.SetCurrentUser(machine.Org.Objects["User"].Records[editor])
	}
	program, err := CompileAnonymousWithOptions(variables+body, CompileOptions{APIVersion: api})
	if err != nil {
		t.Fatal(err)
	}
	var result Result
	if route == "isTest" {
		result, err = machine.ExecuteTestInClass(program, className)
	} else {
		result, err = machine.Execute(program)
	}
	if err != nil {
		var runtimeErr *RuntimeError
		if errors.As(err, &runtimeErr) {
			if _, tail, ok := strings.Cut(runtimeErr.Message, "first error: "); ok {
				status, _, _ := strings.Cut(tail, ",")
				return "exception=System." + strings.TrimPrefix(runtimeErr.Type, "System.") + "|status=" + status
			}
		}
		t.Fatal(err)
	}
	if len(result.Debug) != 1 {
		t.Fatalf("expected one observation, got %v", result.Debug)
	}
	observed := result.Debug[0]
	if scenario == "transfer" {
		storedCase := machine.Org.Objects["Case"].Records[edited]
		shares = machine.Org.Objects["CaseShare"]
		_, _, editorShare := storage.LookupRecordByID(shares.Records, editorShareID)
		_, _, otherShare := storage.LookupRecordByID(shares.Records, otherShareID)
		if !otherShare {
			t.Error("ownership denial removed another recipient's manual Case share")
		}
		count := 0
		if editorShare {
			count = 1
		}
		observed += fmt.Sprintf("|owner-preserved=%t|share-preserved=%d", storage.IDsEqual(storedCase.System.OwnerID, admin), count)
	} else {
		grants := 0
		for _, share := range machine.Org.Objects["CaseShare"].Records {
			recipientField, _ := share.GetField("UserOrGroupId")
			if share.System.IsDeleted || !storage.IDsEqual(storage.ID(storageValueIDText(recipientField)), storage.ID(grantRecipient)) {
				continue
			}
			parent, _ := share.GetField("CaseId")
			if !storage.IDsEqual(storage.ID(storageValueIDText(parent)), owned) {
				t.Error("a new Case share persisted without parent sharing authority")
			}
			grants++
		}
		if grants != 1 {
			t.Errorf("expected only the owner-created Case share, got %d grants", grants)
		}
	}
	return observed
}

func TestPrivateCaseUserModeShareRoleHierarchy(t *testing.T) {
	const managerRole, subordinateRole = "00E000000000001", "00E000000000002"
	const actor, owner, recipient = "005000000000002", "005000000000003", "005000000000001"
	const caseID = "500000000000001"
	for _, tc := range []struct {
		name      string
		ownerRole storage.ID
		want      string
	}{
		{"subordinate", subordinateRole, "success"},
		{"peer", managerRole, "INSUFFICIENT_ACCESS_ON_CROSS_REFERENCE_ENTITY"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			machine := newPrivateCaseShareProbeVM("67.0", false)
			storage.EnsureStandardObject(machine.Org, "UserRole")
			roles := machine.Org.Objects["UserRole"].Records
			roles[managerRole] = storage.Record{ID: managerRole, Object: "UserRole"}
			roles[subordinateRole] = storage.Record{ID: subordinateRole, Object: "UserRole",
				Fields: map[string]storage.Value{"ParentRoleId": storage.IDValue(managerRole)}}
			users := machine.Org.Objects["User"].Records
			users[owner].Fields["UserRoleId"] = storage.IDValue(tc.ownerRole)
			users[actor].Fields["UserRoleId"] = storage.IDValue(managerRole)
			machine.SetCurrentUser(users[actor])
			machine.Org.Objects["Case"].Records[caseID] = storage.Record{ID: caseID, Object: "Case",
				System: storage.SystemFields{OwnerID: owner}}

			body := fmt.Sprintf(`
Database.SaveResult result = Database.insert(new CaseShare(CaseId='%s',UserOrGroupId='%s',
    CaseAccessLevel='Read',RowCause='Manual'),false,AccessLevel.USER_MODE);
System.debug(result.isSuccess() ? 'success' : String.valueOf(result.getErrors()[0].getStatusCode()));
`, caseID, recipient)
			program, err := CompileAnonymousWithOptions(body, CompileOptions{APIVersion: "67.0"})
			if err != nil {
				t.Fatal(err)
			}
			result, err := machine.Execute(program)
			if err != nil {
				t.Fatal(err)
			}
			if len(result.Debug) != 1 || result.Debug[0] != tc.want {
				t.Fatalf("share result = %v, want %s", result.Debug, tc.want)
			}
		})
	}
}
