package apextest

import (
	"encoding/csv"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	gladeschema "github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

// A Standard User running under System.runAs writes a custom field of a
// standard object (Account) that no permission grants. Native rows: explicit
// USER_MODE denies throughout APIs 50.0–68.0; the default mode denies only from
// source API 67.0; SYSTEM_MODE and a granted field always save. Denials are a
// statement DmlException or a failed SaveResult, never a SecurityException.
func TestStandardCustomFieldPolicyNativeConformance(t *testing.T) {
	const family = "testdata/conformance/standard_custom_field_policy"
	rows := readScopeRunnerTSV(t, filepath.Join(family, "org.tsv"), []string{"api", "method", "observation"})
	const casesPerVersion = 36
	if len(rows) != 19*casesPerVersion {
		t.Fatalf("got %d native rows, want 36 methods at each API from 50 through 68", len(rows))
	}
	projectDir := filepath.Join(family, "project")
	for major := 50; major <= 68; major++ {
		api := fmt.Sprintf("%d.0", major)
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			copyTree(t, projectDir, root, "67.0")
			class := fmt.Sprintf("PolicyProbe%d", major)
			if major != 62 && major != 67 {
				classes := filepath.Join(root, "force-app/main/default/classes")
				body, err := os.ReadFile(filepath.Join(classes, "PolicyProbe62.cls"))
				if err != nil {
					t.Fatal(err)
				}
				writeFile(t, filepath.Join(classes, class+".cls"), strings.ReplaceAll(string(body), "PolicyProbe62", class))
				writeFile(t, filepath.Join(classes, class+".cls-meta.xml"), "<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")
			}
			index := loadTestIndex(t, root)
			run := Run(index, Options{SelectedClasses: []string{class}, NoDiskCache: true, Parallelism: 1})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != casesPerVersion {
				t.Fatalf("native %s has %d test methods; Glade %+v", class, casesPerVersion, run.Summary())
			}
			got := map[string]string{}
			for _, tc := range run.Suites[0].Cases {
				if tc.Problem == nil || !strings.HasSuffix(tc.Problem.Type, "AssertException") {
					t.Fatalf("%s.%s missing probe assertion: %+v", class, tc.MethodName, tc.Problem)
				}
				_, observation, ok := strings.Cut(tc.Problem.Message, " => ")
				if !ok {
					t.Fatalf("%s.%s missing probe observation: %s", class, tc.MethodName, tc.Problem.Message)
				}
				got[tc.MethodName] = strings.TrimSpace(observation)
			}
			for i, row := range rows {
				if row[0] == api {
					observation, present := got[row[1]]
					if !present || observation != row[2] {
						t.Errorf("org.tsv:%d %s.%s native=%q Glade=%q", i+2, class, row[1], row[2], observation)
					}
					delete(got, row[1])
				}
			}
			if len(got) != 0 {
				t.Fatalf("missing native rows for %s: %v", class, got)
			}
		})
	}
}

func TestStandardCustomFieldFollowupNativeConformance(t *testing.T) {
	runStandardCustomFieldGrid(t, "standard_custom_field_followup", 4)
}

func TestStandardRequiredCustomFieldNativeConformance(t *testing.T) {
	runStandardCustomFieldPolicy(t, "standard_required_custom_field", "RequiredProbe", 3)
}

func TestStandardCustomFieldScopedNativeConformance(t *testing.T) {
	runStandardCustomFieldPolicy(t, "standard_custom_field_scoped", "Probe", 15)
}

