package sema

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

// parameterSObjectIncrementIndex builds a project with one custom object that
// carries a Number(18,0) field, as in the native fixture, and the given classes.
func parameterSObjectIncrementIndex(t *testing.T, api string, classes map[string]string) typesys.Index {
	t.Helper()
	root := t.TempDir()
	objectDir := filepath.Join(root, "force-app/main/default/objects/Ledger__c")
	for _, dir := range []string{filepath.Join(root, "force-app/main/default/classes"), filepath.Join(objectDir, "fields")} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	writeSemaFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
	for name, source := range classes {
		classPath := filepath.Join(root, "force-app/main/default/classes", name+".cls")
		writeSemaFile(t, classPath, source)
		writeSemaFile(t, classPath+"-meta.xml", `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+api+`</apiVersion><status>Active</status></ApexClass>`)
	}
	writeSemaFile(t, filepath.Join(objectDir, "Ledger__c.object-meta.xml"), `<CustomObject xmlns="http://soap.sforce.com/2006/04/metadata"><deploymentStatus>Deployed</deploymentStatus><label>Ledger</label><pluralLabel>Ledgers</pluralLabel><nameField><label>Name</label><type>Text</type></nameField><sharingModel>ReadWrite</sharingModel></CustomObject>`)
	writeSemaFile(t, filepath.Join(objectDir, "fields/Count__c.field-meta.xml"), `<CustomField xmlns="http://soap.sforce.com/2006/04/metadata"><fullName>Count__c</fullName><label>Count</label><precision>18</precision><scale>0</scale><type>Number</type></CustomField>`)
	writeSemaFile(t, filepath.Join(objectDir, "fields/Ratio__c.field-meta.xml"), `<CustomField xmlns="http://soap.sforce.com/2006/04/metadata"><fullName>Ratio__c</fullName><label>Ratio</label><precision>16</precision><scale>2</scale><type>Number</type></CustomField>`)
	writeSemaFile(t, filepath.Join(objectDir, "fields/Amount__c.field-meta.xml"), `<CustomField xmlns="http://soap.sforce.com/2006/04/metadata"><fullName>Amount__c</fullName><label>Amount</label><precision>18</precision><scale>0</scale><type>Currency</type></CustomField>`)
	writeSemaFile(t, filepath.Join(objectDir, "fields/Rate__c.field-meta.xml"), `<CustomField xmlns="http://soap.sforce.com/2006/04/metadata"><fullName>Rate__c</fullName><label>Rate</label><precision>18</precision><scale>0</scale><type>Percent</type></CustomField>`)
	writeSemaFile(t, filepath.Join(objectDir, "fields/Note__c.field-meta.xml"), `<CustomField xmlns="http://soap.sforce.com/2006/04/metadata"><fullName>Note__c</fullName><label>Note</label><length>80</length><type>Text</type></CustomField>`)
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	s, err := schema.LoadProject(p)
	if err != nil {
		t.Fatal(err)
	}
	index := typesys.Build(p, s)
	if index.HasErrors() {
		t.Fatalf("synthetic metadata/type-index setup: %v", index.Diagnostics)
	}
	return index
}

var parameterSObjectIncrementOperands = map[string]string{
	"__prefix:++":  "++r.Count__c",
	"__postfix:++": "r.Count__c++",
	"__prefix:--":  "--r.Count__c",
	"__postfix:--": "r.Count__c--",
}

// TestIncrementParameterCustomFieldResultCompiles replays
// NATIVE internal/sema/testdata/conformance/parameter-custom-field-increment/org.tsv:2-20
// (anonymous Apex calling saved classes, API 50.0-68.0): a public with-sharing
// top-level class whose static method declares
//
//	Decimal changed = ++r.Count__c;
//
// and the other three operator forms on a custom Number(18,0) field of a
// custom-object parameter compiles at every API.
func TestIncrementParameterCustomFieldResultCompiles(t *testing.T) {
	rows := readNativeIntervalFixture(t, "testdata/conformance/parameter-custom-field-increment")
	if len(rows) != 19 {
		t.Fatalf("expected 19 native rows, got %d", len(rows))
	}
	for _, row := range rows {
		if row.Outcome != "compiled" {
			t.Fatalf("org.tsv:%d outcome %q", row.Line, row.Outcome)
		}
		for callee, operand := range parameterSObjectIncrementOperands {
			t.Run(row.API+"/"+callee, func(t *testing.T) {
				index := parameterSObjectIncrementIndex(t, row.API, map[string]string{
					"LedgerWriter": "public with sharing class LedgerWriter {\n public static Ledger__c apply(Ledger__c r, String mode) {\n  if (mode == 'x') { Decimal changed = " + operand + "; }\n  return r;\n }\n}\n",
				})
				requireNoIncrementErrors(t, Analyze(index))
			})
		}
	}
}

// NATIVE internal/sema/testdata/conformance/increment-parameter-neighbours/org.tsv
// (saved class deploy, API 50.0-68.0): the sharing, access, nesting, signature
// and numeric type around a parameter increment do not change its verdict.
func TestIncrementParameterNeighboursNativeConformance(t *testing.T) {
	const dir = "testdata/conformance/increment-parameter-neighbours"
	raw, err := os.ReadFile(filepath.Join(dir, "cases.json"))
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct{ ID, Source string }
	if err := json.Unmarshal(raw, &cases); err != nil {
		t.Fatal(err)
	}
	sources := map[string]string{}
	for _, c := range cases {
		sources[c.ID] = c.Source
	}
	f, err := os.Open(filepath.Join(dir, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	reader := csv.NewReader(f)
	reader.Comma = '\t'
	reader.LazyQuotes = true
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	accepted, rejected := map[string]map[string]string{}, map[string]map[string]string{}
	messages := map[string]map[string]string{}
	for _, row := range rows[1:] {
		id, api := row[0], row[1]
		if accepted[api] == nil {
			accepted[api], rejected[api], messages[api] = map[string]string{}, map[string]string{}, map[string]string{}
		}
		if row[3] == "true" {
			accepted[api][id] = sources[id]
		} else {
			rejected[api][id] = sources[id]
			messages[api][id] = strings.TrimPrefix(row[4], id+": ")
		}
	}
	for api := range accepted {
		t.Run(api, func(t *testing.T) {
			requireNoIncrementErrors(t, Analyze(parameterSObjectIncrementIndex(t, api, accepted[api])))
			got := map[string]string{}
			for _, d := range Analyze(parameterSObjectIncrementIndex(t, api, rejected[api])).Diagnostics {
				if id := strings.TrimSuffix(filepath.Base(d.File), ".cls"); got[id] == "" {
					got[id] = d.Message
				}
			}
			for id, message := range messages[api] {
				if got[id] != message {
					t.Errorf("%s: native rejects with %q; Glade reports %q", id, message, got[id])
				}
			}
		})
	}
}
