package storage

import (
	"encoding/csv"
	"encoding/json"
	"os"
	"slices"
	"testing"
)

func TestMessagingMessageTypeNativeConformance(t *testing.T) {
	f, err := os.Open("testdata/messaging_message_type/org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	reader := csv.NewReader(f)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil || len(rows) != 1+19*6 {
		t.Fatalf("MessageType native rows: %d, %v", len(rows), err)
	}
	for _, row := range rows[1:] {
		if row[1] != "rest-describe" {
			continue
		}
		t.Run(row[0]+"/"+row[2], func(t *testing.T) {
			var entries []struct {
				Value   string
				Label   string
				Active  bool
				Default bool `json:"defaultValue"`
			}
			if err := json.Unmarshal([]byte(row[3]), &entries); err != nil || len(entries) != 25 {
				t.Fatalf("MessageType native values: %d, %v", len(entries), err)
			}
			want := make([]PicklistValue, len(entries))
			for i, entry := range entries {
				want[i] = PicklistValue{Value: entry.Value, Label: entry.Label, Active: entry.Active, Default: entry.Default}
			}
			definition, ok := StandardObjectDefinition(row[2])
			if !ok {
				t.Fatalf("missing standard definition for %s", row[2])
			}
			field := definition.Fields["MessageType"]
			if got := StandardDescribePicklistValues(row[2], field); !slices.Equal(got, want) {
				t.Errorf("public MessageType values = %v, want %v", got, want)
			}

			// Older fixtures may carry only the first 20 values. Describing
			// one projects the full list without writing to the fixture.
			field.PicklistValues = slices.Clone(want[:20])
			if got := StandardDescribePicklistValues(row[2], field); !slices.Equal(got, want) {
				t.Errorf("public values for an older field = %v, want %v", got, want)
			}
			if !slices.Equal(field.PicklistValues, want[:20]) {
				t.Errorf("describe changed the stored MessageType values: %v", field.PicklistValues)
			}

			field.PicklistValuesConfigured = true
			if got := StandardDescribePicklistValues(row[2], field); !slices.Equal(got, field.PicklistValues) {
				t.Errorf("configured MessageType values = %v, want %v", got, field.PicklistValues)
			}
		})
	}
}
