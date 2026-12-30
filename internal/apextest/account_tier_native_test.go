package apextest

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/vm"
)

// What Apex can do with Account.Tier and Account.IsCustomerPortal, in a
// Developer org (org.tsv) and an Enterprise org (org-b.tsv). gaps.tsv lists
// what Glade does not match, with its answer. Both orgs answer alike for Tier,
// so a project without a declared org gives these answers too.
//
// NATIVE tier testdata/conformance/account_tier/org.tsv istest,anonymous,deploy 50.0,52.0,53.0,62.0,67.0,68.0
// NATIVE tier testdata/conformance/account_tier/org-b.tsv istest,anonymous,deploy 50.0,52.0,53.0,62.0,67.0,68.0
func TestAccountTierNativeConformance(t *testing.T) {
	const dir = "testdata/conformance/account_tier"
	source := readFixtureFile(t, filepath.Join(dir, "sources/classes/TierTest.cls"))
	uses, err := os.ReadDir(filepath.Join(dir, "sources/compile"))
	if err != nil {
		t.Fatal(err)
	}
	rowsOf := func(name string) map[string]map[string]string {
		rows := map[string]map[string]string{}
		for i, row := range readNativeTSV(t, filepath.Join(dir, name)) {
			if rows[row["api"]] == nil {
				rows[row["api"]] = map[string]string{}
			}
			if held, seen := rows[row["api"]][row["id"]]; seen && held != row["outcome"] {
				t.Fatalf("%s:%d differs from the first reading", name, i+2)
			}
			rows[row["api"]][row["id"]] = row["outcome"]
		}
		return rows
	}
	gaps := map[string]string{}
	for _, row := range readNativeTSV(t, filepath.Join(dir, "gaps.tsv")) {
		for _, api := range strings.Split(row["apis"], ",") {
			gaps[row["edition"]+" "+row["id"]+" "+api] = row["glade"]
		}
	}
	for _, shape := range []struct{ name, declaration, rows string }{
		{"Developer", `{"edition":"Developer"}`, "org.tsv"},
		{"Enterprise", `{"edition":"Enterprise"}`, "org-b.tsv"},
		{"undeclared", "", "org.tsv"},
	} {
		for api, rows := range rowsOf(shape.rows) {
			t.Run(shape.name+"/"+api, func(t *testing.T) {
				files := map[string]string{}
				if shape.declaration != "" {
					files["config/project-scratch-def.json"] = shape.declaration
				}
				got := map[string]string{}
				index := flowRefsIndex(t, api, map[string]string{"TierTest": source}, files)
				for _, suite := range Run(index, Options{NoDiskCache: true, Parallelism: 1}).Suites {
					for _, c := range suite.Cases {
						if c.Problem != nil {
							got["TierTest."+c.MethodName] = strings.TrimPrefix(c.Problem.Message, "Assertion Failed: ")
						}
					}
				}
				for _, use := range uses {
					class := readFixtureFile(t, filepath.Join(dir, "sources/compile", use.Name(), "TierUse.cls"))
					index := flowRefsIndex(t, api, map[string]string{"TierUse": class}, files)
					got["compile."+use.Name()] = "deployed"
					for _, d := range sema.Analyze(index).Diagnostics {
						if text := cmpOrText(d.NativeMessage, d.Message); strings.Contains(text, "does not exist") || strings.Contains(text, "No such column") {
							got["compile."+use.Name()] = text
						}
					}
					if got["compile."+use.Name()] != "deployed" {
						continue
					}
					for _, suite := range Run(index, Options{NoDiskCache: true, Parallelism: 1}).Suites {
						for _, c := range suite.Cases {
							if c.Problem != nil {
								got["run."+use.Name()] = strings.TrimPrefix(c.Problem.Type+": "+c.Problem.Message, "System.AssertException: Assertion Failed: ")
							}
						}
					}
				}
				for _, field := range []string{"Tier", "IsCustomerPortal"} {
					if _, captured := rows["anonymous.query"+field]; !captured {
						continue
					}
					index := flowRefsIndex(t, api, nil, files)
					org := orgFromIndex(index)
					runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
					// The captured orgs held an Account of an earlier step.
					program, err := vm.CompileAnonymousWithOptions("insert new Account(Name = 'earlier'); "+readFixtureFile(t, filepath.Join(dir, "anonymous", "query"+field+".apex")), vm.CompileOptions{APIVersion: api})
					if err == nil {
						_, err = runner.execute(program)
					}
					if err != nil {
						_, message, _ := strings.Cut(err.Error(), "Assertion Failed: ")
						got["anonymous.query"+field] = message
					}
				}
				for _, id := range slices.Sorted(maps.Keys(rows)) {
					// The text of a refused deployment begins with its position
					// and the excerpt of the query.
					native, answer := rows[id], got[id]
					if strings.HasPrefix(id, "compile.") {
						if at := strings.LastIndex(native, "\\n"); at >= 0 {
							native = native[at+len("\\n"):]
						} else if strings.HasPrefix(native, "1:") {
							_, native, _ = strings.Cut(native, " ")
						}
						answer = answer[strings.LastIndex(answer, "\n")+1:]
					}
					if shape.name == "undeclared" {
						if strings.Contains(id, "IsCustomerPortal") {
							continue
						}
						if id == "TierTest.allFields" { // The map has two more fields.
							_, native, _ = strings.Cut(native, " ; ")
							_, answer, _ = strings.Cut(answer, " ; ")
						}
					}
					gap, listed := gaps[shape.name+" "+id+" "+api]
					switch {
					case answer == native && listed:
						t.Errorf("%s matches native: remove it from gaps.tsv", id)
					case answer != native && (!listed || gap != answer):
						t.Errorf("%s\n got  %q\n want %q", id, answer, native)
					}
				}
			})
		}
	}
}