// Replay the six administrator entry points at each additional captured class API.
func TestStandardCustomFieldAdminPartialInsertVersions(t *testing.T) {
	family := filepath.Join("testdata", "conformance", "standard_custom_field_scoped")
	rows := readScopeRunnerTSV(t, filepath.Join(family, "admin_partial", "org.tsv"),
		[]string{"api", "entry", "status", "exception_type", "message"})
	if len(rows) != 96 {
		t.Fatalf("expected 96 native observations, got %d", len(rows))
	}
	for version := 50; version <= 66; version++ {
		if version == 62 { // Covered by TestStandardCustomFieldScopedNativeConformance.
			continue
		}
		api := fmt.Sprintf("%d.0", version)
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			if err := os.CopyFS(root, os.DirFS(filepath.Join(family, "project"))); err != nil {
				t.Fatal(err)
			}
			for _, class := range []string{"Probe62", "Probe67", "Probe68"} {
				meta := filepath.Join(root, "force-app/main/default/classes", class+".cls-meta.xml")
				writeFile(t, meta, fmt.Sprintf(`<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>%s</apiVersion><status>Active</status></ApexClass>`, api))
			}
			want := map[string][]string{}
			for _, row := range rows {
				if row[0] == api {
					want[row[1]] = row
				}
			}
			if len(want) != 6 {
				t.Fatalf("expected six native entry points, got %d", len(want))
			}
			run := Run(loadTestIndex(t, root), Options{Filter: ".admin", NoDiskCache: true, Parallelism: 1})
			for _, suite := range run.Suites {
				for _, result := range suite.Cases {
					entry := result.ClassName + "." + result.MethodName
					row, ok := want[entry]
					if !ok {
						t.Fatalf("unexpected entry point %s", entry)
					}
					if string(result.Status) != row[2] || result.Problem == nil || result.Problem.Type != row[3] || result.Problem.Message != row[4] {
						t.Errorf("%s: got %s %+v, want %s", entry, result.Status, result.Problem, row[2:])
					}
					delete(want, entry)
				}
			}
			if len(want) != 0 {
				t.Fatalf("missing results for %v", want)
			}
		})
	}
}

// The default test-runner administrator, without System.runAs, writes and
// queries a custom field of a standard object that no permission metadata
// grants (Probe_B__c). Native rows: API 62.0 saves and reads in system mode;
// API 67.0 fails every insert and update with the statement DmlException or a
// failed SaveResult, and a dynamic SELECT reports no such column.
//
// Both fields are checked with and without an in-test assignment at each API.
func TestStandardCustomFieldAdminNativeConformance(t *testing.T) {
	runStandardCustomFieldGrid(t, "standard_custom_field_admin", 24)
}

// The qualified API 68 grid replay reproduced these exact API 67 native
// observations for default-mode administrator writes and dynamic reads.
func TestStandardCustomFieldAdminAPI68NativeConformance(t *testing.T) {
	methods := map[string]bool{
		"aA_dbif": true, "aB_dbif": true, "aA_dbu": true, "aB_dbu": true,
		"aA_sel": true, "aB_sel": true, "pA_sel": true, "pB_sel": true,
	}
	runStandardCustomFieldPolicyRows(t, "standard_custom_field_admin", "FlsTest", 19*24, "68.0", func(api, method string) bool {
		return api == "67.0" && methods[method]
	})
}

// Saved API 68 tests return the same failed rows as API 67 for denied
// default-mode partial inserts, including the successful row in the list.
func TestStandardCustomFieldPolicyAPI68NativeConformance(t *testing.T) {
	methods := map[string]bool{
		"Anops_dbi_f_def": true, "Anops_dbi_f_list2": true,
		"B_dbi_f_def": true, "B_dbi_f_list2": true,
	}
	runStandardCustomFieldPolicyRows(t, "standard_custom_field_policy", "PolicyProbe", 19*36, "68.0", func(api, method string) bool {
		return api == "67.0" && methods[method]
	})
}

