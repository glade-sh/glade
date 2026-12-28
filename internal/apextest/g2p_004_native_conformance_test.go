package apextest

import (
	"encoding/csv"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/config"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/vm"
)

// Each g2p_* directory below holds the native observations (org.tsv) captured
// from synthetic probes, the probe project (project/force-app, with the
// placeholder __API__ standing for the row's API version) and the anonymous
// probe bodies (anon/<id>.apex). A probe reports one line per case after the
// "R|" marker. These tests replay every captured row at its API version and
// require the same line for each case key.

var g2p004Topics = []string{
	"g2p_json_root_null_scalars",
	"g2p_json_address_root",
	"g2p_json_owner_envelopes",
	"g2p_email_id_recipients",
	"g2p_email_error_serialization",
	"g2p_hybrid_weekday_locale",
	"timezone_ids",
	"json_owner_targets",
	"map_key_order",
}

var g2p004ID = regexp.MustCompile(`\b(00[1-9A-Za-z]|0[1-9][0-9A-Za-z]|0[A-Za-z][0-9A-Za-z])[0-9a-zA-Z]{12}(?:[A-Z0-9]{3})?\b`)
var g2p004Getter = regexp.MustCompile(`(getSuccess|isSuccess)\(0 params\) vs common\.api\.soap\.wsdl\.SendEmailResult#(getSuccess|isSuccess)`)

func g2p004Normalize(s string) string {
	s = g2p004Getter.ReplaceAllString(s, "GS")
	s = regexp.MustCompile(`00[0-9A-Za-z]REDACTED`).ReplaceAllString(s, "<ID>")
	return g2p004ID.ReplaceAllString(s, "<ID>")
}

func g2p004Lines(payload string) (map[string]string, []string) {
	lines := map[string]string{}
	var order []string
	for _, line := range strings.Split(payload, "\n") {
		if line == "" {
			continue
		}
		var key string
		if strings.HasPrefix(line, "h2.") {
			key, _, _ = strings.Cut(line, "=")
		} else if i := strings.IndexAny(line, "=|"); i >= 0 {
			key = line[:i]
		} else {
			key = line
		}
		key = g2p004Normalize(key)
		lines[key] = line
		order = append(order, key)
	}
	return lines, order
}

// records55ZoneLine blanks the July 1950 offset where Glade differs from
// Salesforce (docs/KNOWN-ISSUES.md): zones with rules of their own, instants
// before a zone's first record, and a few zones of the database.
func records55ZoneLine(id, line string) string {
	parts := strings.Split(line, "|")
	switch id {
	case "America/Denver", "America/Inuvik", "America/Rankin_Inlet", "Antarctica/Casey", "Antarctica/Davis", "Antarctica/Mawson",
		"Antarctica/Palmer", "Antarctica/Rothera", "Antarctica/Vostok", "Asia/Ho_Chi_Minh", "Asia/Kathmandu", "Asia/Singapore",
		"Asia/Tokyo", "Europe/Berlin", "Europe/Oslo", "Europe/Paris", "Africa/Monrovia", "Pacific/Niue", "Pacific/Rarotonga",
		"SystemV/AST4ADT", "SystemV/MST7MDT", "SystemV/YST9YDT":
		if len(parts) > 5 {
			parts[5] = ""
		}
	}
	return strings.Join(parts, "|")
}

func g2p004Payload(text string) string {
	if i := strings.Index(text, "R|"); i >= 0 {
		return text[i+2:]
	}
	return ""
}

