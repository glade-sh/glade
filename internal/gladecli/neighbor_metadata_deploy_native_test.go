package gladecli

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/inputview"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/startupcache"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
)

func TestNeighborMetadataDeployNative(t *testing.T) {
	const oracle = "../apextest/testdata/conformance/g2p_metadata_deploy/org.tsv"
	fixture, err := os.Open(oracle)
	if err != nil {
		t.Fatal(err)
	}
	defer fixture.Close()
	reader := csv.NewReader(fixture)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	const casesPerVersion = 11
	if len(rows) > 1+19*casesPerVersion {
		t.Fatalf("unexpected metadata captures: %d rows", len(rows)-1)
	}
	for start := 1; start <= 19*casesPerVersion; start += casesPerVersion {
		api := fmt.Sprintf("%d.0", 50+(start-1)/casesPerVersion)
		t.Run(api, func(t *testing.T) {
			if start+casesPerVersion > len(rows) {
				t.Fatalf("missing native rows for API %s", api)
			}
			root := t.TempDir()
			writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":`+strconv.Quote(api)+`,"packageDirectories":[{"path":"force-app","default":true}]}`)
			paths := writeNeighborMetadataFixtures(t, root)
			var out, stderr bytes.Buffer
			exit := Run(context.Background(), []string{"check", "--project", root, "--json", "--no-progress", "--no-cache"}, &out, &stderr)
			var report diagnostic.Report
			if err := json.Unmarshal(out.Bytes(), &report); err != nil {
				t.Fatalf("check returned %d: %v\n%s\n%s", exit, err, &out, &stderr)
			}
			errorsByFile := map[string][]string{}
			for _, d := range report.Diagnostics {
				if d.Severity == diagnostic.Error {
					path := filepath.ToSlash(d.File)
					errorsByFile[path] = append(errorsByFile[path], d.Message)
				}
			}
			wantExit := 0
			for i, row := range rows[start : start+casesPerVersion] {
				if row[0] != api || row[1] != "metadata-deploy" {
					t.Fatalf("invalid native row at %d", start+i+1)
				}
				path, ok := paths[row[2]]
				if !ok {
					t.Fatalf("unexpected or duplicate native case %q", row[2])
				}
				delete(paths, row[2])
				messages := errorsByFile[path]
				delete(errorsByFile, path)
				if row[3] == "rejected" {
					wantExit = 1
				}
				t.Run(row[2], func(t *testing.T) {
					citation := fmt.Sprintf("NATIVE %s %s %s:%d %s %s", row[3], row[2], oracle, start+i+1, row[1], api)
					switch row[3] {
					case "accepted":
						if len(messages) != 0 || row[4] != "" {
							t.Errorf("%s: got %q", citation, messages)
						}
					case "rejected":
						if len(messages) != 1 || row[4] == "" || messages[0] != row[4] {
							t.Errorf("%s: want %q, got %q", citation, row[4], messages)
						}
					default:
						t.Fatalf("%s: unknown status", citation)
					}
				})
			}
			if exit != wantExit || len(errorsByFile) != 0 {
				t.Errorf("check exit %d, want %d; other diagnostics %v", exit, wantExit, errorsByFile)
			}
		})
	}
}