// The two FlsTest fixture projects have identical class bodies at 62 and 67
// apart from the class name. Keep the deployment project at 67 and select
// the source API on the class, as in the native missing-version sweep.
func runStandardCustomFieldGrid(t *testing.T, name string, methodCount int) {
	t.Helper()
	family := filepath.Join("testdata/conformance", name)
	rows := readScopeRunnerTSV(t, filepath.Join(family, "org.tsv"), []string{"api", "method", "observation"})
	if len(rows) != 19*methodCount {
		t.Fatalf("got %d native rows, want %d", len(rows), 19*methodCount)
	}
	for major := 50; major <= 68; major++ {
		api := fmt.Sprintf("%d.0", major)
		t.Run(api, func(t *testing.T) {
			// A row's line number identifies both the method and the exact oracle.
			lines := map[string]int{}
			for i, row := range rows {
				if row[0] == api {
					if lines[row[1]] != 0 {
						t.Fatalf("duplicate %s at org.tsv:%d", row[1], i+2)
					}
					lines[row[1]] = i + 2
				}
			}
			if len(lines) != methodCount {
				t.Fatalf("got %d methods, want %d", len(lines), methodCount)
			}
			root := t.TempDir()
			project := filepath.Join(family, "project")
			if err := os.CopyFS(root, os.DirFS(project)); err != nil {
				t.Fatal(err)
			}
			class := "FlsTest67"
			if major == 62 {
				class = "FlsTest62"
			} else {
				meta := filepath.Join("force-app/main/default/classes", class+".cls-meta.xml")
				copyTree(t, filepath.Join(project, meta), filepath.Join(root, meta), api)
			}
			index := loadTestIndex(t, root)
			opts := Options{SelectedClasses: []string{class}, NoDiskCache: true, Parallelism: 1}
			var selected []TestCase
			for _, tc := range Discover(index, opts) {
				if lines[tc.MethodName] != 0 {
					if tc.APIVersion != api {
						t.Fatalf("%s source API %s, want %s", tc.MethodName, tc.APIVersion, api)
					}
					selected = append(selected, tc)
				}
			}
			if len(selected) != methodCount {
				t.Fatalf("discovered %d of %d captured methods", len(selected), methodCount)
			}
			run := RunCasesContext(t.Context(), index, opts, selected)
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != methodCount {
				t.Fatalf("unexpected runner observations: %+v", run.Summary())
			}
			for _, tc := range run.Suites[0].Cases {
				line := lines[tc.MethodName]
				if line == 0 || tc.Problem == nil {
					t.Fatalf("missing observation for %s at org.tsv:%d", tc.MethodName, line)
				}
				delete(lines, tc.MethodName)
				t.Run(tc.MethodName, func(t *testing.T) {
					checkStandardCustomFieldObservation(t, tc.MethodName, api, line, rows[line-2][2], tc.Problem.Message)
				})
			}
		})
	}
}

func checkStandardCustomFieldObservation(t *testing.T, method, api string, line int, want, message string) {
	t.Helper()
	_, got, ok := strings.Cut(message, " => ")
	if !ok {
		_, got, ok = strings.Cut(message, "Assertion Failed: ")
	}
	if !ok || strings.TrimSpace(got) != strings.TrimSpace(want) {
		t.Fatalf("NATIVE %s org.tsv:%d istest %s\nnative=%q\nglade =%q", method, line, api, want, message)
	}
}

func runStandardCustomFieldPolicy(t *testing.T, name, prefix string, count int) {
	t.Helper()
	runStandardCustomFieldPolicyRows(t, name, prefix, count, "", nil)
}

