package apextest

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/soql"
	"github.com/glade-sh/glade/internal/storage"
)

func TestStandardLookupFollowupNativeOrder(t *testing.T) {
	rows := readScopeRunnerTSV(t, filepath.Join(followupLookupFixture, "org.tsv"), []string{"api", "object", "field", "observation"})
	checked := 0
	for _, row := range rows {
		api, object, field := row[0], row[1], row[2]
		var observation map[string]any
		if err := json.Unmarshal([]byte(row[3]), &observation); err != nil {
			t.Fatal(err)
		}
		if _, skipped := observation["skip"]; skipped {
			continue
		}
		checked++
		t.Run(api+"/"+object+"."+field, func(t *testing.T) {
			org := storage.NewOrgState()
			org.APIVersion = api
			storage.EnsureStandardObject(&org, object)
			parentType, _ := observation["parentType"].(string)
			storage.EnsureStandardObject(&org, parentType)
			storage.EnsureUniqueKeyPrefixes(&org)
			state := org.Objects[object]
			parentPrefix := org.Objects[parentType].Definition.KeyPrefix
			if parentPrefix == "" || state.Definition.KeyPrefix == "" {
				t.Fatalf("missing standard key prefix for %s or %s", parentType, object)
			}
			labels := make(map[storage.ID]string)
			// N is the null lookup. L and H reference the lower and higher parent IDs.
			for i, label := range []string{"N", "L", "H"} {
				id := storage.ID(fmt.Sprintf("%s%012d", state.Definition.KeyPrefix, i+1))
				fields := make(map[string]storage.Value)
				if label != "N" {
					fields[field] = storage.IDValue(storage.ID(fmt.Sprintf("%s%012d", parentPrefix, i)))
				}
				labels[id] = label
				state.Records[id] = storage.Record{ID: id, Object: object, Fields: fields}
			}
			for _, tail := range nullsOrderTails {
				result, err := soql.ParseAndExecute(org, "SELECT Id FROM "+object+" ORDER BY "+field+" "+tail)
				if err != nil {
					t.Fatal(err)
				}
				if len(result.Records) != len(labels) {
					t.Fatalf("returned %d records, want %d", len(result.Records), len(labels))
				}
				var got strings.Builder
				for _, record := range result.Records {
					got.WriteString(labels[record.ID])
				}
				if want := observation[tail]; got.String() != want {
					t.Errorf("%s: got %q, native %q", tail, got.String(), want)
				}
			}
		})
	}
	if checked != 26 {
		t.Fatalf("replayed %d native orderings, want 26", checked)
	}
}
