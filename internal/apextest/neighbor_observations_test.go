package apextest

import (
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
	"github.com/glade-sh/glade/internal/vm"
)

func neighborSource(t *testing.T, dir, name string) string {
	t.Helper()
	body, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	return string(body)
}

type neighborObservation struct{ name, route, api, want string }

func TestNeighborNativeObservations(t *testing.T) {
	families := []struct {
		dir, probe string
		count      int
	}{
		{"g2p_set_iteration", "", 48},
		{"g2p_email_insert", "", 9},
		{"g2p_implicit_callbacks", "", 70},
		{"g2p_publish_account", "", 106},
		{"g2p_task_child_describe", "", 58},
		{"g2p_any_lookup", "", 24},
		{"g2p_sosl_contact_test", "", 10},
		{"g2p_matcher_midpoint", "", 48},
		{"sosl_fidelity/r3g5-31", "search", 18},
		{"system_hash/r3g5-35", "dispatch", 1},
		{"system_hash/r3g5-37", "globalAndNull", 2},
		{"../../../vm/testdata/conformance/matcher_utf16_replacement/r3g5", "alternate", 38},
	}
	for _, family := range families {
		dir := filepath.Join("testdata/conformance", family.dir)
		path := filepath.Join(dir, "org.tsv")
		reader := csv.NewReader(strings.NewReader(neighborSource(t, dir, "org.tsv")))
		reader.Comma = '\t'
		rows, err := reader.ReadAll()
		if err != nil || len(rows) < 2 {
			t.Fatalf("read %s: %v", path, err)
		}
		count := 0
		for i, cols := range rows[1:] {
			row := neighborObservation{cols[0], cols[1], cols[2], cols[3]}
			if family.probe != "" {
				if !strings.Contains(cols[0], "_"+family.probe+"_") || cols[2] == "anonymous" ||
					(cols[2] == "saved class" && (family.probe == "dispatch" || family.probe == "globalAndNull")) {
					continue
				}
				row = neighborObservation{family.probe, cols[2], cols[1], cols[5]}
			}
			// The legacy saved-test suites already replay these shapes.
			switch family.dir + "/" + row.name + "/" + row.route {
			case "g2p_task_child_describe/direct/istest", "g2p_any_lookup/uppercase/istest", "g2p_sosl_contact_test/fixed/istest":
				continue
			}
			count++
			t.Run(filepath.Base(dir)+"/"+row.name+"/"+row.route+"/"+row.api, func(t *testing.T) {
				t.Logf("NATIVE %s %s:%d %s %s", row.name, path, i+2, row.route, row.api)
				replayNeighborObservation(t, dir, row)
			})
		}
		if count != family.count {
			t.Fatalf("%s replayed %d rows, want %d", path, count, family.count)
		}
	}
}

