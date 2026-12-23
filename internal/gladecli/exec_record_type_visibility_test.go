package gladecli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apexlog"
	"github.com/glade-sh/glade/internal/storage"
)

func TestRunExecRecordTypeVisibilityNativeConformance(t *testing.T) {
	fixture := filepath.Join("..", "apextest", "testdata", "conformance", "record_type_visibility")
	data, err := os.ReadFile(filepath.Join(fixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	for _, api := range []string{"62.0", "67.0"} {
		t.Run(api, func(t *testing.T) {
			var want struct {
				Infos       []string `json:"V35Rt__c.infos"`
				AlphaInsert string   `json:"V35Rt__c.dml.rt:Alpha"`
			}
			for _, line := range strings.Split(string(data), "\n") {
				if row, ok := strings.CutPrefix(line, api+"\tplain\tanonymous\t"); ok {
					if err := json.Unmarshal([]byte(row), &want); err != nil {
						t.Fatal(err)
					}
					break
				}
			}
			if len(want.Infos) == 0 || want.AlphaInsert == "" {
				t.Fatal("missing native anonymous record type observations")
			}
			root := t.TempDir()
			if err := os.CopyFS(root, os.DirFS(filepath.Join(fixture, "project"))); err != nil {
				t.Fatal(err)
			}
			writeTestFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q}`, api))
			source := fmt.Sprintf(`
Schema.SObjectType objectType = Schema.getGlobalDescribe().get('V35Rt__c');
List<String> infos = new List<String>();
for (Schema.RecordTypeInfo info : objectType.getDescribe().getRecordTypeInfos()) {
    infos.add(info.getDeveloperName() + ':' + info.isAvailable() + ':' + info.isDefaultRecordTypeMapping() + ':' + info.isMaster());
}
infos.sort();
System.assertEquals('%s', String.join(infos, ','));
Id alpha = objectType.getDescribe().getRecordTypeInfosByDeveloperName().get('Alpha').getRecordTypeId();
SObject row = objectType.newSObject();
row.put('Name', 'RtVis');
row.put('RecordTypeId', alpha);
String outcome = 'ok';
try {
    insert row;
} catch (DmlException e) {
    outcome = e.getTypeName() + ':' + e.getMessage().replaceAll('012[A-Za-z0-9]{12,15}', '<rtid>');
}
System.assertEquals('%s', outcome);`, strings.Join(want.Infos, ","), strings.ReplaceAll(want.AlphaInsert, "'", "\\'"))
			var stdout, stderr bytes.Buffer
			if code := Run(context.Background(), []string{"exec", "--project", root, "--json", source}, &stdout, &stderr); code != 0 {
				t.Fatalf("exit %d\n%s\n%s", code, stdout.String(), stderr.String())
			}
		})
	}
}

func TestExecAccountInsertWithUnassignedRecordType(t *testing.T) {
	for _, api := range []string{"67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			writeTestFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q}`, api))
			writeTestFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"edition":"Developer"}`)
			dir := filepath.Join(root, "force-app/main/default")
			fixture := filepath.Join("../apextest/testdata/conformance/standard_recordtype_picklist_default/project/force-app/main/default")
			for _, name := range []string{"objects/Account", "objects/X__c"} {
				if err := os.CopyFS(filepath.Join(dir, name), os.DirFS(filepath.Join(fixture, name))); err != nil {
					t.Fatal(err)
				}
			}
			// A plain Developer org has no BusinessLicenseApplication: it rejects the
			// record type (NATIVE record_type_parent_object/org.tsv:2-20).
			permissions, err := os.ReadFile(filepath.Join(fixture, "permissionsets/RTP.permissionset-meta.xml"))
			if err != nil {
				t.Fatal(err)
			}
			const absent = "<recordTypeVisibilities><recordType>BusinessLicenseApplication.RT</recordType><visible>true</visible></recordTypeVisibilities>\n"
			if !strings.Contains(string(permissions), absent) {
				t.Fatal("the fixture permission set no longer names the BusinessLicenseApplication record type")
			}
			writeTestFile(t, filepath.Join(dir, "permissionsets/RTP.permissionset-meta.xml"), strings.Replace(string(permissions), absent, "", 1))
			class := filepath.Join(dir, "classes/AccountWriter.cls")
			writeTestFile(t, class+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion></ApexClass>")
			writeTestFile(t, class, `public class AccountWriter {
				public static void checkInsert() {
					Id rt = Schema.SObjectType.Account.getRecordTypeInfosByDeveloperName().get('RT').getRecordTypeId();
					try {
						insert new Account(Name='Example', RecordTypeId=rt);
						System.assert(false, 'Insert accepted an unassigned Account record type');
					} catch (DmlException e) {
						System.assertEquals('Insert failed. First exception on row 0; first error: INVALID_CROSS_REFERENCE_KEY, Record Type ID: this ID value isn\'t valid for the user: ' + rt + ': [RecordTypeId]', e.getMessage());
					}
				}
			}`)
			var stdout, stderr bytes.Buffer
			if code := Run(context.Background(), []string{"exec", "--project", root, "AccountWriter.checkInsert();"}, &stdout, &stderr); code != 0 {
				t.Fatalf("exit %d\n%s\n%s", code, &stdout, &stderr)
			}
		})
	}
}

func TestRunExecAnonymousRecordTypeRejectionTransport(t *testing.T) {
	// The API 67.0 and 68.0 anonymous captures report the checksum form of
	// the rejected ID. The structured assertion has pipes, which FATAL_ERROR
	// encodes in the log.
	const source = `
Id rt = V35Rt__c.SObjectType.getDescribe().getRecordTypeInfosByDeveloperName().get('Alpha').getRecordTypeId();
System.debug(rt);
try {
    insert new V35Rt__c(Name='a', RecordTypeId=rt);
} catch (DmlException e) {
    System.assert(false, 'R5|x_rt|EXC|' + e.getMessage());
}`
	for _, api := range []string{"67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			fixture := filepath.Join("..", "apextest", "testdata", "conformance", "record_type_visibility", "project")
			if err := os.CopyFS(root, os.DirFS(fixture)); err != nil {
				t.Fatal(err)
			}
			writeTestFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q}`, api))
			path := filepath.Join(root, "anonymous.log")
			var stdout, stderr bytes.Buffer
			if code := Run(context.Background(), []string{"exec", "--project", root, "--json", "--debug-log", path, source}, &stdout, &stderr); code != 1 {
				t.Fatalf("exec exit code = %d, want 1", code)
			}
			log, err := parseDebugLogFile(path)
			if err != nil {
				t.Fatal(err)
			}
			var id string
			var fatal apexlog.Entry
			for _, entry := range log.Entries {
				switch entry.Kind {
				case apexlog.EntryUserDebug:
					id = entry.Data.DebugMessage
				case apexlog.EntryFatalError:
					fatal = entry
				}
			}
			if !strings.HasPrefix(id, "012") || storage.ValidateID(storage.ID(id)) != nil {
				t.Fatal("missing described record-type ID")
			}
			detail := "Insert failed. First exception on row 0; first error: INVALID_CROSS_REFERENCE_KEY, Record Type ID: this ID value isn't valid for the user: " + storage.ID18(id) + ": [RecordTypeId]"
			wantText := "Assertion Failed: R5|x_rt|EXC|" + detail
			wantWire := "System.AssertException: Assertion Failed: R5&#124;x_rt&#124;EXC&#124;" + detail
			if fatal.Payload != wantWire {
				t.Errorf("fatal log payload = %q, want %q", fatal.Payload, wantWire)
			}
			if fatal.Data.ExceptionType != "System.AssertException" || fatal.Data.ExceptionText != wantText {
				t.Errorf("decoded exception = %q: %q, want System.AssertException: %q", fatal.Data.ExceptionType, fatal.Data.ExceptionText, wantText)
			}
		})
	}
}
