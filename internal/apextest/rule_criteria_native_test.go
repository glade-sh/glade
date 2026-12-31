package apextest

import (
	"path/filepath"
	"strings"
	"testing"
)

// The criteria of workflow and of assignment rules ignore letter case and take
// a list of values; the formulas of workflow and of validation rules respect
// letter case.
//
// NATIVE save-ends rule_criteria/org.tsv istest 50.0,62.0
func TestRuleCriteriaMatchNative(t *testing.T) {
	root := filepath.Join("testdata", "conformance", "rule_criteria")
	native := map[string]map[string]string{}
	for _, row := range readNativeTSV(t, filepath.Join(root, "org.tsv")) {
		if native[row["api"]] == nil {
			native[row["api"]] = map[string]string{}
		}
		native[row["api"]][row["id"]] = row["outcome"]
	}
	for api, rows := range native {
		t.Run(api, func(t *testing.T) {
			project := t.TempDir()
			writeFile(t, filepath.Join(project, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"`+api+`"}`)
			copyTreeWith(t, filepath.Join(root, "project", "force-app"), filepath.Join(project, "force-app"), "__API__", api)
			result := Run(loadTestIndex(t, project), Options{NoDiskCache: true, Parallelism: 1})
			compared := 0
			for _, suite := range result.Suites {
				for _, test := range suite.Cases {
					want, ok := rows[test.ClassName+"."+test.MethodName]
					if !ok {
						continue
					}
					compared++
					got := ""
					if test.Problem != nil {
						got = test.Problem.Message
					}
					if !strings.HasSuffix(got, want) {
						t.Errorf("%s.%s\n got %s\nwant %s", test.ClassName, test.MethodName, got, want)
					}
				}
			}
			if compared != len(rows) {
				t.Errorf("compared %d of %d rows", compared, len(rows))
			}
		})
	}
}

// Every operator of workflow criteria on every type of field, on names and on
// the running user.
//
// NATIVE save-ends rule_criteria/fields.tsv istest 62.0
func TestRuleCriteriaByFieldMatchNative(t *testing.T) {
	root := filepath.Join("testdata", "conformance", "rule_criteria")
	rows := map[string]string{}
	for _, row := range readNativeTSV(t, filepath.Join(root, "fields.tsv")) {
		rows[row["id"]] = row["outcome"]
	}
	compared := 0
	for _, portion := range []string{"portion1", "portion2", "portion3"} {
		t.Run(portion, func(t *testing.T) {
			project := t.TempDir()
			writeFile(t, filepath.Join(project, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"62.0"}`)
			for _, part := range []string{"base", portion} {
				copyTreeWith(t, filepath.Join(root, "fields", part), filepath.Join(project, "force-app"), "@NAME@", "System User")
			}
			workflow := readTestFile(t, filepath.Join(root, "fields", portion, "main", "default", "workflows", "ScCrit__c.workflow-meta.xml"))
			result := Run(loadTestIndex(t, project), Options{NoDiskCache: true, Parallelism: 1})
			for _, suite := range result.Suites {
				for _, test := range suite.Cases {
					if !strings.Contains(workflow, "<fullName>W_"+test.MethodName+"</fullName>") {
						continue
					}
					compared++
					got := ""
					if test.Problem != nil {
						got = test.Problem.Message
					}
					if want := rows[test.ClassName+"."+test.MethodName]; want == "" || !strings.HasSuffix(got, want) {
						t.Errorf("%s\n got %s\nwant %s", test.MethodName, got, want)
					}
				}
			}
		})
	}
	if compared != len(rows) {
		t.Errorf("compared %d of %d rows", compared, len(rows))
	}
}