func writeNeighborMetadataFixtures(t *testing.T, root string) map[string]string {
	t.Helper()
	const source = "force-app/main/default/"
	const ns = ` xmlns="http://soap.sforce.com/2006/04/metadata"`
	write := func(path, kind, body string) string {
		path = source + path
		writeTestFile(t, filepath.Join(root, path), "<"+kind+ns+">"+body+"</"+kind+">")
		return path
	}
	write("objects/GmLocal__mdt/GmLocal__mdt.object-meta.xml", "CustomObject", "<label>Gm Local</label><pluralLabel>Gm Locals</pluralLabel><visibility>Public</visibility>")
	write("objects/GmPrefs__c/GmPrefs__c.object-meta.xml", "CustomObject", "<customSettingsType>Hierarchy</customSettingsType><label>Gm Prefs</label><visibility>Public</visibility>")
	field := func(object, name, value string) string {
		return write("objects/"+object+"/fields/"+name+"__c.field-meta.xml", "CustomField", "<fullName>"+name+"__c</fullName><defaultValue>"+value+"</defaultValue><label>"+name+"</label><type>Checkbox</type>")
	}
	field("GmPrefs__c", "GmFlag", "false")
	paths := map[string]string{}
	for key, name := range map[string]string{"missing_type": "GmMissing", "local_type": "GmLocal", "absent_namespace_same_local": "gmghost__GmLocal"} {
		paths[key] = write("customMetadata/"+name+".Sample.md-meta.xml", "CustomMetadata", "<label>Sample</label><protected>false</protected>")
	}
	// This synthetic package version supplies one public CMDT to the subscriber.
	provider := filepath.Join(root, "provider")
	writeTestFile(t, filepath.Join(provider, "sfdx-project.json"), `{"namespace":"fixturepkg","packageDirectories":[{"path":"force-app","default":true}]}`)
	writeTestFile(t, filepath.Join(provider, source, "objects", "Ns113bFlag__mdt", "Ns113bFlag__mdt.object-meta.xml"), "<CustomObject"+ns+"><label>Ns113bFlag</label><pluralLabel>Ns113bFlags</pluralLabel><visibility>Public</visibility></CustomObject>")
	writeTestFile(t, filepath.Join(root, "glade.yml"), "project:\n  managedPackageDependencies: [\"fixturepkg:provider\"]\n")
	for key, member := range map[string]string{"installed_missing_type": "fixturepkg__GmMissing.Sample", "installed_present_type": "fixturepkg__Ns113bFlag.GmSample"} {
		paths[key] = write("customMetadata/"+member+".md-meta.xml", "CustomMetadata", "<label>Sample</label><protected>false</protected>")
	}
	for name, value := range map[string]string{"GmSetup": "$Setup.GmPrefs__c.GmFlag__c", "GmNot": "NOT(false)", "GmTrue": "true", "GmFalse": "false"} {
		paths[name] = field("Account", name, value)
	}
	for name, description := range map[string]string{"GmPresent": "<shortDescription>Description</shortDescription>", "GmOmitted": ""} {
		body := "<labels><fullName>" + name + "</fullName><language>en_US</language><protected>false</protected>" + description + "<value>Sample</value></labels>"
		paths[name] = write("labels/"+name+".labels-meta.xml", "CustomLabels", body)
	}
	return paths
}

