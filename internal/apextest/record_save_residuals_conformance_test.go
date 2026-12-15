package apextest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/vm"
)

// TestRecordSaveResidualsNativeConformance replays the record_save_residuals
// capture (PersonAccounts scratch org) through the named-test route at Apex
// each captured API:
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
	apis := stageCapturedVersionedClasses(t, root, "CedarSave", rows)
	classes := make([]string, 0, len(apis))
	for _, api := range apis {
		classes = append(classes, "CedarSave"+strings.TrimSuffix(api, ".0")+"Test")
	}
	index := loadTestIndex(t, root)
	run := Run(index, Options{SelectedClasses: classes, NoDiskCache: true, Parallelism: 1})
	const marker = "Expected: SENTINEL, Actual: "
	seen := 0
	for _, suite := range run.Suites {
		for _, c := range suite.Cases {
			api := strings.TrimSuffix(strings.TrimPrefix(c.ClassName, "CedarSave"), "Test") + ".0"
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
	if want := 6 * len(apis); seen != want {
		t.Fatalf("ran %d probe cases, want %d: %+v", seen, want, run.Summary())
	}
	loaded, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	org := orgFromIndex(index)
	if err := applyConfiguredTestPermissions(&org, loaded); err != nil {
		t.Fatal(err)
	}
	runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
	triggers, problems := compileProjectTriggers(index)
	if len(problems) > 0 {
		t.Fatal(problems)
	}
	for _, trigger := range triggers {
		if err := runner.base.RegisterTrigger(trigger); err != nil {
			t.Fatal(err)
		}
	}
	body, err := os.ReadFile(filepath.Join(fixture, "anonymous.apex"))
	if err != nil {
		t.Fatal(err)
	}
	for _, api := range apis {
		t.Run(api+"/anonymous", func(t *testing.T) {
			want, ok := native[api+"/anonymous/anonymous"]
			if !ok {
				t.Fatal("missing anonymous native row")
			}
			program, err := vm.CompileAnonymousWithOptions(string(body), vm.CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			_, err = runner.execute(program)
			if err == nil {
				t.Fatal("missing sentinel assertion")
			}
			_, got, found := strings.Cut(err.Error(), marker)
			if !found || got != want {
				t.Fatalf("got %s; want %s", err, want)
			}
		})
	}
}

func TestTaskDefaultQueryFieldAccessNativeConformance(t *testing.T) {
	const fixture = "testdata/conformance/record_save_residuals"
	rows := readNativeTSV(t, filepath.Join(fixture, "ungranted-task-query.tsv"))
	apis := nativeAPIs50Through68()
	if len(rows) != len(apis) {
		t.Fatalf("got %d native rows, want %d", len(rows), len(apis))
	}
	for i, api := range apis {
		t.Run(api, func(t *testing.T) {
			row := rows[i]
			if row["api"] != api || row["route"] != "istest" || row["case"] != "flow" ||
				row["exception"] == "" || row["message"] == "" {
				t.Fatalf("invalid native Task flow row for API %s: %v", api, row)
			}
			root := t.TempDir()
			if err := os.CopyFS(root, os.DirFS(filepath.Join(fixture, "project"))); err != nil {
				t.Fatal(err)
			}
			// The fresh PersonAccounts orgs had the fixture deployed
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
			probe := filepath.Join(classes, "CedarSave67.cls")
			source, err := os.ReadFile(probe)
			if err != nil {
				t.Fatal(err)
			}
			writeFile(t, probe, strings.ReplaceAll(string(source), "api=67.0", "api="+api))
			run := Run(loadTestIndex(t, root), Options{SelectedClasses: []string{"CedarSave67Test"}, SelectedMethod: "flow", NoDiskCache: true, Parallelism: 1})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
				t.Fatalf("expected one Task test, got %+v", run.Summary())
			}
			result := run.Suites[0].Cases[0]
			if result.Problem == nil || result.Problem.Type != row["exception"] || result.Problem.Message != row["message"] {
				t.Fatalf("status %s, problem %+v, want %s: %s", result.Status, result.Problem, row["exception"], row["message"])
			}
		})
	}
}
