package apextest

import (
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestRefusedPassNativeConformance logs the turns of a pass that is taken back
// because a trigger or a flow refused some of its rows, and of the update that many
// interviews of one save make on the same master.
//
// NATIVE refused_pass/org.tsv and many.tsv, @IsTest at 50.0, 62.0, 67.0 and 68.0
func TestRefusedPassNativeConformance(t *testing.T) {
	checkRefusedPass(t, "testdata/conformance/refused_pass", "org.tsv", "many.tsv")
}

// An upsert saves its new and its known rows apart, each with a flow update of at
// most twelve parts.
//
// NATIVE refused_pass_upsert/org.tsv and refused_pass_upsert_order/org.tsv, @IsTest
// at 50.0, 62.0, 67.0 and 68.0
func TestRefusedPassOfAnUpsertNativeConformance(t *testing.T) {
	checkRefusedPass(t, "testdata/conformance/refused_pass_upsert", "org.tsv")
}

func TestOrderOfAnUpsertNativeConformance(t *testing.T) {
	checkRefusedPass(t, "testdata/conformance/refused_pass_upsert_order", "org.tsv")
}

func checkRefusedPass(t *testing.T, dir string, files ...string) {
	recordID := regexp.MustCompile(`Api call: [0-9A-Za-z]{15}\b`)
	for _, api := range []string{"50.0", "62.0", "67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			want := map[string]string{}
			for _, file := range files {
				for _, row := range readReleaseGateTSV(t, filepath.Join(dir, file), observedTestHeader) {
					if row[1] == api {
						want[row[0]] = strings.ReplaceAll(strings.TrimSpace(row[5]), `\n`, "\n")
					}
				}
			}
			seen := 0
			root := capturedProject(t, dir+"/force-app/main/default", api)
			// Only the classes and triggers have the version. A Custom Error needs a newer project.
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"62.0"}`)
			run := Run(loadTestIndex(t, root), Options{NoDiskCache: true})
			for _, excluded := range run.ExcludedClasses {
				t.Fatalf("%s line %d: %s", excluded.ClassName, excluded.Line, excluded.Message)
			}
			for _, suite := range run.Suites {
				for _, c := range suite.Cases {
					id, got := c.ClassName+"."+c.MethodName, ""
					if c.Problem != nil {
						got = strings.TrimSpace(strings.TrimPrefix(c.Problem.Message, "Assertion Failed: "))
						got = recordID.ReplaceAllString(got, "Api call: ID")
					}
					native, ok := want[id]
					if !ok {
						t.Errorf("no row for %s", id)
						continue
					}
					seen++
					if (api == "67.0" || api == "68.0") && strings.Contains(id, ".n200_") && strings.Contains(id, "_update_") {
						continue // See RUN-FACTS.txt.
					}
					if strings.Contains(id, ".noteMany_") {
						// The cut can go through the last Id.
						native = native[:len(native)-40]
						got = got[:min(len(got), len(native))]
					}
					if got != native {
						t.Errorf("NATIVE %s\nwant %.1500s\ngot  %.1500s", id, native, got)
					}
				}
			}
			if seen != len(want) {
				t.Errorf("%d tests ran for %d rows", seen, len(want))
			}
		})
	}
}

// Code saved before API 50 keeps the answers of Glade 0.5.4: a statement for each
// value, no refusal, and no turn of the parents beyond those. The expected texts
// are those that 0.5.4 gives for the same classes, but for the query of the flow's
// filter, which every version is charged for since 0.5.5.
func TestUpsertPartsBelowAPI50(t *testing.T) {
	root := capturedProject(t, "testdata/conformance/refused_pass_upsert/force-app/main/default", "49.0")
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"62.0"}`)
	want := map[string]string{
		"new13_id_atomic":   "OBS ok 13 bad [] | statements 14 rows 26 queries 1 | p0:13/n12 | {} |",
		"new13_id_partial":  "OBS ok 13 bad [] | statements 14 rows 26 queries 1 | p0:13/n12 | {} |",
		"both13_id_atomic":  "OBS ok 26 bad [] | statements 27 rows 52 queries 2 | p0:26/n12 | {} |",
		"both13_id_partial": "OBS ok 26 bad [] | statements 27 rows 52 queries 2 | p0:26/n12 | {} |",
	}
	seen := 0
	for _, suite := range Run(loadTestIndex(t, root), Options{NoDiskCache: true}).Suites {
		for _, c := range suite.Cases {
			if text, ok := want[c.MethodName]; ok && c.Problem != nil {
				seen++
				if got := strings.TrimPrefix(c.Problem.Message, "Assertion Failed: "); !strings.HasPrefix(got, text) {
					t.Errorf("%s\nwant %s\ngot  %.300s", c.MethodName, text, got)
				}
			}
		}
	}
	if seen != len(want) {
		t.Errorf("%d answers, want %d", seen, len(want))
	}
}

// An atomic statement whose flow refuses rows does not pay for its flows, also
// when no parent sums the rows.
//
// NATIVE refused-pass-fault noFault_13_atomic and noFault_14_atomic, @IsTest at
// 50.0, 62.0, 67.0 and 68.0: 0 queries, 1 statement and only the rows of the list.
func TestRefusedAtomicStatementDoesNotPayForItsFlows(t *testing.T) {
	files := createRoundFiles()
	orderedFlow(files, "Touch", "Src__c", "RecordAfterSave", "Upd", createRoundElement("recordUpdates", "Upd", "", `<filterLogic>and</filterLogic><filters><field>Id</field><operator>EqualTo</operator><value><elementReference>$Record.Parent__c</elementReference></value></filters><inputAssignments><field>Note__c</field><value><elementReference>$Record.Note__c</elementReference></value></inputAssignments><object>Rp__c</object>`), 1)
	saveRepairSource(files, "classes/RpTest.cls", "ApexClass", `@IsTest private class RpTest {
    static void run(Integer n, Boolean whole, Integer good, String used) {
        Rp__c p = new Rp__c(Name='p'); insert p;
        List<Src__c> rows = new List<Src__c>();
        for (Integer i = 0; i < n; i++) rows.add(new Src__c(Name='n' + i, Parent__c=p.Id, Note__c='v' + i));
        Integer q = Limits.getQueries(), s = Limits.getDmlStatements(), r = Limits.getDmlRows();
        try { Database.insert(rows, whole); System.assertEquals(false, whole && n > 12); }
        catch (DmlException e) { System.assertEquals(n - 12, e.getNumDml()); System.assertEquals(StatusCode.DUPLICATE_VALUE, e.getDmlType(0)); }
        System.assertEquals(used, (Limits.getQueries() - q) + '/' + (Limits.getDmlStatements() - s) + '/' + (Limits.getDmlRows() - r));
        System.assertEquals(good, [SELECT COUNT() FROM Src__c]);
    }
    @IsTest static void twelve() { run(12, true, 12, '1/2/24'); }
    @IsTest static void thirteen() { run(13, true, 0, '0/1/13'); }
    @IsTest static void fourteen() { run(14, true, 0, '0/1/14'); }
    @IsTest static void partial() { run(13, false, 12, '1/2/25'); }
}`)
	checkSummaryCases(t, files, 4)
}
