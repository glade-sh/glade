package gladecli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// glade exec runs anonymous Apex as the default administrator. Without a field
// grant an ordinary custom field is invisible to it: static references do not
// compile and describe omits the field (native admin_optional_field_api_matrix
// anonStatic*/anon* rows at 62.0-68.0). An Admin.profile field grant makes it
// visible (native profile row). Exec has no permission set assignment state
// (test.permissionSets is test-only), so a deployed permission set that grants
// the field counts as assigned: natively an assigned set makes the field
// visible, and the schema_reference_gate loaded rows run it that way.
func TestExecAdminOptionalFieldVisibility(t *testing.T) {
	t.Setenv("GLADE_HOME", t.TempDir())
	t.Setenv("GLADE_ROOT", "")
	const family = "../apextest/testdata/conformance/admin_optional_field_api_matrix"
	read := func(rel string) string {
		b, err := os.ReadFile(filepath.Join(family, rel))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	staticSoql, probe := read("anon/static_soql.apex"), read("anon/probe.apex")
	for _, api := range []string{"62.0", "67.0", "68.0"} {
		for _, mode := range []string{"noGrant", "adminProfileGrant", "deployedPermissionSet"} {
			granted := mode != "noGrant"
			name := api + "/" + mode
			t.Run(name, func(t *testing.T) {
				root := t.TempDir()
				project := filepath.Join(family, "project")
				if err := filepath.WalkDir(project, func(path string, entry fs.DirEntry, err error) error {
					if err != nil || entry.IsDir() {
						return err
					}
					rel, err := filepath.Rel(project, path)
					if err != nil || strings.Contains(rel, "classes") || (mode != "deployedPermissionSet" && strings.Contains(rel, "permissionsets")) {
						return err
					}
					body, err := os.ReadFile(path)
					if err != nil {
						return err
					}
					writeTestFile(t, filepath.Join(root, rel), string(body))
					return nil
				}); err != nil {
					t.Fatal(err)
				}
				writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"`+api+`","packageDirectories":[{"path":"force-app","default":true}]}`)
				if mode == "adminProfileGrant" {
					writeTestFile(t, filepath.Join(root, "force-app/main/default/profiles/Admin.profile-meta.xml"), `<?xml version="1.0" encoding="UTF-8"?><Profile xmlns="http://soap.sforce.com/2006/04/metadata"><custom>false</custom><fieldPermissions><editable>true</editable><field>CapObj__c.Optional__c</field><readable>true</readable></fieldPermissions></Profile>`)
				}
				exec := func(source string) (int, string) {
					var stdout, stderr bytes.Buffer
					code := Run(context.Background(), []string{"exec", "--project", root, "--json", source}, &stdout, &stderr)
					return code, stdout.String() + stderr.String()
				}
				code, output := exec(staticSoql)
				if granted != (code == 0) {
					t.Fatalf("static SOQL exit=%d: %s", code, output)
				}
				if !granted && (!strings.Contains(output, `ERROR at Row:1:Column:12\nNo such column 'Optional__c' on entity 'CapObj__c'.`)) {
					t.Fatalf("static SOQL is not a compile error naming the field: %s", output)
				}
				code, output = exec(probe)
				if code != 0 {
					t.Fatalf("probe exit=%d: %s", code, output)
				}
				var envelope struct {
					Data struct{ Debug []string }
				}
				if err := json.Unmarshal([]byte(output), &envelope); err != nil {
					t.Fatalf("%v: %s", err, output)
				}
				var observed map[string]any
				for _, line := range envelope.Data.Debug {
					if _, payload, ok := strings.Cut(line, "OBSERVED|anonymous|"); ok {
						if err := json.Unmarshal([]byte(payload), &observed); err != nil {
							t.Fatal(err)
						}
					}
				}
				if observed == nil {
					t.Fatalf("missing observation: %s", output)
				}
				if observed["fieldInMap"] != granted {
					t.Fatalf("fieldInMap=%v, want %v: %v", observed["fieldInMap"], granted, observed)
				}
				wantPut := "System.SObjectException:Invalid field Optional__c for CapObj__c"
				if granted {
					wantPut = "ok"
				}
				if observed["insert"] != wantPut {
					t.Fatalf("insert=%v, want %v", observed["insert"], wantPut)
				}
			})
		}
	}
}

// A named class called from anonymous Apex keeps the class API's field policy
// (native class rows: at 67.0 the unassigned administrator's static SELECT of
// an ungranted custom field fails with "No such column"; at 62.0 it returns
// rows). Behavior change versus the previous exec: the 67.0 class query now
// throws instead of returning 0 rows. A deployed permission set that grants the
// field counts as assigned in exec, so the query succeeds.
func TestExecNamedClassAdminOptionalFieldPolicy(t *testing.T) {
	t.Setenv("GLADE_HOME", t.TempDir())
	t.Setenv("GLADE_ROOT", "")
	const family = "../apextest/testdata/conformance/admin_optional_field_api_matrix"
	for _, tc := range []struct {
		api, mode string
		wantErr   bool
	}{
		{"62.0", "noGrant", false},
		{"67.0", "noGrant", true},
		{"68.0", "noGrant", true},
		{"67.0", "deployedPermissionSet", false},
		{"62.0", "deployedPermissionSet", false},
	} {
		t.Run(tc.api+"/"+tc.mode, func(t *testing.T) {
			root := t.TempDir()
			project := filepath.Join(family, "project")
			if err := filepath.WalkDir(project, func(path string, entry fs.DirEntry, err error) error {
				if err != nil || entry.IsDir() {
					return err
				}
				rel, err := filepath.Rel(project, path)
				if err != nil || strings.Contains(rel, "classes") || (tc.mode == "noGrant" && strings.Contains(rel, "permissionsets")) {
					return err
				}
				body, err := os.ReadFile(path)
				if err != nil {
					return err
				}
				writeTestFile(t, filepath.Join(root, rel), string(body))
				return nil
			}); err != nil {
				t.Fatal(err)
			}
			api := strings.TrimSuffix(tc.api, ".0")
			writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"`+tc.api+`","packageDirectories":[{"path":"force-app","default":true}]}`)
			writeTestFile(t, filepath.Join(root, "force-app/main/default/classes/Rd.cls"), `public class Rd { public static Integer n() { return [SELECT Id, Optional__c FROM CapObj__c].size(); } }`)
			writeTestFile(t, filepath.Join(root, "force-app/main/default/classes/Rd.cls-meta.xml"), `<?xml version="1.0" encoding="UTF-8"?><ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+api+`.0</apiVersion><status>Active</status></ApexClass>`)
			var stdout, stderr bytes.Buffer
			code := Run(context.Background(), []string{"exec", "--project", root, "--json", "System.debug(Rd.n());"}, &stdout, &stderr)
			output := stdout.String() + stderr.String()
			if tc.wantErr {
				if code == 0 || !strings.Contains(output, "No such column") {
					t.Fatalf("exit=%d, want QueryException No such column: %s", code, output)
				}
			} else if code != 0 {
				t.Fatalf("exit=%d: %s", code, output)
			}
		})
	}
}

const deployedPermissionSetFixture = "../apextest/testdata/conformance/standard_recordtype_picklist_default/project/force-app/main/default"

// Replay the captured query routes before and after assigning RTP.
func TestExecDeveloperDeployedPermissionSetQueries(t *testing.T) {
	t.Setenv("GLADE_HOME", t.TempDir())
	t.Setenv("GLADE_ROOT", "")
	rows, err := os.ReadFile(filepath.Join(deployedPermissionSetFixture, "../../../../developer_saved_query/org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range strings.Split(strings.TrimSpace(string(rows)), "\n")[1:] {
		cols := strings.SplitN(row, "\t", 6)
		if len(cols) != 6 {
			t.Fatalf("invalid native query row %q", row)
		}
		api, route, assignments, result, outcome := cols[0], cols[1], cols[3], cols[4], cols[5]
		t.Run(api+"/"+route+"/assignments="+assignments, func(t *testing.T) {
			metadata, root := setupExecDeployedPermissionSetRecordTypeProject(t)
			writeTestFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q}`, api))
			classMeta := fmt.Sprintf(`<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>%s</apiVersion><status>Active</status></ApexClass>`, api)
			writeTestFile(t, filepath.Join(metadata, "classes/PicklistReader.cls-meta.xml"), classMeta)
			writeTestFile(t, filepath.Join(metadata, "classes/PicklistReader.cls"), `public class PicklistReader {
				public static String read() {
					X__c x = new X__c(Name = 'a');
					insert x;
					return [SELECT P__c FROM X__c WHERE Id = :x.Id].P__c;
				}
			}`)
			if assignments == "1" {
				writeTestFile(t, filepath.Join(root, "glade.yml"), "test:\n  permissionSets: [RTP]\n")
			}
			query := "PicklistReader.read()"
			body := ""
			if route == "anonymous-inline" {
				body = "X__c x = new X__c(Name = 'a'); insert x; "
				query = "[SELECT P__c FROM X__c WHERE Id = :x.Id].P__c"
			}
			switch result {
			case "compile-error":
				err := runExec(t.Context(), []string{"--project", root, body + "System.debug(" + query + ");"}, io.Discard)
				if err == nil || !strings.Contains(err.Error(), "ERROR at Row:1:Column:8\nNo such column 'P__c' on entity 'X__c'.") {
					t.Fatalf("expected anonymous compilation to reject P__c, got %v", err)
				}
				return
			case "caught":
				body += `try { PicklistReader.read(); System.assert(false, 'Expected QueryException'); }
					catch (QueryException e) { System.assert(e.getMessage().contains('No such column \'P__c\' on entity \'X__c\'')); }`
			case "returned":
				want := "null"
				if outcome == "OK|B" {
					want = "'B'"
				} else if outcome != "OK|null" {
					t.Fatalf("unexpected returned value %q", outcome)
				}
				body += "System.assertEquals(" + want + ", " + query + ");"
			default:
				t.Fatalf("unknown native result %q", result)
			}
			if route == "istest-saved-class" {
				writeTestFile(t, filepath.Join(metadata, "classes/PicklistReaderTest.cls-meta.xml"), classMeta)
				writeTestFile(t, filepath.Join(metadata, "classes/PicklistReaderTest.cls"), "@IsTest private class PicklistReaderTest { @IsTest static void read() { "+body+" } }")
				var stdout, stderr bytes.Buffer
				if code := Run(t.Context(), []string{"test", "--project", root, "--class", "PicklistReaderTest", "--no-serve", "--no-cache", "--no-progress", "--json"}, &stdout, &stderr); code != 0 {
					t.Fatalf("test exited %d: %s%s", code, &stdout, &stderr)
				}
				return
			}
			db := ""
			if assignments == "1" {
				db = assignExecRecordTypePermissionSet(t, root)
			}
			runExecRecordTypeProbe(t, root, db, body)
		})
	}
}

