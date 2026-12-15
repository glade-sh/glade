package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/vm"
)

func TestGateAnonymousUserRecordAccessModes(t *testing.T) {
	const dir = "testdata/conformance/g2p_ura_mode_controls"
	const path = dir + "/org.tsv"
	rows := readNativeTSV(t, path)
	incident := regexp.MustCompile(`^(System\.UnexpectedException: Salesforce System Error: )[0-9]+-[0-9]+( \(-[0-9]+\) \(-[0-9]+\))$`)
	cases := []string{"count", "count-with-binds", "cursor", "cursor-open", "cursor-system", "cursor-with-binds", "cursor-with-binds-open", "cursor-with-binds-system", "locator", "locator-with-binds", "query", "query-with-binds"}
	if len(rows) != 19*len(cases) {
		t.Fatalf("expected all 19 API versions for all %d routes, got %d rows", len(cases), len(rows))
	}
	for version := 50; version <= 68; version++ {
		api := fmt.Sprintf("%d.0", version)
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q}`, api))
			index := loadTestIndex(t, root)
			org := storage.NewOrgState()
			storage.EnsureDeterministicPlatformData(&org)
			storage.EnsureStandardObject(&org, "Account")
			storage.EnsureStandardObject(&org, "UserRecordAccess")
			org.APIVersion = api
			runner := newConformanceRunner(t, index, conformanceRunnerOptions{Org: &org})
			for j, name := range cases {
				i := (version-50)*len(cases) + j
				row := rows[i]
				t.Run(name, func(t *testing.T) {
					if row["api"] != api || row["route"] != "anonymous" || row["case"] != name {
						t.Fatalf("unexpected row %d", i+2)
					}
					t.Logf("NATIVE %s internal/apextest/%s:%d %s %s", name, path, i+2, row["route"], api)
					data, err := os.ReadFile(filepath.Join(dir, name+".apex"))
					if err != nil {
						t.Fatal(err)
					}
					source := string(data)
					analysis := sema.AnalyzeAnonymous(index, source, api)
					for _, d := range analysis.Diagnostics {
						if d.Severity != diagnostic.Error {
							continue
						}
						msg := d.NativeMessage
						if msg == "" {
							msg = d.Message
						}
						if row["status"] != "compile" || msg != row["observation"] {
							t.Fatalf("native %s %q, Glade compile %q", row["status"], row["observation"], msg)
						}
						return
					}
					if row["status"] != "observed" && row["status"] != "uncaught" {
						t.Fatalf("native %s %q, Glade compiled", row["status"], row["observation"])
					}
					program, err := vm.CompileAnonymousWithOptions(source, vm.CompileOptions{APIVersion: api})
					if err != nil {
						t.Fatal(err)
					}
					_, err = runner.execute(program)
					if err == nil {
						t.Fatal("missing observation")
					}
					if row["status"] == "uncaught" {
						// The incident number changes on every invocation. Match its
						// complete format and preserve both copies of the stable fault code.
						native := incident.FindStringSubmatch(row["observation"])
						actual := incident.FindStringSubmatch(err.Error())
						if len(native) != 3 || len(actual) != 3 || native[2] != actual[2] {
							t.Fatalf("native %q, Glade %v", row["observation"], err)
						}
						return
					}
					_, actual, found := strings.Cut(err.Error(), "Assertion Failed: ORIOLE|")
					if !found || actual != row["observation"] {
						t.Fatalf("native %q, Glade %v", row["observation"], err)
					}
				})
			}
		})
	}
}
