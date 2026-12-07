package apextest

import (
	"bufio"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/vm"
)

// TestTriggerAssertWrapConformance replays native rows for assertions (and,
// as controls, thrown exceptions and addError) raised inside Account triggers
// fired by DML. Native treats an AssertException like any trigger exception:
// the DML raises DmlException CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY whose text is
// "<Trigger>: execution of <Event>\n\ncaused by: <cause>\n\n<frames>".
// Source and transport use matching APIs 50.0 through 68.0. The source-67
// fixture also exercises the original mixed-version anonymous replay at API 62.
// The captured script ran every cell as one block, so its stack texts end with
// the cell's own AnonymousBlock line; the line number is the script's, not the row's.
var anonymousBlockFrames = regexp.MustCompile(`(\nAnonymousBlock: line \d+, column 1)+`)

func TestTriggerAssertWrapConformance(t *testing.T) {
	dir := filepath.Join("testdata", "trigger_assert_wrap")
	file, err := os.Open(filepath.Join(dir, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	byAPI := map[string]map[string]string{}
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 1<<20), 1<<20)
	for scanner.Scan() {
		fields := strings.SplitN(scanner.Text(), "\t", 5)
		if scanner.Text() == "api\tcontext\trow\tstatus\tvalue" {
			continue
		}
		if len(fields) != 5 || fields[3] != "observed" {
			t.Fatalf("invalid observation: %s", scanner.Text())
		}
		var payload struct {
			Value string `json:"value"`
		}
		if err := json.Unmarshal([]byte(fields[4]), &payload); err != nil {
			t.Fatalf("row %s/%s: %v", fields[0], fields[2], err)
		}
		api, key := fields[0], fields[1]+"/"+fields[2]
		if byAPI[api] == nil {
			byAPI[api] = map[string]string{}
		}
		if _, exists := byAPI[api][key]; exists {
			t.Fatalf("duplicate row %s/%s", api, key)
		}
		byAPI[api][key] = payload.Value
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
	reference := byAPI["67.0"]
	if len(reference) != 197 {
		t.Fatalf("API 67.0 has %d cases, want 197", len(reference))
	}
	for version := 50; version <= 68; version++ {
		api := fmt.Sprintf("%d.0", version)
		t.Run(api, func(t *testing.T) {
			rows := byAPI[api]
			if len(rows) != len(reference) {
				t.Fatalf("captured %d cases, want %d", len(rows), len(reference))
			}
			for key, referenceValue := range reference {
				value, ok := rows[key]
				if !ok {
					t.Fatalf("missing case %s", key)
				}
				if api == "62.0" && value != referenceValue {
					t.Fatalf("captured rows for %s differ between 62.0 and 67.0", key)
				}
			}
			replayTriggerAssertWrap(t, dir, api, rows)
		})
	}
}

func replayTriggerAssertWrap(t *testing.T, dir, sourceAPI string, rows map[string]string) {
	t.Helper()
	index := loadTestIndex(t, triggerAssertWrapProject(t, dir, sourceAPI))
	if index.HasErrors() {
		t.Fatalf("synthetic project index: %v", index.Diagnostics)
	}
	if analysis := sema.Analyze(index); analysis.HasErrors() {
		t.Fatalf("diagnostics: %v", analysis.Diagnostics)
	}
	callerAPIs := []string{sourceAPI}
	if sourceAPI == "67.0" {
		callerAPIs = append(callerAPIs, "62.0")
	}
	runners := map[string]*conformanceRunner{}
	for _, api := range callerAPIs {
		org := capturedFixtureOrg(t, index, api)
		runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
		triggers, triggerErrors := compileProjectTriggers(index)
		if len(triggerErrors) > 0 {
			t.Fatal(triggerErrors)
		}
		for _, trigger := range triggers {
			if err := runner.base.RegisterTrigger(trigger); err != nil {
				t.Fatal(err)
			}
		}
		runners[api] = runner
	}
	run := Run(index, Options{SelectedClasses: []string{"TWTests"}, NoDiskCache: true})
	got := map[string]string{}
	gotStack := map[string][]string{}
	for _, suite := range run.Suites {
		for _, testCase := range suite.Cases {
			if testCase.Problem == nil {
				t.Fatalf("%s passed; every cell reports through a failing test", testCase.MethodName)
			}
			message := testCase.Problem.Message
			if strings.HasPrefix(testCase.MethodName, "unc") {
				for _, frame := range testCase.Problem.Stack {
					gotStack[testCase.MethodName] = append(gotStack[testCase.MethodName], fmt.Sprintf("Class.%s: line %d, column 1", frame.Symbol, frame.Line))
				}
				got[testCase.MethodName] = testCase.Problem.Type + ": " + message
				continue
			}
			const marker = "Actual: "
			i := strings.Index(message, marker)
			if i < 0 {
				// The cell's own insert failed outside its catch.
				got[testCase.MethodName] = "UNCAUGHT " + testCase.Problem.Type + ": " + message
				continue
			}
			got[testCase.MethodName] = message[i+len(marker):]
		}
	}
	cells := triggerWrapAnonymousCells(t, runners[sourceAPI], dir, sourceAPI)
	checked := 0
	for key, want := range rows {
		context, name, _ := strings.Cut(key, "/")
		switch {
		case context == "isTest" && strings.HasPrefix(name, "unc"):
			// trigger_assert_wrap/org.tsv unc_b_api_eq (62.0 and 67.0) includes
			// the qualified System.DmlException type in the named test report.
			message, nativeStack, _ := strings.Cut(want, "|Class.TWTests.")
			nativeFrames := []string{"Class.TWTests." + nativeStack}
			if frames := gotStack[name]; len(frames) != len(nativeFrames) || (len(frames) > 0 && frames[0] != nativeFrames[0]) {
				t.Errorf("test %s stack\n got: %q\nwant: %q", name, frames, nativeFrames)
			}
			actual, ok := got[name]
			if !ok {
				t.Errorf("test %s did not run", name)
			} else if actual != message {
				t.Errorf("test %s\n got: %q\nwant: %q", name, actual, message)
			}
			checked++
		case context == "isTest":
			actual, ok := got[name]
			if !ok {
				t.Errorf("test %s did not run", name)
			} else if actual != want {
				t.Errorf("test %s\n got: %q\nwant: %q", name, actual, want)
			}
			checked++
		case strings.HasPrefix(name, "anon_"):
			if actual, ok := cells[name]; !ok || actual != want {
				t.Errorf("anonymous block %s at %s\n got: %q\nwant: %q", name, sourceAPI, actual, want)
			}
			checked++
			// Preserve the single-line replays with source-67 helpers and
			// anonymous callers at API 62.0 and 67.0.
			if sourceAPI == "67.0" {
				checkTriggerWrapSingleCell(t, runners, name, want)
			}
		case strings.HasPrefix(name, "anonunc_"):
			// trigger_assert_wrap/org.tsv:592 includes System.DmlException for addError at 50.0.
			key := strings.ReplaceAll(strings.TrimPrefix(name, "anonunc_"), "_", "-")
			program, err := vm.CompileAnonymousWithOptions("insert new Account(Name='"+key+"');", vm.CompileOptions{APIVersion: sourceAPI})
			if err != nil {
				t.Fatal(err)
			}
			_, execErr := runners[sourceAPI].execute(program)
			if execErr == nil {
				t.Errorf("anonymous %s did not fail", name)
			} else if execErr.Error() != want {
				t.Errorf("anonymous %s\n got: %q\nwant: %q", name, execErr.Error(), want)
			}
			checked++
		}
	}
	if checked != len(rows) {
		t.Fatalf("checked %d of %d rows", checked, len(rows))
	}
}

func triggerWrapAnonymousCells(t *testing.T, runner *conformanceRunner, dir, api string) map[string]string {
	t.Helper()
	// Replay the native bulk block so its stack traces include the original
	// caller line numbers for every cell. See trigger_assert_wrap/org.tsv:554-555
	// for the two caller frames in anon_b_assert_dbT and anon_b_assert_ins at 50.0.
	source, err := os.ReadFile(filepath.Join(dir, "cells.apex"))
	if err != nil {
		t.Fatal(err)
	}
	program, err := vm.CompileAnonymousWithOptions(string(source), vm.CompileOptions{APIVersion: api})
	if err != nil {
		t.Fatal(err)
	}
	result, err := runner.execute(program)
	if err != nil {
		t.Fatal(err)
	}
	values := map[string]string{}
	for _, line := range result.Debug {
		if cell, ok := strings.CutPrefix(line, "CAP|"); ok {
			name, encoded, ok := strings.Cut(cell, "|")
			value, err := base64.StdEncoding.DecodeString(encoded)
			if !ok || err != nil {
				t.Fatalf("invalid anonymous observation %q", cell)
			}
			if _, duplicate := values[name]; duplicate {
				t.Fatalf("duplicate result for %s", name)
			}
			values[name] = string(value)
		}
	}
	return values
}

func checkTriggerWrapSingleCell(t *testing.T, runners map[string]*conformanceRunner, name, want string) {
	t.Helper()
	base := strings.TrimPrefix(name, "anon_")
	cut := strings.LastIndex(base, "_")
	kind, key := base[cut+1:], strings.ReplaceAll(base[:cut], "_", "-")
	for _, api := range []string{"62.0", "67.0"} {
		program, err := vm.CompileAnonymousWithOptions("System.debug('OBS|'+TWHelper.cell('"+kind+"','"+key+"'));", vm.CompileOptions{APIVersion: api})
		if err != nil {
			t.Fatal(err)
		}
		result, err := runners[api].execute(program)
		actual := ""
		if err != nil {
			actual = "UNCAUGHT " + err.Error()
		}
		for _, line := range result.Debug {
			if strings.HasPrefix(line, "OBS|") {
				actual = strings.TrimPrefix(line, "OBS|")
			}
		}
		// Matching sources retain all native caller frames, at line 1 of
		// the single-cell replay. The source-67/caller-62 control has none.
		replayWant := anonymousBlockFrames.ReplaceAllString(want, "")
		if api == "67.0" {
			replayWant = anonymousBlockFrames.ReplaceAllStringFunc(want, func(frames string) string {
				return strings.Repeat("\nAnonymousBlock: line 1, column 1", strings.Count(frames, "AnonymousBlock: line "))
			})
		}
		if actual != replayWant {
			t.Errorf("anonymous %s at %s\n got: %q\nwant: %q", name, api, actual, replayWant)
		}
	}
}

func triggerAssertWrapProject(t *testing.T, src, api string) string {
	t.Helper()
	if api == "67.0" {
		return src
	}
	dir := t.TempDir()
	err := filepath.WalkDir(src, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dir, rel)
		if entry.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		if rel == "org.tsv" || rel == "RUN-FACTS.txt" {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if strings.HasSuffix(path, "-meta.xml") || strings.HasSuffix(path, "sfdx-project.json") {
			data = []byte(strings.ReplaceAll(string(data), "67.0", api))
		}
		return os.WriteFile(target, data, 0o644)
	})
	if err != nil {
		t.Fatal(err)
	}
	return dir
}