// g2p_metadata_deploy/org.tsv:136 rejects the explicitly foreign type
// even when its local name is present.
func TestForeignCustomMetadataRecordMaterialization(t *testing.T) {
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"62.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	source := filepath.Join(root, "force-app/main/default")
	writeTestFile(t, filepath.Join(source, "objects/GmLocal__mdt/GmLocal__mdt.object-meta.xml"), `<CustomObject><label>Gm Local</label><pluralLabel>Gm Locals</pluralLabel><visibility>Public</visibility></CustomObject>`)
	for _, name := range []string{"GmLocal.Valid", "gmghost__GmLocal.Sample"} {
		writeTestFile(t, filepath.Join(source, "customMetadata", name+".md-meta.xml"), `<CustomMetadata><label>Record</label><protected>false</protected></CustomMetadata>`)
	}
	writeTestFile(t, filepath.Join(source, "classes/RecordTest.cls"), `
@IsTest private class RecordTest {
    @IsTest static void onlyValidRecord() {
        List<GmLocal__mdt> rows = [SELECT DeveloperName FROM GmLocal__mdt];
        System.assertEquals(1, rows.size());
        System.assertEquals('Valid', rows[0].DeveloperName);
    }
}`)
	const localType = "GmLocal__mdt"
	ctx := context.Background()
	const message = "Custom metadata type gmghost__GmLocal__mdt is not available in this organization."
	seedForeignRecord := func(t *testing.T, entry *startupcache.Entry, subdir string, oldVersion int) {
		t.Helper()
		entry.Version = oldVersion
		// Reproduce the old cache's placement of the foreign record on the local type.
		if err := storage.ApplyCustomMetadataRecords(&entry.Org, []schema.CustomMetadataRecord{{
			ObjectName: localType, DeveloperName: "Sample", Label: "Record",
			File: filepath.Join(source, "customMetadata", "gmghost__GmLocal.Sample.md-meta.xml"),
		}}); err != nil {
			t.Fatal(err)
		}
		if rows := len(entry.Org.Objects[localType].Records); rows != 2 {
			t.Fatalf("stale %s cache has %d local records, want 2", subdir, rows)
		}
		if err := startupcache.Write(entry, subdir); err != nil {
			t.Fatal(err)
		}
	}

	runApexTest := func(t *testing.T, extra ...string) {
		t.Helper()
		apextest.InvalidateRuntimeCaches()
		args := []string{"test", "--project", root, "--no-serve", "--parallelism", "1", "--no-progress", "--json"}
		var stdout, stderr bytes.Buffer
		if code := Run(ctx, append(args, extra...), &stdout, &stderr); code != 0 {
			t.Errorf("Apex record query failed (%d): %s %s", code, &stdout, &stderr)
		} else if result := requireCommandJSON(t, stdout.Bytes(), "test", 0); string(result.Summary["passed"]) != "1" {
			t.Errorf("expected the record query test to pass, got %s", &stdout)
		}
	}
	t.Run("ApexStartup", func(t *testing.T) {
		t.Cleanup(apextest.EnableDiskCacheForTesting())
		t.Cleanup(apextest.InvalidateRuntimeCaches)
		runApexTest(t, "--no-cache")
		runApexTest(t)
		entry, err := startupcache.Read(root, startupcache.SubdirTest)
		if err != nil || entry == nil {
			t.Fatalf("read test startup cache: found=%t err=%v", entry != nil, err)
		}
		seedForeignRecord(t, entry, startupcache.SubdirTest, 17)
		runApexTest(t)
	})
	t.Run("DAPStartup", func(t *testing.T) {
		checkRejection := func() {
			t.Helper()
			org, _, _, err := loadDAPStartupState(root)
			if err == nil || !strings.Contains(err.Error(), message) {
				t.Errorf("DAP startup accepted %d local records or returned the wrong error: %v", len(org.Objects[localType].Records), err)
			}
		}
		checkRejection()
		view := inputview.New()
		defer view.Close()
		p, err := project.LoadWithInputs(root, view)
		if err != nil {
			t.Fatal(err)
		}
		org := storage.NewOrgState()
		if err := storage.ApplyCustomMetadataRecords(&org, []schema.CustomMetadataRecord{{
			ObjectName: localType, DeveloperName: "Valid", Label: "Record",
		}}); err != nil {
			t.Fatal(err)
		}
		entry := startupcache.NewEntry(root, p, typesys.Index{}, org, startupcache.CompiledRuntime{})
		entry.Inputs = view.Observations()
		const oldVersion = 28
		seedForeignRecord(t, &entry, startupcache.SubdirDAP, oldVersion)
		if !startupcache.Fresh(&entry, root, oldVersion) || !dapObservationsHold(root, &entry) {
			t.Fatal("seeded DAP cache does not match project inputs")
		}
		checkRejection()
	})

	var stdout, stderr bytes.Buffer
	code := Run(ctx, []string{"db", "inspect", "--project", root, "--db", filepath.Join(root, "test.db")}, &stdout, &stderr)
	if code == 0 || !strings.Contains(stderr.String(), message) {
		t.Errorf("db inspect exit %d, want rejection %q, got %s %s", code, message, &stdout, &stderr)
	}
}
