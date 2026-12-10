package apextest

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/vm"
)

// Legal Apex observations are separate from duplicate registration and
// dependency-overlay loader controls: native Apex has no such source inventory.
func TestConstructorInvocationNativeConformance(t *testing.T) {
	type observation struct {
		API, Route, ID, Method, Anonymous string
		Classes                           map[string]string
		TestClass                         string
		Native                            json.RawMessage
	}
	var data struct {
		NativeFilesSHA256 map[string]string
		Rows              []observation
		Rejections        []struct {
			API, Message string
			Source       string
		}
	}
	raw, err := os.ReadFile("testdata/conformance/constructor_invocation_native.json")
	if err != nil {
		t.Fatal(err)
	}
	if err = json.Unmarshal(raw, &data); err != nil {
		t.Fatal(err)
	}
	if len(data.Rows) != 18 || len(data.Rejections) != 3 {
		t.Fatal("incomplete constructor observations")
	}
	if len(data.NativeFilesSHA256) == 0 {
		t.Fatal("missing native evidence binding")
	}
	const fixture = "testdata/native-capture/44626d86c3f1"
	var additional []string
	for name, expected := range data.NativeFilesSHA256 {
		raw, err := os.ReadFile(filepath.Join(fixture, name))
		if err != nil {
			t.Fatal(err)
		}
		if name == "org.tsv" {
			// The first 21 data rows are bound to the original evidence packet.
			parts := bytes.SplitAfterN(raw, []byte("\n"), 23)
			if len(parts) != 23 {
				t.Fatal("incomplete constructor capture")
			}
			raw = bytes.Join(parts[:22], nil)
			additional = strings.Split(strings.TrimSuffix(string(parts[22]), "\n"), "\n")
		}
		digest := sha256.Sum256(raw)
		if hex.EncodeToString(digest[:]) != expected {
			t.Fatalf("native evidence changed: %s", name)
		}
	}
	if len(additional) != 112 {
		t.Fatalf("additional constructor observations: %d", len(additional))
	}
	versions := map[string]int{}
	originals := append([]observation(nil), data.Rows...)
	for _, line := range additional {
		cells := strings.SplitN(line, "\t", 5)
		if len(cells) != 5 {
			t.Fatalf("invalid native row: %q", line)
		}
		api, route, id, status, value := cells[0], cells[1], cells[2], cells[3], cells[4]
		versions[api]++
		if route == "deploy" {
			if id != "DUPLICATE_SIGNATURE" || status != "rejected" || !strings.Contains(value, "Method already defined: <init>") {
				t.Fatalf("missing duplicate declaration rejection: %q", line)
			}
			continue
		}
		matched := false
		for _, original := range originals {
			if original.API != "62.0" || original.Route != route || original.ID != id {
				continue
			}
			if status != "observed" || !json.Valid([]byte(value)) {
				t.Fatalf("missing constructor observation: %q", line)
			}
			suffix := strings.TrimSuffix(api, ".0")
			rename := strings.NewReplacer("OwnedCtor62", "OwnedCtor"+suffix, "PcConstructorCountsA62Test", "PcConstructorCountsA"+suffix+"Test")
			row := original
			row.API, row.Native = api, json.RawMessage(value)
			row.Anonymous, row.TestClass = rename.Replace(row.Anonymous), rename.Replace(row.TestClass)
			row.Classes = make(map[string]string, len(original.Classes))
			for name, source := range original.Classes {
				row.Classes[rename.Replace(name)] = rename.Replace(source)
			}
			data.Rows = append(data.Rows, row)
			matched = true
			break
		}
		if !matched {
			t.Fatalf("unknown constructor case: %q", line)
		}
	}
	for _, api := range []string{"50.0", "51.0", "52.0", "53.0", "54.0", "55.0", "56.0", "57.0", "58.0", "59.0", "60.0", "61.0", "63.0", "64.0", "65.0", "66.0"} {
		if count := versions[api]; count != 7 {
			t.Fatalf("API %s has %d constructor observations, want 7", api, count)
		}
	}
	seen := map[string]bool{}
	for _, row := range data.Rows {
		key := row.API + "/" + row.Route + "/" + row.ID
		t.Run(key, func(t *testing.T) {
			if seen[key] {
				t.Fatal("duplicate cell")
			}
			seen[key] = true
			if row.API != "62.0" && row.API != "67.0" && row.API != "68.0" && versions[row.API] != 7 {
				t.Fatal("unobserved API")
			}
			if row.Route == "isTest" {
				source := nativeBoundaryRoute{ID: row.ID, Classes: row.Classes, Tests: []string{row.TestClass}, TestMethod: row.Method}
				residualObservationObserveExact(t, row.API, row.Route, source, nativeObservationExpected{Outcome: "runtime", Value: row.Native})
				return
			}
			if row.Route != "anonymous" {
				t.Fatal("unobserved route")
			}
			index := nativeBoundaryIndex(t, row.API, row.Classes, nil)
			analysis := sema.Analyze(index)
			anonymous := sema.AnalyzeAnonymous(index, row.Anonymous, row.API)
			if index.HasErrors() || analysis.HasErrors() || anonymous.HasErrors() {
				t.Fatalf("native accepted; diagnostics=%v %v %v", index.Diagnostics, analysis.Diagnostics, anonymous.Diagnostics)
			}
			program, err := vm.CompileAnonymousWithOptions(row.Anonymous, vm.CompileOptions{APIVersion: row.API})
			if err != nil {
				t.Fatal(err)
			}
			org := orgFromIndex(index)
			runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
			result, err := runner.execute(program)
			if err != nil {
				t.Fatal(err)
			}
			marker := "NATIVE_RESULT|" + row.ID + "|"
			var payload string
			for _, line := range result.Debug {
				if strings.HasPrefix(line, marker) {
					if payload != "" {
						t.Fatal("duplicate observation")
					}
					payload = strings.TrimPrefix(line, marker)
				}
			}
			var got, want map[string]any
			if json.Unmarshal([]byte(payload), &got) != nil || json.Unmarshal(row.Native, &want) != nil || !reflect.DeepEqual(got, want) {
				t.Fatalf("native=%s local=%s", row.Native, payload)
			}
		})
	}
	for _, row := range data.Rejections {
		// A deployment rejection is evidence about an invalid declaration, not
		// evidence for choosing one of two VM-registered source implementations.
		if row.Source == "" || !strings.Contains(row.Message, "Method already defined: <init>") {
			t.Fatal("missing duplicate declaration rejection")
		}
		t.Logf("native API%s duplicate declaration rejected: %s", row.API, row.Message)
	}
}
