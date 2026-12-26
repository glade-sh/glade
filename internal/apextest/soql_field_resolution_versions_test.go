package apextest

import (
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/storage"
)

// Native rows in soql_field_resolution_versions/org.tsv cover APIs 50.0–68.0.
// Each granted control checks the running user’s recorded assignment before the observation.
func TestSOQLFieldResolutionVersions(t *testing.T) {
	const fixtures = "testdata/conformance"
	dir := filepath.Join(fixtures, "soql_field_resolution_versions")
	projects := map[string]string{}
	for _, tc := range readNativeTSV(t, filepath.Join(dir, "cases.tsv")) {
		projects[tc["entry"]] = filepath.Join(fixtures, tc["project"])
	}
	projectVersion := regexp.MustCompile(`("sourceApiVersion"\s*:\s*")[0-9]+\.0"`)
	classVersion := regexp.MustCompile(`<apiVersion>[0-9]+\.0</apiVersion>`)
	identities := regexp.MustCompile(`"orgId":"00D[0-9A-Za-z]{15}"|"userId":"005[0-9A-Za-z]{15}"|"profileId":"00e[0-9A-Za-z]{15}"`)
	recordID := regexp.MustCompile(`"(?:Id|WhatId)":"(?:a[0-9A-Za-z]{2}|00T)[0-9A-Za-z]{15}"`)
	rows := readNativeTSV(t, filepath.Join(dir, "org.tsv"))
	if len(rows) == 0 {
		t.Fatal("missing native observations")
	}
	for _, row := range rows {
		entry, grant := row["entry"], row["permission_set"]
		class, method, ok := strings.Cut(entry, ".")
		if !ok || projects[entry] == "" || row["message"] == "" {
			t.Fatalf("incomplete native row for %q", entry)
		}
		first, firstOK := apexversion.Major(row["first_api"])
		last, lastOK := apexversion.Major(row["last_api"])
		if !firstOK || !lastOK || first > last {
			t.Fatalf("invalid source API range for %s", entry)
		}
		for major := first; major <= last; major++ {
			api := strconv.Itoa(major) + ".0"
			t.Run(path.Join(entry, grant, api), func(t *testing.T) {
				root := t.TempDir()
				err := filepath.WalkDir(projects[entry], func(path string, file os.DirEntry, err error) error {
					// The capture sets the runner permissions separately from deployed metadata.
					if err != nil || file.IsDir() || file.Name() == "glade.yml" {
						return err
					}
					body, err := os.ReadFile(path)
					if err != nil {
						return err
					}
					switch {
					case grant != "" && file.Name() == class+".cls":
						signature := regexp.MustCompile(`\bvoid\s+` + regexp.QuoteMeta(method) + `\(\)\s*\{`)
						if !signature.Match(body) {
							t.Fatalf("missing fixture method %s", entry)
						}
						check := "System.assertEquals(1, [SELECT COUNT() FROM PermissionSetAssignment WHERE AssigneeId = :UserInfo.getUserId() AND PermissionSet.Name = '" + grant + "'], 'missing captured assignment');"
						body = signature.ReplaceAll(body, []byte("${0}"+check))
					case file.Name() == "sfdx-project.json":
						body = projectVersion.ReplaceAll(body, []byte("${1}"+api+"\""))
					case strings.HasSuffix(path, ".cls-meta.xml"):
						body = classVersion.ReplaceAll(body, []byte("<apiVersion>"+api+"</apiVersion>"))
					}
					rel, err := filepath.Rel(projects[entry], path)
					if err != nil {
						return err
					}
					writeFile(t, filepath.Join(root, rel), string(body))
					return nil
				})
				if err != nil {
					t.Fatal(err)
				}
				if grant != "" {
					writeFile(t, filepath.Join(root, "glade.yml"), "test:\n  permissionSets: ["+grant+"]\n")
				}
				run := Run(loadTestIndex(t, root), Options{
					SelectedClasses: []string{class}, SelectedMethod: method, NoDiskCache: true, Parallelism: 1,
				})
				if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
					t.Fatal("selected method did not run")
				}
				result := run.Suites[0].Cases[0]
				if result.ClassName != class || result.MethodName != method || result.Problem == nil || result.Problem.Type != "System.AssertException" {
					t.Fatal("missing native assertion transport")
				}
				message := identities.ReplaceAllStringFunc(result.Problem.ResultMessage(), func(field string) string {
					key, _, _ := strings.Cut(field, ":")
					return key + `:"<` + strings.Trim(key, `"`) + `>"`
				})
				// Keep the target and Task distinct, and require WhatId to equal What.Id.
				records := map[string]string{}
				message = recordID.ReplaceAllStringFunc(message, func(field string) string {
					key, value, _ := strings.Cut(field, ":")
					id := strings.Trim(value, `"`)
					if storage.ID18(id[:15]) != id {
						t.Fatalf("invalid record ID in %s", entry)
					}
					if records[id] == "" {
						kind := "custom"
						if strings.HasPrefix(id, "00T") {
							kind = "task"
						}
						records[id] = kind + strconv.Itoa(len(records)+1)
					}
					return key + `:"<` + records[id] + `>"`
				})
				if message != row["message"] {
					t.Fatalf("assertion payload differs from native %s", row["capture_rows"])
				}
			})
		}
	}
}