func cmpOrText(first, second string) string {
	if first != "" {
		return first
	}
	return second
}

// Code around the field map of Account keeps working with Tier in it: a query
// of every field, a locator, a clone and an update of the rows, JSON, and a
// field of the project with the same name.
func TestAccountTierInEveryFieldQuery(t *testing.T) {
	const source = `@IsTest private class EveryField {
	static String every() { return 'SELECT ' + String.join(new List<String>(Account.SObjectType.getDescribe().fields.getMap().keySet()), ',') + ' FROM Account'; }
	@IsTest static void rows() {
		insert new Account(Name = 'x');
		Account row = (Account) Database.query(every(), AccessLevel.SYSTEM_MODE)[0];
		System.assertEquals(null, row.Tier);
		System.assertEquals(null, new Account(Name = 'z').Tier);
		String unread;
		try { unread = [SELECT Id FROM Account LIMIT 1].Tier; } catch (SObjectException e) { unread = e.getMessage(); }
		System.assertEquals('SObject row was retrieved via SOQL without querying the requested field: Account.Tier', unread);
		System.assertEquals(null, row.get(Account.Tier));
		System.assertEquals(Account.SObjectType.getDescribe().fields.getMap().get('tier'), Account.Tier);
		System.assertEquals(false, Account.Tier.getDescribe().isAccessible());
		row.Name = 'y';
		update row;
		Account copy = row.clone(false, true);
		insert copy;
		System.assertEquals(2, [SELECT COUNT() FROM Account WHERE Name = 'y']);
		System.assert(JSON.serialize(row).contains('"Name":"y"'));
	}
	@IsTest static void ownMode() {
		insert new Account(Name = 'x');
		String answer;
		try { answer = ((Account) Database.query(every())[0]).Name; } catch (QueryException e) { answer = e.getMessage().substringBefore(' on'); }
		System.assertEquals('OWN', answer);
	}
	@IsTest static void locator() {
		insert new Account(Name = 'x');
		Database.QueryLocatorIterator rows = Database.getQueryLocator(every(), AccessLevel.SYSTEM_MODE).iterator();
		System.assertEquals('x', ((Account) rows.next()).Name);
	}
	@IsTest static void batch() {
		insert new Account(Name = 'x');
		Test.startTest();
		Database.executeBatch(new EveryFieldBatch(every()));
		Test.stopTest();
		System.assertEquals('batched', [SELECT Name FROM Account].Name);
	}
	@IsTest static void writable() {
		Account row = new Account(Name = 'x');
		for (Schema.SObjectField field : Account.SObjectType.getDescribe().fields.getMap().values()) {
			if (field.getDescribe().isCreateable() && field.getDescribe().getType() == Schema.DisplayType.STRING) row.put(field, 'x');
		}
		insert row;
	}
}`
	const batch = `public class EveryFieldBatch implements Database.Batchable<SObject> {
	String query;
	public EveryFieldBatch(String query) { this.query = query; }
	public Database.QueryLocator start(Database.BatchableContext c) { return Database.getQueryLocator(query, AccessLevel.SYSTEM_MODE); }
	public void execute(Database.BatchableContext c, List<Account> scope) { for (Account a : scope) a.Name = 'batched'; update scope; }
	public void finish(Database.BatchableContext c) {}
}`
	for _, declaration := range []string{"", `{"edition":"Developer"}`} {
		for _, api := range []string{"50.0", "52.0", "53.0", "58.0", "62.0", "66.0", "67.0", "68.0"} {
			t.Run(cmpOrText(declaration, "undeclared")+"/"+api, func(t *testing.T) {
				files := map[string]string{}
				if declaration != "" {
					files["config/project-scratch-def.json"] = declaration
				}
				// From 67.0 a query runs in user mode, which does not know Tier.
				text := strings.Replace(source, "'OWN'", map[bool]string{true: `'No such column \'tier\''`, false: "'x'"}[api >= "67.0"], 1)
				if api < "53.0" { // Tier does not compile before 53.0.
					text = regexp.MustCompile(`(?m)^.*\bTier\b.*$`).ReplaceAllString(text, "")
				}
				run := Run(flowRefsIndex(t, api, map[string]string{"EveryField": text, "EveryFieldBatch": batch}, files), Options{NoDiskCache: true, Parallelism: 1})
				if summary := run.Summary(); summary.Passed != 5 {
					for _, suite := range run.Suites {
						for _, c := range suite.Cases {
							if c.Problem != nil {
								t.Errorf("%s: %s: %s", c.MethodName, c.Problem.Type, c.Problem.Message)
							}
						}
					}
					t.Errorf("summary %+v", summary)
				}
			})
		}
	}
}