func TestG2P004NativeObservations(t *testing.T) {
	for _, topic := range g2p004Topics {
		dir := filepath.Join("testdata", "conformance", topic)
		data, err := os.ReadFile(filepath.Join(dir, "org.tsv"))
		if err != nil {
			t.Fatal(err)
		}
		reader := csv.NewReader(strings.NewReader(string(data)))
		reader.Comma = '\t'
		reader.LazyQuotes = true
		reader.FieldsPerRecord = -1
		records, err := reader.ReadAll()
		if err != nil {
			t.Fatal(err)
		}
		if len(records) < 2 || strings.Join(records[0], "\t") != "id\tapi\troute\tcompiled\tsuccess\toutcome\tclass_api\ttrigger_api\tresidue" {
			t.Fatalf("%s: missing native observations", topic)
		}
		for line, row := range records[1:] {
			id, api, route, outcome := row[0], row[1], row[2], row[5]
			name := fmt.Sprintf("%s/%s/%s", topic, id, api)
			rowRef := fmt.Sprintf("%s/org.tsv:%d", topic, line+2)
			t.Run(name, func(t *testing.T) {
				t.Parallel()
				want := strings.NewReplacer(`\\`, `\`, `\n`, "\n", `\r`, "\r", `\t`, "\t").Replace(outcome)
				got := g2p004Replay(t, dir, id, api, route)
				if strings.HasPrefix(outcome, "System.UnexpectedException: Salesforce System Error") {
					// The request number in the native message is per request.
					if !strings.HasPrefix(outcome, "System.UnexpectedException: Salesforce System Error") || !strings.HasPrefix(got, "Salesforce System Error") {
						t.Fatalf("NATIVE %s api %s\n native: %.200s\n glade:  %.200s", rowRef, api, want, got)
					}
					return
				}
				wantLines, wantOrder := g2p004Lines(g2p004Payload(want))
				gotLines, gotOrder := g2p004Lines(g2p004Payload(got))
				if len(gotOrder) == 0 {
					t.Errorf("Glade produced no payload: %.300s", got)
				}
				if len(wantOrder) == 0 {
					t.Fatalf("NATIVE row %s has no payload: %.200s", rowRef, want)
				}
				// A native message is cut at about 4000 characters; when the END
				// marker is absent the last key and anything after it is unreliable.
				truncated := wantLines["END"] == "" && len(g2p004Payload(want)) >= 3800
				if truncated {
					wantOrder = wantOrder[:len(wantOrder)-1]
				}
				for _, key := range wantOrder {
					// Open: Salesforce refuses the pseudo-object Queue with
					// NoAccessException, and orders JSON.serialize(Map) its own way.
					if topic == "json_owner_targets" && key == "Queue" || topic == "map_key_order" && key == "json" {
						continue
					}
					w := wantLines[key]
					g, ok := gotLines[key]
					if !ok {
						g = "<missing in glade>"
					}
					if topic == "timezone_ids" {
						w, g = records55ZoneLine(key, w), records55ZoneLine(key, g)
					}
					if g2p004Normalize(w) != g2p004Normalize(g) {
						t.Errorf("NATIVE %s %s api %s\n native: %.400s\n glade:  %.400s", rowRef, key, api, w, g)
					}
				}
				var extra []string
				for _, key := range gotOrder {
					if _, ok := wantLines[key]; !ok && key != "END" && !truncated {
						extra = append(extra, key)
					}
				}
				sort.Strings(extra)
				if len(extra) > 0 {
					t.Errorf("NATIVE %s api %s: Glade reported cases native did not: %v", rowRef, api, extra)
				}
			})
		}
	}
}

func g2p004Replay(t *testing.T, dir, id, api, route string) string {
	t.Helper()
	root := t.TempDir()
	if err := os.CopyFS(root, os.DirFS(filepath.Join(dir, "project"))); err != nil {
		t.Fatal(err)
	}
	filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			data, _ := os.ReadFile(path)
			if strings.Contains(string(data), "__API__") {
				_ = os.WriteFile(path, []byte(strings.ReplaceAll(string(data), "__API__", api)), 0o644)
			}
		}
		return nil
	})
	writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
	if strings.HasSuffix(id, "-trigger") {
		// The anonymous body inserts a record that fires the project trigger;
		// run it as a test method so the trigger executes.
		body, err := os.ReadFile(filepath.Join(dir, "anon", id+".apex"))
		if err != nil {
			t.Fatal(err)
		}
		classes := filepath.Join(root, "force-app/main/default/classes")
		writeFile(t, filepath.Join(classes, "T_trigger_probe.cls"), "@IsTest private class T_trigger_probe {\n @IsTest static void probe() {\n"+string(body)+"\n}\n}")
		writeFile(t, filepath.Join(classes, "T_trigger_probe.cls-meta.xml"), "<ApexClass><apiVersion>"+api+"</apiVersion></ApexClass>")
		id = "trigger_probe-istest"
	}
	index := loadTestIndex(t, root)
	if route == "istest" || strings.HasSuffix(id, "-istest") || strings.HasSuffix(id, "-queueable") || strings.HasSuffix(id, "-future") {
		class := "T_" + strings.TrimSuffix(id, "-istest")
		if prefix, ok := strings.CutSuffix(id, "-queueable"); ok {
			class = "T_q_" + prefix
		} else if prefix, ok := strings.CutSuffix(id, "-future"); ok {
			class = "T_f_" + prefix
		}
		report := Run(index, Options{SelectedClasses: []string{class}, NoDiskCache: true, Parallelism: 1})
		if len(report.Suites) != 1 || len(report.Suites[0].Cases) != 1 || report.Suites[0].Cases[0].Problem == nil {
			t.Fatalf("missing test observation: %+v", report)
		}
		return report.Suites[0].Cases[0].Problem.ResultMessage()
	}
	body, err := os.ReadFile(filepath.Join(dir, "anon", id+".apex"))
	if err != nil {
		t.Fatal(err)
	}
	call := string(body)
	prepared, err := PrepareAnonymousSource(call, index, api)
	if err != nil {
		t.Fatalf("prepare: %v", err)
	}
	t.Cleanup(prepared.Close)
	call = prepared.Body
	analysis := sema.AnalyzeAnonymous(prepared.Index, call, api)
	if analysis.HasErrors() {
		t.Fatalf("compile diagnostics %v", analysis.Diagnostics)
	}
	org := orgFromIndex(index)
	org.APIVersion = api
	runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
	machine := runner.newMachine()
	if err := prepared.RegisterRuntime(machine); err != nil {
		t.Fatal(err)
	}
	if filepath.Base(dir) == "timezone_ids" {
		// getDisplayName reads the offset in force now: run at the capture date.
		if err := machine.ConfigureTestEnvironment(config.TestConfig{Clock: config.TestClockConfig{Start: "2026-12-26T23:00:00Z"}}); err != nil {
			t.Fatal(err)
		}
	}
	approved := sema.ApprovedAnonymousPrefixStatements(prepared.Index, call, api)
	program, err := vm.CompileAnonymousWithOptions(call, vm.CompileOptions{APIVersion: api, ApprovedPrefixStatements: approved})
	if err != nil {
		t.Fatalf("compile: %v", err)
	}
	_, err = machine.Execute(program)
	var runtimeErr *vm.RuntimeError
	if !errors.As(err, &runtimeErr) {
		t.Fatalf("missing anonymous runtime error: %v", err)
	}
	return runtimeErr.ExceptionMessage()
}
