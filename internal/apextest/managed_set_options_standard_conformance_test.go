package apextest

import (
	"path/filepath"
	"strings"
	"testing"
)

// Native rows for the second SET-01 managed package version
// (managed_set_options_standard): a packaged custom field on a STANDARD
// object (Account.Collide__c, the Apex Developer Guide's example shape)
// installed in a subscriber that holds a subscriber-local twin field of the
// same name (Account.Collide__c). Managed Beta 1.0 (Beta 9) carries
// AcctProbe67 (saved 67.0) and AcctProbe68 (saved 68.0), each with the same
// plain, static, qualified and SET OPTIONS explicitNamespace probes.
// Subscriber @IsTest classes saved at 62.0, 66.0, 67.0 and 68.0 seed one
// Account (local twin = 'sub', packaged field = 'pkg') inside each test
// method and call the probes with either value.
//
// Beta 10 adds AcctDot67/AcctDot68 (dotted reads and writes, getMap,
// getDescribe and static tokens from the package) and subscriber cases for
// the same surfaces.
//
// Native answers (identical at every subscriber caller API):
//
//   - unset, static SOQL and explicitNamespace=false in the package: the
//     packaged class resolves its own field (package precedence), so the
//     'pkg' value counts and the 'sub' value does not;
//   - explicitNamespace=true in a class saved 68.0: the unqualified name
//     resolves the subscriber-local twin ('sub' counts, 'pkg' does not);
//     a namespace-qualified name still resolves the packaged field;
//   - the SET OPTIONS key is an API 68.0 gate keyed on the EXECUTING class:
//     a class saved before 68.0 (the 67.0 package probe, or a subscriber
//     class saved 62.0, 66.0 or 67.0) raises the captured QueryException for
//     any non-null explicitNamespace, true or false, whatever the caller's
//     version.
func TestManagedSetOptionsStandardNativeConformance(t *testing.T) {
	dir := filepath.Join("testdata", "conformance", "managed_set_options_standard")
	rows := readReleaseGateTSV(t, filepath.Join(dir, "org.tsv"), "case,class_api,route,outcome")
	apis := []string{"62.0", "66.0", "67.0", "68.0"}
	cases := managedSetOptionsStandardCases()
	want := map[string]map[string]string{}
	for _, row := range rows {
		if row[2] != "istest" {
			t.Fatalf("unexpected native row %q", row)
		}
		if want[row[1]] == nil {
			want[row[1]] = map[string]string{}
		}
		if _, seen := want[row[1]][row[0]]; seen {
			t.Fatalf("repeated native row %s@%s", row[0], row[1])
		}
		want[row[1]][row[0]] = row[3]
	}
	for _, api := range apis {
		if len(want[api]) != len(cases) {
			t.Fatalf("incomplete native matrix at %s: %d of %d cases", api, len(want[api]), len(cases))
		}
	}
	runConformanceAPIVersions(t, apis, func(t *testing.T, api string) {
		base := t.TempDir()
		root := filepath.Join(base, "consumer")
		copyTreePlain(t, filepath.Join(dir, "dep"), filepath.Join(base, "dep"))
		copyTreePlain(t, filepath.Join(dir, "project"), root)
		writeFile(t, filepath.Join(root, "glade.yml"), "project:\n  managedPackageDependencies: [\"gladens004:../dep\"]\n")
		const access = "AccountFieldTwinAccess"
		writeHarnessAccessPermissionSet(t, root, access, "Account", []string{"Collide__c", "gladens004__Collide__c"}, false)
		writeCapturedAssignments(t, root, access)
		class := "GpAcctReplay" + strings.TrimSuffix(api, ".0")
		writeFile(t, filepath.Join(root, "force-app/main/default/classes", class+".cls"), managedSetOptionsStandardReplaySource(class, cases))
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
		if len(observed) != len(cases) {
			t.Fatalf("expected %d observations, got %d", len(cases), len(observed))
		}
		for _, c := range cases {
			// NATIVE managed standard-object twin resolution testdata/conformance/managed_set_options_standard/org.tsv istest <api>
			if got := observed[c.id]; got != want[api][c.id] {
				t.Errorf("%s@%s: native <%s> glade <%s>", c.id, api, want[api][c.id], got)
			}
		}
	})
}

type managedSetOptionsStandardCase struct{ id, expr string }