func TestExecDeployedPermissionSetInactiveRecordType(t *testing.T) {
	t.Setenv("GLADE_HOME", t.TempDir())
	t.Setenv("GLADE_ROOT", "")
	metadata, root := setupExecDeployedPermissionSetRecordTypeProject(t)
	recordTypes := filepath.Join(metadata, "objects/X__c/recordTypes")
	path := filepath.Join(recordTypes, "RT.recordType-meta.xml")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, path, strings.Replace(string(data), "<active>true</active>", "<active>false</active>", 1))
	for _, name := range []string{"First", "Second"} {
		writeExecRecordType(t, recordTypes, name)
	}

	runExecRecordTypeProbe(t, root, assignExecRecordTypePermissionSet(t, root), `X__c x = new X__c(Name = 'a');
		insert x;
		X__c stored = [SELECT RecordTypeId, P__c FROM X__c WHERE Id = :x.Id];
		System.assertEquals(null, stored.RecordTypeId);
		System.assertEquals(null, stored.P__c);`)
}

func TestExecDeployedPermissionSetRecordTypeNamespaces(t *testing.T) {
	t.Setenv("GLADE_HOME", t.TempDir())
	t.Setenv("GLADE_ROOT", "")
	const describe = `Map<String, Schema.RecordTypeInfo> infos = X__c.SObjectType.getDescribe().getRecordTypeInfosByDeveloperName();`
	t.Run("local grant", func(t *testing.T) {
		metadata, root := setupExecDeployedPermissionSetRecordTypeProject(t)
		writeExecRecordType(t, filepath.Join(metadata, "objects/X__c/recordTypes"), "pkg__RT")

		db := assignExecRecordTypePermissionSet(t, root)
		seedLegacyRecordTypeAvailability(t, db)
		runExecRecordTypeProbe(t, root, db, describe+`
			System.assertEquals(false, infos.get('pkg__RT').isAvailable());
			System.assertEquals(false, infos.get('pkg__RT').isDefaultRecordTypeMapping());
			System.assertEquals(true, infos.get('RT').isAvailable());
			System.assertEquals(true, infos.get('RT').isDefaultRecordTypeMapping());
			X__c x = new X__c(Name = 'a');
			insert x;
			X__c stored = [SELECT RecordTypeId, P__c FROM X__c WHERE Id = :x.Id];
			System.assertEquals(infos.get('RT').getRecordTypeId(), stored.RecordTypeId);
			System.assertEquals('B', stored.P__c);`)
		runExecRecordTypeProbe(t, root, db, `delete [SELECT Id FROM PermissionSetAssignment
			WHERE AssigneeId = :UserInfo.getUserId() AND PermissionSet.Name = 'RTP'];`)
		t.Chdir(root)
		runExecRecordTypeProbe(t, "", db, `
			Map<String, Schema.RecordTypeInfo> infos = Schema.getGlobalDescribe().get('X__c').getDescribe().getRecordTypeInfosByDeveloperName();
			System.assertEquals(false, infos.get('RT').isAvailable());
			System.assertEquals(false, infos.get('RT').isDefaultRecordTypeMapping());
			System.assertEquals(false, infos.get('pkg__RT').isAvailable());`)
	})
	t.Run("distinct grants", func(t *testing.T) {
		metadata, root := setupExecDeployedPermissionSetRecordTypeProject(t)
		writeExecRecordType(t, filepath.Join(metadata, "objects/X__c/recordTypes"), "pkg__RT")
		path := filepath.Join(metadata, "permissionsets/RTP.permissionset-meta.xml")
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		writeTestFile(t, path, strings.Replace(string(data), "</PermissionSet>",
			`<recordTypeVisibilities><recordType>X__c.pkg__RT</recordType><visible>true</visible></recordTypeVisibilities></PermissionSet>`, 1))

		runExecRecordTypeProbe(t, root, assignExecRecordTypePermissionSet(t, root), describe+`
			System.assertEquals(false, infos.get('RT').isDefaultRecordTypeMapping());
			System.assertEquals(false, infos.get('pkg__RT').isDefaultRecordTypeMapping());
			X__c x = new X__c(Name = 'a');
			insert x;
			X__c stored = [SELECT RecordTypeId, P__c FROM X__c WHERE Id = :x.Id];
			System.assertEquals(null, stored.RecordTypeId);
			System.assertEquals(null, stored.P__c);`)
	})
}