func runStandardCustomFieldPolicyRows(t *testing.T, name, prefix string, count int, replayAPI string, selected func(api, method string) bool) {
	t.Helper()
	family := filepath.Join("testdata/conformance", name)
	raw, err := os.Open(filepath.Join(family, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer raw.Close()
	reader := csv.NewReader(raw)
	reader.Comma = '\t'
	reader.LazyQuotes = true
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1+count || strings.Join(rows[0], ",") != "api,method,observation" {
		t.Fatalf("incomplete native rows: %d", len(rows))
	}
	root := t.TempDir()
	project := filepath.Join(family, "project")
	err = filepath.WalkDir(project, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		body, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(project, path)
		if err != nil {
			return err
		}
		if replayAPI != "" && strings.HasSuffix(rel, ".cls-meta.xml") {
			body = []byte(strings.ReplaceAll(string(body), "<apiVersion>67.0</apiVersion>", "<apiVersion>"+replayAPI+"</apiVersion>"))
		}
		writeFile(t, filepath.Join(root, rel), string(body))
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	index := loadTestIndex(t, root)
	for i, row := range rows[1:] {
		api, method, want := row[0], row[1], row[2]
		if selected != nil && !selected(api, method) {
			continue
		}
		class := prefix + strings.TrimSuffix(api, ".0")
		if replayAPI != "" {
			api = replayAPI
		}
		line := i + 2
		t.Run(api+"/"+method, func(t *testing.T) {
			run := Run(index, Options{SelectedClasses: []string{class}, SelectedMethod: method, NoDiskCache: true, Parallelism: 1})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 || run.Suites[0].Cases[0].Problem == nil {
				t.Fatalf("missing runner observation %+v", run.Summary())
			}
			checkStandardCustomFieldObservation(t, method, api, line, want, run.Suites[0].Cases[0].Problem.Message)
		})
	}
}

// Shapes next to the captured administrator rows keep their earlier behavior:
// default-mode DML and dynamic SOQL at API 62.0, the
// administrator's all-or-none and list USER_MODE inserts, a custom
// field of another standard object, Account in a Person Account org,
// a field that an assigned permission set grants, static SOQL, an
// explicit SYSTEM_MODE query and an API 62.0 explicit USER_MODE update all
// save or read as before. A Standard User's insert with an ungranted custom
// field of a standard object is a row error, a DmlException or a failed
// result: NATIVE namespaced_profile_access/org.tsv GpnFld f1 istest 50.0-68.0
// (account.insert from 67.0, account.insertUser), and for a partial list
// null_order_setup/org.tsv L2Matrix workload 68.0. Its scoped partial insert,
// explicit "upsert as user" and a scoped partial list insert keep their
// SecurityException. A scoped partial
// insert of a custom object field the scope grants still saves. Only
// the captured shapes change. A set that a test assigns to the running
// administrator does not apply outside runAs whatever else it grants; those
// shapes moved to permset_in_test_account, which has the native rows.
func TestStandardCustomFieldAdminUncapturedNeighbors(t *testing.T) {
	project := filepath.Join("testdata/conformance/standard_custom_field_admin/project/force-app/main/default")
	field := func(name string) string {
		body, err := os.ReadFile(filepath.Join(project, "objects/Account/fields", name+".field-meta.xml"))
		if err != nil {
			t.Fatal(err)
		}
		return string(body)
	}
	permissionSet, err := os.ReadFile(filepath.Join(project, "permissionsets/Probe_Access.permissionset-meta.xml"))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, api, features, body string
	}{
		{"case_field", "67.0", "", `Case c = new Case(Subject='x'); c.put('Probe_C__c','v'); insert c; c.put('Probe_C__c','w'); update c; System.assertEquals('w', (String) Database.query('SELECT Probe_C__c FROM Case WHERE Id = \'' + c.Id + '\'')[0].get('Probe_C__c'));`},
		{"text_length_neighbor", "67.0", "", `Account a = new Account(Name='x'); a.put('Probe_Short__c','v'); insert a; System.assertEquals('v', (String) Database.query('SELECT Probe_Short__c FROM Account LIMIT 1')[0].get('Probe_Short__c'));`},
		{"query_null_neighbor", "67.0", "", `System.assertEquals(0, Database.query('SELECT Probe_B__c FROM Account WHERE Name = null').size());`},
		{"query_numeric_neighbor", "67.0", "", `String result = 'none'; try { result = String.valueOf(Database.query('SELECT Probe_B__c FROM Account WHERE Name = 5').size()); } catch (Exception e) { result = e.getMessage(); } System.assertEquals('value of filter criterion for field \'Name\' must be of type string and should be enclosed in quotes', result);`},
		{"query_name_neighbor", "67.0", "", `try { Database.query('SELECT Probe_B__c FROM Account WHERE Name = \'y\''); System.assert(false); } catch (QueryException e) { System.assert(e.getMessage().contains('No such column')); }`},
		{"query_shape_neighbor", "67.0", "", `Account a = new Account(Name='x', Probe_B__c='b'); insert as system a; System.assertEquals('b', (String) Database.query('SELECT Probe_B__c FROM Account')[0].get('Probe_B__c'));`},
		{"admin_partial_multiple_fields", "67.0", "", `Account a = new Account(Name='x', Probe_B__c='v', Phone='123'); System.assertEquals(true, Database.insert(a, false, AccessLevel.USER_MODE).isSuccess());`},
		{"standard_user_multiple_fields", "67.0", "", `Profile p = [SELECT Id FROM Profile WHERE Name = 'Standard User']; User u = new User(Alias='su7', Email='su@example.invalid', EmailEncodingKey='UTF-8', LastName='T', LanguageLocaleKey='en_US', LocaleSidKey='en_US', ProfileId=p.Id, TimeZoneSidKey='America/Los_Angeles', UserName='su7@example.invalid.glade'); insert u; String got = 'none'; System.runAs(u) { Account a = new Account(Name='x', Probe_B__c='v', Phone='123'); try { insert a; } catch (Exception e) { got = e.getTypeName(); } } System.assertEquals('System.DmlException', got);`},
		{"multiple_fields_neighbor", "67.0", "", `Account a = new Account(Name='x', Probe_A__c='a', Probe_B__c='b'); insert a; System.assertEquals(1, Database.query('SELECT Probe_A__c, Probe_B__c FROM Account').size());`},
		{"mixed_dml_list", "62.0", "", `insert new PermissionSetAssignment(AssigneeId=UserInfo.getUserId(), PermissionSetId=[SELECT Id FROM PermissionSet WHERE Name='Probe_Access'].Id); List<Database.SaveResult> rs = Database.insert(new List<Account>{new Account(Name='x', Probe_B__c='v')}, false); System.assertEquals(false, rs[0].isSuccess()); System.assertEquals(true, rs[0].getErrors()[0].getMessage().startsWith('Insert failed. First exception on row 0; first error: MIXED_DML_OPERATION, '));`},
		{"mixed_dml_name_only", "62.0", "", `insert new PermissionSetAssignment(AssigneeId=UserInfo.getUserId(), PermissionSetId=[SELECT Id FROM PermissionSet WHERE Name='Probe_Access'].Id); Database.SaveResult r = Database.insert(new Account(Name='x'), false); System.assertEquals(false, r.isSuccess()); System.assertEquals(true, r.getErrors()[0].getMessage().startsWith('Insert failed. First exception on row 0; first error: MIXED_DML_OPERATION, '));`},
		{"default_mode_admin", "62.0", "", `Account a = new Account(Name='x', Probe_B__c='v'); insert a; a.Probe_B__c='w'; update a; System.assertEquals(true, Database.insert(new Account(Name='y', Probe_B__c='v'), false).isSuccess()); System.assertEquals('w', (String) Database.query('SELECT Probe_B__c FROM Account WHERE Id = \'' + a.Id + '\'')[0].get('Probe_B__c'));`},
		{"explicit_unassigned_set_neighbor", "67.0", "", `Account a = new Account(Name='x', Probe_A__c='v'); System.assertEquals(true, Database.insert(a, false, AccessLevel.USER_MODE).isSuccess());`},
		{"run_as_admin_partial", "67.0", "", `User u=[SELECT Id FROM User WHERE Id=:UserInfo.getUserId()]; System.runAs(u) { Account a=new Account(Name='x', Probe_B__c='v'); System.assertEquals(true, Database.insert(a, false, AccessLevel.USER_MODE).isSuccess()); }`},
		{"admin_user_mode_all_or_none_and_list", "67.0", "", `Account a = new Account(Name='x', Probe_B__c='v'); System.assertEquals(true, Database.insert(a, true, AccessLevel.USER_MODE).isSuccess()); List<Database.SaveResult> rs = Database.insert(new List<Account>{new Account(Name='y', Probe_B__c='v')}, false, AccessLevel.USER_MODE); System.assertEquals(true, rs[0].isSuccess());`},
		{"standard_user_short_text", "67.0", "", `Profile p = [SELECT Id FROM Profile WHERE Name = 'Standard User']; User u = new User(Alias='su5', Email='su@example.invalid', EmailEncodingKey='UTF-8', LastName='T', LanguageLocaleKey='en_US', LocaleSidKey='en_US', ProfileId=p.Id, TimeZoneSidKey='America/Los_Angeles', UserName='su5@example.invalid.glade'); insert u; String got = 'none'; System.runAs(u) { Account a = new Account(Name='x'); a.put('Probe_Short__c', 'v'); try { insert a; } catch (Exception e) { got = e.getTypeName(); } } System.assertEquals('System.DmlException', got);`},
		{"standard_user_number_field", "67.0", ``, `Profile p = [SELECT Id FROM Profile WHERE Name = 'Standard User']; User u = new User(Alias='su3', Email='su@example.invalid', EmailEncodingKey='UTF-8', LastName='T', LanguageLocaleKey='en_US', LocaleSidKey='en_US', ProfileId=p.Id, TimeZoneSidKey='America/Los_Angeles', UserName='su3@example.invalid.glade'); insert u; String got = 'none'; System.runAs(u) { Account a = new Account(Name='x'); a.put('Probe_N__c', 5); try { insert a; } catch (Exception e) { got = e.getTypeName(); } } System.assertEquals('System.DmlException', got);`},
		{"standard_user_explicit_upsert", "67.0", ``, `Profile p = [SELECT Id FROM Profile WHERE Name = 'Standard User']; User u = new User(Alias='su3', Email='su@example.invalid', EmailEncodingKey='UTF-8', LastName='T', LanguageLocaleKey='en_US', LocaleSidKey='en_US', ProfileId=p.Id, TimeZoneSidKey='America/Los_Angeles', UserName='su3@example.invalid.glade'); insert u; String got = 'none'; System.runAs(u) { Account a = new Account(Name='x', Probe_B__c='v'); try { upsert as user a; } catch (Exception e) { got = e.getTypeName(); } } System.assertEquals('System.SecurityException', got);`},
		{"scoped_standard_user_list", "67.0", `,"features":["ApexUserModeWithPermset"]`, `Profile p = [SELECT Id FROM Profile WHERE Name = 'Standard User']; User u = new User(Alias='su3', Email='su@example.invalid', EmailEncodingKey='UTF-8', LastName='T', LanguageLocaleKey='en_US', LocaleSidKey='en_US', ProfileId=p.Id, TimeZoneSidKey='America/Los_Angeles', UserName='su3@example.invalid.glade'); insert u; String got = 'none'; Id ps = [SELECT Id FROM PermissionSet WHERE Name = 'Probe_Access'].Id; System.runAs(u) { try { Database.insert(new List<Account>{new Account(Name='x', Probe_B__c='v')}, false, AccessLevel.USER_MODE.withPermissionSetId(ps)); got = 'returned'; } catch (Exception e) { got = e.getTypeName(); } } System.assertEquals('System.SecurityException', got);`},
		{"standard_user_explicit_list_partial", "67.0", ``, `Profile p = [SELECT Id FROM Profile WHERE Name = 'Standard User']; User u = new User(Alias='su8', Email='su@example.invalid', EmailEncodingKey='UTF-8', LastName='T', LanguageLocaleKey='en_US', LocaleSidKey='en_US', ProfileId=p.Id, TimeZoneSidKey='America/Los_Angeles', UserName='su8@example.invalid.glade'); insert u; String got = 'none'; System.runAs(u) { try { got = String.valueOf(Database.insert(new List<Account>{new Account(Name='x', Probe_B__c='v')}, false, AccessLevel.USER_MODE)[0].isSuccess()); } catch (Exception e) { got = e.getTypeName(); } } System.assertEquals('false', got);`},
		{"standard_user_explicit_list_all_or_none", "62.0", ``, `Profile p = [SELECT Id FROM Profile WHERE Name = 'Standard User']; User u = new User(Alias='su8', Email='su@example.invalid', EmailEncodingKey='UTF-8', LastName='T', LanguageLocaleKey='en_US', LocaleSidKey='en_US', ProfileId=p.Id, TimeZoneSidKey='America/Los_Angeles', UserName='su8@example.invalid.glade'); insert u; String got = 'none'; System.runAs(u) { try { Database.insert(new List<Account>{new Account(Name='x', Probe_B__c='v')}, true, AccessLevel.USER_MODE); got = 'returned'; } catch (Exception e) { got = e.getTypeName(); } } System.assertEquals('System.DmlException', got);`},
		{"standard_user_explicit_list_statement", "67.0", ``, `Profile p = [SELECT Id FROM Profile WHERE Name = 'Standard User']; User u = new User(Alias='su8', Email='su@example.invalid', EmailEncodingKey='UTF-8', LastName='T', LanguageLocaleKey='en_US', LocaleSidKey='en_US', ProfileId=p.Id, TimeZoneSidKey='America/Los_Angeles', UserName='su8@example.invalid.glade'); insert u; String got = 'none'; System.runAs(u) { try { insert as user new List<Account>{new Account(Name='x', Probe_B__c='v')}; got = 'returned'; } catch (Exception e) { got = e.getTypeName(); } } System.assertEquals('System.DmlException', got);`},
		// The API 66 constructor control has a native named-test result in native-run.md.
		{"standard_user_api66", "66.0", ``, `Profile p = [SELECT Id FROM Profile WHERE Name = 'Standard User']; User u = new User(Alias='su4', Email='su@example.invalid', EmailEncodingKey='UTF-8', LastName='T', LanguageLocaleKey='en_US', LocaleSidKey='en_US', ProfileId=p.Id, TimeZoneSidKey='America/Los_Angeles', UserName='su4@example.invalid.glade'); insert u; String got = 'none'; System.runAs(u) { Account a = new Account(Name='x', Probe_B__c='v'); try { Database.insert(a, true, AccessLevel.USER_MODE); } catch (Exception e) { got = e.getTypeName() + ':' + e.getMessage(); } } System.assertEquals('System.DmlException:Operation failed due to fields being inaccessible on Sobject Account, check errors on Exception or Result!', got.trim());`},
		{"scoped_custom_object_row", "67.0", `,"features":["ApexUserModeWithPermset"]`, `Profile p = [SELECT Id FROM Profile WHERE Name = 'Standard User']; User u = new User(Alias='su4', Email='su@example.invalid', EmailEncodingKey='UTF-8', LastName='T', LanguageLocaleKey='en_US', LocaleSidKey='en_US', ProfileId=p.Id, TimeZoneSidKey='America/Los_Angeles', UserName='su4@example.invalid.glade'); insert u; String got = 'none'; Id ps = [SELECT Id FROM PermissionSet WHERE Name = 'Probe_Object'].Id; System.runAs(u) { SObject o = Schema.getGlobalDescribe().get('Probe_Obj__c').newSObject(); o.put('Name', 'x'); o.put('Probe_F__c', 'v'); try { got = String.valueOf(Database.insert(o, false, AccessLevel.USER_MODE.withPermissionSetId(ps)).isSuccess()); } catch (Exception e) { got = e.getTypeName(); } } System.assertEquals('true', got);`},
		{"standard_user_person_account_org", "67.0", `,"features":["PersonAccounts"]`, `Profile p = [SELECT Id FROM Profile WHERE Name = 'Standard User']; User u = new User(Alias='su6', Email='su@example.invalid', EmailEncodingKey='UTF-8', LastName='T', LanguageLocaleKey='en_US', LocaleSidKey='en_US', ProfileId=p.Id, TimeZoneSidKey='America/Los_Angeles', UserName='su6@example.invalid.glade'); insert u; String got = 'none'; System.runAs(u) { Account a = new Account(Name='x', Probe_B__c='v'); try { insert a; } catch (Exception e) { got = e.getTypeName(); } } System.assertEquals('System.DmlException', got);`},
		{"person_account_org", "67.0", `,"features":["PersonAccounts"]`, `Account a = new Account(Name='x', Probe_B__c='v'); insert a; a.Probe_B__c='w'; update a; System.assertEquals('w', (String) Database.query('SELECT Probe_B__c FROM Account')[0].get('Probe_B__c'));`},
		{"assigned_grant", "67.0", "", `Account a = new Account(Name='x', Probe_A__c='v'); insert a; System.assertEquals('v', (String) Database.query('SELECT Probe_A__c FROM Account')[0].get('Probe_A__c'));`},
		{"static_and_system_query", "67.0", "", `Account a = new Account(Name='x'); insert a; System.assertEquals(1, [SELECT Probe_B__c FROM Account].size()); System.assertEquals(1, Database.query('SELECT Probe_B__c FROM Account', AccessLevel.SYSTEM_MODE).size());`},
		{"api62_user_mode_update", "62.0", "", `Account a = new Account(Name='x'); insert a; a.Probe_B__c='v'; System.assertEquals(true, Database.update(a, false, AccessLevel.USER_MODE).isSuccess());`},
		{"standard_user_case_field", "67.0", "", `Profile p = [SELECT Id FROM Profile WHERE Name = 'Standard User']; User u = new User(Alias='su1', Email='su@example.invalid', EmailEncodingKey='UTF-8', LastName='T', LanguageLocaleKey='en_US', LocaleSidKey='en_US', ProfileId=p.Id, TimeZoneSidKey='America/Los_Angeles', UserName='su1@example.invalid.glade'); insert u; String got = 'none'; System.runAs(u) { Case c = new Case(Subject='x'); c.put('Probe_C__c','v'); try { insert c; } catch (Exception e) { got = e.getTypeName(); } } System.assertEquals('System.DmlException', got);`},
		{"scoped_standard_user_case_field", "67.0", `,"features":["ApexUserModeWithPermset"]`, `Profile p = [SELECT Id FROM Profile WHERE Name = 'Standard User']; User u = new User(Alias='su2', Email='su@example.invalid', EmailEncodingKey='UTF-8', LastName='T', LanguageLocaleKey='en_US', LocaleSidKey='en_US', ProfileId=p.Id, TimeZoneSidKey='America/Los_Angeles', UserName='su2@example.invalid.glade'); insert u; Id ps = [SELECT Id FROM PermissionSet WHERE Name = 'Probe_Access'].Id; String got = 'none'; System.runAs(u) { Case c = new Case(Subject='x'); c.put('Probe_C__c','v'); try { Database.insert(c, false, AccessLevel.USER_MODE.withPermissionSetId(ps)); got = 'returned'; } catch (Exception e) { got = e.getTypeName(); } } System.assertEquals('System.SecurityException', got);`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q}`, tc.api))
			writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"edition":"Developer"`+tc.features+`}`)
			if tc.name == "assigned_grant" {
				writeCapturedAssignments(t, root, "Probe_Access")
			}
			base := filepath.Join(root, "force-app/main/default")
			writeFile(t, filepath.Join(base, "objects/Account/fields/Probe_A__c.field-meta.xml"), field("Probe_A__c"))
			writeFile(t, filepath.Join(base, "objects/Account/fields/Probe_B__c.field-meta.xml"), field("Probe_B__c"))
			writeFile(t, filepath.Join(base, "objects/Account/fields/Probe_Short__c.field-meta.xml"), strings.ReplaceAll(strings.ReplaceAll(field("Probe_B__c"), "Probe_B", "Probe_Short"), "<length>255</length>", "<length>80</length>"))
			writeFile(t, filepath.Join(base, "objects/Case/fields/Probe_C__c.field-meta.xml"), strings.ReplaceAll(field("Probe_B__c"), "Probe_B", "Probe_C"))
			writeFile(t, filepath.Join(base, "objects/Probe_Obj__c/Probe_Obj__c.object-meta.xml"), `<?xml version="1.0" encoding="UTF-8"?>
<CustomObject xmlns="http://soap.sforce.com/2006/04/metadata"><deploymentStatus>Deployed</deploymentStatus><label>Probe Obj</label><pluralLabel>Probe Objs</pluralLabel><nameField><label>Name</label><type>Text</type></nameField><sharingModel>ReadWrite</sharingModel></CustomObject>`)
			writeFile(t, filepath.Join(base, "objects/Probe_Obj__c/fields/Probe_F__c.field-meta.xml"), strings.ReplaceAll(field("Probe_B__c"), "Probe_B", "Probe_F"))
			writeFile(t, filepath.Join(base, "permissionsets/Probe_Object.permissionset-meta.xml"), `<?xml version="1.0" encoding="UTF-8"?>
<PermissionSet xmlns="http://soap.sforce.com/2006/04/metadata"><label>Probe Object</label><fieldPermissions><editable>true</editable><field>Probe_Obj__c.Probe_F__c</field><readable>true</readable></fieldPermissions><objectPermissions><allowCreate>true</allowCreate><allowDelete>false</allowDelete><allowEdit>true</allowEdit><allowRead>true</allowRead><modifyAllRecords>false</modifyAllRecords><object>Probe_Obj__c</object><viewAllRecords>false</viewAllRecords></objectPermissions></PermissionSet>`)
			writeFile(t, filepath.Join(base, "objects/Account/fields/Probe_N__c.field-meta.xml"), `<?xml version="1.0" encoding="UTF-8"?>
<CustomField xmlns="http://soap.sforce.com/2006/04/metadata"><fullName>Probe_N__c</fullName><label>Probe_N</label><precision>18</precision><scale>0</scale><type>Number</type><required>false</required></CustomField>`)
			writeFile(t, filepath.Join(base, "permissionsets/Probe_Access.permissionset-meta.xml"), string(permissionSet))
			writeFile(t, filepath.Join(base, "classes/NeighborProbe.cls"), "@IsTest private class NeighborProbe { @IsTest static void run() { "+tc.body+" } }")
			writeFile(t, filepath.Join(base, "classes/NeighborProbe.cls-meta.xml"), fmt.Sprintf(`<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>%s</apiVersion><status>Active</status></ApexClass>`, tc.api))
			run := Run(loadTestIndex(t, root), Options{SelectedClasses: []string{"NeighborProbe"}, NoDiskCache: true, Parallelism: 1})
			if summary := run.Summary(); summary.Total != 1 || summary.Passed != 1 {
				var problem any
				if len(run.Suites) == 1 && len(run.Suites[0].Cases) == 1 {
					problem = run.Suites[0].Cases[0].Problem
				}
				t.Fatalf("%+v %+v", summary, problem)
			}
		})
	}
}

// Benchmark the API 67 test-runner route with the captured Account field,
// partial DML and dynamic read, including the project runtime setup.
func BenchmarkAdminFreshAccountFieldDML(b *testing.B) {
	root := filepath.Join("testdata/conformance/standard_custom_field_admin", "project")
	p, err := project.Load(root)
	if err != nil {
		b.Fatal(err)
	}
	schema, err := gladeschema.LoadProject(p)
	if err != nil {
		b.Fatal(err)
	}
	index := typesys.Build(p, schema)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		run := Run(index, Options{SelectedClasses: []string{"FlsTest67"}, SelectedMethod: "aB_dbif", NoDiskCache: true, Parallelism: 1})
		if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
			b.Fatalf("missing benchmark result: %+v", run.Summary())
		}
	}
}
