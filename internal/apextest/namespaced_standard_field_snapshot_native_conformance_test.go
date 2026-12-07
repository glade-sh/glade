package apextest

import (
	"crypto/sha256"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

const namespacedFieldFixture = "testdata/conformance/namespaced_standard_field_soql"

func TestNamespacedStandardFieldInlineNativeConformance(t *testing.T) {
	checkNamespacedStandardFieldInlineRows(t, "anonymous")
}

func TestNamespacedStandardFieldSavedNativeConformance(t *testing.T) {
	checkNamespacedStandardFieldInlineRows(t, "istest")
}

func checkNamespacedStandardFieldInlineRows(t *testing.T, expectedRoute string) {
	t.Helper()
	cases, rows := namespacedFieldSnapshotRows(t)
	column := regexp.MustCompile(`ERROR at Row:1:Column:[0-9]+`)
	seen := map[string]bool{}
	for _, row := range rows {
		api, org, route, id := row[0], row[1], row[2], strings.SplitN(row[3], "_", 2)[0]
		if route != expectedRoute {
			continue
		}
		switch id {
		case "N02", "N03", "N05", "N06", "N07", "N14", "N15", "N16", "N17", "N18":
		default:
			continue
		}
		key := strings.Join([]string{api, org, route, id}, "/")
		if seen[key] {
			continue
		}
		seen[key] = true
		t.Run(key, func(t *testing.T) {
			index := namespacedFieldSnapshotIndex(t, api, "complete", org == "package-installed", cases[row[3]], route == "istest")
			analysis := sema.Analyze
			if route == "anonymous" {
				analysis = func(index typesys.Index) sema.Result {
					return sema.AnalyzeAnonymous(index, cases[row[3]], api)
				}
			}
			result := analysis(index)
			var want struct {
				Compiled       bool
				CompileProblem string
			}
			if err := json.Unmarshal([]byte(row[4]), &want); err != nil {
				t.Fatal(err)
			}
			if want.Compiled {
				if result.HasErrors() {
					t.Fatal(result.Diagnostics)
				}
				return
			}
			_, message, ok := strings.Cut(want.CompileProblem, "\nERROR at Row:")
			_, message, hasMessage := strings.Cut(message, "\n")
			if !ok || !hasMessage || column.FindString(want.CompileProblem) == "" {
				t.Fatalf("invalid native compile problem: %q", want.CompileProblem)
			}
			if len(result.Diagnostics) != 1 {
				t.Fatalf("expected one compile diagnostic, got %v", result.Diagnostics)
			}
			code := "GLADESEMA_QUERY_FIELD"
			if id == "N18" {
				code = "GLADESEMA_QUERY_RELATIONSHIP"
			}
			got := result.Diagnostics[0]
			if got.Code != code || !strings.HasSuffix(got.Message, message) {
				t.Fatalf("got %v, native %q", got, want.CompileProblem)
			}
			if column.FindString(got.Message) != column.FindString(want.CompileProblem) {
				t.Fatalf("got %v, native %q", got, want.CompileProblem)
			}
		})
	}
	required := []string{"62.0/package-installed/anonymous/N02", "67.0/package-installed/anonymous/N15"}
	if expectedRoute == "istest" {
		required = []string{"62.0/plain-no-package/istest/N03", "67.0/plain-no-package/istest/N03", "68.0/plain-no-package/istest/N03"}
	}
	for _, id := range []string{"N17", "N18"} {
		required = append(required, "67.0/plain-no-package/"+expectedRoute+"/"+id)
	}
	for _, key := range required {
		if !seen[key] {
			t.Errorf("missing native row %s", key)
		}
	}
}

func TestNamespacedStandardFieldCaretSkipsStringLiteral(t *testing.T) {
	const field = "pkgone__NoSuchField__c"
	const query = "SELECT Id FROM Contact WHERE LastName = 'x\\' " + field + "' AND " + field + " = null"
	const body = "List<Contact> rows = [" + query + "];"
	index := namespacedFieldSnapshotIndex(t, "67.0", "complete", false, "", false)
	result := sema.AnalyzeAnonymous(index, body, "67.0")
	if len(result.Diagnostics) != 1 {
		t.Fatalf("expected one compile diagnostic, got %v", result.Diagnostics)
	}
	got := result.Diagnostics[0]
	column := fmt.Sprintf("ERROR at Row:1:Column:%d ", strings.LastIndex(query, field)+1)
	if got.Code != "GLADESEMA_QUERY_FIELD" || got.Range == nil || got.Range.Start.Offset != strings.LastIndex(body, field) ||
		!strings.Contains(got.Message, column) {
		t.Fatalf("expected caret at the WHERE field (%s), got %v", column, got)
	}
}

func TestDynamicQueryMissingNamespacedFieldNativeConformance(t *testing.T) {
	cases, rows := namespacedFieldSnapshotRows(t)
	seen := map[string]bool{}
	for _, row := range rows {
		api, org, route, id := row[0], row[1], row[2], strings.SplitN(row[3], "_", 2)[0]
		if route != "anonymous" || (id != "N08" && id != "N09" && id != "N10") {
			continue
		}
		key := strings.Join([]string{api, org, id}, "/")
		if seen[key] {
			continue
		}
		seen[key] = true
		t.Run(key, func(t *testing.T) {
			var want struct {
				Compiled         bool
				ExceptionMessage string
			}
			if err := json.Unmarshal([]byte(row[4]), &want); err != nil || !want.Compiled {
				t.Fatalf("invalid native runtime observation %q: %v", row[4], err)
			}
			body := cases[row[3]]
			index := namespacedFieldSnapshotIndex(t, api, "complete", org == "package-installed", "", false)
			err := executeNamespacedFieldSnapshotProbe(t, index, body, api)
			if want.ExceptionMessage == "System.DmlException: ok" {
				if err != nil {
					t.Fatal(err)
				}
				return
			}
			if !strings.HasPrefix(want.ExceptionMessage, "System.QueryException: ") {
				t.Fatalf("expected native QueryException, got %q", want.ExceptionMessage)
			}
			if err == nil || strings.TrimPrefix(trimContext216(err.Error()), "System.") != strings.TrimPrefix(want.ExceptionMessage, "System.") {
				t.Fatalf("got %v, native %q", err, want.ExceptionMessage)
			}
		})
	}
	for _, key := range []string{"62.0/package-installed/N08", "67.0/package-installed/N09", "68.0/plain-no-package/N10"} {
		if !seen[key] {
			t.Errorf("missing native row %s", key)
		}
	}
}

func TestNamespacedStandardFieldDatabaseQueryParity(t *testing.T) {
	const field = "pkgone__NoSuchField__c"
	for _, tc := range []struct {
		query  string
		entity string
	}{
		{"SELECT " + field + " FROM Contact", "Contact"},
		{"SELECT Id FROM Contact WHERE " + field + " = null", "Contact"},
		{"SELECT Id FROM Contact ORDER BY " + field, "Contact"},
		{"SELECT Id FROM Contact WHERE Account." + field + " = null", "Account"},
	} {
		t.Run(tc.query, func(t *testing.T) {
			index := namespacedFieldSnapshotIndex(t, "67.0", "complete", true, "", false)
			result := sema.AnalyzeAnonymous(index, "List<Contact> rows = ["+tc.query+"];", "67.0")
			if len(result.Diagnostics) != 1 {
				t.Fatalf("expected one inline compile diagnostic, got %v", result.Diagnostics)
			}
			_, message, found := strings.Cut(result.Diagnostics[0].Message, "No such column ")
			if !found || !strings.HasPrefix(message, "'"+field+"' on entity '"+tc.entity+"'.") {
				t.Fatalf("unexpected compile diagnostic: %v", result.Diagnostics[0])
			}
			err := executeNamespacedFieldSnapshotProbe(t, index, "Database.query('"+tc.query+"');", "67.0")
			if err == nil || strings.TrimPrefix(trimContext216(err.Error()), "System.") != "QueryException: No such column "+message {
				t.Fatalf("runtime error %v differs from the inline missing-column message", err)
			}
		})
	}
}

func TestNamespacedActivityFieldInCompleteSnapshots(t *testing.T) {
	const api = "67.0"
	const field = "pkgone__ActivityCode__c"
	for _, object := range []string{"Task", "Event"} {
		t.Run(object, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"67.0","namespace":"pkgone","packageDirectories":[{"path":"force-app","default":true}]}`)
			writeFile(t, filepath.Join(root, "force-app/main/default/objects/Activity/fields/ActivityCode__c.field-meta.xml"),
				`<CustomField><fullName>ActivityCode__c</fullName><label>Activity Code</label><length>30</length><type>Text</type></CustomField>`)
			raw := fmt.Sprintf(`{"objects":[{"name":%q,"fieldsComplete":true,"fields":[{"name":"Id","type":"Id"}]}]}`, object)
			writeFile(t, filepath.Join(root, "snapshot.json"), raw)
			writeFile(t, filepath.Join(root, "glade.yml"), fmt.Sprintf("project:\n  schemaSnapshot: snapshot.json\n  schemaSnapshotSHA256: %x\n", sha256.Sum256([]byte(raw))))

			query := "SELECT " + field + " FROM " + object
			inline := "List<" + object + "> rows = [" + query + "];"
			file := filepath.Join(root, "force-app/main/default/classes/Probe.cls")
			writeFile(t, file, "@IsTest private class Probe { @IsTest static void runProbe() { "+inline+" } }")
			writeFile(t, file+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion></ApexClass>")
			index := loadTestIndex(t, root)
			if index.HasErrors() {
				t.Fatal(index.Diagnostics)
			}

			t.Run("declared", func(t *testing.T) {
				if result := sema.Analyze(index); len(result.Diagnostics) != 0 {
					t.Errorf("saved inline diagnostics: %v", result.Diagnostics)
				}
				if result := sema.AnalyzeAnonymous(index, inline, api); len(result.Diagnostics) != 0 {
					t.Errorf("anonymous inline diagnostics: %v", result.Diagnostics)
				} else if err := executeNamespacedFieldSnapshotProbe(t, index, inline, api); err != nil {
					t.Errorf("inline execution: %v", err)
				}
				if err := executeNamespacedFieldSnapshotProbe(t, index, "Database.query('"+query+"');", api); err != nil {
					t.Errorf("dynamic execution: %v", err)
				}
			})
			t.Run("absent", func(t *testing.T) {
				const missing = "pkgone__NoSuchField__c"
				result := sema.AnalyzeAnonymous(index, strings.Replace(inline, field, missing, 1), api)
				want := "No such column '" + missing + "' on entity '" + object + "'."
				if len(result.Diagnostics) != 1 || result.Diagnostics[0].Code != "GLADESEMA_QUERY_FIELD" ||
					!strings.Contains(result.Diagnostics[0].Message, want) {
					t.Fatalf("expected %s, got %v", want, result.Diagnostics)
				}
			})
		})
	}
}

func TestNamespacedStandardFieldPermissionReferenceRespectsSnapshot(t *testing.T) {
	const missing = "pkgone__NoSuchField__c"
	const declared = "pkgone__ParentRouteValue__c"
	for _, snapshot := range []string{"complete", "incomplete"} {
		t.Run(snapshot, func(t *testing.T) {
			index := namespacedFieldSnapshotIndex(t, "67.0", snapshot, true, "", false)
			root := index.Project.Root
			writeFile(t, filepath.Join(root, "force-app/main/default/permissionsets/Probe.permissionset-meta.xml"), `<PermissionSet xmlns="http://soap.sforce.com/2006/04/metadata">
	<label>Probe</label>
	<fieldPermissions><field>Contact.`+missing+`</field><readable>true</readable></fieldPermissions>
	<fieldPermissions><field>Contact.`+declared+`</field><readable>true</readable></fieldPermissions>
</PermissionSet>`)
			index = loadTestIndex(t, root)
			err := executeNamespacedFieldSnapshotProbe(t, index, "Database.query('SELECT "+missing+" FROM Contact');", "67.0")
			if snapshot == "complete" {
				const want = "QueryException: No such column '" + missing + "' on entity 'Contact'."
				if err == nil || !strings.HasPrefix(strings.TrimPrefix(trimContext216(err.Error()), "System."), want) {
					t.Errorf("missing field: got %v, want %s", err, want)
				}
			} else if err != nil {
				t.Errorf("open snapshot rejected the permission reference: %v", err)
			}
			if err := executeNamespacedFieldSnapshotProbe(t, index, "Database.query('SELECT "+declared+" FROM Contact');", "67.0"); err != nil {
				t.Errorf("declared field: %v", err)
			}
		})
	}
}

func TestNamespacedStandardFieldOpenSnapshotRoutes(t *testing.T) {
	const query = "SELECT pkgone__NoSuchField__c FROM Contact WHERE Account.pkgone__NoSuchField__c = null ORDER BY pkgone__NoSuchField__c"
	const inline = "List<Contact> rows = [" + query + "];"
	const dynamic = "List<Contact> rows = Database.query('" + query + "');"
	for _, snapshot := range []string{"none", "omitted", "incomplete", "partial", "partial complete"} {
		t.Run(snapshot, func(t *testing.T) {
			index := namespacedFieldSnapshotIndex(t, "67.0", snapshot, true, inline, true)
			if result := sema.Analyze(index); len(result.Diagnostics) != 0 {
				t.Fatalf("saved inline diagnostics: %v", result.Diagnostics)
			}
			for _, body := range []string{inline, dynamic} {
				if err := executeNamespacedFieldSnapshotProbe(t, index, body, "67.0"); err != nil {
					t.Fatalf("%s: %v", body, err)
				}
			}
		})
	}
}

func executeNamespacedFieldSnapshotProbe(t *testing.T, index typesys.Index, body, api string) error {
	t.Helper()
	if result := sema.AnalyzeAnonymous(index, body, api); len(result.Diagnostics) != 0 {
		t.Fatalf("unexpected compile diagnostic: %v", result.Diagnostics)
	}
	program, err := vm.CompileAnonymousWithOptions(body, vm.CompileOptions{APIVersion: api})
	if err != nil {
		t.Fatal(err)
	}
	org := orgFromIndex(index)
	runner := newConformanceRunner(t, index, conformanceRunnerOptions{Org: &org, LinkProject: true})
	_, err = runner.newMachine().Execute(program)
	return err
}

func namespacedFieldSnapshotIndex(t *testing.T, api, snapshot string, installed bool, body string, saved bool) typesys.Index {
	t.Helper()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
	if saved {
		file := filepath.Join(root, "force-app/main/default/classes/Probe.cls")
		writeFile(t, file, "@IsTest private class Probe { @IsTest static void runProbe() { "+body+" } }")
		writeFile(t, file+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion></ApexClass>")
	}
	if snapshot != "none" {
		flags := map[string]string{
			"complete":         `"fieldsComplete":true,`,
			"incomplete":       `"fieldsComplete":false,`,
			"partial":          `"partial":true,`,
			"partial complete": `"partial":true,"fieldsComplete":true,`,
		}[snapshot]
		fields := `{"name":"LastName","type":"Text"}, {"name":"AccountId","type":"Lookup","referenceTo":["Account"],"relationshipName":"Account"}`
		if installed {
			fields += `,{"name":"pkgone__ParentRouteValue__c","type":"Text"}`
		}
		raw := fmt.Sprintf(`{"objects":[{"name":"Contact",%s"fields":[%s]},{"name":"Account",%s"fields":[{"name":"Name","type":"Text"}]}]}`, flags, fields, flags)
		writeFile(t, filepath.Join(root, "snapshot.json"), raw)
		writeFile(t, filepath.Join(root, "glade.yml"), fmt.Sprintf("project:\n  schemaSnapshot: snapshot.json\n  schemaSnapshotSHA256: %x\n", sha256.Sum256([]byte(raw))))
	}
	index := loadTestIndex(t, root)
	if index.HasErrors() {
		t.Fatal(index.Diagnostics)
	}
	return index
}

func namespacedFieldSnapshotRows(t *testing.T) (map[string]string, [][]string) {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(namespacedFieldFixture, "cases.json"))
	if err != nil {
		t.Fatal(err)
	}
	var cases map[string]string
	if err := json.Unmarshal(raw, &cases); err != nil {
		t.Fatal(err)
	}
	file, err := os.Open(filepath.Join(namespacedFieldFixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	reader.LazyQuotes = true
	rows, err := reader.ReadAll()
	if err != nil || len(rows) < 2 {
		t.Fatalf("native rows=%d, err=%v", len(rows), err)
	}
	return cases, rows[1:]
}
