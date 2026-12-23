package apextest

import (
	"encoding/csv"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

// Each NullCore probe inserts three WorkCapacityUsage children: the first
// assigns a null ServiceTerritoryId and the other two reference new
// ServiceTerritory parents. The org has no Work Capacity feature.
//
// NATIVE work-capacity-disabled nulls_order_required_lookup/org.tsv:1614 istest 55.0
// NATIVE work-capacity-disabled nulls_order_required_lookup/org.tsv:2429 istest 58.0
// NATIVE work-capacity-disabled nulls_order_required_lookup/org.tsv:2700 istest 59.0
// NATIVE work-capacity-disabled nulls_order_required_lookup/org.tsv:5131 istest 68.0
// NATIVE work-capacity-disabled nulls_order_standard_lookups_followup/org.tsv:2279 istest 55.0
// NATIVE work-capacity-disabled nulls_order_standard_lookups_followup/org.tsv:3152 istest 58.0
// NATIVE work-capacity-disabled nulls_order_standard_lookups_followup/org.tsv:5480 istest 68.0
// NATIVE work-capacity-disabled nulls_order_remaining_lookup/org.tsv:179 istest 62.0
// NATIVE work-capacity-disabled nulls_order_remaining_lookup/org.tsv:3784 istest 68.0
// NATIVE work-capacity-disabled nulls_order_remaining_lookup/workcapacity-feature-disabled/org.tsv:2 istest 58.0
func TestWorkCapacityDisabledInsertNative(t *testing.T) {
	const conformance = "testdata/conformance"
	plain := nativeBoundaryMetadata{scratchDefinition: `{"edition":"Developer"}`}
	// Explicit system-mode child insert.
	t.Run("system", func(t *testing.T) {
		replayWorkCapacityRows(t, filepath.Join(conformance, "nulls_order_required_lookup"),
			"project/force-app/main/default/classes", "NullProbe62_06", "m14", 55, plain)
	})
	// Plain child insert.
	t.Run("default", func(t *testing.T) {
		replayWorkCapacityRows(t, filepath.Join(conformance, "nulls_order_standard_lookups_followup"),
			"project/force-app/main/default/classes", "NullProbe62_06", "m17", 55, plain)
	})
	// Child insert inside System.runAs in an org with LiveAgent and
	// LiveMessage. Its RUN-FACTS say APIs 50-56 used plain DML, so the
	// checked-in system-mode source replays from API 57.
	remaining := filepath.Join(conformance, "nulls_order_remaining_lookup")
	scratch, err := os.ReadFile(filepath.Join(remaining, "scratch-def.json"))
	if err != nil {
		t.Fatal(err)
	}
	featured := nativeBoundaryMetadata{scratchDefinition: string(scratch)}
	t.Run("runas", func(t *testing.T) {
		replayWorkCapacityRows(t, remaining, "force-app/main/default/classes", "NullProbe62_06", "m01", 57, featured)
	})
	t.Run("runas-cluster", func(t *testing.T) {
		replayTier2LookupRows(t, filepath.Join(remaining, "force-app/main/default/classes"), "NullCore62",
			readNativeTSV(t, filepath.Join(remaining, "workcapacity-feature-disabled", "org.tsv")), featured)
	})
}

func replayWorkCapacityRows(t *testing.T, fixture, classes, class, method string, firstAPI int, metadata nativeBoundaryMetadata) {
	t.Helper()
	file, err := os.Open(filepath.Join(fixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma, reader.FieldsPerRecord = '\t', 4
	rows, err := reader.ReadAll()
	if err != nil || strings.Join(rows[0], ",") != "api,object,field,observation" {
		t.Fatalf("invalid native table: %v", err)
	}
	replayed := 0
	for _, row := range rows[1:] {
		if row[1] != "WorkCapacityUsage" || row[2] != "ServiceTerritoryId" {
			continue
		}
		api := row[0]
		major, err := strconv.Atoi(strings.TrimSuffix(api, ".0"))
		if err != nil {
			t.Fatalf("invalid native api %q", api)
		}
		if major < firstAPI {
			continue
		}
		var want map[string]any
		if err := json.Unmarshal([]byte(row[3]), &want); err != nil {
			t.Fatal(err)
		}
		replayed++
		t.Run(api, func(t *testing.T) {
			result := runTier2LookupMethod(t, filepath.Join(fixture, classes), api, class, method, "NullCore62", metadata)
			_, payload, ok := strings.Cut(result, "CAPTURE|WorkCapacityUsage|")
			var report map[string]map[string]any
			if !ok || json.Unmarshal([]byte(payload), &report) != nil {
				t.Fatalf("invalid capture: %s", result)
			}
			if got := report["ServiceTerritoryId"]; !reflect.DeepEqual(got, want) {
				t.Errorf("Glade %v\nnative %v", got, want)
			}
		})
	}
	if replayed != 68-firstAPI+1 {
		t.Fatalf("replayed %d native rows from API %d", replayed, firstAPI)
	}
}
