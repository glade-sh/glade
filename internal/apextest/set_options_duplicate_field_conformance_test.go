package apextest

import (
	"path/filepath"
	"strings"
	"testing"
)

// Native rows for the SET OPTIONS duplicate-field-name error
// (set_options_duplicate_field, REVIEW-HANDOFF follow-up 9): a
// default-mode (package-precedence) query that selects BOTH the
// unqualified and the namespace-qualified name of the same packaged field
// fails natively with a duplicate field name error, documented by the
// Apex Developer Guide's "Prevent Field Name Collisions in Managed SOQL
// Queries" alongside the SET-01 resolution rows. Captured with @IsTest
// probe classes saved at 62.0, 67.0 and 68.0 in a persistent namespaced
// campaign dev org (owner-approved; the object, field and probe classes
// were deployed for the capture and deleted and verified gone after it):
//
//   - dupDefault: the dynamic default-mode query selecting both
//     Pick__c and <ns>__Pick__c raises the captured duplicate-field
//     QueryException;
//   - dupExplicitFalse (68.0 probe only): the same two-name query bound
//     with Database.QueryOptions.explicitNamespace=false — which matches
//     the unset default — raises the same error;
//   - controlUnqualified / controlQualified: the one-name controls run
//     and count the row each test method seeds (ROWS=1).
//
// The rows are identical at all three probe APIs (62.0, 67.0 and 68.0):
// the duplicate follows the resolution, not the caller's version. The
// committed rows replay under the fixture's own namespace (gladens004);
// the captured org used the campaign packaging namespace, templated out
// of the committed rows like the managed_set_options fixture (no
// behavior depends on the token value).
func TestSetOptionsDuplicateFieldNativeConformance(t *testing.T) {
	runSetOptionsDuplicateFieldReplay(t, []string{"62.0", "67.0", "68.0"}, true)
}

func TestSetOptionsDuplicateFieldWithoutFieldGrantNativeConformance(t *testing.T) {
	runSetOptionsDuplicateFieldReplay(t, []string{"67.0", "68.0"}, false)
}

func runSetOptionsDuplicateFieldReplay(t *testing.T, apis []string, grant bool) {
	t.Helper()
	dir := filepath.Join("testdata", "conformance", "set_options_duplicate_field")
	rows := readReleaseGateTSV(t, filepath.Join(dir, "org.tsv"), "case,class_api,route,outcome")
	if len(rows) != 10 {
		t.Fatalf("incomplete native matrix: %d rows", len(rows))
	}
	perAPI := map[string]map[string]string{}
	for _, row := range rows {
		if row[2] != "istest" {
			t.Fatalf("unexpected native row %q", row)
		}
		if perAPI[row[1]] == nil {
			perAPI[row[1]] = map[string]string{}
		}
		if _, seen := perAPI[row[1]][row[0]]; seen {
			t.Fatalf("repeated native row %s@%s", row[0], row[1])
		}
		perAPI[row[1]][row[0]] = row[3]
	}
	if len(perAPI["62.0"]) != 3 || len(perAPI["67.0"]) != 3 || len(perAPI["68.0"]) != 4 {
		t.Fatalf("incomplete native matrix: 62.0 has %d cases, 67.0 has %d, 68.0 has %d",
			len(perAPI["62.0"]), len(perAPI["67.0"]), len(perAPI["68.0"]))
	}
	runConformanceAPIVersions(t, apis, func(t *testing.T, api string) {
		base := t.TempDir()
		root := filepath.Join(base, "consumer")
		copyTreePlain(t, filepath.Join(dir, "dep"), filepath.Join(base, "dep"))
		copyTreePlain(t, filepath.Join(dir, "project"), root)
		writeFile(t, filepath.Join(root, "glade.yml"), "project:\n  managedPackageDependencies: [\"gladens004:../dep\"]\n")
		if grant {
			const access = "DuplicateProjectionAccess"
			writeHarnessAccessPermissionSet(t, root, access, "gladens004__DupSel__c", []string{"gladens004__Pick__c"}, false)
			writeCapturedAssignments(t, root, access)
		}
		var methods []string
		for _, row := range rows {
			if row[1] == api && (grant || strings.HasPrefix(row[0], "dup")) {
				methods = append(methods, row[0])
			}
		}
		class := "DupReplay" + strings.TrimSuffix(api, ".0")
		writeFile(t, filepath.Join(root, "force-app/main/default/classes", class+".cls"), setOptionsDuplicateFieldReplaySource(class, api, methods))
		writeFile(t, filepath.Join(root, "force-app/main/default/classes", class+".cls-meta.xml"), "<ApexClass><apiVersion>"+api+"</apiVersion></ApexClass>")
		index := loadTestIndex(t, root)
		if index.HasErrors() {
			t.Fatal(index.Diagnostics)
		}
		run := Run(index, Options{SelectedClasses: []string{class}, NoDiskCache: true, Parallelism: 1})
		observed := map[string]string{}
		for _, suite := range run.Suites {
			for _, c := range suite.Cases {
				if c.Problem == nil {
					t.Fatalf("case %s passed; native rows all assert", c.MethodName)
				}
				rest, ok := strings.CutPrefix(c.Problem.Message, "Assertion Failed: DUP_REPLAY|case=")
				if !ok || !strings.HasSuffix(c.Problem.Type, "AssertException") {
					t.Fatalf("no replay marker in %q", c.Problem.Message)
				}
				id, outcome, _ := strings.Cut(rest, "|out=")
				observed[id] = outcome
			}
		}
		if len(observed) != len(methods) {
			t.Fatalf("expected %d observations at %s, got %d (%v)", len(methods), api, len(observed), observed)
		}
		for _, method := range methods {
			if got, want := observed[method], perAPI[api][method]; got != want {
				t.Errorf("%s@%s: native <%s> glade <%s>", method, api, want, got)
			}
		}
	})
}

// setOptionsDuplicateFieldReplaySource mirrors the captured DupSel probe
// classes: each method seeds one row of the packaged object (the packaged
// field only) inside the test, then calls the package probe method the
// captured classes ran inline, recording ROWS=<n> or the exception.
func setOptionsDuplicateFieldReplaySource(class, api string, methods []string) string {
	probe := "gladens004.DupSelProbe" + strings.TrimSuffix(api, ".0")
	var b strings.Builder
	b.WriteString("@IsTest\nprivate class " + class + " {\n")
	for _, m := range methods {
		b.WriteString("    @IsTest\n    static void " + m + "() {\n")
		b.WriteString("        String observed;\n        try {\n")
		b.WriteString("            insert as system new gladens004__DupSel__c(gladens004__Pick__c = 'seed');\n")
		b.WriteString("            " + "observed = " + probe + "." + m + "();\n")
		b.WriteString("        } catch (Exception e) {\n            observed = 'EXC|' + e.getTypeName() + '|' + e.getMessage();\n        }\n")
		b.WriteString("        System.assert(false, 'DUP_REPLAY|case=" + m + "|out=' + observed);\n")
		b.WriteString("    }\n")
	}
	b.WriteString("}\n")
	return b.String()
}