// managedSetOptionsStandardCases mirrors the captured GpAcct62/66/67/68
// classes (gen_sub.py of the capture driver).
func managedSetOptionsStandardCases() []managedSetOptionsStandardCase {
	const ns = "gladens004"
	explicit := func(field, val string, enable bool) string {
		flag := "false"
		if enable {
			flag = "true"
		}
		return "Database.countQueryWithBinds('SELECT COUNT() FROM Account WHERE " + field + " = :val SET OPTIONS :opts', new Map<String, Object>{'val' => '" + val + "', 'opts' => Database.QueryOptions.builder().withExplicitNamespace(" + flag + ").build()}, AccessLevel.SYSTEM_MODE)"
	}
	cases := []managedSetOptionsStandardCase{
		{"localUnqual", "[SELECT COUNT() FROM Account WHERE Collide__c = 'sub']"},
		{"localQual", "[SELECT COUNT() FROM Account WHERE " + ns + "__Collide__c = 'pkg']"},
		{"localExplicitTrueSub", explicit("Collide__c", "sub", true)},
		{"localExplicitTrueQualPkg", explicit(ns+"__Collide__c", "pkg", true)},
	}
	for _, p := range []string{"67", "68"} {
		probe := ns + ".AcctProbe" + p
		for _, c := range []managedSetOptionsStandardCase{
			{"unsetPkg", probe + ".countUnset('pkg')"},
			{"unsetSub", probe + ".countUnset('sub')"},
			{"staticPkg", probe + ".countStaticUnset('pkg')"},
			{"staticSub", probe + ".countStaticUnset('sub')"},
			{"qualPkg", probe + ".countQualified('pkg')"},
			{"explFalsePkg", probe + ".countExplicit(false, 'pkg')"},
			{"explFalseSub", probe + ".countExplicit(false, 'sub')"},
			{"explTruePkg", probe + ".countExplicit(true, 'pkg')"},
			{"explTrueSub", probe + ".countExplicit(true, 'sub')"},
			{"explTrueQualPkg", probe + ".countExplicitQualified(true, 'pkg')"},
			{"explTrueQualSub", probe + ".countExplicitQualified(true, 'sub')"},
		} {
			cases = append(cases, managedSetOptionsStandardCase{"p" + p + "_" + c.id, c.expr})
		}
	}
	cases = append(cases,
		managedSetOptionsStandardCase{"dotLocalRead", "'R=' + a.Collide__c"},
		managedSetOptionsStandardCase{"dotQualRead", "'R=' + a." + ns + "__Collide__c"},
		managedSetOptionsStandardCase{"dotLocalWrite", "dotw(a, 'L')"},
		managedSetOptionsStandardCase{"dotQualWrite", "dotq(a, 'Q')"},
		managedSetOptionsStandardCase{"dotQueriedRead", "queried()"},
		managedSetOptionsStandardCase{"subMapKeys", "mapkeys()"},
		managedSetOptionsStandardCase{"subMapContainsLocal", "'C=' + Schema.SObjectType.Account.fields.getMap().containsKey('collide__c')"},
		managedSetOptionsStandardCase{"subMapContainsQual", "'C=' + Schema.SObjectType.Account.fields.getMap().containsKey('" + ns + "__collide__c')"},
		managedSetOptionsStandardCase{"subDescLocal", "descf('collide__c')"},
		managedSetOptionsStandardCase{"subDescQual", "descf('" + ns + "__collide__c')"},
		managedSetOptionsStandardCase{"subTokenLocal", "Account.Collide__c.getDescribe().getName() + '|' + Account.Collide__c.getDescribe().getLabel()"},
		managedSetOptionsStandardCase{"subTokenQual", "Account." + ns + "__Collide__c.getDescribe().getName() + '|' + Account." + ns + "__Collide__c.getDescribe().getLabel()"},
		managedSetOptionsStandardCase{"subFieldsLocal", "Schema.SObjectType.Account.fields.Collide__c.getName()"},
	)
	for _, p := range []string{"67", "68"} {
		probe := ns + ".AcctDot" + p
		for _, c := range []managedSetOptionsStandardCase{
			{"dotRead", probe + ".dotRead(rec())"},
			{"dotReadQual", probe + ".dotReadQual(rec())"},
			{"dotWrite", "after(" + probe + ".dotWrite(rec(), 'W'))"},
			{"dotWriteQual", "after(" + probe + ".dotWriteQual(rec(), 'W'))"},
			{"queriedRead", probe + ".queriedRead()"},
			{"mapKeys", probe + ".mapKeys()"},
			{"mapContainsLocal", probe + ".mapContains('collide__c')"},
			{"mapContainsQual", probe + ".mapContains('" + ns + "__collide__c')"},
			{"descLocal", probe + ".describeInfo('collide__c')"},
			{"descQual", probe + ".describeInfo('" + ns + "__collide__c')"},
			{"token", probe + ".tokenInfo()"},
		} {
			cases = append(cases, managedSetOptionsStandardCase{"d" + p + "_" + c.id, c.expr})
		}
	}
	return cases
}

