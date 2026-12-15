package apextest

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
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
	const retainedRows = 30
	if err != nil || len(rows) != 1+retainedRows+2*19 {
		t.Fatalf("invalid LiveMessage native observations, rows=%d: %v", len(rows), err)
	}
	nativeByAPI := make(map[string]map[string]any)
	for _, row := range rows[1 : 1+retainedRows] {
		api := row[0]
		// Each API has separate WorkPlan and missing-lookup rows. Unmarshal merges them.
		observed := nativeByAPI[api]
		if err := json.Unmarshal([]byte(row[1]), &observed); err != nil {
			t.Fatal(err)
		}
		nativeByAPI[api] = observed
	}
	observations := make(map[string][]map[string]any)
	for api, retained := range nativeByAPI {
		observations[api] = []map[string]any{retained}
	}
	for _, row := range rows[1+retainedRows:] {
		var observed map[string]any
		if err := json.Unmarshal([]byte(row[1]), &observed); err != nil {
			t.Fatal(err)
		}
		observations[row[0]] = append(observations[row[0]], observed)
	}
	for version := 50; version <= 68; version++ {
		api := fmt.Sprintf("%d.0", version)
		wantRows := 3 // The retained observation plus both independent replays.
		if version >= 52 && version <= 54 {
			wantRows = 2 // These APIs were first captured in the two replays.
		}
		wants := observations[api]
		if len(wants) != wantRows {
			t.Fatalf("API %s has %d native observations, want %d", api, len(wants), wantRows)
		}
		for _, feature := range []string{"LiveMessage", "livemessage"} {
			t.Run(api+"/"+feature, func(t *testing.T) {
				scratchDefinition := strings.Replace(string(definition), `"LiveMessage"`, `"`+feature+`"`, 1)
				class := "WorkPlanProbe62"
				if api >= "65.0" {
					class = "WorkPlanProbe67"
				}
				problem := runTier2DMLProbeWithScratchDefinition(t, filepath.Join(dir, "classes"), api, class, "probe", scratchDefinition)
				if problem == nil || problem.Type != "System.AssertException" {
					t.Fatalf("missing observation: %+v", problem)
				}
				capture := tier2DMLCapture(t, problem.Message)
				got, ok := capture["rows"].(map[string]any)
				if !ok {
					t.Fatalf("missing WorkPlan observation: %v", capture)
				}
				for row, want := range wants {
					if !reflect.DeepEqual(got, want) {
						t.Errorf("WorkPlan observation %d:\nSalesforce: %v\n     Glade: %v", row+1, want, got)
					}
				}
			})
		}
	}
}