// Uses of Account.Tier without a captured row keep the answer of Glade 0.5.4:
// everything in a class saved before API 50.0, and a typed write at every
// version. 0.5.4 knew the field at run time only if some source of the project
// named it, so it refused the strings of get, put and Database.query, and a
// field named in WHERE only, where no source did. The answers were read from
// 0.5.4 with these sources. Two values differ on purpose: the label of the field
// is now the captured one, and the field map before 53.0 never has the field.
func TestAccountTierKeepsEarlierAnswers(t *testing.T) {
	const noField, noColumn = "System.SObjectException Invalid field Tier for Account", "System.QueryException No such column 'Tier' on entity 'Account'"
	type use struct {
		body, named, unnamed string
		apis                 []string
	}
	old, every := []string{"49.0"}, []string{"49.0", "53.0", "62.0"}
	uses := map[string]use{
		"field":  {"Account a = new Account(Name = 'y'); Object o = a.Tier; m = 'field ' + o;", "field null", "field null", old},
		"token":  {"Schema.SObjectField f = Account.Tier; m = 'token ' + f;", "token Tier", "token Tier", old},
		"tget":   {"m = 'tget ' + new Account(Name = 'y').get(Account.Tier);", "tget null", "tget null", old},
		"desc":   {"m = 'desc ' + Account.Tier.getDescribe().getName();", "desc Tier", "desc Tier", old},
		"select": {"Account a = [SELECT Tier FROM Account LIMIT 1]; m = 'select ' + a.Tier;", "select null", "select null", old},
		"where":  {"m = 'where ' + [SELECT COUNT() FROM Account WHERE Tier = null];", "where 1", noColumn, old},
		"get":    {"m = 'get ' + new Account(Name = 'y').get('Tier');", "get null", noField, old},
		"put":    {"Account a = new Account(Name = 'y'); a.put('Tier', 'A'); m = 'put ' + a.get('Tier');", "put A", noField, old},
		"query":  {"m = 'query ' + Database.query('SELECT Id, Tier FROM Account')[0].get('Tier');", "query null", noColumn, old},
		"init":   {"Account a = new Account(Name = 'y', Tier = 'A'); insert a; m = 'init ' + [SELECT Tier FROM Account WHERE Name = 'y'].Tier;", "init A", "init A", every},
		"write":  {"Account a = new Account(Name = 'y'); a.Tier = 'A'; insert a; m = 'write ' + [SELECT Tier FROM Account WHERE Name = 'y'].Tier;", "write A", "write A", every},
		"update": {"Account a = [SELECT Id FROM Account LIMIT 1]; a.Tier = 'B'; update a; m = 'update ' + [SELECT Tier FROM Account LIMIT 1].Tier;", "update B", "update B", every},
		// From 67.0 the query runs in user mode, which does not know the field.
		"insert": {"Account a = new Account(Name = 'y'); a.Tier = 'A'; insert a; m = 'insert ' + (a.Id != null) + ' ' + a.Tier;", "insert true A", "insert true A", []string{"67.0", "68.0"}},
	}
	for _, declaration := range []string{"", `{"edition":"Developer"}`} {
		for _, name := range slices.Sorted(maps.Keys(uses)) {
			use := uses[name]
			for _, api := range use.apis {
				for _, named := range []bool{false, true} {
					want := map[bool]string{false: use.unnamed, true: use.named}[named]
					t.Run(fmt.Sprintf("%s/%s/%s/named=%t", cmpOrText(declaration, "undeclared"), name, api, named), func(t *testing.T) {
						classes := map[string]string{"Use": "@IsTest private class Use { @IsTest static void go() { insert new Account(Name = 'x'); String m; try { " + use.body + " } catch (Exception e) { m = e.getTypeName() + ' ' + e.getMessage(); } System.assert(false, m); } }"}
						fixed := map[string]string{"Use": api}
						if named {
							classes["Names"] = "public class Names { public static Schema.SObjectField f = Account.Tier; }"
						}
						index := nativeBoundaryIndexWithClassAPIs(t, "62.0", classes, nil, fixed, nativeBoundaryMetadata{scratchDefinition: declaration})
						for _, d := range sema.Analyze(index).Diagnostics {
							if d.Severity == diagnostic.Error {
								t.Errorf("refused: %s", d.Message)
							}
						}
						var got string
						for _, suite := range Run(index, Options{NoDiskCache: true, Parallelism: 1}).Suites {
							for _, c := range suite.Cases {
								if c.Problem != nil {
									got = strings.TrimPrefix(c.Problem.Message, "Assertion Failed: ")
								}
							}
						}
						if !strings.HasPrefix(got, want) {
							t.Errorf("got %q, 0.5.4 answered %q", got, want)
						}
					})
				}
			}
		}
	}
}

