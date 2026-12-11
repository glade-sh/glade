package apextest

import (
	"encoding/json"
	"fmt"
	"maps"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/sema"
)

type cartObservation struct{ class, method, phase, outcome, citation string }

func TestCartNeighborNative(t *testing.T) {
	const dir = "testdata/conformance/g2p_cart_neighbors"
	type variant struct{ class, api string }
	groups := map[variant][]cartObservation{}
	for i, r := range readNativeTSV(t, filepath.Join(dir, "org.tsv")) {
		k := variant{r["class"], r["api"]}
		citation := fmt.Sprintf("NATIVE %s.%s internal/apextest/%s/org.tsv:%d %s %s", k.class, r["method"], dir, i+2, r["route"], k.api)
		groups[k] = append(groups[k], cartObservation{k.class, r["method"], r["phase"], r["outcome"], citation})
	}

	plans := readNativeTSV(t, filepath.Join(dir, "cases.tsv"))
	sources := map[string]string{}
	for _, p := range plans {
		for _, name := range append(strings.Fields(p["dependencies"]), p["class"]) {
			if _, ok := sources[name]; ok {
				continue
			}
			path := filepath.Join(dir, name+".cls")
			switch name {
			case "CartGroupProbe":
				path = "testdata/conformance/cart_item_delivery_group/CartGroupProbe.cls"
			case "OrchSlice", "OrchSliceTest":
				path = "testdata/conformance/cart_orchestrator_runtime/project/force-app/main/default/classes/" + name + ".cls"
			}
			sources[name] = readSavedApexFixture(t, path)
		}
	}
	shape := nativeBoundaryMetadata{scratchDefinition: readSavedApexFixture(t, "testdata/conformance/cart_billing_address/project/config/project-scratch-def.json")}
	fixedAPI := map[string]string{"BasketRecords": "68.0"}
	expectedVariants := 0
	for _, p := range plans {
		expectedVariants += len(strings.Fields(p["apis"]))
	}
	for v := 50; v <= 68; v++ {
		api := fmt.Sprintf("%d.0", v)
		t.Run(api, func(t *testing.T) {
			accepted := map[string]string{}
			var runtimeRows []cartObservation
			var selected []string
			for _, p := range plans {
				if !slices.Contains(strings.Fields(p["apis"]), api) {
					continue
				}

				class := p["class"]
				rows := groups[variant{class, api}]
				if len(rows) == 0 {
					t.Fatalf("missing native rows for %s", class)
				}
				classes := map[string]string{class: sources[class]}
				for _, dep := range strings.Fields(p["dependencies"]) {
					classes[dep] = sources[dep]
				}
				if rows[0].phase == "compile" {
					idx := nativeBoundaryIndexWithClassAPIs(t, api, classes, nil, fixedAPI, shape)
					var got, want []string
					for _, d := range append(idx.Diagnostics, sema.Analyze(idx).Diagnostics...) {
						if d.Severity != diagnostic.Error {
							continue
						}
						msg := d.NativeMessage
						if msg == "" {
							msg = d.Message
						}
						got = append(got, msg)
					}
					for _, r := range rows {
						if r.phase != "compile" {
							t.Fatal("mixed compiler and execution outcomes for " + class)
						}
						want = append(want, r.outcome)
					}
					slices.Sort(want)
					slices.Sort(got)
					if !slices.Equal(want, got) {
						t.Errorf("%s: native diagnostics %q, Glade %q", rows[0].citation, want, got)
					}
					continue
				}
				methods := strings.Fields(p["methods"])
				var captured []string
				for _, r := range rows {
					switch r.phase {
					case "test":
						captured = append(captured, r.method)
					case "setup":
					default:
						t.Fatalf("%s: unknown execution phase %q", r.citation, r.phase)
					}
				}
				slices.Sort(methods)
				slices.Sort(captured)
				if !slices.Equal(methods, captured) {
					t.Fatalf("%s: planned methods %v, captured %v", class, methods, captured)
				}
				maps.Copy(accepted, classes)
				selected = append(selected, class)
				runtimeRows = append(runtimeRows, rows...)
			}

			idx := nativeBoundaryIndexWithClassAPIs(t, api, accepted, nil, fixedAPI, shape)
			analysis := sema.Analyze(idx)
			if idx.HasErrors() || analysis.HasErrors() {
				t.Fatalf("native compiled; Glade diagnostics: %v %v", idx.Diagnostics, analysis.Diagnostics)
			}
			run := Run(idx, Options{SelectedClasses: selected, NoDiskCache: true, Parallelism: 1})
			type key struct{ class, method string }
			results := map[key]string{}
			setupPassed := map[string]bool{}
			for _, s := range run.Suites {
				for _, c := range s.Cases {
					k := key{c.ClassName, c.MethodName}
					if _, ok := results[k]; ok {
						t.Fatalf("duplicate Glade result %v", k)
					}
					result := string(c.Status)
					if c.Problem != nil {
						result = c.Problem.Type + ": " + c.Problem.Message
					}
					results[k] = result
					if !c.EntryNotRun {
						setupPassed[c.ClassName] = true
					}
				}
			}
			for _, setup := range run.SetupResults {
				k := key{setup.ClassName, setup.MethodName}
				if _, ok := results[k]; ok {
					t.Fatalf("duplicate Glade result %v", k)
				}
				results[k] = string(setup.Status)
			}
			for _, r := range runtimeRows {
				if r.phase == "setup" {
					// A thrown setup exception prevents invocation of the consuming test.
					if !setupPassed[r.class] || r.outcome != "Pass" {
						t.Errorf("%s: setup outcome differs", r.citation)
					}
				}
				k := key{r.class, r.method}
				if got, ok := results[k]; !ok || !cartNativeOutcomeEqual(got, r.outcome) {
					t.Errorf("%s: native %q, Glade %q", r.citation, r.outcome, got)
				}
				delete(results, k)
			}
			if len(results) > 0 {
				t.Fatalf("unexpected Glade results: %v", results)
			}
		})
	}
	// Also reject evidence for an unplanned class or source API.
	if expectedVariants != len(groups) {
		t.Errorf("planned %d class/API pairs, captured %d", expectedVariants, len(groups))
	}
}

func cartNativeOutcomeEqual(got, want string) bool {
	if got == want || got == "pass" && want == "Pass" {
		return true
	}
	// Compare the entire observation, allowing JSON object fields in any order.
	i, j := strings.IndexByte(got, '{'), strings.IndexByte(want, '{')
	if i < 0 || j < 0 || got[:i] != want[:j] {
		return false
	}
	var a, b any
	return json.Unmarshal([]byte(got[i:]), &a) == nil && json.Unmarshal([]byte(want[j:]), &b) == nil && reflect.DeepEqual(a, b)
}
