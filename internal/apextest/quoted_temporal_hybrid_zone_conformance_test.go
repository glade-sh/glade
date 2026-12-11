package apextest

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/vm"
)

const temporalCaptureDir = "testdata/conformance/g2p_date_null_tz/"

type temporalProbe struct {
	id, behavior, method, argument, document string
}

type temporalCell struct{ id, api, route string }
type temporalObservation struct {
	text string
	line int
}
type temporalOracle map[temporalCell]temporalObservation

func loadTemporalOracle(t *testing.T) ([]temporalProbe, temporalOracle) {
	t.Helper()
	cases := readScopeRunnerTSV(t, temporalCaptureDir+"cases.tsv", []string{"case", "behavior", "method", "argument", "document"})
	rows := readScopeRunnerTSV(t, temporalCaptureDir+"org.tsv", []string{"case", "api", "route", "observation"})
	// Eight JSON cases on both routes, all 426 active zones and an unknown-zone
	// control on the explicit route, plus four full runAs sweeps.
	if len(cases) != 8+426+1 || len(rows) != 19*(len(cases)+8)+4*426 {
		t.Errorf("incomplete native matrix: %d cases, %d observations", len(cases), len(rows))
	}
	var probes []temporalProbe
	seenIDs, seenInputs := map[string]bool{}, map[string]bool{}
	for _, c := range cases {
		input := strings.Join(c[2:], "\t")
		if seenIDs[c[0]] || seenInputs[input] {
			t.Fatalf("duplicate case %q", c)
		}
		seenIDs[c[0]], seenInputs[input] = true, true
		probes = append(probes, temporalProbe{c[0], c[1], c[2], c[3], c[4]})
	}
	native := make(temporalOracle, len(rows))
	for i, row := range rows {
		key := temporalCell{row[0], row[1], row[2]}
		if _, exists := native[key]; exists {
			t.Fatalf("duplicate native cell %+v", key)
		}
		native[key] = temporalObservation{row[3], i + 2}
	}
	return probes, native
}

func (native temporalOracle) want(t *testing.T, c temporalProbe, api, route string) string {
	t.Helper()
	obs, ok := native[temporalCell{c.id, api, route}]
	if !ok {
		t.Fatalf("missing %s/%s/%s", c.id, api, route)
	}
	t.Logf("NATIVE %s-%s-%s internal/apextest/%sorg.tsv:%d %s %s", c.behavior, c.method, c.argument, temporalCaptureDir, obs.line, route, api)
	return obs.text
}

func TestQuotedTemporalRootNativeConformance(t *testing.T) {
	cases, native := loadTemporalOracle(t)
	source, err := os.ReadFile(temporalCaptureDir + "QuotedTemporalRoot.cls")
	if err != nil {
		t.Fatal(err)
	}
	for major := 50; major <= 68; major++ {
		api := fmt.Sprintf("%d.0", major)
		t.Run(api, func(t *testing.T) {
			var named []string
			for _, c := range cases {
				if c.behavior == "hybrid-zone" {
					continue
				}
				want := native.want(t, c, api, "anonymous")
				body := fmt.Sprintf(`String observed;
try { observed=JSON.serialize(JSON.%s('%s',%s.class)); }
catch (Exception e) { observed='EXC|'+e.getTypeName()+'|'+e.getMessage(); }`, c.method, c.document, c.argument)
				program, err := vm.CompileAnonymousWithOptions(body, vm.CompileOptions{APIVersion: api})
				if err != nil {
					t.Fatal(err)
				}
				machine := vm.New(nil)
				if _, err := machine.Execute(program); err != nil {
					t.Fatal(err)
				}
				if got := machine.Globals["observed"].Text; got != want {
					t.Errorf("%s %s %s: got %q, native %q", c.id, c.method, c.argument, got, want)
				}
				named = append(named, native.want(t, c, api, "istest"))
			}
			payload, err := json.Marshal(named)
			if err != nil {
				t.Fatal(err)
			}
			runVMCoreSavedTest(t, "QuotedTemporalRoot.cls", source, nil, api, vmCoreNeighborAssert("observe", "OBS|", string(payload)))
		})
	}
}

func TestHybridFormatZoneInventoryNativeConformance(t *testing.T) {
	cases, native := loadTemporalOracle(t)
	source, err := os.ReadFile(temporalCaptureDir + "hybrid_zone.apex")
	if err != nil {
		t.Fatal(err)
	}
	for major := 50; major <= 68; major++ {
		api := fmt.Sprintf("%d.0", major)
		routes := []string{"anonymous"}
		if major == 50 || major == 62 || major == 67 || major == 68 {
			routes = append(routes, "istest-runAs")
		}
		for _, route := range routes {
			t.Run(api+"/"+route, func(t *testing.T) {
				body := string(source)
				if route == "istest-runAs" {
					body = strings.Replace(body, ", zone)", ")", 1)
				}
				program, err := vm.CompileAnonymousWithOptions(body, vm.CompileOptions{APIVersion: api})
				if err != nil {
					t.Fatal(err)
				}
				machine := vm.New(nil)
				for _, c := range cases {
					if c.behavior != "hybrid-zone" {
						continue
					}
					if route == "istest-runAs" {
						if c.argument == "Unlisted/Zone" {
							continue
						} // Not a User.TimeZoneSidKey picklist entry.
						machine.SetCurrentUser(storage.Record{Object: "User", Fields: map[string]storage.Value{
							"TimeZoneSidKey": storage.StringValue(c.argument), "LocaleSidKey": storage.StringValue("en_US"),
						}})
					} else {
						machine.Globals["zone"] = vm.String(c.argument)
					}
					want := native.want(t, c, api, route)
					if _, err := machine.Execute(program); err != nil {
						t.Errorf("%s: %v", c.argument, err)
						continue
					}
					if got := machine.Globals["observed"].Text; got != want {
						t.Errorf("%s: got %q, native %q", c.argument, got, want)
					}
				}
			})
		}
	}
}
