package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
)

const securityEnforcedDeniedRow = "QueryException|Insufficient permissions: secure query included inaccessible field|"

// securityEnforcedUnproven runs Ag7Gd, queries WITH SECURITY_ENFORCED whose
// form no captured row covers, and returns the answers by "user case".
func securityEnforcedUnproven(t *testing.T, api string) map[string]string {
	t.Helper()
	conformance := filepath.Join("testdata", "conformance")
	root := inaccessibleShapesProject(t, filepath.Join(conformance, "security_enforced_lookups"), api)
	body, err := os.ReadFile(filepath.Join(conformance, "security_enforced_unproven", "Ag7Gd.cls"))
	if err != nil {
		t.Fatal(err)
	}
	class := filepath.Join(root, "force-app", "main", "default", "classes", "Ag7Gd.cls")
	writeFile(t, class, string(body))
	writeFile(t, class+"-meta.xml", `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+api+`</apiVersion><status>Active</status></ApexClass>`)
	index := loadTestIndex(t, root)
	if analysis := sema.Analyze(index); index.HasErrors() || analysis.HasErrors() {
		t.Fatalf("source diagnostics: %v %v", index.Diagnostics, analysis.Diagnostics)
	}
	report := Run(index, Options{SelectedClasses: []string{"Ag7Gd"}, NoDiskCache: true, Parallelism: 1})
	users := map[string]string{"ras": "reader", "std": "standard", "nor": "admin", "ada": "runas"}
	got := map[string]string{}
	for _, suite := range report.Suites {
		for _, c := range suite.Cases {
			if c.Problem == nil || !strings.Contains(c.Problem.Message, "CAPTURE\n") {
				t.Fatalf("%s: no answers: %+v", c.MethodName, c.Problem)
			}
			_, body, _ := strings.Cut(c.Problem.Message, "CAPTURE\n")
			for _, line := range strings.Split(body, "\n") {
				if name, value, ok := strings.Cut(line, "="); ok {
					got[users[c.MethodName[:3]]+" "+name] = value
				}
			}
		}
	}
	return got
}

// A form without a captured row answers as the published Glade 0.4.3, whose
// outcomes v0.4.3.tsv records. Only the message of a denied object or field may
// be the captured one (custom_profile_access L2Enf k7, user_mode_access_modes
// kid_ses). A form that gets a native row moves to that fixture.
func TestSecurityEnforcedUnprovenFormsKeepAnswers(t *testing.T) {
	rows := readReleaseGateTSV(t, filepath.Join("testdata", "conformance", "security_enforced_unproven", "v0.4.3.tsv"), "apis,user,observation,cases")
	runConformanceAPIVersions(t, []string{"50.0", "62.0", "68.0"}, func(t *testing.T, api string) {
		got := securityEnforcedUnproven(t, api)
		var diff []string
		compared := 0
		for _, row := range rows {
			if !slices.Contains(strings.Fields(row[0]), strings.TrimSuffix(api, ".0")) {
				continue
			}
			for _, name := range strings.Split(row[3], ";") {
				compared++
				value := got[row[1]+" "+name]
				denied := strings.HasPrefix(row[2], "QueryException|sObject type '") || strings.HasPrefix(row[2], "QueryException|No such column '")
				if value != row[2] && !(denied && value == securityEnforcedDeniedRow) {
					diff = append(diff, fmt.Sprintf("%s %s\n  0.4.3=%s\n  now  =%s", row[1], name, row[2], value))
				}
			}
		}
		if compared != 444 {
			t.Errorf("%d recorded, %d answers", compared, len(got))
		}
		if len(diff) != 0 {
			slices.Sort(diff)
			t.Errorf("%d of %d differ:\n%s", len(diff), compared, strings.Join(diff, "\n"))
		}
	})
}

// The approval history query and its kind, and MAX of a lookup that
// Salesforce answers, stay answered.
func TestSecurityEnforcedOrdinaryPolymorphicQueriesAnswer(t *testing.T) {
	runConformanceAPIVersions(t, []string{"50.0", "62.0"}, func(t *testing.T, api string) {
		got := securityEnforcedUnproven(t, api)
		for _, user := range []string{"admin", "runas", "standard"} {
			for _, name := range []string{
				"child steps", "child tasks_who", "child tasks_who_ord", "child events_who", "child events_who_ord", "child shares",
				"SetupEntityAccess.SetupEntity.Name max", "RecordAction.Record.Name max", "RecordActionHistory.ParentRecord.Name max",
				"CaseParticipant.Participant.Name sel", "SocialPost.Who.Name sel", "Visit.Visitor.Name sel", "AgentWork.WorkItem.Name max",
			} {
				if value := got[user+" "+name]; value != "ok" {
					t.Errorf("%s %s = %q", user, name, value)
				}
			}
		}
		for _, name := range []string{"admin child lookup_id", "reader child lookup_id", "admin child lookup_whr", "runas child lookup_whr", "admin Case.Source.Name sel"} {
			if value := got[name]; value != "ok" {
				t.Errorf("%s = %q", name, value)
			}
		}
	})
}
