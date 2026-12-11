package apextest

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/testreport"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

func TestGateChildQueryNativeConformance(t *testing.T) {
	const fixture = "testdata/conformance/g2p_child_queries"
	const evidence = fixture + "/org.tsv"
	root := t.TempDir()
	if err := os.CopyFS(root, os.DirFS("testdata/conformance/r4g2_child_query/project")); err != nil {
		t.Fatal(err)
	}
	defaults := filepath.Join(root, "force-app/main/default")
	if err := os.CopyFS(defaults, os.DirFS(filepath.Join(fixture, "metadata"))); err != nil {
		t.Fatal(err)
	}
	classes := filepath.Join(defaults, "classes")
	meta, err := os.ReadFile(filepath.Join(classes, "QuillFixture.cls-meta.xml"))
	if err != nil {
		t.Fatal(err)
	}
	writeClass := func(prefix, version, api string) {
		t.Helper()
		source, err := os.ReadFile(filepath.Join(fixture, prefix+"VVersion.cls"))
		if err != nil {
			t.Fatal(err)
		}
		name := prefix + "V" + version
		writeFile(t, filepath.Join(classes, name+".cls"), strings.ReplaceAll(string(source), "VVersion", "V"+version))
		writeFile(t, filepath.Join(classes, name+".cls-meta.xml"), strings.ReplaceAll(string(meta), ">62.0<", ">"+api+"<"))
	}
	rows := readNativeTSV(t, evidence)
	if len(rows) != 193 {
		t.Fatalf("expected 193 native observations, got %d", len(rows))
	}
	for _, row := range rows {
		major := strings.TrimSuffix(row["api"], ".0")
		api := row["api"]
		if row["ledger_row"] == "593" {
			writeClass("G2P593Helper", major, api)
			api = "68.0"
		}
		writeClass("G2P"+row["ledger_row"]+"Query", major, api)
	}
	index := loadTestIndex(t, root)
	live := childQueryLiveObservations(t, index)
	run := Run(index, Options{Parallelism: 1, NoDiskCache: true})
	cases := map[string]testreport.Case{}
	for _, suite := range run.Suites {
		for _, result := range suite.Cases {
			cases[result.ClassName] = result
		}
	}
	for i, row := range rows {
		name := "G2P" + row["ledger_row"] + "QueryV" + strings.TrimSuffix(row["api"], ".0")
		citation := fmt.Sprintf("NATIVE %s internal/apextest/%s:%d %s %s", row["behavior"], evidence, i+2, row["route"], row["api"])
		t.Run(name+"/"+row["route"], func(t *testing.T) {
			if row["ledger_row"] == "585" {
				actorRows := live[row["route"]]
				have := map[string]string{"parents": actorRows["parents"], "children": actorRows["children"], "projection": actorRows[strings.TrimSuffix(row["api"], ".0")]}
				var want map[string]string
				if err := json.Unmarshal([]byte(row["observation"]), &want); err != nil {
					t.Fatal(err)
				}
				if !reflect.DeepEqual(have, want) {
					t.Fatalf("%s: native %v; Glade %v", citation, want, have)
				}
				return
			}
			result, found := cases[name]
			if !found || result.Problem == nil {
				t.Fatalf("%s: missing assertion for %s", citation, name)
			}
			_, got, present := strings.Cut(result.Problem.Message, "G2P|")
			if !present {
				t.Fatalf("%s: %s", citation, result.Problem.Message)
			}
			var want, have map[string]any
			if err := json.Unmarshal([]byte(row["observation"]), &want); err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal([]byte(got), &have); err != nil {
				t.Fatalf("%s: %v", citation, err)
			}
			if !reflect.DeepEqual(want, have) {
				t.Fatalf("%s: native %v; Glade %v", citation, want, have)
			}
		})
	}
}

func childQueryLiveObservations(t *testing.T, index typesys.Index) map[string]map[string]string {
	t.Helper()
	org := orgFromIndex(index)
	assignCapturedPermissionSets(t, &org, "QuillRead")
	runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
	machine := runner.newMachine()
	machine.SetOrg(&org)
	triggers, errs := compileProjectTriggers(index)
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	for _, trigger := range triggers {
		if err := machine.RegisterTrigger(trigger); err != nil {
			t.Fatal(err)
		}
	}
	execute := func(source string) vm.Result {
		t.Helper()
		program, err := vm.CompileAnonymousWithOptions(source, vm.CompileOptions{APIVersion: "68.0"})
		if err != nil {
			t.Fatal(err)
		}
		result, err := machine.Execute(program)
		if err != nil {
			t.Fatal(err)
		}
		return result
	}
	execute("QuillFixture.createReader();")
	execute("User actor=QuillFixture.reader(); actor.ProfileId=[SELECT Id FROM Profile WHERE Name='Standard User'].Id; update actor;")
	execute("QuillFixture.seed(QuillFixture.reader().Id);")
	actors := map[string]storage.Record{"saved-trigger-admin": org.Objects["User"].Records[storage.DefaultUserID]}
	for _, u := range org.Objects["User"].Records {
		if u.Fields["LastName"].String == "Quill Reader" {
			actors["saved-trigger-reader"] = u
		}
	}
	if len(actors) != 2 {
		t.Fatal("missing restricted fixture user")
	}
	captures := map[string]map[string]string{}
	for name, actor := range actors {
		machine.SetCurrentUser(actor)
		result := execute("try {insert new QuillParent__c(Name='G2P585');} catch(DmlException e) {System.debug(e.getDmlMessage(0));}")
		for _, line := range result.Debug {
			if _, payload, ok := strings.Cut(line, "G2P|"); ok {
				var m map[string]string
				if err := json.Unmarshal([]byte(payload), &m); err != nil {
					t.Fatal(err)
				}
				captures[name] = m
			}
		}
		if len(captures[name]) != 21 {
			t.Fatalf("missing trigger observation for %s: %v", name, result.Debug)
		}
	}
	return captures
}
