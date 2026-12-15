package apextest

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"strings"
	"testing"
)

func TestSchemaConstructorPopulationNativeConformance(t *testing.T) {
	const file = "schema_constructor_population_native.json"
	var evidence struct {
		NativeFacetCount, ReplayedNativeFacetCount int
		Capture                                    struct {
			CapturedBody, CapturedBodySHA256 string
			ExcludedFacets                   []string
		}
		Rows []struct {
			Anonymous, Named string
			Cells            []struct {
				API, Route, NativeSHA256 string
				Native                   map[string]any
				Provenance               struct {
					SourceAPI, TransportAPI, Context, RawAnswerSHA256, CapturedBodySHA256 string
					OriginalNativeFacetCount                                              int
					OriginalNative                                                        map[string]any
				}
			}
		}
		UnobservedShapes []struct {
			ObservationStatus, Facet string
			NativeByCell             map[string][]any
		}
	}
	raw, err := os.ReadFile("testdata/conformance/" + file)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &evidence); err != nil {
		t.Fatal(err)
	}
	if evidence.NativeFacetCount != 240 || evidence.ReplayedNativeFacetCount != 228 || len(evidence.Rows) != 1 || len(evidence.UnobservedShapes) != 2 {
		t.Fatal("incomplete population observation facets")
	}
	capture := evidence.Capture
	if !reflect.DeepEqual(capture.ExcludedFacets, []string{"masterRecordType.keys", "nullRecordType.keys"}) || fmt.Sprintf("%x", sha256.Sum256([]byte(capture.CapturedBody))) != capture.CapturedBodySHA256 {
		t.Fatal("changed original capture source")
	}
	replay := strings.Replace(capture.CapturedBody,
		"System.assert(false,'SCOPED_NATIVE|'+JSON.serialize(cells));",
		"cells.remove('masterRecordType.keys');\ncells.remove('nullRecordType.keys');\nSystem.debug('SCOPED_NATIVE|'+JSON.serialize(cells));", 1)
	row := evidence.Rows[0]
	if row.Anonymous != replay || row.Named != replay {
		t.Fatal("changed replay transformation or observed implementation carry")
	}
	for i, carry := range evidence.UnobservedShapes {
		if carry.ObservationStatus != "observed-not-implemented" || carry.Facet != capture.ExcludedFacets[i] || len(carry.NativeByCell) != 6 {
			t.Fatal("changed observed implementation carry")
		}
	}
	for _, cell := range row.Cells {
		p := cell.Provenance
		key := cell.API + "/" + cell.Route
		if p.SourceAPI != cell.API || p.TransportAPI != cell.API || p.Context != cell.Route || len(p.RawAnswerSHA256) != 64 || p.RawAnswerSHA256 != cell.NativeSHA256 || p.CapturedBodySHA256 != capture.CapturedBodySHA256 || p.OriginalNativeFacetCount != 40 || len(p.OriginalNative) != 40 {
			t.Fatalf("incomplete native provenance for %s", key)
		}
		for _, carry := range evidence.UnobservedShapes {
			nativeKeys, ok := p.OriginalNative[carry.Facet].([]any)
			carriedKeys, present := carry.NativeByCell[key]
			if !ok || len(nativeKeys) != 0 || !present || carriedKeys == nil || len(carriedKeys) != 0 {
				t.Fatalf("missing observed empty populated keys for %s/%s", key, carry.Facet)
			}
			delete(p.OriginalNative, carry.Facet)
			t.Logf("excluded from the original replay %s/%s: native=[]", key, carry.Facet)
		}
		if !reflect.DeepEqual(p.OriginalNative, cell.Native["value"]) {
			t.Fatalf("replay excludes more than the carried facets for %s", key)
		}
	}
	// The shared harness's legacy UnobservedShapes field also carries observed
	// implementation gaps; the checks above retain their exact native values.
	runScopedNativeConformance(t, file, "SchemaConstructorPopulationObservation", 1, 6, 12)
}

// schema_constructor_population_native.json records empty masterRecordType.keys
// for anonymous and saved Apex at source APIs 62, 67, and 68.
func TestSchemaMasterRecordTypeConstructorPopulatedFields(t *testing.T) {
	const body = `
		SObject value = Account.SObjectType.newSObject('012000000000000AAA', false);
		System.assertEquals(new Set<String>(), value.getPopulatedFieldsAsMap().keySet());
	`
	const class = "MasterRecordTypePopulationProbe"
	classes := map[string]string{class: "@IsTest private class " + class + " { @IsTest static void probe() {" + body + "} }"}
	for _, api := range []string{"62.0", "67.0", "68.0"} {
		t.Run(api+"/anonymous", func(t *testing.T) {
			index := nativeBoundaryIndex(t, api, nil, nil)
			org := orgFromIndex(index)
			org.APIVersion = api
			runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
			if _, err := runAnonymousObservation(t, runner, index, body, api); err != nil {
				t.Fatal(err)
			}
		})
		t.Run(api+"/istest", func(t *testing.T) {
			requireVersionOracleSavedObservation(t, api, class+".probe", `[{"method":"probe","status":"pass"}]`, classes)
		})
	}
}
