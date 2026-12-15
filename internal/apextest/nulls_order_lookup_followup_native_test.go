package apextest

import (
	"encoding/csv"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

const followupLookupFixture = "testdata/conformance/nulls_order_standard_lookups_followup"

func followupLookupRows(t *testing.T) [][]string {
	t.Helper()
	file, err := os.Open(filepath.Join(followupLookupFixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	r := csv.NewReader(file)
	r.Comma = '\t'
	r.FieldsPerRecord = 4
	rows, err := r.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	return rows
}

func TestStandardLookupFollowupNativeOrdering(t *testing.T) {
	classesDir := filepath.Join(followupLookupFixture, "project", "force-app", "main", "default", "classes")
	methods := map[string]struct{ class, method string }{
		"Swarm":                    {"NullProbe62_05", "m19"},
		"DevopsEnvDeployment":      {"NullProbe62_01", "m18"},
		"DevopsEnvDeploymentMbr":   {"NullProbe62_01", "m19"},
		"AlternativePaymentMethod": {"NullProbe62_00", "m02"},
		"PaymentGatewayLog":        {"NullProbe62_04", "m08"},
	}
	seen := 0
	for _, row := range followupLookupRows(t)[1:] {
		api, object, field := row[0], row[1], row[2]
		var want map[string]any
		if err := json.Unmarshal([]byte(row[3]), &want); err != nil {
			t.Fatal(err)
		}
		if _, skip := want["skip"]; skip {
			continue
		}
		seen++
		t.Run(api+"/"+object+"."+field, func(t *testing.T) {
			probe, ok := methods[object]
			if !ok {
				t.Fatalf("missing probe for %s.%s", object, field)
			}
			result := runTier2LookupMethod(t, classesDir, api, probe.class, probe.method, "NullCore62",
				nativeBoundaryMetadata{scratchDefinition: `{"edition":"Developer"}`})
			_, payload, ok := strings.Cut(result, "CAPTURE|"+object+"|")
			var report map[string]map[string]any
			if !ok || json.Unmarshal([]byte(payload), &report) != nil {
				t.Fatalf("invalid capture: %s", result)
			}
			if got := report[field]; !reflect.DeepEqual(got, want) {
				t.Errorf("Glade %v, native %v", got, want)
			}
		})
	}
	if seen != 26 {
		t.Fatalf("replayed %d successful lookup observations, want 26", seen)
	}
}