func setupExecDeployedPermissionSetRecordTypeProject(t *testing.T) (metadata, root string) {
	t.Helper()
	root = t.TempDir()
	metadata = filepath.Join(root, "force-app/main/default")
	for _, dir := range []string{"objects/X__c", "permissionsets"} {
		if err := os.CopyFS(filepath.Join(metadata, dir), os.DirFS(filepath.Join(deployedPermissionSetFixture, dir))); err != nil {
			t.Fatal(err)
		}
	}
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"67.0"}`)
	writeTestFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"edition":"Developer","features":["PublicSectorAccess","RecordTypes"]}`)
	return metadata, root
}

func writeExecRecordType(t *testing.T, recordTypes, name string) {
	t.Helper()
	writeTestFile(t, filepath.Join(recordTypes, name+".recordType-meta.xml"),
		`<RecordType xmlns="http://soap.sforce.com/2006/04/metadata"><fullName>`+name+`</fullName><active>true</active><label>`+name+`</label></RecordType>`)
}

func seedLegacyRecordTypeAvailability(t *testing.T, db string) {
	t.Helper()
	store, err := storage.OpenSQLite(db)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	org, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	state := org.Objects["X__c"]
	for i := range state.Definition.RecordTypes {
		state.Definition.RecordTypes[i].Unavailable = false
	}
	org.Objects["X__c"] = state
	if err := store.Save(org); err != nil {
		t.Fatal(err)
	}
}

func assignExecRecordTypePermissionSet(t *testing.T, root string) string {
	t.Helper()
	db := filepath.Join(root, "org.sqlite")
	runExecRecordTypeProbe(t, root, db, `
		PermissionSet ps = [SELECT Id FROM PermissionSet WHERE Name = 'RTP'];
		insert new PermissionSetAssignment(AssigneeId = UserInfo.getUserId(), PermissionSetId = ps.Id);`)
	return db
}

func runExecRecordTypeProbe(t *testing.T, root, db, body string) {
	t.Helper()
	args := []string{"exec", "--json"}
	if root != "" {
		args = append(args, "--project", root)
	}
	if db != "" {
		args = append(args, "--db", db)
	}
	var stdout, stderr bytes.Buffer
	code := Run(t.Context(), append(args, body), &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exec exited %d: %s%s", code, stdout.String(), stderr.String())
	}
}
