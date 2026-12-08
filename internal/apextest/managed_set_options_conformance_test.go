package apextest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// copyTreePlain copies a fixture tree verbatim (no API-version rewriting).
func copyTreePlain(t *testing.T, src, dst string) {
	t.Helper()
	info, err := os.Stat(src)
	if err != nil {
		t.Fatal(err)
	}
	if !info.IsDir() {
		body, err := os.ReadFile(src)
		if err != nil {
			t.Fatal(err)
		}
		writeFile(t, dst, string(body))
		return
	}
	if err := os.MkdirAll(dst, 0o755); err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(src)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		copyTreePlain(t, filepath.Join(src, entry.Name()), filepath.Join(dst, entry.Name()))
	}
}

// Native rows for SET-01 (managed_set_options): the managed SET OPTIONS /
// Database.QueryOptions.explicitNamespace surface, captured with the one
// approved managed Beta version (QueryProbe67 saved 67.0 with plain queries,
// QueryProbe68 saved 68.0 with the options queries) installed in a fresh
// subscriber scratch org. The captured subscriber classes seeded one row per
// object inside each test method — the packaged field only: the wave-1.1
// packet's planned subscriber twin on the installed custom object never
// materialized (every creation mechanism recorded an accepted request and
// the org describe kept listing only the packaged field) — then called the
// package probes:
//
//   - collisionUnset / collisionExplicitFalse / soloUnset: the packaged
//     class's unqualified custom name resolves the PACKAGE field (the Apex
//     Developer Guide's package namespace precedence) — the seeded row
//     counts, ROWS=1 at both caller APIs;
//   - collisionExplicitTrue / soloExplicitTrue: with explicitNamespace=true
//     there is no fallback to the packaged field, so a name with no
//     subscriber-local field raises the captured QueryException
//     "No such column '<field>' on entity '<object>' ...".
//
// The rows are identical at both subscriber caller APIs (67.0 and 68.0): the
// resolution follows the executing managed class, not the caller's version.
// The packet's qualified probe shipped the literal 'ns__Collide__c' (never
// templated), so its rows are a packet artifact and are not replayed.
func TestManagedSetOptionsNativeConformance(t *testing.T) {
	dir := filepath.Join("testdata", "conformance", "managed_set_options")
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
	if len(perAPI["67.0"]) != 5 || len(perAPI["68.0"]) != 5 {
		t.Fatalf("incomplete native matrix: 67.0 has %d cases, 68.0 has %d", len(perAPI["67.0"]), len(perAPI["68.0"]))
	}
	runConformanceAPIVersions(t, []string{"67.0", "68.0"}, func(t *testing.T, api string) {
		base := t.TempDir()
		root := filepath.Join(base, "consumer")
		copyTreePlain(t, filepath.Join(dir, "dep"), filepath.Join(base, "dep"))
		copyTreePlain(t, filepath.Join(dir, "project"), root)
		writeFile(t, filepath.Join(root, "glade.yml"), "project:\n  managedPackageDependencies: [\"gladens004:../dep\"]\n")
		class := "GpSetReplay" + strings.TrimSuffix(api, ".0")
		writeFile(t, filepath.Join(root, "force-app/main/default/classes", class+".cls"), managedSetOptionsReplaySource(class))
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
				rest, ok := strings.CutPrefix(c.Problem.Message, "Assertion Failed: SET_REPLAY|case=")
				if !ok || !strings.HasSuffix(c.Problem.Type, "AssertException") {
					t.Fatalf("no replay marker in %q", c.Problem.Message)
				}
				id, outcome, _ := strings.Cut(rest, "|out=")
				observed[id] = outcome
			}
		}
		if len(observed) != 5 {
			t.Fatalf("expected five observations, got %d (%v)", len(observed), observed)
		}
		for _, row := range rows {
			if row[1] != api {
				continue
			}
			if got := observed[row[0]]; got != row[3] {
				t.Errorf("%s@%s: native <%s> glade <%s>", row[0], api, row[3], got)
			}
		}
	})
}

// managedSetOptionsReplaySource mirrors the captured GpSeed67/68 probe
// classes: each method seeds one row (the packaged field only, as the
// captured runs did), then calls the package probe the captured classes
// called, recording ROWS=<n> or the exception.
func managedSetOptionsReplaySource(class string) string {
	methods := []struct {
		name string
		seed string
		body string
	}{
		{"collisionUnset", "seedCollision", "observed = 'ROWS=' + gladens004.QueryProbe67.countCollisionUnset();"},
		{"collisionExplicitFalse", "seedCollision", "observed = 'ROWS=' + gladens004.QueryProbe68.countCollisionExplicit(false);"},
		{"collisionExplicitTrue", "seedCollision", "observed = 'ROWS=' + gladens004.QueryProbe68.countCollisionExplicit(true);"},
		{"soloUnset", "seedSolo", "observed = 'ROWS=' + gladens004.QueryProbe67.countSoloUnset();"},
		{"soloExplicitTrue", "seedSolo", "observed = 'ROWS=' + gladens004.QueryProbe68.countSoloExplicit(true);"},
	}
	var b strings.Builder
	b.WriteString("@IsTest\nprivate class " + class + " {\n")
	b.WriteString("    private static String seedCollision() {\n")
	b.WriteString("        insert new gladens004__Collision__c(gladens004__Collide__c = 'pkg');\n")
	b.WriteString("        return 'SEEDED';\n")
	b.WriteString("    }\n")
	b.WriteString("    private static String seedSolo() {\n")
	b.WriteString("        insert new gladens004__Solo__c(gladens004__Only__c = 'pkg');\n")
	b.WriteString("        return 'SEEDED';\n")
	b.WriteString("    }\n")
	for _, m := range methods {
		call := m.seed + "()"
		b.WriteString("    @IsTest\n    static void " + m.name + "() {\n")
		b.WriteString("        String observed;\n        try {\n            " + call + ";\n            " + m.body + "\n")
		b.WriteString("        } catch (Exception e) {\n            observed = 'EXC|' + e.getTypeName() + '|' + e.getMessage();\n        }\n")
		b.WriteString("        System.assert(false, 'SET_REPLAY|case=" + m.name + "|out=' + observed);\n")
		b.WriteString("    }\n")
	}
	b.WriteString("}\n")
	return b.String()
}