func managedSetOptionsStandardReplaySource(class string, cases []managedSetOptionsStandardCase) string {
	var b strings.Builder
	b.WriteString("@IsTest\nprivate class " + class + " {\n")
	b.WriteString("    static void seed() {\n")
	b.WriteString("        Account a = new Account(Name = 'GpAcct row', Collide__c = 'sub');\n")
	b.WriteString("        a.put('gladens004__Collide__c', 'pkg');\n")
	b.WriteString("        insert a;\n")
	b.WriteString("    }\n")
	b.WriteString("    static Account rec() { Account a = new Account(Name = 'GpAcct row', Collide__c = 'sub'); a.put('gladens004__Collide__c', 'pkg'); return a; }\n")
	b.WriteString("    static String after(Account a) { return 'local=' + a.get('Collide__c') + ';pkg=' + a.get('gladens004__Collide__c'); }\n")
	b.WriteString("    static String dotw(Account a, String v) { a.Collide__c = v; return after(a); }\n")
	b.WriteString("    static String dotq(Account a, String v) { a.gladens004__Collide__c = v; return after(a); }\n")
	b.WriteString("    static String queried() { insert new Account(Name = 'GpAcct q', Collide__c = 'sub', gladens004__Collide__c = 'pkg'); Account q = [SELECT Collide__c, gladens004__Collide__c FROM Account LIMIT 1]; return 'local=' + q.Collide__c + ';pkg=' + q.gladens004__Collide__c; }\n")
	b.WriteString("    static String mapkeys() { List<String> ks = new List<String>(); for (String k : Schema.SObjectType.Account.fields.getMap().keySet()) { if (k.contains('collide')) { ks.add(k); } } ks.sort(); return String.join(ks, ','); }\n")
	b.WriteString("    static String descf(String k) { Schema.SObjectField f = Schema.SObjectType.Account.fields.getMap().get(k); if (f == null) { return 'NULL'; } Schema.DescribeFieldResult d = f.getDescribe(); return d.getName() + '|' + d.getLabel() + '|' + d.getLocalName(); }\n")
	for _, c := range cases {
		b.WriteString("    @IsTest\n    static void " + c.id + "() {\n")
		b.WriteString("        seed();\n        Account a = rec();\n        String observed;\n        try {\n")
		b.WriteString("            observed = 'ROWS=' + " + c.expr + ";\n")
		b.WriteString("        } catch (Exception e) {\n            observed = 'EXC|' + e.getTypeName() + '|' + e.getMessage();\n        }\n")
		b.WriteString("        System.assert(false, 'SET_REPLAY|case=" + c.id + "|out=' + observed);\n")
		b.WriteString("    }\n")
	}
	b.WriteString("}\n")
	return b.String()
}

// Uncaptured neighbors keep their pre-existing behavior: a subscriber class
// saved 68.0 running explicitNamespace on a custom object, and any standard
// object other than Account, stay outside the captured shapes.
func TestManagedSetOptionsStandardNeighborsStayUnsupported(t *testing.T) {
	dir := filepath.Join("testdata", "conformance", "managed_set_options_standard")
	base := t.TempDir()
	root := filepath.Join(base, "consumer")
	copyTreePlain(t, filepath.Join(dir, "dep"), filepath.Join(base, "dep"))
	copyTreePlain(t, filepath.Join(dir, "project"), root)
	writeFile(t, filepath.Join(root, "glade.yml"), "project:\n  managedPackageDependencies: [\"gladens004:../dep\"]\n")
	body := "@IsTest\nprivate class GpNeighbor {\n"
	for id, object := range map[string]string{"contact": "Contact", "custom": "Thing__c"} {
		body += "    @IsTest static void " + id + "() {\n        String observed;\n        try {\n"
		body += "            observed = 'ROWS=' + Database.countQueryWithBinds('SELECT COUNT() FROM " + object + " SET OPTIONS :opts', new Map<String, Object>{'opts' => Database.QueryOptions.builder().withExplicitNamespace(true).build()}, AccessLevel.SYSTEM_MODE);\n"
		body += "        } catch (Exception e) {\n            observed = e.getMessage();\n        }\n"
		body += "        System.assert(false, 'NEIGHBOR|" + id + "|' + observed);\n    }\n"
	}
	body += "}\n"
	writeFile(t, filepath.Join(root, "force-app/main/default/classes/GpNeighbor.cls"), body)
	writeFile(t, filepath.Join(root, "force-app/main/default/classes/GpNeighbor.cls-meta.xml"), "<ApexClass><apiVersion>68.0</apiVersion></ApexClass>")
	index := loadTestIndex(t, root)
	run := Run(index, Options{SelectedClasses: []string{"GpNeighbor"}, NoDiskCache: true, Parallelism: 1})
	seen := 0
	for _, suite := range run.Suites {
		for _, c := range suite.Cases {
			if c.Problem == nil {
				t.Fatalf("case %s passed", c.MethodName)
			}
			if !strings.Contains(c.Problem.Message, "SET OPTIONS key explicitNamespace") {
				t.Errorf("%s: neighbor left the unsupported path: %s", c.MethodName, c.Problem.Message)
			}
			seen++
		}
	}
	if seen != 2 {
		t.Fatalf("expected 2 neighbor cases, got %d", seen)
	}
}