// The criteria of assignment rules on Case, on a field of its own and of a
// parent, and the filter of a duplicate rule on Contact. Each row has one
// active rule.
//
// NATIVE save-ends rule_criteria/rules.tsv istest 62.0 assign.*, contact.*
func TestAssignmentAndDuplicateRuleCriteriaMatchNative(t *testing.T) {
	root := filepath.Join("testdata", "conformance", "rule_criteria")
	rules := filepath.Join(root, "rules")
	compared := 0
	for _, row := range readNativeTSV(t, filepath.Join(root, "rules.tsv")) {
		kind, name, _ := strings.Cut(row["id"], ".")
		if kind != "assign" && kind != "contact" {
			continue // The unit test of internal/dml holds the sharing rows.
		}
		compared++
		t.Run(row["id"], func(t *testing.T) {
			project := t.TempDir()
			main := filepath.Join(project, "force-app", "main", "default")
			writeFile(t, filepath.Join(project, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"62.0"}`)
			class := "SrConTest"
			rule := readTestFile(t, filepath.Join(rules, kind, name+".xml"))
			if kind == "assign" {
				class = "SrAssignTest"
				writeFile(t, filepath.Join(main, "assignmentRules", "Case.assignmentRules-meta.xml"), rule)
				writeFile(t, filepath.Join(main, "objects", "Case", "fields", "SrPick__c.field-meta.xml"), readTestFile(t, filepath.Join(rules, kind, "SrPick__c.field-meta.xml")))
				writeFile(t, filepath.Join(main, "queues", "SeQEquals.queue-meta.xml"), readTestFile(t, filepath.Join(root, "project", "force-app", "main", "default", "queues", "SeQEquals.queue-meta.xml")))
			} else {
				writeFile(t, filepath.Join(main, "duplicateRules", "Contact.SrE.duplicateRule-meta.xml"), rule)
				writeFile(t, filepath.Join(main, "matchingRules", "Contact.matchingRule-meta.xml"), readTestFile(t, filepath.Join(rules, kind, "Contact.matchingRule-meta.xml")))
			}
			writeFile(t, filepath.Join(main, "classes", class+".cls"), strings.ReplaceAll(readTestFile(t, filepath.Join(rules, kind, class+".cls")), "__KIND__", row["asks"]))
			writeFile(t, filepath.Join(main, "classes", class+".cls-meta.xml"), `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>62.0</apiVersion><status>Active</status></ApexClass>`)
			result := Run(loadTestIndex(t, project), Options{NoDiskCache: true, Parallelism: 1})
			if len(result.Suites) != 1 || len(result.Suites[0].Cases) != 1 || result.Suites[0].Cases[0].Problem == nil {
				t.Fatalf("want one observation: %+v", result.Summary())
			}
			if got := result.Suites[0].Cases[0].Problem.Message; !strings.HasSuffix(got, row["outcome"]) {
				t.Errorf("\n got %s\nwant %s", got, row["outcome"])
			}
		})
	}
	if compared != 36 {
		t.Errorf("compared %d rows, want 36", compared)
	}
}

// The criteria of a Case assignment rule on the record type and on a date/time.
// Only the label of the record type counts; a day is its midnight in the zone of
// the user.
//
// NATIVE assign-more rule_criteria/rules.tsv istest 62.0 case.*
func TestAssignmentRuleOnRecordTypeAndTimeMatchesNative(t *testing.T) {
	root := filepath.Join("testdata", "conformance", "rule_criteria")
	rules := filepath.Join(root, "rules", "case")
	compared := 0
	for _, row := range readNativeTSV(t, filepath.Join(root, "rules.tsv")) {
		name, ok := strings.CutPrefix(row["id"], "case.")
		if !ok {
			continue
		}
		compared++
		t.Run(name, func(t *testing.T) {
			project := t.TempDir()
			main := filepath.Join(project, "force-app", "main", "default")
			writeFile(t, filepath.Join(project, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"62.0"}`)
			copyTree(t, filepath.Join(rules, "base"), main, "62.0")
			writeFile(t, filepath.Join(main, "assignmentRules", "Case.assignmentRules-meta.xml"), readTestFile(t, filepath.Join(rules, name+".xml")))
			writeFile(t, filepath.Join(main, "classes", "AcTest.cls"), readTestFile(t, filepath.Join(rules, "AcTest.cls")))
			writeFile(t, filepath.Join(main, "classes", "AcTest.cls-meta.xml"), `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>62.0</apiVersion><status>Active</status></ApexClass>`)
			result := Run(loadTestIndex(t, project), Options{SelectedClasses: []string{"AcTest"}, SelectedMethod: row["asks"], NoDiskCache: true, Parallelism: 1})
			if len(result.Suites) != 1 || len(result.Suites[0].Cases) != 1 || result.Suites[0].Cases[0].Problem == nil {
				t.Fatalf("want one observation: %+v", result.Summary())
			}
			if got := result.Suites[0].Cases[0].Problem.Message; !strings.HasSuffix(got, row["outcome"]) {
				t.Errorf("\n got %s\nwant %s", got, row["outcome"])
			}
		})
	}
	if compared != 16 {
		t.Errorf("compared %d rows, want 16", compared)
	}
}