// TestTriggerAssertWrapTestResultStackAPI62 replays the isTest unc_* stacks at
// API 62.0 (the rows are identical at 62.0 and 67.0). The test-result stack
// holds one frame per Apex method, with the DML statement's line, like native.
func TestTriggerAssertWrapTestResultStackAPI62(t *testing.T) {
	src := filepath.Join("testdata", "trigger_assert_wrap")
	dir := triggerAssertWrapProject(t, src, "62.0")
	native := map[string]string{}
	file, err := os.Open(filepath.Join(src, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 1<<20), 1<<20)
	for scanner.Scan() {
		fields := strings.SplitN(scanner.Text(), "\t", 5)
		if len(fields) != 5 || fields[0] != "62.0" || fields[1] != "isTest" || fields[3] != "observed" || !strings.HasPrefix(fields[2], "unc") {
			continue
		}
		var payload struct {
			Value string `json:"value"`
		}
		if err := json.Unmarshal([]byte(fields[4]), &payload); err != nil {
			t.Fatal(err)
		}
		_, stack, _ := strings.Cut(payload.Value, "|Class.TWTests.")
		native[fields[2]] = "Class.TWTests." + stack
	}
	index := loadTestIndex(t, dir)
	if index.HasErrors() {
		t.Fatalf("synthetic project index: %v", index.Diagnostics)
	}
	run := Run(index, Options{SelectedClasses: []string{"TWTests"}, NoDiskCache: true})
	checked := 0
	for _, suite := range run.Suites {
		for _, testCase := range suite.Cases {
			want, ok := native[testCase.MethodName]
			if !ok || testCase.Problem == nil {
				continue
			}
			var frames []string
			for _, frame := range testCase.Problem.Stack {
				frames = append(frames, fmt.Sprintf("Class.%s: line %d, column 1", frame.Symbol, frame.Line))
			}
			if len(frames) != 1 || frames[0] != want {
				t.Errorf("test %s stack at 62.0\n got: %q\nwant: %q", testCase.MethodName, frames, want)
			}
			checked++
		}
	}
	if checked != len(native) {
		t.Fatalf("checked %d of %d native stacks", checked, len(native))
	}
}
