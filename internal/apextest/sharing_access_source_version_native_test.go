package apextest

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

// Replay the captured access checks with the operation and its caller at the
// swept source version. The exception formatter retains its deployed API.
func TestSharingAccessSourceVersionGrid(t *testing.T) {
	const base = "testdata/conformance"
	rows := readNativeTSV(t, filepath.Join(base, "sharing_access_version_grid/org.tsv"))
	if len(rows) != 19*22+2 {
		t.Fatalf("expected 22 probes at 19 APIs and two mixed-version controls, got %d rows", len(rows))
	}
	for major := 50; major <= 68; major++ {
		api := fmt.Sprintf("%d.0", major)
		t.Run(api, func(t *testing.T) {
			want := map[string]string{}
			for _, row := range rows {
				if row["api"] == api && row["helper_api"] == api {
					want[row["probe"]] = row["observation"]
				}
			}
			if len(want) != 22 {
				t.Fatalf("expected 22 distinct probes, got %d", len(want))
			}
			root := t.TempDir()
			copyTreePlain(t, filepath.Join(base, "sharing_access_modes/project"), root)
			classes := filepath.Join(root, "force-app/main/default/classes")
			for name, family := range map[string]string{"SamFollow62": "follow", "SamGate56": "gate", "SamExtra66": "extra"} {
				copyTreePlain(t, filepath.Join(base, "sharing_access_"+family, "project/force-app/main/default/classes", name+".cls"), filepath.Join(classes, name+".cls"))
			}
			for _, name := range []string{"PclMsgCcLeadTest", "PclMsgSupport"} {
				copyTreePlain(t, filepath.Join(base, "external_user_query_denial/project", name+".cls"), filepath.Join(classes, name+".cls"))
			}
			copyTreePlain(t, filepath.Join(base, "external_user_query_denial/project-scratch-def.json"), filepath.Join(root, "config/project-scratch-def.json"))
			for _, name := range []string{"SamProbe62", "SamShW62", "SamShWo62", "SamGate56", "SamExtra66", "SamFollow62", "PclMsgCcLeadTest", "PclMsgSupport"} {
				copyTree(t, filepath.Join(classes, "SamFmt.cls-meta.xml"), filepath.Join(classes, name+".cls-meta.xml"), api)
			}
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"`+api+`"}`)
			writeFile(t, filepath.Join(classes, "SeededLeadCount.cls"), `@IsTest private class SeededLeadCount {
				@IsTest static void run() {
					User u = PclMsgSupport.community();
					System.runAs(new User(Id = UserInfo.getUserId())) {
						insert as system new Lead(Company='Fixture', LastName='Row');
					}
					String m;
					System.runAs(u) { m = LeadCountQuery.q(); }
					System.assert(false, 'admin=' + LeadCountQuery.q() + ' community=' + m);
				}
			}`)
			writeFile(t, filepath.Join(classes, "LeadCountQuery.cls"), `public class LeadCountQuery {
				public static String q() {
					try { return String.valueOf(Database.countQuery('SELECT COUNT() FROM Lead')); }
					catch (Exception e) { return e.getTypeName() + ':' + e.getMessage(); }
				}
			}`)
			copyTree(t, filepath.Join(classes, "SamFmt.cls-meta.xml"), filepath.Join(classes, "SeededLeadCount.cls-meta.xml"), "68.0")
			copyTree(t, filepath.Join(classes, "SamFmt.cls-meta.xml"), filepath.Join(classes, "LeadCountQuery.cls-meta.xml"), api)
			index := loadTestIndex(t, root)
			opts := Options{NoDiskCache: true, Parallelism: 1, LimitMode: vm.LimitModeStrict}
			var selected []TestCase
			for _, c := range Discover(index, opts) {
				if _, ok := want[c.ClassName+"."+c.MethodName]; ok {
					selected = append(selected, c)
				}
			}
			if len(selected) != len(want) {
				t.Fatalf("discovered %d of %d captured probes", len(selected), len(want))
			}
			run := RunCasesContext(t.Context(), index, opts, selected)
			for _, suite := range run.Suites {
				for _, c := range suite.Cases {
					probe := c.ClassName + "." + c.MethodName
					expected, ok := want[probe]
					if !ok || c.Problem == nil {
						t.Fatalf("unexpected result for %s: %+v", probe, c.Problem)
					}
					got := c.Problem.Message
					if !strings.HasPrefix(got, c.Problem.Type+": ") {
						got = c.Problem.Type + ": " + got
					}
					if got != expected {
						t.Errorf("%s: native=%q Glade=%q", probe, expected, got)
					}
					delete(want, probe)
				}
			}
			if len(want) != 0 {
				t.Fatalf("missing probe results: %v", want)
			}
		})
	}
}
