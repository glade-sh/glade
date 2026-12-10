package apextest

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apexlog"
	"github.com/glade-sh/glade/internal/storage"
)

// Compare the actual USER_DEBUG payload, including pipe escaping, both
// reference vectors, key membership and the total inventory. InstanceName is
// an org input: supply the same Organization row to the named Apex method.
func TestWhatIDVersionedDeveloperDebugLog(t *testing.T) {
	var binding struct {
		Class        string
		Dependencies []string
		InstanceName string
	}
	input := readTestFile(t, filepath.Join(whatIDTiebreakFixture, "saved-replay-input.json"))
	if err := json.Unmarshal([]byte(input), &binding); err != nil {
		t.Fatal(err)
	}
	if binding.Class == "" || len(binding.Dependencies) != 2 || binding.InstanceName == "" {
		t.Fatal("incomplete archived replay input")
	}
	rows, err := os.ReadFile(filepath.Join(whatIDTiebreakFixture, "saved-debug-outcomes.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	source, err := os.ReadFile(filepath.Join(whatIDTiebreakFixture, "project", "anon.apex"))
	if err != nil {
		t.Fatal(err)
	}
	classes := map[string]string{
		binding.Class: "@IsTest private class " + binding.Class + " {\n    @IsTest static void probe() {\n" + string(source) + "\n    }\n}\n",
	}
	for _, name := range binding.Dependencies {
		classes[name] = readTestFile(t, filepath.Join(whatIDTiebreakFixture, "project", "classes", name+".cls"))
	}
	lines := strings.Split(strings.TrimSpace(string(rows)), "\n")
	if len(lines) != 20 || lines[0] != "api\toutcome" {
		t.Fatalf("got %d version rows", len(lines)-1)
	}
	for i, line := range lines[1:] {
		api, want, ok := strings.Cut(line, "\t")
		if !ok || api != fmt.Sprintf("%d.0", 50+i) {
			t.Fatalf("missing capture for API %d", 50+i)
		}
		t.Run(api, func(t *testing.T) {
			var native []struct {
				Method    string
				Status    string
				Exception *string `json:"exception_type"`
				Message   *string
				Debug     []string
			}
			if err := json.Unmarshal([]byte(want), &native); err != nil {
				t.Fatal(err)
			}
			if len(native) != 1 || native[0].Method != "probe" || native[0].Status != "pass" ||
				native[0].Exception != nil || native[0].Message != nil {
				t.Fatal("expected one passing native probe")
			}
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"`+api+`"}`)
			writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"edition":"Developer","orgName":"Version Oracle"}`)
			for name, body := range classes {
				path := filepath.Join(root, "force-app/main/default/classes", name+".cls")
				writeFile(t, path, body)
				writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")
			}
			index := loadTestIndex(t, root)
			org := capturedFixtureOrg(t, index, api)
			storage.EnsureMutableObjectRecords(&org, "Organization")
			state := org.Objects["Organization"]
			if len(state.Records) != 1 {
				t.Fatal("expected one Organization")
			}
			for id, rec := range state.Records {
				rec = rec.Clone()
				rec.Fields["InstanceName"] = storage.StringValue(binding.InstanceName)
				state.PutRecord(id, rec)
			}
			org.Objects["Organization"] = state
			runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
			cases := Discover(index, Options{SelectedClasses: []string{binding.Class}, SelectedMethod: "probe"})
			if len(cases) != 1 {
				t.Fatal("expected one saved test method")
			}
			methods, methodErrors := compileTestMethodsForIndex(&index, cases)
			programs, programErrors := compileTestInvokePrograms(cases)
			key := testCaseKey(cases[0])
			if methodErrors[key] != nil || programErrors[key] != nil || methods[key].APIVersion != api {
				t.Fatalf("source API %s: %v %v", methods[key].APIVersion, methodErrors[key], programErrors[key])
			}
			machine := runner.newMachine()
			machine.EnableTestContext()
			machine.SetTraceEnabled(true)
			if err := machine.RegisterMethod(methods[key]); err != nil {
				t.Fatal(err)
			}
			result, err := machine.ExecuteTestInClass(programs[key], cases[0].ClassName)
			if err != nil {
				t.Fatal(err)
			}
			log := apexlog.Format(&result, nil, apexlog.Options{APIVersion: api})
			var messages []string
			for _, line := range strings.Split(log, "\n") {
				if strings.Contains(line, "|USER_DEBUG|") {
					_, message, found := strings.Cut(line, "|DEBUG|")
					if !found {
						t.Fatal("unexpected USER_DEBUG level")
					}
					messages = append(messages, message)
				}
			}
			if !slices.Equal(messages, native[0].Debug) {
				t.Errorf("native %s\nGlade %v", want, messages)
			}
		})
	}
}

// Two independent orgs returned the same serialized message except for their
// Organization.InstanceName. Compare the unconfigured project to both.
func TestWhatIDVersionedDebugAcrossInstances(t *testing.T) {
	const class = "ActivityTargetTest"
	source := readTestFile(t, filepath.Join(whatIDTiebreakFixture, "project", "anon.apex"))
	classes := map[string]string{class: "@IsTest private class ActivityTargetTest { @IsTest static void probe() {" + source + "} }"}
	lines := func(file string) []string {
		return strings.Split(strings.TrimSpace(readTestFile(t, filepath.Join(whatIDTiebreakFixture, file))), "\n")[1:]
	}
	archive, repeat := lines("saved-debug-outcomes.tsv"), lines("second-saved-observation.tsv")
	if len(archive) != 19 || len(repeat) != 19 {
		t.Fatal("incomplete native capture")
	}
	for i := 0; i < 19; i++ {
		api := fmt.Sprintf("%d.0", 50+i)
		t.Run(api, func(t *testing.T) {
			a, outcome, ok := strings.Cut(archive[i], "\t")
			b, second, ok2 := strings.Cut(repeat[i], "\t")
			var native []struct {
				Method, Status string
				Debug          []string
			}
			if !ok || !ok2 || a != api || b != api || json.Unmarshal([]byte(outcome), &native) != nil || len(native) != 1 || native[0].Method != "probe" || native[0].Status != "pass" || len(native[0].Debug) != 1 {
				t.Fatal("invalid native row")
			}
			got, problem := runTier2SavedProbe(t, api, classes, class, "probe")
			if len(got) != 1 || problem != nil {
				t.Fatalf("expected one passing observation, got %d lines, problem %v", len(got), problem)
			}
			withoutInstance := func(line string) (string, string) {
				raw, ok := strings.CutPrefix(line, "CAPTURE&#124;")
				var env struct{ Instance string }
				if !ok || json.Unmarshal([]byte(raw), &env) != nil || env.Instance == "" {
					t.Fatal("missing instance in observation")
				}
				value, _ := json.Marshal(env.Instance)
				field := `"instance":` + string(value)
				if strings.Count(raw, field) != 1 {
					t.Fatal("expected one instance member")
				}
				return strings.Replace(raw, field, `"instance":null`, 1), env.Instance
			}
			first, firstHost := withoutInstance(native[0].Debug[0])
			other, otherHost := withoutInstance(second)
			local, _ := withoutInstance(strings.ReplaceAll(got[0], "|", "&#124;"))
			if firstHost == otherHost || first != other || local != first {
				t.Fatal("WhatId observation differs outside the instance name or captures share a host")
			}
		})
	}
}