// The field map of Account has the same names for every user, although a user
// without access can read none of the fields: code that counts it as the
// administrator and again in System.runAs gets one number. The rows are the plain
// Developer org's, by profile. The other shapes and the user in another language
// have no row of their own; they follow the rule that the user does not matter.
//
// One older difference is left, named here so that it cannot grow: in a project
// that declares no org, code inside System.runAs also gets Division and the
// state and country codes, whoever the user is.
//
// NATIVE restricted_user_routes/org.tsv:2-4,125-127,262-264 istest 50.0,62.0,67.0,68.0
// NATIVE custom_profile_access/org.tsv L2Desc p4-p6,p8 istest 50.0-68.0
func TestAccountFieldMapIsTheSameForEveryUser(t *testing.T) {
	const reader = `public class MapReader {
	public static String names() {
		List<String> names = new List<String>(SObjectType.Account.fields.getMap().keySet());
		names.sort();
		return String.join(names, ',');
	}
}`
	const source = `@IsTest private class EveryUser {
	static String asUser(String profile, String language) {
		User u = new User(LastName = 'u', Alias = 'u', Email = 'u@example.com', Username = 'u' + profile.hashCode() + language + '@every.user.example', TimeZoneSidKey = 'GMT', LocaleSidKey = language, LanguageLocaleKey = language, EmailEncodingKey = 'UTF-8', ProfileId = [SELECT Id FROM Profile WHERE Name = :profile].Id);
		String names;
		System.runAs(u) { names = MapReader.names(); }
		return names;
	}
	static String join(String own, String more) {
		List<String> names = own.split(',');
		if (more != '') names.addAll(more.split(','));
		names.sort();
		return String.join(names, ',');
	}
	@IsTest static void go() {
		String own = MapReader.names();
		String more = 'MORE';
		for (String profile : new List<String>{ 'Standard User', 'Minimum Access - Salesforce', 'Standard Platform User', 'System Administrator' })
			System.assertEquals(join(own, more), asUser(profile, 'en_US'), profile);
		System.assertEquals(join(own, more), asUser('Standard User', 'fr'), 'fr');
		System.assert(false, own);
	}
}`
	plain := map[string]string{}
	for _, row := range readNativeTSV(t, "testdata/conformance/account_field_map/org.tsv") {
		plain[row["api"]] = row["names"]
	}
	for _, declaration := range []string{"", `{"edition":"Developer"}`, `{"edition":"Developer","features":["EnableSetPasswordInApi"],"settings":{"lightningExperienceSettings":{"enableS1DesktopEnabled":true}}}`, `{"edition":"Enterprise"}`} {
		for _, api := range []string{"50.0", "53.0", "62.0", "64.0", "67.0", "68.0"} {
			t.Run(cmpOrText(declaration, "undeclared")+"/"+api, func(t *testing.T) {
				more := map[bool]string{true: "billingcountrycode,billingstatecode,division,shippingcountrycode,shippingstatecode"}[declaration == ""]
				index := nativeBoundaryIndexWithClassAPIs(t, api, map[string]string{"EveryUser": strings.Replace(source, "MORE", more, 1), "MapReader": reader}, nil, nil, nativeBoundaryMetadata{scratchDefinition: declaration})
				var got string
				for _, suite := range Run(index, Options{NoDiskCache: true, Parallelism: 1}).Suites {
					for _, c := range suite.Cases {
						if c.Problem != nil {
							got = strings.TrimPrefix(c.Problem.Message, "Assertion Failed: ")
						}
					}
				}
				if !strings.HasPrefix(got, "accountnumber,") {
					t.Fatalf("the maps differ: %s", got)
				}
				if tier := slices.Contains(strings.Split(got, ","), "tier"); tier != (api >= "53.0") {
					t.Errorf("tier listed: %t", tier)
				}
				if want := plain[api]; declaration == `{"edition":"Developer"}` && want != "" && got != want {
					t.Errorf("got %s\nwant %s", got, want)
				}
			})
		}
	}
}