func TestTypeofPopulatedProjection(t *testing.T) {
	const class = "C11Q5A67C1"
	const branch = "TYPEOF What WHEN DootSecQ5B1031__c THEN Hidden__c END"
	root := t.TempDir()
	copyTreePlain(t, "testdata/conformance/c11_q345/project/c11-q5-fresh-api67-restricted-admin-c1", root)
	file := filepath.Join(root, "packet/classes", class+".cls")
	source := strings.TrimSuffix(strings.TrimSpace(readTestFile(t, file)), "}")
	writeFile(t, filepath.Join(root, "packet/triggers/RejectTask.trigger"), `trigger RejectTask on Task (after update) {
		for (Task row : Trigger.new) row.addError('rejected task update');
	}`)
	heap := 0
	for _, fields := range []string{branch + ", Id", "Id, " + branch} {
		writeFile(t, file, source+`
		@IsTest static void projection() {
			DootSecQ5B1031__c parent = new DootSecQ5B1031__c(Name='Q5', Hidden__c='secret');
			insert as system parent;
			Task seed = new Task(Subject='Q5', WhatId=parent.Id);
			insert as system seed;
			Id tid = seed.Id;
			System.runAs(admin()) {
				List<Task> rows = Database.query('SELECT `+fields+` FROM Task WHERE Id=:tid WITH USER_MODE');
				Task row = rows[0];
				Integer charge = Limits.getHeapSize();
				System.assert(row.getPopulatedFieldsAsMap().containsKey('Id'));
				try { update row; System.assert(false, 'expected rejection'); }
				catch (DmlException e) { System.assert(e.getMessage().contains('rejected task update'), e.getMessage()); }
				System.assertEquals(tid, row.Id);
				System.assertEquals(tid, row.getPopulatedFieldsAsMap().get('Id'));
				System.assert(false, 'projection=' + charge + ',' + row.getPopulatedFieldsAsMap().containsKey('Id'));
			}
		}}`)
		message := runIsTestRouteProbe(t, loadTestIndex(t, root), class, "projection")
		_, result, ok := strings.Cut(message, "projection=")
		charge, idPresent, _ := strings.Cut(result, ",")
		got, err := strconv.Atoi(charge)
		if !ok || err != nil || got <= 0 {
			t.Fatalf("missing query heap charge for %s: %s", fields, message)
		}
		t.Logf("%s: heap=%d, Id after rejection=%s", fields, got, idPresent)
		if heap != 0 && heap != got {
			t.Errorf("changing populated-field order changed heap from %d to %d", heap, got)
		}
		heap = got
		// A rejected update leaves the caller's query projection intact.
		if idPresent != "true" {
			t.Errorf("Id after rejected update for %s: %s", fields, idPresent)
		}
	}
}
