package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/dml"
	"github.com/glade-sh/glade/internal/storage"
)

func TestExplicitKeyPreflightNative(t *testing.T) {
	const fixture = "testdata/conformance/g2p_keys"
	const evidence = fixture + "/org.tsv"
	cases := []struct{ name, behavior string }{
		{"atomic", "oversized selector precedes required-field validation and trigger dispatch"},
		{"access", "explicit access mode and source API determine the upsert exception"},
		{"duplicates", "selector length precedes duplicate-input detection"},
		{"stored", "seed writes validate UTF-16 length"},
		{"narrowed", "a retained oversized selector cannot update the matching record"},
	}
	rows := readReleaseGateTSV(t, evidence, "api,route,probe,compiled,outcome")
	if len(rows) != 19*len(cases) {
		t.Fatalf("expected %d API/route observations, got %d", 19*len(cases), len(rows))
	}
	paddedRows := readReleaseGateTSV(t, fixture+"/padded_options/org.tsv", "api,route,outcome")
	if len(paddedRows) != 2 || paddedRows[0][0] != "62.0" || paddedRows[0][1] != "anonymous" ||
		paddedRows[1][0] != "62.0" || paddedRows[1][1] != "isTest" || paddedRows[0][2] != paddedRows[1][2] {
		t.Fatalf("unexpected padded options captures: %v", paddedRows)
	}
	const modeEvidence = "testdata/conformance/g2p_key_modes/org.tsv"
	modeRows := readReleaseGateTSV(t, modeEvidence, "api,route,probe,compiled,stage,outcome")
	if len(modeRows) != 19*4 {
		t.Fatalf("expected 76 access-mode and truncation observations, got %d", len(modeRows))
	}
	root := t.TempDir()
	if err := os.CopyFS(root, os.DirFS(filepath.Join(fixture, "project"))); err != nil {
		t.Fatal(err)
	}
	for version := 50; version <= 68; version++ {
		for _, method := range []struct{ name, source string }{{"Three", "access_default"}, {"Four", "access"}} {
			body := readCapturedApex(t, filepath.Join(fixture, method.source+".apex"))
			name := fmt.Sprintf("RidgeMode%s%d", method.name, version)
			prefix := filepath.Join(root, "force-app", "main", "default", "classes", name+".cls")
			writeFile(t, prefix, "public class "+name+" { public static void observe() {\n"+body+"\n} }\n")
			writeFile(t, prefix+"-meta.xml", gapClassMeta(fmt.Sprintf("%d.0", version)))
		}
	}
	paddedBody := readCapturedApex(t, filepath.Join(fixture, "padded_options", "probe.apex"))
	const paddedClass = "RidgePaddedOptionsTest"
	paddedPath := filepath.Join(root, "force-app/main/default/classes", paddedClass+".cls")
	writeFile(t, paddedPath, "@IsTest private class "+paddedClass+" { @IsTest static void observe() {\n"+routeProbeBody(paddedBody)+"\n} }")
	writeFile(t, paddedPath+"-meta.xml", gapClassMeta("62.0"))
	for _, object := range []string{"RidgeKey__c", "RidgeLegacy__c"} {
		writeHarnessAccessPermissionSet(t, root, "Memo"+strings.TrimSuffix(object, "__c"), object, []string{"Memo__c"}, false)
		writeFile(t, filepath.Join(root, "force-app/main/default/objects", object, "fields/Memo__c.field-meta.xml"),
			`<CustomField xmlns="http://soap.sforce.com/2006/04/metadata"><fullName>Memo__c</fullName><label>Memo</label><type>TextArea</type></CustomField>`)
	}
	index := loadTestIndex(t, root)
	triggers, failures := compileProjectTriggers(index)
	if len(failures) != 0 || len(triggers) != 2 {
		t.Fatalf("trigger count=%d, failures=%v", len(triggers), failures)
	}
	org := orgFromIndex(index)
	// The scratch org supports API 68 even when an older source executes.
	org.APIVersion = "68.0"
	// Salesforce retained both existing values when the field narrowed from 8 to 5.
	legacy := org.Objects["RidgeLegacy__c"]
	field := legacy.Definition.Fields["Token__c"]
	if field.Length != 5 {
		t.Fatalf("captured selector width is 5, got %d", field.Length)
	}
	field.Length = 8
	legacy.Definition.Fields["Token__c"] = field
	engine := dml.NewEngine(&org)
	for _, seed := range []struct{ name, key string }{{"ASCII", "abcdef"}, {"Control", "five5"}, {"Unicode", "four🚀"}} {
		results := engine.Insert([]storage.Record{{Object: "RidgeLegacy__c", Fields: map[string]storage.Value{
			"Name": storage.StringValue(seed.name), "Token__c": storage.StringValue(seed.key),
		}}})
		if !results[0].Success {
			t.Fatalf("seed %s: %v", seed.name, results[0])
		}
	}
	field.Length = 5
	legacy.Definition.Fields["Token__c"] = field
	assignCapturedPermissionSets(t, &org, "RidgeProbeAccess", "RidgeLegacyAccess", "MemoRidgeKey", "MemoRidgeLegacy")
	runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
	for _, trigger := range triggers {
		if err := runner.base.RegisterTrigger(trigger); err != nil {
			t.Fatal(err)
		}
	}
	compare := func(t *testing.T, api, source, want string) {
		t.Helper()
		_, err := runAnonymousObservation(t, runner, index, source, api)
		message := anonymousAssertionMessage(t, err)
		_, payload, ok := strings.Cut(message, "RIDGE|")
		if !ok || payload != want {
			t.Errorf("native=%s\nGlade=%s", want, message)
		}
	}
	for version := 50; version <= 68; version++ {
		api := fmt.Sprintf("%d.0", version)
		t.Run(api, func(t *testing.T) {
			for i, check := range []struct{ route, probe, class string }{
				{"anonymous", "access_default", ""},
				{"saved", "access_default", "Three"},
				{"saved", "access", "Four"},
				{"anonymous", "truncation", ""},
			} {
				offset := (version-50)*4 + i
				row := modeRows[offset]
				t.Run(check.route+"_"+check.probe, func(t *testing.T) {
					behavior := "explicit access mode governs oversized-key rejection and trigger visits"
					if check.probe == "truncation" {
						behavior = "explicit truncation cuts external-ID Text at its UTF-16 width"
					}
					t.Logf("NATIVE %s %s:%d %s %s", behavior, modeEvidence, offset+2, check.route, api)
					if row[0] != api || row[1] != check.route || row[2] != check.probe || row[3] != "true" || row[4] != "execute" {
						t.Fatalf("unexpected row %v", row[:5])
					}
					var src string
					if check.class != "" {
						src = fmt.Sprintf("RidgeMode%s%d.observe();", check.class, version)
					} else {
						src = readCapturedApex(t, filepath.Join(fixture, check.probe+".apex"))
					}
					compare(t, api, src, row[5])
				})
			}
			if version == 62 {
				for _, check := range []struct{ name, source string }{
					{"mixed_upsert_text", `
						List<SObject> rows = new List<SObject>{
							new RidgeKey__c(Name='Triggered', Token__c='k', Memo__c='\ttrim\t'),
							new RidgeLegacy__c(Name='Sibling', Token__c='l', Memo__c='\nkept\n')
						};
						Database.UpsertResult[] results = Database.upsert(rows, RidgeKey__c.Token__c, false);
						System.assert(results[0].isSuccess() && results[1].isSuccess());
						System.assertEquals('trim', [SELECT Memo__c FROM RidgeKey__c WHERE Name='Triggered'].Memo__c);
						System.assertEquals('\nkept\n', [SELECT Memo__c FROM RidgeLegacy__c WHERE Name='Sibling'].Memo__c);
						results = Database.upsert(new List<SObject>{
							new RidgeLegacy__c(Name='First', Token__c='m'),
							new RidgeKey__c(Name='Second', Token__c='n', Memo__c='\nkept\n')
						}, RidgeKey__c.Token__c, false);
						System.assert(results[0].isSuccess() && results[1].isSuccess());
						System.assertEquals('\nkept\n', [SELECT Memo__c FROM RidgeKey__c WHERE Name='Second'].Memo__c);
						RidgeKey__c second = [SELECT Id, Name, Memo__c FROM RidgeKey__c WHERE Name='Second'];
						second.Name = 'Renamed';
						update second;
						System.assertEquals('\nkept\n', [SELECT Memo__c FROM RidgeKey__c WHERE Id=:second.Id].Memo__c);
					`},
					{"partial_surrogate_width", `
						String pair = '🚀';
						for (Integer edge : new List<Integer>{0, 1}) {
							RidgeKey__c row = new RidgeKey__c(Name='Write', Token__c=pair.substring(edge, edge+1) + pair + 'ZZ');
							Database.SaveResult saved = Database.insert(row, false);
							System.assert(!saved.isSuccess());
							System.assertEquals(StatusCode.STRING_TOO_LONG, saved.getErrors()[0].getStatusCode());
						}
					`},
					{"inline_fitting_surrogate", `
						RidgeKey__c row = new RidgeKey__c(Name='Write', Token__c='🚀'.substring(0, 1) + '🚀Z');
						Database.DMLOptions opts = new Database.DMLOptions();
						opts.allowFieldTruncation = true;
						System.assert(Database.insert(row, opts).isSuccess());
						String stored = [SELECT Token__c FROM RidgeKey__c WHERE Id=:row.Id].Token__c;
						System.assertEquals(new List<Integer>{55357, 55357, 56960, 90}, stored.getChars());
					`},
				} {
					t.Run(check.name, func(t *testing.T) {
						if _, err := runAnonymousObservation(t, runner, index, check.source, api); err != nil {
							t.Fatal(err)
						}
					})
				}
				t.Run("padded_record_options", func(t *testing.T) {
					result, err := runAnonymousObservation(t, runner, index, paddedBody, api)
					want := "PADDED|" + paddedRows[0][2]
					if err != nil || len(result.Debug) != 1 || result.Debug[0] != want {
						t.Errorf("anonymous: got %q (%v), want %s", result.Debug, err, want)
					}
					message := runIsTestRouteProbe(t, index, paddedClass, "observe")
					if want := "Assertion Failed: PADDED|" + paddedRows[1][2]; message != want {
						t.Fatalf("saved @IsTest: got %q, want %q", message, want)
					}
				})
			}
			for i, probe := range cases {
				name := probe.name
				offset := (version-50)*len(cases) + i
				row := rows[offset]
				t.Run(name, func(t *testing.T) {
					t.Logf("NATIVE %s %s:%d anonymous %s", probe.behavior, evidence, offset+2, api)
					if row[0] != api || row[1] != "anonymous" || row[2] != name || row[3] != "true" {
						t.Fatalf("unexpected row %v", row[:4])
					}
					compare(t, api, readCapturedApex(t, filepath.Join(fixture, name+".apex")), row[4])
				})
			}
		})
	}
}