func replayNeighborObservation(t *testing.T, dir string, row neighborObservation) {
	t.Helper()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, row.api))
	class := func(name, source, api string) {
		path := filepath.Join(root, "force-app/main/default/classes", name+".cls")
		writeFile(t, path, source)
		writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion></ApexClass>")
	}
	read := func(file string) string { return neighborSource(t, dir, file) }
	addClass := func(name, api string) { class(name, read(name+".cls"), api) }
	trigger := func(name string) {
		path := filepath.Join(root, "force-app/main/default/triggers", name+".trigger")
		writeFile(t, path, read(name+".trigger"))
		writeFile(t, path+"-meta.xml", "<ApexTrigger><apiVersion>"+row.api+"</apiVersion><status>Active</status></ApexTrigger>")
	}
	var anon, seed, testName, method string
	switch filepath.Base(dir) {
	case "g2p_set_iteration":
		switch row.name {
		case "set-helper":
			addClass("ElmSet", row.api)
			anon = strings.ReplaceAll(read("set-helper.apex"), "ElmSetVERSION", "ElmSet")
		case "set-trigger":
			trigger("ElmSetTrigger")
			anon = read("set-trigger.apex")
		default:
			testName, method = "ElmSetTest", row.name
			methods := strings.TrimSuffix(strings.TrimSpace(strings.TrimPrefix(read("ElmSet.cls"), "public class ElmSet {")), "}")
			class(testName, strings.Replace(read(testName+".cls"), "SET_METHODS", methods, 1), row.api)
		}
	case "g2p_email_insert":
		addClass("ElmEmail", "68.0")
		switch row.name {
		case "namedInsert":
			anon = read("email-helper.apex")
		default:
			testName, method = "ElmEmailTest", row.name
			extra := ""
			if row.api == "68.0" {
				extra = read("ElmEmailAt68.apex")
			}
			class(testName, strings.Replace(read(testName+".cls"), "AT_68", extra, 1), row.api)
			if row.name == "triggerDml" {
				trigger("ElmMailTrigger")
			}
		}
	case "g2p_implicit_callbacks":
		testName, method = "ElmImplicitTest", row.name
		const jobsDir = "../vm/testdata/conformance/async_mixed_dml/implicit/r3g6-26"
		for _, name := range []string{testName, "ElmJobs"} {
			class(name, neighborSource(t, jobsDir, name+".cls"), row.api)
		}
		if row.name == "triggeredFuture" {
			trigger("ElmFutureTrigger")
		}
	default:
		switch row.name {
		case "search":
			seed = read("seed.apex")
		case "dispatch":
			addClass("G5ReedHash", row.api)
			addClass("G5ThornHash", row.api)
		case "globalAndNull":
			addClass("G5GlobalHash", row.api)
			addClass("G5NullHash", row.api)
		}
		body := read(row.name + ".apex")
		switch row.route {
		case "anonymous":
			anon = body + "\nSystem.debug('G6|'+observed);"
		case "saved class":
			class("ObservationHelper", "public class ObservationHelper { public static String run() {\n"+body+"\nreturn observed; } }", row.api)
			anon = "System.debug('G6|'+ObservationHelper.run());"
		case "istest":
			testName, method = "ObservationTest", "observe"
			class(testName, "@IsTest private class ObservationTest { @IsTest static void observe() {\n"+body+"\nSystem.assert(false,'G6|'+observed); } }", row.api)
		default:
			t.Fatal("unknown route", row.route)
		}
	}

	index := loadTestIndex(t, root)
	var got string
	if testName != "" {
		run := Run(index, Options{SelectedClasses: []string{testName}, SelectedMethod: method, LimitMode: vm.LimitModeStrict, NoDiskCache: true, Parallelism: 1})
		if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
			t.Fatalf("missing test result: %+v", run.Summary())
		}
		c := run.Suites[0].Cases[0]
		if c.Status != testreport.StatusFail || c.Problem == nil {
			t.Fatalf("expected reported exception, got %s", c.Status)
		}
		got = c.Problem.Type + ": " + c.Problem.Message
	} else {
		org := orgFromIndex(index)
		org.APIVersion = row.api
		runtime, err := CompileProjectRuntimeForRequestWithSourceDigests(index, nil)
		if err != nil {
			t.Fatal(err)
		}
		runner := newConformanceRunner(t, index, conformanceRunnerOptions{RequestRuntime: &runtime, Org: &org})
		machine := runner.newMachine()
		if seed != "" {
			if _, err := runSOSLAnonymous(t, machine, index, row.api, seed); err != nil {
				t.Fatal(err)
			}
			next := runner.newMachine()
			next.SetOrg(machine.Org)
			machine = next
		}
		result, err := runSOSLAnonymous(t, machine, index, row.api, anon)
		if err != nil {
			var issue *vm.RuntimeError
			if !errors.As(err, &issue) {
				t.Fatal(err)
			}
			got = issue.Type + ": " + issue.ExceptionMessage()
		} else if len(result.Debug) == 1 {
			got = result.Debug[0]
		} else {
			t.Fatalf("missing observation: %v", result.Debug)
		}
	}
	got = strings.TrimPrefix(got, "System.AssertException: Assertion Failed: G6|")
	got = strings.TrimPrefix(got, "G6|")
	want := row.want
	if filepath.Base(dir) == "g2p_implicit_callbacks" {
		want = "ElmJobs.CallbackException: G6|" + strings.TrimPrefix(want, "CallbackException: ")
	}
	if got == want {
		return
	}
	if json.Valid([]byte(want)) && json.Valid([]byte(got)) {
		var a, b any
		if json.Unmarshal([]byte(want), &a) == nil && json.Unmarshal([]byte(got), &b) == nil && reflect.DeepEqual(a, b) {
			return
		}
	}
	t.Fatalf("native %q; Glade %q", want, got)
}
