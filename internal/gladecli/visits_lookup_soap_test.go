package gladecli

import (
	"encoding/json"
	"encoding/xml"
	"fmt"
	"html"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apexlog"
	"github.com/glade-sh/glade/internal/dml"
	"github.com/glade-sh/glade/internal/server"
	"github.com/glade-sh/glade/internal/storage"
)

func TestVisitsLookupSOAPNative(t *testing.T) {
	const fixture = "../apextest/testdata/conformance/g2p_visits_lookup_soap"
	probe, err := os.ReadFile(filepath.Join(fixture, "probe.apex"))
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(fixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	rows := strings.Split(strings.TrimSpace(string(data)), "\n")
	if len(rows) != 85 {
		t.Fatalf("got %d native rows, want 84", len(rows)-1)
	}
	for i := 1; i < len(rows); i += 6 {
		head := strings.Split(rows[i], "\t")
		shape, api := head[0], head[1]
		t.Run(shape+"/"+api, func(t *testing.T) {
			root := t.TempDir()
			if err := copySelectionFixture(filepath.Join(fixture, "project"), root); err != nil {
				t.Fatal(err)
			}
			if shape == "visits" {
				p := filepath.Join(root, "config")
				if err := os.Rename(filepath.Join(p, "visits-scratch-def.json"), filepath.Join(p, "project-scratch-def.json")); err != nil {
					t.Fatal(err)
				}
			}
			writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"`+api+`"}`)
			org, err := orgForProject(root)
			if err != nil {
				t.Fatal(err)
			}
			assignVisitsLookupGrant(t, &org)
			metadata, err := serverSourceMetadata(root)
			if err != nil {
				t.Fatal(err)
			}
			handler := server.NewWithSource(&org, metadata)
			t.Cleanup(func() { handler.Close() })
			index, err := loadIndex(root)
			if err != nil {
				t.Fatal(err)
			}
			handler.SetProjectIndex(index)

			source := string(probe)
			var expected []string
			for j, key := range []string{"database15", "statement15", "database18", "statement18", "partial", "allOrNone"} {
				row := strings.Split(rows[i+j], "\t")
				if len(row) != 5 || row[0] != shape || row[1] != api || row[2] != "anonymous" || row[3] != key {
					t.Fatalf("unexpected native row %d", i+j+1)
				}
				t.Logf("NATIVE %s %s/org.tsv:%d SOAP-executeAnonymous %s", key, "internal/apextest/testdata/conformance/g2p_visits_lookup_soap", i+j+1, api)
				switch key {
				case "partial":
					successes, count, ok := strings.Cut(row[4], "|saved=")
					if !ok {
						t.Fatal(row[4])
					}
					for _, out := range strings.Split(successes, ",") {
						expected = append(expected, "bulkfalse "+out)
					}
					expected = append(expected, "countfalse "+count)
				case "allOrNone":
					parts := strings.Split(row[4], "|")
					if len(parts) != 3 {
						t.Fatal(row[4])
					}
					expected = append(expected, "bulktrue "+strings.TrimPrefix(parts[0], "index=")+" "+parts[1], "counttrue "+strings.TrimPrefix(parts[2], "saved="))
				default:
					label := strings.NewReplacer("database", "db", "statement", "stmt").Replace(key)
					expected = append(expected, label+" "+strings.ReplaceAll(row[4], "|", " "))
				}
			}
			source += "\nSystem.assertEquals(" + fmt.Sprint(len(expected)) + ",results.size());\n"
			for n, want := range expected {
				source += fmt.Sprintf("System.assertEquals('%s',results[%d]);\n", strings.ReplaceAll(want, "'", "\\'"), n)
			}
			t.Run("direct", func(t *testing.T) {
				db := filepath.Join(t.TempDir(), "org.sqlite")
				runExecRecordTypeProbe(t, root, db, "PermissionSet ps=[SELECT Id FROM PermissionSet WHERE Name='ColdLookupCapture']; insert new PermissionSetAssignment(AssigneeId=UserInfo.getUserId(),PermissionSetId=ps.Id);")
				runExecRecordTypeProbe(t, root, db, source)
			})
			rec := httptest.NewRecorder()
			body := `<soap:Envelope xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/" xmlns:apex="http://soap.sforce.com/2006/08/apex"><soap:Header><apex:DebuggingHeader><apex:debugLevel>DEBUGONLY</apex:debugLevel></apex:DebuggingHeader></soap:Header><soap:Body><executeAnonymous xmlns="http://soap.sforce.com/2006/08/apex"><apexcode>` + html.EscapeString(source) + `</apexcode></executeAnonymous></soap:Body></soap:Envelope>`
			handler.ServeHTTP(rec, httptest.NewRequest("POST", "/services/Soap/s/"+api+"/local", strings.NewReader(body)))
			if rec.Code != 200 || !strings.Contains(rec.Body.String(), "<success>true</success>") {
				t.Fatalf("SOAP execution failed, HTTP %d", rec.Code)
			}
			var response struct {
				Log string `xml:"Header>DebuggingInfo>debugLog"`
			}
			if err := xml.Unmarshal(rec.Body.Bytes(), &response); err != nil {
				t.Fatal(err)
			}
			values, err := json.Marshal(expected)
			if err != nil {
				t.Fatal(err)
			}
			log, err := apexlog.Parse(strings.NewReader(response.Log))
			if err != nil {
				t.Fatal(err)
			}
			var messages []string
			for _, entry := range log.Entries {
				if entry.Kind == apexlog.EntryUserDebug {
					messages = append(messages, entry.Data.DebugMessage)
				}
			}
			if len(messages) != 1 || messages[0] != "F22="+string(values)+"=END" {
				t.Errorf("SOAP USER_DEBUG values %q, want F22=%s=END", messages, values)
			}
		})
	}
}

func assignVisitsLookupGrant(t *testing.T, org *storage.OrgState) {
	t.Helper()
	for id, record := range org.Objects["PermissionSet"].Records {
		name, _ := record.GetField("Name")
		if name.String != "ColdLookupCapture" {
			continue
		}
		engine := dml.NewEngine(org)
		results := engine.Insert([]storage.Record{{Object: "PermissionSetAssignment", Fields: map[string]storage.Value{"AssigneeId": storage.IDValue(storage.DefaultUserID), "PermissionSetId": storage.IDValue(id)}}})
		if len(results) != 1 || !results[0].Success {
			t.Fatalf("assign lookup permission set: %v", results)
		}
		return
	}
	t.Fatal("missing lookup permission set")
}
