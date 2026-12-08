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

const messagingSessionProbeFamily = "nulls_order_messaging_conversation_boundary"

func TestMessagingSessionRequiredFieldsNativeConformance(t *testing.T) {
	runTier2DMLNativeConformance(t, messagingSessionProbeFamily, "messaging-session-required-fields",
		"classes", 4, "rows")
}

func TestMessagingSessionLiveMessageNativeConformance(t *testing.T) {
	dir := filepath.Join("testdata/conformance", messagingSessionProbeFamily)
	definition, err := os.ReadFile(filepath.Join(dir, "scratch-def.json"))
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(dir, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	reader := csv.NewReader(strings.NewReader(string(data)))
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil || len(rows) != 5 {
		t.Fatalf("invalid LiveMessage native observations, rows=%d: %v", len(rows), err)
	}
	nativeByAPI := make(map[string]map[string]any)
	for _, row := range rows[1:] {
		api := row[0]
		// Each API has separate WorkPlan and missing-lookup rows. Unmarshal merges them.
		observed := nativeByAPI[api]
		if err := json.Unmarshal([]byte(row[1]), &observed); err != nil {
			t.Fatal(err)
		}
		nativeByAPI[api] = observed
	}
	for _, probe := range []struct{ api, feature string }{
		{"62.0", "LiveMessage"},
		{"62.0", "livemessage"},
		{"67.0", "LiveMessage"},
		{"67.0", "livemessage"},
	} {
		api, feature := probe.api, probe.feature
		t.Run(api+"/"+feature, func(t *testing.T) {
			scratchDefinition := strings.Replace(string(definition), `"LiveMessage"`, `"`+feature+`"`, 1)
			want := nativeByAPI[api]
			class := "WorkPlanProbe" + strings.TrimSuffix(api, ".0")
			problem := runTier2DMLProbeWithScratchDefinition(t, filepath.Join(dir, "classes"), api, class, "probe", scratchDefinition)
			if problem == nil || problem.Type != "System.AssertException" {
				t.Fatalf("missing observation: %+v", problem)
			}
			capture := tier2DMLCapture(t, problem.Message)
			got, ok := capture["rows"].(map[string]any)
			if !ok {
				t.Fatalf("missing WorkPlan observation: %v", capture)
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("WorkPlan observation:\nSalesforce: %v\n     Glade: %v", want, got)
			}
		})
	}
}
