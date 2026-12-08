package apextest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestRecordSaveResidualsNativeConformance replays the record_save_residuals
// capture (PersonAccounts scratch org) through the named-test route at Apex
// API 62.0 and 67.0:
//   - owner: validation rules on Task and a custom object see OwnerId on
//     insert and update, and see CreatedById, CreatedDate and LastModifiedById
//     blank on insert only;
//   - objecttype: $ObjectType.<object>.Fields.<field> in a validation formula
//     is not null and not blank;
//   - bind: a SOQL bind of a string literal or a parenthesized expression;
//   - person: a person account's contact is created without Contact
//     validation rules, Contact triggers or the Contact.AccountId lookup
//     filter, while a business contact on a person account is rejected;
//   - flow: a Task inserted with WhatId = an Account reads back that
//     AccountId; a Task after-save flow decides on $Record.Account.Id, writes
//     it to a lookup, and creates a record from $Record.Account.Name and
//     $Record.RecordType.DeveloperName;
//   - page: Page.<name> for a page that binds an Activity lookup on Event and
//     Task rows.
//
// Each probe ends with assertEquals('SENTINEL', observed), so the failure
// message carries the observed text that org.tsv records.
func TestRecordSaveResidualsNativeConformance(t *testing.T) {
	const fixture = "testdata/conformance/record_save_residuals"
	rows, err := os.ReadFile(filepath.Join(fixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	native := map[string]string{}
	for _, line := range strings.Split(strings.TrimSpace(string(rows)), "\n")[1:] {
		fields := strings.Split(line, "\t")
		if len(fields) != 4 {
			t.Fatalf("malformed row %q", line)
		}
		native[fields[0]+"/"+fields[1]+"/"+fields[2]] = fields[3]
	}
	root := t.TempDir()
	if err := os.CopyFS(root, os.DirFS(filepath.Join(fixture, "project"))); err != nil {
		t.Fatal(err)
	}
	index := loadTestIndex(t, root)
	run := Run(index, Options{SelectedClasses: []string{"CedarSave62Test", "CedarSave67Test"}, NoDiskCache: true, Parallelism: 1})
	const marker = "Expected: SENTINEL, Actual: "
	seen := 0
	for _, suite := range run.Suites {
		for _, c := range suite.Cases {
			api := "67.0"
			if strings.Contains(c.ClassName, "62") {
				api = "62.0"
			}
			key := api + "/istest/" + c.MethodName
			want, ok := native[key]
			if !ok {
				t.Fatalf("no native row for %s", key)
			}
			seen++
			if c.Problem == nil || !strings.Contains(c.Problem.Message, marker) {
				t.Errorf("%s: want the sentinel assertion, got %+v", key, c.Problem)
				continue
			}
			got := strings.TrimRight(c.Problem.Message[strings.Index(c.Problem.Message, marker)+len(marker):], " \n")
			if got != want {
				t.Errorf("%s:\n got  %s\n want %s", key, got, want)
			}
		}
	}
	if seen != 12 {
		t.Fatalf("ran %d probe cases, want 12: %+v", seen, run.Summary())
	}
}

func TestTaskDefaultQueryFieldAccessNativeConformance(t *testing.T) {
	const fixture = "testdata/conformance/record_save_residuals/project"
	const missingColumn = "No such column 'Cedar_Account__c' on entity 'Task'. If you are attempting to use a custom field, be sure to append the '__c' after the custom field name. Please reference your WSDL or the describe call for the appropriate names."
	for _, api := range []string{"67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			if err := os.CopyFS(root, os.DirFS(fixture)); err != nil {
				t.Fatal(err)
			}
			// The grid's fresh PersonAccounts org had the fixture deployed
			// without its permission-set assignment.
			if err := os.Remove(filepath.Join(root, "glade.yml")); err != nil {
				t.Fatal(err)
			}
			writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"edition":"Developer","features":["PersonAccounts"],"settings":{"lightningExperienceSettings":{"enableS1DesktopEnabled":true}}}`)
			classes := filepath.Join(root, "force-app/main/default/classes")
			files, err := os.ReadDir(classes)
			if err != nil {
				t.Fatal(err)
			}
			for _, entry := range files {
				if strings.HasSuffix(entry.Name(), ".cls-meta.xml") {
					writeFile(t, filepath.Join(classes, entry.Name()), "<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")
				}
			}
			run := Run(loadTestIndex(t, root), Options{SelectedClasses: []string{"CedarSave67Test"}, SelectedMethod: "flow", NoDiskCache: true, Parallelism: 1})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
				t.Fatalf("expected one Task test, got %+v", run.Summary())
			}
			result := run.Suites[0].Cases[0]
			if result.Problem == nil || result.Problem.Type != "System.QueryException" || result.Problem.Message != missingColumn {
				t.Fatalf("status %s, problem %+v", result.Status, result.Problem)
			}
		})
	}
}
