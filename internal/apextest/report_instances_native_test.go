package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

// The report instance list is unordered. Both orders occur on the same
// source. Preserve every id and the separate query of the second report.
var reportListDigits = regexp.MustCompile(`[0-9]+:[0-9]+\|`)

func reportRunObservation(msg string) string {
	msg = strings.ReplaceAll(msg, "|y|x|other=", "|x|y|other=")
	return reportListDigits.ReplaceAllStringFunc(msg, func(s string) string {
		start := strings.IndexByte(s, ':') + 1
		digits := []byte(s[start : len(s)-1])
		slices.Sort(digits)
		return s[:start] + string(digits) + "|"
	})
}

func TestProjectReportInstancesNative(t *testing.T) {
	for _, bound := range []bool{false, true} {
		t.Run(fmt.Sprintf("bound=%v", bound), func(t *testing.T) {
			defer vm.SetBoundTier(bound)()
			t.Run("lifecycle", func(t *testing.T) { replayReportRuns(t, "", 7) })
			t.Run("identity", func(t *testing.T) { replayReportRuns(t, "/identity", 5) })
		})
	}
}

func replayReportRuns(t *testing.T, suffix string, methods int) {
	const base = "testdata/conformance/report_instances"
	dir := base + suffix
	raw, err := os.ReadFile(dir + "/org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	repeat, err := os.ReadFile(dir + "/repeat.tsv")
	if err != nil || reportRunObservation(string(raw)) != reportRunObservation(string(repeat)) {
		t.Fatalf("repeat observations disagree: %v", err)
	}
	rows := strings.Split(strings.TrimSpace(string(raw)), "\n")[1:]
	if len(rows) != 4 {
		t.Fatalf("got %d report rows", len(rows))
	}
	for _, row := range rows {
		col := strings.Split(row, "\t")
		if len(col) != 9 || col[2] != "istest" || col[1] != col[6] {
			t.Fatalf("invalid report capture %q", row)
		}
		api := col[1]
		t.Run(api, func(t *testing.T) {
			want := map[string]string{}
			for _, entry := range strings.Split(col[5], "; ") {
				method, msg, ok := strings.Cut(entry, "=Fail ")
				if !ok {
					t.Fatal(entry)
				}
				want[method] = reportRunObservation(msg)
			}
			if len(want) != methods {
				t.Fatalf("only %d observations", len(want))
			}
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
			if err := os.CopyFS(root, os.DirFS(base+"/project")); err != nil {
				t.Fatal(err)
			}
			writeFile(t, filepath.Join(root, "force-app/main/default/classes/ReportRuns.cls-meta.xml"), `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+api+`</apiVersion><status>Active</status></ApexClass>`)
			if suffix != "" {
				body, err := os.ReadFile(dir + "/ReportRuns.cls")
				if err != nil {
					t.Fatal(err)
				}
				writeFile(t, filepath.Join(root, "force-app/main/default/classes/ReportRuns.cls"), string(body))
			}
			index := loadTestIndex(t, root)
			run := Run(index, Options{NoDiskCache: true, Parallelism: 1})
			for _, suite := range run.Suites {
				for _, c := range suite.Cases {
					expected, ok := want[c.MethodName]
					if !ok || c.Problem == nil {
						t.Fatalf("missing native observation for %s", c.MethodName)
					}
					msg := c.Problem.Type + ": " + c.Problem.Message
					if reportRunObservation(msg) != expected {
						t.Errorf("%s: got %s, want %s", c.MethodName, msg, expected)
					}
					delete(want, c.MethodName)
				}
			}
			if len(want) != 0 {
				t.Fatalf("unreplayed methods %v: %v", want, firstRunProblem(run))
			}
		})
	}
}

// Salesforce can finish the job between two reads in anonymous Apex. Check
// only the submission and identity shared by both captures, in a fresh VM.
func TestProjectReportSubmissionAnonymous(t *testing.T) {
	const dir = "testdata/conformance/report_instances"
	const stable = "new=New:true:true:true:true:false:System.NoDataFoundException The report results aren't available because the instance has not finished running."
	for _, api := range []string{"50.0", "62.0", "67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			for _, capture := range []string{"first", "second"} {
				raw, err := os.ReadFile(dir + "/anonymous-" + capture + ".tsv")
				if err != nil {
					t.Fatal(err)
				}
				rowFound := false
				for _, row := range strings.Split(string(raw), "\n") {
					if strings.HasPrefix(row, "execute\t"+api+"\t") {
						for _, item := range strings.Split(strings.Split(row, "\t")[5], "|") {
							if strings.HasPrefix(item, "list=") && strings.HasSuffix(item, ":true") {
								rowFound = strings.Contains(row, stable+"|get=")
							}
						}
					}
				}
				if !rowFound {
					t.Fatalf("missing submission for %s", capture)
				}
			}
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
			base := filepath.Join(root, "force-app/main/default/reports")
			if err := os.MkdirAll(base, 0755); err != nil {
				t.Fatal(err)
			}
			if err := os.CopyFS(base, os.DirFS(dir+"/project/force-app/main/default/reports")); err != nil {
				t.Fatal(err)
			}
			index := loadTestIndex(t, root)
			org := orgFromIndex(index)
			runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
			_, err := runAnonymousObservation(t, runner, index, `
Id rid=[SELECT Id FROM Report WHERE DeveloperName='LocalAccounts' LIMIT 1].Id;
Reports.ReportInstance i=Reports.ReportManager.runAsyncReport(rid);
System.assertEquals('New',i.getStatus());
System.assertEquals(rid,i.getReportId());
System.assertEquals(UserInfo.getUserId(),i.getOwnerId());
System.assertNotEquals(null,i.getRequestDate());
System.assertEquals(null,i.getCompletionDate());
System.assertEquals(i.getId(),Reports.ReportManager.getReportInstance(i.getId()).getId());
System.assertEquals(i.getId(),Reports.ReportManager.getReportInstances(rid)[0].getId());`, api)
			if err != nil {
				t.Fatal(err)
			}
		})
	}
}
