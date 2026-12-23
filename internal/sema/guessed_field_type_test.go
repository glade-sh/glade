package sema

import (
	"cmp"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

// guessedFieldIndex builds two classes: one reads a field in the asked form,
// the other makes Glade guess the field's type. Glade reads the classes in
// file order, so the order of the two must not matter.
func guessedFieldIndex(t *testing.T, api, reader, guesser string, guessFirst bool) typesys.Index {
	t.Helper()
	root := t.TempDir()
	names := []string{"AReader", "ZGuesser"}
	if guessFirst {
		names = []string{"ZReader", "AGuesser"}
	}
	var files []string
	for i, body := range []string{reader, guesser} {
		file := filepath.Join(root, names[i]+".cls")
		if err := os.WriteFile(file, []byte("public class "+names[i]+" {\n"+body+"\n}\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		files = append(files, file)
	}
	slices.Sort(files)
	return typesys.Build(project.Project{Root: root, SourceAPIVersion: api, ApexFiles: files}, schema.Schema{})
}

func guessedFieldMessages(result Result) []string {
	var out []string
	for _, d := range result.Diagnostics {
		out = append(out, cmp.Or(d.NativeMessage, d.Message))
	}
	return out
}

// A type that Glade guessed from the project's own use of a field does not
// prove that the field has no fields. Salesforce deploys the ApexClass forms
// without a problem at 50.0, 62.0 and 68.0 (class UqrOk). The fields of a
// text field stay refused (platform_value_fields).
func TestGuessedFieldTypeIsNoProof(t *testing.T) {
	t.Parallel()
	const job = `  public String f(List<AsyncApexJob> j, Map<Id, AsyncApexJob> m, AsyncApexJob one, Id i) { return `
	const guessJob = `  public static String g(AsyncApexJob j) { return j.ApexClass.Name; }`
	for _, tc := range []struct{ name, reader, guesser, want string }{
		{"call", job + `j.get(0).ApexClass.Name; }`, guessJob, ""},
		{"index", job + `j[0].ApexClass.Name; }`, guessJob, ""},
		{"map", job + `m.get(i).ApexClass.Name; }`, guessJob, ""},
		{"variable", job + `one.ApexClass.Name; }`, guessJob, ""},
		{"parentheses", job + `(one.ApexClass).Name; }`, guessJob, ""},
		{"query", job + `[SELECT ApexClass.Name FROM AsyncApexJob LIMIT 1].ApexClass.Name; }`, guessJob, ""},
		{"safe", job + `j.get(0)?.ApexClass?.Name; }`, guessJob, ""},
		{"other field", job + `j.get(0).ApexClass.NamespacePrefix; }`, guessJob, ""},
		{"common name", job + `j.get(0).CreatedBy.Name; }`, `  public static String g(AsyncApexJob j) { return j.CreatedBy.Name; }`, ""},
		{"relationship read alone", job + `j.get(0).ApexClass.Name; }`, `  public static Object g(AsyncApexJob j) { return j.ApexClass; }`, ""},
		// Not a real name: it stands for any relationship that the catalog
		// lacks and whose name looks like a text field to the guess.
		{"relationship the catalog lacks", job + `j.get(0).SampleClass.Name; }`, `  public static String g(AsyncApexJob j) { return j.SampleClass.Name; }`, ""},
		{"custom relationship", `  public String f(List<Widget__c> w) { return w.get(0).Ref__r.Name; }`,
			`  public static Widget__c g(Account a, Widget__c w) { String s = w.Ref__r.Name; return new Widget__c(Ref__c = a.Id); }`, ""},
		{"custom field of a guessed parent", `  public Object f(List<Widget__c> w) { return w.get(0).Ref__r.Other__c; }`,
			`  public static Widget__c g(Account a) { return new Widget__c(Ref__c = a.Id); }`, ""},
		{"standard field of a guessed parent", `  public Object f(List<Widget__c> w) { return w.get(0).Ref__r.CaseNumber; }`,
			`  public static Widget__c g(Account a) { return new Widget__c(Ref__c = a.Id); }`, ""},
		{"namespaced relationship", `  public String f(List<Account> w) { return w.get(0).pkgx__Ref__r.Name; }`,
			`  public static Object g(Account w) { return w.pkgx__Ref__r; }`, ""},
		{"text field", job + `j.get(0).Status.Name; }`, `  public static String g(AsyncApexJob j) { return j.Status; }`, "Name"},
		{"id field", job + `j.get(0).ApexClassId.Name; }`, `  public static Id g(AsyncApexJob j) { return j.ApexClassId; }`, "Name"},
		{"text value", job + `j.get(0).Status.trim().Name; }`, guessJob, "Name"},
		{"text local", job + `j.get(0).Id; } void h(List<String> s) { Object o = s.get(0).Name; }`, guessJob, "Name"},
	} {
		for _, api := range []string{"50.0", "62.0", "68.0"} {
			for _, guessFirst := range []bool{false, true} {
				order := "/guess last"
				if guessFirst {
					order = "/guess first"
				}
				t.Run(tc.name+"/"+api+order, func(t *testing.T) {
					t.Parallel()
					var want []string
					if tc.want != "" {
						want = []string{"Variable does not exist: " + tc.want}
					}
					if got := guessedFieldMessages(Analyze(guessedFieldIndex(t, api, tc.reader, tc.guesser, guessFirst))); !slices.Equal(got, want) {
						t.Errorf("problems = %q, want %q", got, want)
					}
				})
			}
		}
	}
}

func TestGuessedFieldTypeIsNoProofInAnonymousApex(t *testing.T) {
	t.Parallel()
	for _, api := range []string{"50.0", "62.0", "68.0"} {
		index := guessedFieldIndex(t, api, `  Integer n;`, `  public static String g(AsyncApexJob j) { return j.ApexClass.Name + j.Status; }`, true)
		for source, want := range map[string][]string{
			`List<AsyncApexJob> j = new List<AsyncApexJob>(); String s = j.get(0).ApexClass.Name;`: nil,
			`List<AsyncApexJob> j = new List<AsyncApexJob>(); String s = j[0].ApexClass.Name;`:     nil,
			`List<AsyncApexJob> j = new List<AsyncApexJob>(); Object s = j.get(0).Status.Name;`:    {"Variable does not exist: Name"},
		} {
			if got := guessedFieldMessages(AnalyzeAnonymous(index, source, api)); !slices.Equal(got, want) {
				t.Errorf("%s at %s: problems = %q, want %q", source, api, got, want)
			}
		}
	}
}

// A guessed type is no proof in the bind of a query either: Class_Start__c may
// be a Datetime and Class_Size__c an Integer. A field of the catalog keeps the
// catalog's type.
func TestGuessedFieldTypeIsNoProofInBinds(t *testing.T) {
	t.Parallel()
	const head = `  public Object f(Widget__c w, Contact c) { return `
	for _, tc := range []struct{ name, reader, guesser, want string }{
		{"datetime column", head + `[SELECT Id FROM Account WHERE CreatedDate > :w.Class_Start__c]; }`, `  public static Object g(Widget__c w) { return w.Class_Start__c; }`, ""},
		{"limit", head + `[SELECT Id FROM Account LIMIT :w.Class_Size__c]; }`, `  public static Object g(Widget__c w) { return w.Class_Size__c; }`, ""},
		{"guessed column", head + `[SELECT Id FROM Widget__c WHERE Class_Start__c > :System.now()]; }`, `  public static Object g(Widget__c w) { return w.Class_Start__c; }`, ""},
		{"catalog field", head + `[SELECT Id FROM Account LIMIT :c.Department]; }`, `  public static Object g(Contact c) { return c.Department; }`, "Limit expression must be of type Integer"},
	} {
		for _, api := range []string{"50.0", "62.0", "68.0"} {
			for _, guessFirst := range []bool{false, true} {
				var want []string
				if tc.want != "" {
					want = []string{tc.want}
				}
				if got := guessedFieldMessages(Analyze(guessedFieldIndex(t, api, tc.reader, tc.guesser, guessFirst))); !slices.Equal(got, want) {
					t.Errorf("%s at %s, guess first %t: problems = %q, want %q", tc.name, api, guessFirst, got, want)
				}
			}
		}
	}
}
